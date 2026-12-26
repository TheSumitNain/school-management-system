package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"school-management-system/internal/schooltime"
)

// RunDueTimetablePublicationSchedules claims a bounded batch through the
// runtime-only SECURITY DEFINER boundary and publishes through the dedicated
// signed publisher connection. It deliberately processes one claimed row at a
// time so the lease window is not consumed while later jobs wait in memory.
func (r *AcademicRepository) RunDueTimetablePublicationSchedules(ctx context.Context, limit int) (int, error) {
	if r == nil || r.db == nil {
		return 0, ErrAcademicAccessDenied
	}
	if r.publicationDB == nil || r.publicationKeyID == "" || len(r.publicationSigningKey) != timetablePublicationAssertionKeyMinBytes {
		return 0, ErrTimetablePublisherUnavailable
	}
	if limit != 1 {
		return 0, ErrInvalidTimetableInput
	}

	rows, err := r.db.Query(ctx, `
		SELECT `+timetablePublicationScheduleColumns+`
		FROM public.claim_due_timetable_publication_schedules($1)
		ORDER BY effective_from,id
	`, limit)
	if err != nil {
		return 0, fmt.Errorf("claim due timetable publication schedules: %w", err)
	}
	claimed := make([]TimetablePublicationSchedule, 0, limit)
	for rows.Next() {
		item, scanErr := scanTimetablePublicationSchedule(rows)
		if scanErr != nil {
			rows.Close()
			return 0, fmt.Errorf("scan claimed timetable publication schedule: %w", scanErr)
		}
		if item.LeaseToken == "" || item.Status != "processing" {
			rows.Close()
			return 0, fmt.Errorf("claimed timetable publication schedule has no active lease")
		}
		claimed = append(claimed, *item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, fmt.Errorf("iterate claimed timetable publication schedules: %w", err)
	}
	rows.Close()

	processed := 0
	var firstErr error
	for i := range claimed {
		if ctx.Err() != nil {
			return processed, ctx.Err()
		}
		if err := r.processClaimedTimetablePublicationSchedule(ctx, claimed[i]); err != nil && firstErr == nil {
			firstErr = err
		}
		processed++
	}
	return processed, firstErr
}

func (r *AcademicRepository) processClaimedTimetablePublicationSchedule(
	ctx context.Context, schedule TimetablePublicationSchedule,
) error {
	calendar, err := schooltime.NewCalendar(schedule.SchoolTimezone)
	if err != nil {
		return r.failClaimedTimetablePublicationSchedule(ctx, schedule, "The saved school timezone is invalid.")
	}
	calendarCtx, err := schooltime.WithCalendar(ctx, calendar)
	if err != nil {
		return r.failClaimedTimetablePublicationSchedule(ctx, schedule, "The saved school calendar could not be initialized.")
	}

	// Recover both the commit-before-completion crash window and a manual
	// publication of this same version while its Auto-publish job was pending.
	// A timetable version is immutable after publication; never append it twice
	// merely because the admin used Apply Now before the worker claimed the job.
	var existingID int64
	lookupErr := r.db.QueryRow(ctx, `
		SELECT id
		FROM public.timetable_publications
		WHERE school_id=$1 AND academic_year_id=$2 AND timetable_version_id=$3
	`, schedule.SchoolID, schedule.AcademicYearID, schedule.TimetableVersionID).Scan(&existingID)
	if lookupErr == nil {
		return r.completeClaimedTimetablePublicationSchedule(ctx, schedule, existingID)
	}
	if !errors.Is(lookupErr, pgx.ErrNoRows) {
		// Do not treat a database or permission failure as evidence that no
		// publication exists; only the driver's explicit no-row result is safe.
		return r.retryClaimedTimetablePublicationSchedule(ctx, schedule, lookupErr)
	}

	publication, publishErr := r.publishClaimedTimetableVersion(calendarCtx, schedule)
	if errors.Is(publishErr, ErrTimetablePublicationScheduleLeaseLost) {
		// Withdrawal already invalidated this claim while holding the school
		// schedule mutex. The cancelled row is terminal; do not retry/fail it.
		return nil
	}
	if publishErr != nil {
		if isTerminalScheduledTimetablePublicationError(publishErr) {
			return r.failClaimedTimetablePublicationSchedule(ctx, schedule, publishErr.Error())
		}
		return r.retryClaimedTimetablePublicationSchedule(ctx, schedule, publishErr)
	}
	return r.completeClaimedTimetablePublicationSchedule(ctx, schedule, publication.ID)
}


func (r *AcademicRepository) publishClaimedTimetableVersion(
	ctx context.Context, schedule TimetablePublicationSchedule,
) (*TimetablePublication, error) {
	publishCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	heartbeatDone := make(chan struct{})
	heartbeatErr := make(chan error, 1)
	go func() {
		defer close(heartbeatDone)
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-publishCtx.Done():
				return
			case <-ticker.C:
				var renewed bool
				err := r.db.QueryRow(publishCtx, `
					SELECT public.renew_timetable_publication_schedule_lease($1,$2::uuid)
				`, schedule.ID, schedule.LeaseToken).Scan(&renewed)
				if err != nil || !renewed {
					if err == nil { err = fmt.Errorf("publication schedule lease was lost during publish") }
					select { case heartbeatErr <- err: default: }
					cancel()
					return
				}
			}
		}
	}()

	// Carry the claimed lease into the publication transaction. Keep this
	// derived context separate: the heartbeat goroutine concurrently observes
	// publishCtx cancellation and must not race with reassignment.
	scheduledPublishCtx := withTimetablePublicationScheduleLease(publishCtx, schedule.ID, schedule.LeaseToken)
	publication, publishErr := r.PublishTimetableVersion(
		scheduledPublishCtx, schedule.ActorPrincipalID, schedule.SchoolID, schedule.TimetableVersionID,
		PublishTimetableVersionInput{EffectiveFrom: schedule.EffectiveFrom, Reason: schedule.Reason},
	)
	cancel()
	<-heartbeatDone
	select {
	case err := <-heartbeatErr:
		return nil, fmt.Errorf("renew publication schedule lease: %w", err)
	default:
	}
	return publication, publishErr
}

func isTerminalScheduledTimetablePublicationError(err error) bool {
	var overlap *TimetablePublicationOverlapError
	return errors.As(err, &overlap) ||
		errors.Is(err, ErrTimetablePublicationScheduleLeaseLost) ||
		errors.Is(err, ErrTimetablePublicationBlocked) ||
		errors.Is(err, ErrTimetablePublicationAuthorization) ||
		errors.Is(err, ErrTimetableAccessDenied) ||
		errors.Is(err, ErrInvalidTimetableInput) ||
		errors.Is(err, ErrTimetableNotFound)
}

func (r *AcademicRepository) completeClaimedTimetablePublicationSchedule(
	ctx context.Context, schedule TimetablePublicationSchedule, publicationID int64,
) error {
	var completed bool
	err := r.db.QueryRow(ctx, `
		SELECT public.complete_timetable_publication_schedule($1,$2::uuid,$3)
	`, schedule.ID, schedule.LeaseToken, publicationID).Scan(&completed)
	if err != nil {
		return fmt.Errorf("complete timetable publication schedule %d: %w", schedule.ID, err)
	}
	if !completed {
		return fmt.Errorf("timetable publication schedule %d lease was lost before completion", schedule.ID)
	}
	return nil
}

func (r *AcademicRepository) failClaimedTimetablePublicationSchedule(
	ctx context.Context, schedule TimetablePublicationSchedule, reason string,
) error {
	var failed bool
	err := r.db.QueryRow(ctx, `
		SELECT public.fail_timetable_publication_schedule($1,$2::uuid,$3)
	`, schedule.ID, schedule.LeaseToken, reason).Scan(&failed)
	if err != nil {
		return fmt.Errorf("mark timetable publication schedule %d failed: %w", schedule.ID, err)
	}
	if !failed {
		return fmt.Errorf("timetable publication schedule %d lease was lost before failure recording", schedule.ID)
	}
	return nil
}

func (r *AcademicRepository) retryClaimedTimetablePublicationSchedule(
	ctx context.Context, schedule TimetablePublicationSchedule, cause error,
) error {
	var retried bool
	err := r.db.QueryRow(ctx, `
		SELECT public.retry_timetable_publication_schedule($1,$2::uuid,$3)
	`, schedule.ID, schedule.LeaseToken, cause.Error()).Scan(&retried)
	if err != nil {
		return fmt.Errorf("retry timetable publication schedule %d: %w", schedule.ID, err)
	}
	if !retried {
		return fmt.Errorf("timetable publication schedule %d lease was lost before retry recording", schedule.ID)
	}
	return nil
}

// TimetablePublicationWorkerInterval is intentionally conservative: the
// database lease and SKIP LOCKED claim function remain the concurrency source
// of truth across multiple API instances.
const TimetablePublicationWorkerInterval = 15 * time.Second

// RunTimetablePublicationWorker runs until cancellation. It is separate from
// API request handling so startup can gate it on completed database migration
// and the presence of the dedicated publisher credentials.
func (r *AcademicRepository) RunTimetablePublicationWorker(ctx context.Context, onError func(error)) {
	ticker := time.NewTicker(TimetablePublicationWorkerInterval)
	defer ticker.Stop()
	for {
		if err:=r.RefreshTimetablePublicationAlerts(ctx); err!=nil && !errors.Is(err,context.Canceled) && onError!=nil {
			onError(err)
		}
		if _, err := r.RunDueTimetablePublicationSchedules(ctx, 1); err != nil && !errors.Is(err, context.Canceled) && onError != nil {
			onError(err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
