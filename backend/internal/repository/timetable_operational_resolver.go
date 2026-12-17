package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type operationalTimetableEntryReference struct {
	ID                       int64
	AcademicYearID           int64
	SectionID                int64
	SubjectID                int64
	TeacherPrincipalID       int64
	TeacherSubjectAssignmentID int64
	PeriodID                 int64
	DayOfWeek                int
	Room                     *string
	TimetableVersionID       *int64
}

func timetableEntryVersionIsOperational(entryVersionID *int64, selected *TimetablePublication) bool {
	if selected == nil {
		return entryVersionID == nil
	}
	return entryVersionID != nil && *entryVersionID == selected.TimetableVersionID
}

// resolveOperationalTimetableEntryReference resolves one recurring entry for
// an explicit school-local date. A legacy row is operational only when no
// publication is selected for that section/date; a version-owned row is
// operational only when its exact version wins the immutable publication
// ledger for that date. Draft and superseded rows are never operational.
func resolveOperationalTimetableEntryReference(
	ctx context.Context,
	queryer timetablePublicationQueryer,
	schoolID, timetableEntryID int64,
	schoolLocalDate string,
) (*operationalTimetableEntryReference, error) {
	if queryer == nil || schoolID <= 0 || timetableEntryID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	parsedDate, err := time.Parse("2006-01-02", schoolLocalDate)
	if err != nil || parsedDate.Format("2006-01-02") != schoolLocalDate {
		return nil, ErrInvalidTimetableInput
	}

	var item operationalTimetableEntryReference
	var versionID *int64
	err = queryer.QueryRow(ctx, `
		SELECT te.id,te.academic_year_id,te.section_id,te.subject_id,
		       te.teacher_principal_id,te.teacher_subject_assignment_id,
		       te.period_id,te.day_of_week,te.room,te.timetable_version_id
		FROM public.timetable_entries te
		WHERE te.id=$1 AND te.school_id=$2
	`, timetableEntryID, schoolID).Scan(
		&item.ID, &item.AcademicYearID, &item.SectionID, &item.SubjectID,
		&item.TeacherPrincipalID, &item.TeacherSubjectAssignmentID,
		&item.PeriodID, &item.DayOfWeek, &item.Room, &versionID,
	)
	if err != nil {
		return nil, timetableWriteError(err)
	}
	item.TimetableVersionID = versionID

	isoWeekday := (int(parsedDate.Weekday())+6)%7 + 1
	if item.DayOfWeek != isoWeekday {
		return nil, ErrTimetableNotFound
	}
	yearStart, yearEndExclusive, publications, err := loadTimetablePublicationSnapshot(
		ctx, queryer, schoolID, item.AcademicYearID, item.SectionID,
	)
	if err != nil {
		return nil, err
	}
	selected, err := ResolveTimetablePublicationForDate(
		publications, schoolID, item.AcademicYearID, item.SectionID,
		schoolLocalDate, yearStart, yearEndExclusive,
	)
	if err != nil {
		return nil, err
	}
	if !timetableEntryVersionIsOperational(item.TimetableVersionID, selected) {
		return nil, ErrTimetableNotFound
	}
	return &item, nil
}

var _ timetablePublicationQueryer = (pgx.Tx)(nil)
