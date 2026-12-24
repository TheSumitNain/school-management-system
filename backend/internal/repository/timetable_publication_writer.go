package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

var ErrTimetablePublisherUnavailable = errors.New("timetable publisher database connection is not configured")
var ErrTimetablePublicationDateOutsideConfiguredRange = errors.New("publication effective date is outside the timetable configured Start Date–End Date range")
var ErrTimetablePublicationScheduleLeaseLost = errors.New("scheduled timetable publication lease was cancelled or superseded")

type timetablePublicationScheduleLeaseContextKey struct{}

type timetablePublicationScheduleLease struct {
	ScheduleID int64
	LeaseToken string
}

func withTimetablePublicationScheduleLease(ctx context.Context, scheduleID int64, leaseToken string) context.Context {
	return context.WithValue(ctx, timetablePublicationScheduleLeaseContextKey{},
		timetablePublicationScheduleLease{ScheduleID: scheduleID, LeaseToken: leaseToken})
}

func timetablePublicationScheduleLeaseFromContext(ctx context.Context) (timetablePublicationScheduleLease, bool) {
	lease, ok := ctx.Value(timetablePublicationScheduleLeaseContextKey{}).(timetablePublicationScheduleLease)
	return lease, ok
}


func validateTimetablePublicationConfiguredDateRange(startDate, endDate *string, effectiveFrom string) error {
	if startDate == nil || endDate == nil || *startDate == "" || *endDate == "" ||
		effectiveFrom < *startDate || effectiveFrom > *endDate {
		return ErrTimetablePublicationDateOutsideConfiguredRange
	}
	return nil
}

type PublishTimetableVersionInput struct {
	EffectiveFrom string
	Reason        string
}

func timetablePublicationWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		// PZ001 is reserved for a rejected publication authorization assertion.
		// It must never be translated into a retryable publication conflict.
		if pgErr.Code == "PZ001" {
			return ErrTimetablePublicationAuthorization
		}
		switch pgErr.Code {
		case "40001":
			return ErrTimetablePublicationConflict
		case "23505":
			if pgErr.ConstraintName == "ux_timetable_publications_version_once" ||
				pgErr.ConstraintName == "ux_timetable_publications_successor" ||
				pgErr.ConstraintName == "ux_timetable_publications_default_effective_from" ||
				pgErr.ConstraintName == "ux_timetable_publications_section_effective_from" {
				return ErrTimetablePublicationConflict
			}
		}
	}
	return timetableWriteError(err)
}

// PublishTimetableVersion revalidates the complete read-only impact inside the
// same transaction that appends the immutable publication, changes version
// status, and writes the audit event. The preview is never used as a token.
func (r *AcademicRepository) PublishTimetableVersion(
	ctx context.Context,
	actorID, schoolID, versionID int64,
	input PublishTimetableVersionInput,
) (*TimetablePublication, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || versionID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	if r.publicationDB == nil || r.publicationKeyID == "" || len(r.publicationSigningKey) != timetablePublicationAssertionKeyMinBytes {
		return nil, ErrTimetablePublisherUnavailable
	}

	tx, err := r.publicationDB.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin timetable publication: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := timetableAuthorize(ctx, tx, actorID, schoolID, "timetable.manage"); err != nil {
		return nil, err
	}
	timezone, _, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil {
		return nil, calendarErr
	}
	if err := lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil {
		return nil, err
	}
	if lease, scheduled := timetablePublicationScheduleLeaseFromContext(ctx); scheduled {
		if lease.ScheduleID <= 0 || lease.LeaseToken == "" {
			return nil, ErrTimetablePublicationScheduleLeaseLost
		}
		var leaseValid bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM public.timetable_publication_schedules
				WHERE id=$1 AND school_id=$2 AND timetable_version_id=$3
				  AND status='processing' AND lease_token=$4::uuid
			)
		`, lease.ScheduleID, schoolID, versionID, lease.LeaseToken).Scan(&leaseValid); err != nil {
			return nil, fmt.Errorf("verify scheduled timetable publication lease: %w", err)
		}
		if !leaseValid {
			return nil, ErrTimetablePublicationScheduleLeaseLost
		}
	}

	var academicYearID int64
	if err := tx.QueryRow(ctx, `
		SELECT academic_year_id FROM public.timetable_versions
		WHERE id=$1 AND school_id=$2
	`, versionID, schoolID).Scan(&academicYearID); err != nil {
		return nil, timetableWriteError(err)
	}
	txRepository := NewAcademicRepository(tx)
	impact, err := txRepository.LoadTimetablePublicationImpact(
		ctx, actorID, schoolID, academicYearID, versionID,
		TimetablePublicationImpactInput{EffectiveFrom: input.EffectiveFrom, Reason: input.Reason},
	)
	if err != nil {
		return nil, err
	}
	if len(impact.Conflicts) > 0 || len(impact.Blockers) > 0 {
		return nil, ErrTimetablePublicationBlocked
	}

	var predecessor any
	if impact.Plan.Publication.GlobalPredecessorPublicationID != nil {
		predecessor = *impact.Plan.Publication.GlobalPredecessorPublicationID
	}
	var publication TimetablePublication
	nonce, err := NewTimetablePublicationAssertionNonce()
	if err != nil {
		return nil, err
	}
	issuedAt := time.Now().UTC().Truncate(time.Second)
	assertion := TimetablePublicationAssertion{
		KeyID: r.publicationKeyID,
		ActorPrincipalID: actorID,
		SchoolID: schoolID,
		AcademicYearID: academicYearID,
		TimetableVersionID: versionID,
		EffectiveFrom: impact.Plan.Publication.EffectiveFrom,
		Reason: impact.Plan.Reason,
		ExpectedPredecessorID: impact.Plan.Publication.GlobalPredecessorPublicationID,
		IssuedAt: issuedAt,
		Nonce: nonce,
	}
	_, signature, err := SignTimetablePublicationAssertion(assertion, r.publicationSigningKey)
	if err != nil {
		return nil, err
	}

	err = tx.QueryRow(ctx, `
		SELECT id,school_id,academic_year_id,scope_type,section_id,
		       day_scope_type,weekday_mask,priority,timetable_version_id,
		       to_char(effective_from,'YYYY-MM-DD'),supersedes_publication_id,published_at
		FROM public.publish_timetable_version($1,$2,$3,$4,$5::date,$6,$7,$8,$9,$10,$11,$12)`,
		actorID, schoolID, academicYearID, versionID,
		impact.Plan.Publication.EffectiveFrom, impact.Plan.Reason, predecessor,
		r.publicationKeyID, r.publicationSigningKey, signature, issuedAt, nonce[:],
	).Scan(
		&publication.ID, &publication.SchoolID, &publication.AcademicYearID,
		&publication.ScopeType, &publication.SectionID, &publication.DayScopeType,
		&publication.WeekdayMask, &publication.Priority, &publication.TimetableVersionID,
		&publication.EffectiveFrom, &publication.SupersedesPublicationID, &publication.PublishedAt,
	)
	if err != nil {
		return nil, timetablePublicationWriteError(fmt.Errorf("append timetable publication: %w", err))
	}
	publication.EffectiveUntilExclusive = impact.Plan.EffectiveUntilExclusive
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit timetable publication: %w", err)
	}
	return &publication, nil
}
