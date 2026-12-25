package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrTimetablePublisherUnavailable = errors.New("timetable publisher database connection is not configured")
var ErrTimetablePublicationDateOutsideConfiguredRange = errors.New("publication effective date is outside the timetable configured Start Date–End Date range")
var ErrTimetablePublicationScheduleLeaseLost = errors.New("scheduled timetable publication lease was cancelled or superseded")


type timetablePublishedEditApplyContextKey struct{}
type timetablePublishedEditApplyContext struct { WorkspaceID string; SchoolID int64; AcademicYearID int64; ChildVersionID int64 }

func withTimetablePublishedEditApplyContext(ctx context.Context, workspaceID string, schoolID, yearID, childVersionID int64) context.Context {
	return context.WithValue(ctx,timetablePublishedEditApplyContextKey{},timetablePublishedEditApplyContext{WorkspaceID:workspaceID,SchoolID:schoolID,AcademicYearID:yearID,ChildVersionID:childVersionID})
}
func isTimetablePublishedEditApplyContext(ctx context.Context,schoolID,yearID,versionID int64) bool {
	value,ok:=ctx.Value(timetablePublishedEditApplyContextKey{}).(timetablePublishedEditApplyContext)
	return ok&&value.WorkspaceID!=""&&value.SchoolID==schoolID&&value.AcademicYearID==yearID&&value.ChildVersionID==versionID
}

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
		case "40001", "23P01", "55000":
			return ErrTimetablePublicationConflict
		case "23505":
			if pgErr.ConstraintName == "ux_timetable_publications_successor" ||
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

	publication, err := r.publishTimetableVersionInTx(ctx, tx, actorID, schoolID, versionID, input)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit timetable publication: %w", err)
	}
	return publication, nil
}

// publishTimetableVersionInTx appends a signed publication using a caller-owned
// transaction. The caller must authorize timetable.manage and hold the
// timezone-row + school schedule mutex. Published-edit Apply uses this after
// its signed source withdrawal so both lifecycle events commit or roll back
// together.
func (r *AcademicRepository) publishTimetableVersionInTx(
	ctx context.Context,
	tx pgx.Tx,
	actorID, schoolID, versionID int64,
	input PublishTimetableVersionInput,
) (*TimetablePublication, error) {
	if r == nil || tx == nil || actorID <= 0 || schoolID <= 0 || versionID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	if r.publicationKeyID == "" || len(r.publicationSigningKey) != timetablePublicationAssertionKeyMinBytes {
		return nil, ErrTimetablePublisherUnavailable
	}
	if lease, scheduled := timetablePublicationScheduleLeaseFromContext(ctx); scheduled {
		if lease.ScheduleID <= 0 || lease.LeaseToken == "" {
			return nil, ErrTimetablePublicationScheduleLeaseLost
		}
		var leaseValid bool
		if err := tx.QueryRow(ctx, `
			SELECT public.assert_timetable_publication_schedule_lease($1,$2::uuid,$3,$4)
		`, lease.ScheduleID, lease.LeaseToken, schoolID, versionID).Scan(&leaseValid); err != nil {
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
	if !isTimetablePublishedEditApplyContext(ctx,schoolID,academicYearID,versionID) {
		if err := rejectTimetableWorkspaceChild(ctx,tx,schoolID,academicYearID,versionID); err != nil { return nil,err }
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
		FROM public.publish_timetable_version_with_lifecycle($1,$2,$3,$4,$5::date,$6,$7,$8,$9,$10,$11,$12)`,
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
	return &publication, nil
}

// withdrawTimetablePublicationInTx performs the signed withdrawal using a caller-owned
// transaction. The caller must have authorized the actor and acquired the school
// timetable write mutex; this lets deletion append withdrawal and tombstone atomically.
func (r *AcademicRepository) withdrawTimetablePublicationInTx(
	ctx context.Context, tx pgx.Tx, actorID, schoolID, versionID int64, reason string,
) (int64, error) {
	return r.withdrawTimetablePublicationInTxAtDate(ctx, tx, actorID, schoolID, versionID, reason, "")
}

// withdrawTimetablePublicationInTxAtDate appends a signed withdrawal at the
// exact supplied school-local date. An empty date preserves the legacy
// Move-to-Draft behavior; Published-edit Apply supplies the same date used by
// the successor publication. The database assertion enforces its lower bound.
type sameRecordTimetableEdit struct {
	publicationID int64
	effectiveDate string
	reason string
}

func (r *AcademicRepository) beginSameRecordTimetableEditInTx(
	ctx context.Context, tx pgx.Tx, actorID, schoolID, yearID, versionID int64, reason string,
) (*sameRecordTimetableEdit, error) {
	if r == nil || tx == nil || actorID <= 0 || schoolID <= 0 || yearID <= 0 || versionID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	if r.publicationKeyID == "" || len(r.publicationSigningKey) != timetablePublicationAssertionKeyMinBytes {
		return nil, ErrTimetablePublisherUnavailable
	}
	normalizedReason, err := normalizeTimetablePublicationReason(reason)
	if err != nil { return nil, err }
	var publicationID int64
	if err := tx.QueryRow(ctx, `
		SELECT publication_id FROM public.lock_timetable_publication_for_withdrawal($1,$2)
	`, schoolID, versionID).Scan(&publicationID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) { return nil, ErrTimetableNotFound }
		return nil, fmt.Errorf("load Published timetable episode for same-record edit: %w", err)
	}
	var effectiveDate string
	if err := tx.QueryRow(ctx, `
		SELECT GREATEST((statement_timestamp() AT TIME ZONE school.timezone)::date,publication.effective_from)::text
		  FROM public.schools school
		  JOIN public.timetable_publications publication ON publication.school_id=school.id
		 WHERE school.id=$1 AND publication.id=$2 AND publication.timetable_version_id=$3
	`, schoolID, publicationID, versionID).Scan(&effectiveDate); err != nil {
		return nil, timetableWriteError(err)
	}
	var lifecycleHeadID int64
	if err := tx.QueryRow(ctx, `
		SELECT lifecycle_head_id FROM public.read_timetable_publication_lifecycle_head($1)
	`, schoolID).Scan(&lifecycleHeadID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) { return nil, ErrTimetablePublicationConflict }
		return nil, fmt.Errorf("load lifecycle head for same-record timetable edit: %w", err)
	}
	if lifecycleHeadID <= 0 { return nil, ErrTimetablePublicationConflict }
	nonce, err := NewTimetablePublicationAssertionNonce()
	if err != nil { return nil, err }
	issuedAt := time.Now().UTC().Truncate(time.Second)
	assertion := TimetablePublicationWithdrawalAssertion{
		KeyID:r.publicationKeyID,ActorPrincipalID:actorID,SchoolID:schoolID,
		TimetableVersionID:versionID,PublicationID:publicationID,
		ExpectedLifecycleHeadID:&lifecycleHeadID,EffectiveSchoolDate:effectiveDate,
		Reason:normalizedReason,IssuedAt:issuedAt,Nonce:nonce,
	}
	_,signature,err:=SignTimetablePublicationWithdrawalAssertion(assertion,r.publicationSigningKey)
	if err!=nil{return nil,err}
	var eventID int64
	if err:=tx.QueryRow(ctx,`
		SELECT public.begin_timetable_version_same_record_edit($1,$2,$3,$4,$5,$6,$7,$8,$9,$10::date,$11,$12)
	`,assertion.KeyID,r.publicationSigningKey,signature,assertion.IssuedAt,assertion.Nonce[:],
		actorID,schoolID,versionID,publicationID,effectiveDate,normalizedReason,lifecycleHeadID).Scan(&eventID);err!=nil{
		return nil,timetablePublicationWithdrawalWriteError(fmt.Errorf("begin same-record timetable edit: %w",err))
	}
	if eventID<=0{return nil,ErrTimetablePublicationConflict}
	return &sameRecordTimetableEdit{publicationID:publicationID,effectiveDate:effectiveDate,reason:normalizedReason},nil
}

func (r *AcademicRepository) finishSameRecordTimetableEditInTx(
	ctx context.Context,tx pgx.Tx,actorID,schoolID,yearID,versionID int64,edit *sameRecordTimetableEdit,
) error {
	if r==nil||tx==nil||edit==nil||actorID<=0||schoolID<=0||yearID<=0||versionID<=0||
		edit.publicationID<=0||edit.effectiveDate==""||edit.reason=="" {return ErrInvalidTimetableInput}
	nonce,err:=NewTimetablePublicationAssertionNonce();if err!=nil{return err}
	issuedAt:=time.Now().UTC().Truncate(time.Second)
	predecessorID:=edit.publicationID
	assertion:=TimetablePublicationAssertion{
		KeyID:r.publicationKeyID,ActorPrincipalID:actorID,SchoolID:schoolID,
		AcademicYearID:yearID,TimetableVersionID:versionID,EffectiveFrom:edit.effectiveDate,
		Reason:edit.reason,ExpectedPredecessorID:&predecessorID,IssuedAt:issuedAt,Nonce:nonce,
	}
	_,signature,err:=SignTimetablePublicationAssertion(assertion,r.publicationSigningKey);if err!=nil{return err}
	var publicationID int64
	if err:=tx.QueryRow(ctx,`
		SELECT publication.id FROM public.finish_timetable_version_same_record_edit(
			$1,$2,$3,$4,$5::date,$6,$7,$8,$9,$10,$11,$12
		) publication
	`,actorID,schoolID,yearID,versionID,edit.effectiveDate,edit.reason,predecessorID,
		assertion.KeyID,r.publicationSigningKey,signature,assertion.IssuedAt,assertion.Nonce[:]).Scan(&publicationID);err!=nil{
		return timetablePublicationWriteError(fmt.Errorf("finish same-record timetable edit: %w",err))
	}
	if publicationID<=0{return ErrTimetablePublicationConflict}
	return nil
}

func (r *AcademicRepository) withTimetableVersionMutation(
	ctx context.Context, actorID, schoolID, yearID, versionID int64,
	mutate func(pgx.Tx, string) error,
) error {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || yearID <= 0 || versionID <= 0 || mutate == nil {
		return ErrInvalidTimetableInput
	}
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.manage"); err != nil { return err }
	tx, err := r.db.Begin(ctx)
	if err != nil { return fmt.Errorf("begin timetable version mutation: %w", err) }
	defer func() { _ = tx.Rollback(ctx) }()
	timezone, today, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil { return calendarErr }
	if err := lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil { return err }
	if err := rejectTimetableWorkspaceSource(ctx, tx, schoolID, yearID, versionID); err != nil { return err }
	edit, err := r.beginPublishedTimetableEditIfNeededInTx(ctx, tx, actorID, schoolID, yearID, versionID)
	if err != nil { return err }
	if err := rejectTimetableWorkspaceChild(ctx, tx, schoolID, yearID, versionID); err != nil { return err }
	if err := mutate(tx, today); err != nil { return err }
	if edit != nil {
		impact, impactErr := NewAcademicRepository(tx).LoadTimetablePublicationImpact(ctx, actorID, schoolID, yearID, versionID, TimetablePublicationImpactInput{EffectiveFrom: edit.effectiveDate, Reason: edit.reason})
		if impactErr != nil { return impactErr }
		if !impact.CanPublish || len(impact.Blockers) > 0 || len(impact.Conflicts) > 0 { return ErrTimetablePublicationBlocked }
		if err := r.finishSameRecordTimetableEditInTx(ctx, tx, actorID, schoolID, yearID, versionID, edit); err != nil { return err }
	}
	if err := tx.Commit(ctx); err != nil { return fmt.Errorf("commit timetable version mutation: %w", err) }
	return nil
}

func withTimetableVersionMutationResult[T any](
	ctx context.Context, r *AcademicRepository, actorID, schoolID, yearID, versionID int64,
	mutate func(pgx.Tx, string) (T, error),
) (T, error) {
	var result T
	if mutate == nil { return result, ErrInvalidTimetableInput }
	err := r.withTimetableVersionMutation(ctx, actorID, schoolID, yearID, versionID, func(tx pgx.Tx, today string) error {
		value, mutationErr := mutate(tx, today)
		if mutationErr != nil { return mutationErr }
		result = value
		return nil
	})
	return result, err
}

func (r *AcademicRepository) beginPublishedTimetableEditIfNeededInTx(
	ctx context.Context,tx pgx.Tx,actorID,schoolID,yearID,versionID int64,
)(*sameRecordTimetableEdit,error){
	var status string
	if err:=tx.QueryRow(ctx,`
		SELECT status FROM public.timetable_versions WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 FOR UPDATE
	`,versionID,schoolID,yearID).Scan(&status);err!=nil{return nil,timetableWriteError(err)}
	switch status{
	case "draft": return nil,nil
	case "published":
		return r.beginSameRecordTimetableEditInTx(ctx,tx,actorID,schoolID,yearID,versionID,
			"Timetable updated by an authorized school administrator.")
	default: return nil,ErrTimetablePublicationConflict
	}
}

func (r *AcademicRepository) withdrawTimetablePublicationInTxAtDate(
	ctx context.Context, tx pgx.Tx, actorID, schoolID, versionID int64, reason, selectedEffectiveDate string,
) (int64, error) {
	normalizedReason, err := normalizeTimetablePublicationReason(reason)
	if err != nil {
		return 0, err
	}
	var publicationID int64
	if err := tx.QueryRow(ctx, `
		SELECT publication_id
		  FROM public.lock_timetable_publication_for_withdrawal($1,$2)
	`, schoolID, versionID).Scan(&publicationID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrTimetableNotFound
		}
		return 0, fmt.Errorf("load Published timetable episode for withdrawal: %w", err)
	}
	var requestedDate any
	if selectedEffectiveDate != "" {
		requestedDate = selectedEffectiveDate
	}
	var effectiveDate string
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(
		         $4::date,
		         GREATEST(
		           (statement_timestamp() AT TIME ZONE school.timezone)::date,
		           publication.effective_from
		         )
		       )::text
		  FROM public.schools school
		  JOIN public.timetable_publications publication
		    ON publication.school_id=school.id
		 WHERE school.id=$1
		   AND publication.id=$2
		   AND publication.timetable_version_id=$3
	`, schoolID, publicationID, versionID, requestedDate).Scan(&effectiveDate); err != nil {
		return 0, timetableWriteError(err)
	}

	var expectedHeadID *int64
	var headID int64
	headErr := tx.QueryRow(ctx, `
		SELECT lifecycle_head_id
		  FROM public.read_timetable_publication_lifecycle_head($1)
	`, schoolID).Scan(&headID)
	if headErr == nil {
		expectedHeadID = &headID
	} else if !errors.Is(headErr, pgx.ErrNoRows) {
		return 0, fmt.Errorf("load timetable lifecycle head: %w", headErr)
	}

	nonce, err := NewTimetablePublicationAssertionNonce()
	if err != nil {
		return 0, err
	}
	issuedAt := time.Now().UTC().Truncate(time.Second)
	assertion := TimetablePublicationWithdrawalAssertion{
		KeyID: r.publicationKeyID, ActorPrincipalID: actorID, SchoolID: schoolID,
		TimetableVersionID: versionID, PublicationID: publicationID,
		ExpectedLifecycleHeadID: expectedHeadID, EffectiveSchoolDate: effectiveDate,
		Reason: normalizedReason, IssuedAt: issuedAt, Nonce: nonce,
	}
	_, signature, err := SignTimetablePublicationWithdrawalAssertion(assertion, r.publicationSigningKey)
	if err != nil {
		return 0, err
	}
	var eventID int64
	err = tx.QueryRow(ctx, `
		SELECT public.withdraw_timetable_publication($1,$2,$3,$4,$5,$6,$7,$8,$9,$10::date,$11,$12)
	`, assertion.KeyID, r.publicationSigningKey, signature, assertion.IssuedAt,
		assertion.Nonce[:], actorID, schoolID, versionID, publicationID, effectiveDate,
		normalizedReason, expectedHeadID).Scan(&eventID)
	if err != nil {
		return 0, timetablePublicationWithdrawalWriteError(fmt.Errorf("withdraw timetable publication: %w", err))
	}
	return eventID, nil
}

// WithdrawTimetablePublication moves the same Published timetable record to Draft.

func (r *AcademicRepository) withdrawTimetablePublicationForWorkspaceApplyInTxAtDate(
	ctx context.Context, tx pgx.Tx, actorID, schoolID, versionID int64,
	workspaceID string, expectedRevision, expectedLifecycleHeadID int64, reason, selectedEffectiveDate string,
) (int64, error) {
	normalizedReason, err := normalizeTimetablePublicationReason(reason)
	if err != nil { return 0, err }
	if strings.TrimSpace(workspaceID)=="" || expectedRevision<=0 || expectedLifecycleHeadID<=0 || selectedEffectiveDate=="" {
		return 0, ErrInvalidTimetableInput
	}
	var publicationID int64
	if err:=tx.QueryRow(ctx,`SELECT publication_id FROM public.lock_timetable_publication_for_withdrawal($1,$2)`,schoolID,versionID).Scan(&publicationID);err!=nil {
		if errors.Is(err,pgx.ErrNoRows){return 0,ErrTimetableNotFound}
		return 0,fmt.Errorf("load Published workspace source for withdrawal: %w",err)
	}
	nonce,err:=NewTimetablePublicationAssertionNonce()
	if err!=nil{return 0,err}
	issuedAt:=time.Now().UTC().Truncate(time.Second)
	assertion:=TimetablePublicationWithdrawalAssertion{
		KeyID:r.publicationKeyID,ActorPrincipalID:actorID,SchoolID:schoolID,
		TimetableVersionID:versionID,PublicationID:publicationID,
		ExpectedLifecycleHeadID:&expectedLifecycleHeadID,
		EffectiveSchoolDate:selectedEffectiveDate,Reason:normalizedReason,IssuedAt:issuedAt,Nonce:nonce,
	}
	_,signature,err:=SignTimetablePublicationWithdrawalAssertion(assertion,r.publicationSigningKey)
	if err!=nil{return 0,err}
	var eventID int64
	err=tx.QueryRow(ctx,`
		SELECT public.withdraw_timetable_publication_for_workspace_apply(
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10::date,$11,$12,$13::uuid,$14
		)
	`,assertion.KeyID,r.publicationSigningKey,signature,assertion.IssuedAt,assertion.Nonce[:],
		actorID,schoolID,versionID,publicationID,selectedEffectiveDate,normalizedReason,
		expectedLifecycleHeadID,strings.TrimSpace(workspaceID),expectedRevision).Scan(&eventID)
	if err!=nil{return 0,timetablePublicationWithdrawalWriteError(fmt.Errorf("append deferred workspace source withdrawal: %w",err))}
	return eventID,nil
}

func (r *AcademicRepository) WithdrawTimetablePublication(
 ctx context.Context,actorID,schoolID,versionID int64,reason string,
)(int64,error){
 if r==nil||r.db==nil||actorID<=0||schoolID<=0||versionID<=0{return 0,ErrInvalidTimetableInput}
 if r.publicationDB==nil||r.publicationKeyID==""||len(r.publicationSigningKey)!=timetablePublicationAssertionKeyMinBytes{
  return 0,ErrTimetablePublisherUnavailable
 }
 tx,err:=r.publicationDB.Begin(ctx);if err!=nil{return 0,fmt.Errorf("begin timetable publication withdrawal: %w",err)}
 defer func(){_=tx.Rollback(ctx)}()
 if err:=timetableAuthorize(ctx,tx,actorID,schoolID,"timetable.manage");err!=nil{return 0,err}
 timezone,_,calendarErr:=attendanceCalendarSnapshot(ctx,time.Now().UTC());if calendarErr!=nil{return 0,calendarErr}
 if err:=lockSchoolScheduleWriteAndVerifyTimezone(ctx,tx,schoolID,timezone);err!=nil{return 0,err}
	var academicYearID int64
	if err:=tx.QueryRow(ctx,`SELECT academic_year_id FROM public.timetable_versions WHERE id=$1 AND school_id=$2`,versionID,schoolID).Scan(&academicYearID);err!=nil{return 0,timetableWriteError(err)}
	if err:=rejectTimetableWorkspaceSource(ctx,tx,schoolID,academicYearID,versionID);err!=nil{return 0,err}
 eventID,err:=r.withdrawTimetablePublicationInTx(ctx,tx,actorID,schoolID,versionID,reason)
 if err!=nil{return 0,err}
 if err:=tx.Commit(ctx);err!=nil{return 0,fmt.Errorf("commit timetable publication withdrawal: %w",err)}
 return eventID,nil
}

func timetablePublicationWithdrawalWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "PZ001", "42501":
			return ErrTimetablePublicationAuthorization
		case "40001", "55000":
			// A stale/replayed withdrawal or a version that is no longer Published
			// is a lifecycle conflict, not an internal server error.
			return ErrTimetablePublicationConflict
		}
	}
	return timetableWriteError(err)
}
