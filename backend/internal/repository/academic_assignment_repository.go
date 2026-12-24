package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
)

type TeacherSubjectAssignment struct {
	ID int64 `json:"id"`
	SchoolID int64 `json:"school_id"`
	AcademicYearID int64 `json:"academic_year_id"`
	SectionID int64 `json:"section_id"`
	SectionName string `json:"section_name"`
	ClassName string `json:"class_name"`
	SubjectID int64 `json:"subject_id"`
	SubjectName string `json:"subject_name"`
	TeacherPrincipalID int64 `json:"teacher_principal_id"`
	TeacherUsername string `json:"teacher_username"`
	AssignedByPrincipalID int64 `json:"assigned_by_principal_id"`
	AssignedAt time.Time `json:"assigned_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	EffectiveFrom time.Time `json:"effective_from"`
	EffectiveTo *time.Time `json:"effective_to,omitempty"`
}

type ClassInchargeAssignment struct {
	ID int64 `json:"id"`
	SchoolID int64 `json:"school_id"`
	AcademicYearID int64 `json:"academic_year_id"`
	SectionID int64 `json:"section_id"`
	SectionName string `json:"section_name"`
	ClassName string `json:"class_name"`
	TeacherPrincipalID int64 `json:"teacher_principal_id"`
	TeacherUsername string `json:"teacher_username"`
	AssignedByPrincipalID int64 `json:"assigned_by_principal_id"`
	AssignedAt time.Time `json:"assigned_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	EffectiveFrom time.Time `json:"effective_from"`
	EffectiveTo *time.Time `json:"effective_to,omitempty"`
}


func assignmentEffectiveFromForSchoolYear(ctx context.Context, tx pgx.Tx, schoolID, yearID int64, today string) (time.Time, error) {
	var startsOn, endsOn time.Time
	if err := tx.QueryRow(ctx, `SELECT starts_on, ends_on FROM academic_years WHERE id=$1 AND school_id=$2`, yearID, schoolID).Scan(&startsOn, &endsOn); err != nil {
		return time.Time{}, academicWriteError(err)
	}
	localToday, err := time.Parse("2006-01-02", today)
	if err != nil {
		return time.Time{}, ErrSchoolTimezoneInvalid
	}
	if localToday.Before(startsOn) {
		localToday = startsOn
	}
	if localToday.After(endsOn) {
		localToday = endsOn
	}
	return localToday, nil
}

func (r *AcademicRepository) ListTeacherSubjectAssignments(ctx context.Context, actorID, schoolID, yearID, sectionID int64) ([]TeacherSubjectAssignment,error) {
	if r==nil||r.db==nil{return nil,ErrAcademicAccessDenied}
	if err:=authorizeAcademic(ctx,r.db,actorID,schoolID,"teacher_assignments.read");err!=nil{return nil,err}
	rows,err:=r.db.Query(ctx,`SELECT a.id,a.school_id,a.academic_year_id,a.section_id,s.name,c.name,
		a.subject_id,sub.name,a.teacher_principal_id,u.username,a.assigned_by_principal_id,a.assigned_at,a.revoked_at,a.effective_from,a.effective_to
		FROM teacher_subject_assignments a
		JOIN sections s ON s.id=a.section_id AND s.school_id=a.school_id
		JOIN classes c ON c.id=s.class_id AND c.school_id=s.school_id
		JOIN subjects sub ON sub.id=a.subject_id AND sub.school_id=a.school_id
		JOIN users u ON u.principal_id=a.teacher_principal_id AND u.school_id=a.school_id
		WHERE a.school_id=$1 AND ($2=0 OR a.academic_year_id=$2) AND ($3=0 OR a.section_id=$3)
		ORDER BY a.academic_year_id,s.class_id,s.display_order,a.section_id,sub.name,a.id`,schoolID,yearID,sectionID)
	if err!=nil{return nil,fmt.Errorf("list teacher subject assignments: %w",err)}
	defer rows.Close()
	items:=make([]TeacherSubjectAssignment,0)
	for rows.Next(){var v TeacherSubjectAssignment;if err:=rows.Scan(&v.ID,&v.SchoolID,&v.AcademicYearID,&v.SectionID,&v.SectionName,&v.ClassName,&v.SubjectID,&v.SubjectName,&v.TeacherPrincipalID,&v.TeacherUsername,&v.AssignedByPrincipalID,&v.AssignedAt,&v.RevokedAt,&v.EffectiveFrom,&v.EffectiveTo);err!=nil{return nil,fmt.Errorf("scan teacher subject assignment: %w",err)};items=append(items,v)}
	if err:=rows.Err();err!=nil{return nil,fmt.Errorf("iterate teacher subject assignments: %w",err)}
	return items,nil
}

func (r *AcademicRepository) CreateTeacherSubjectAssignment(ctx context.Context,actorID,schoolID,yearID,sectionID,subjectID,teacherID int64) (*TeacherSubjectAssignment,error) {
	// Legacy internal callers omit dates; the repository resolves the school's
	// local date and clamps it to the selected Academic Year's boundaries.
	return r.CreateTeacherSubjectAssignmentWithDates(ctx, actorID, schoolID, yearID, sectionID, subjectID, teacherID, time.Time{}, nil)
}

func (r *AcademicRepository) CreateTeacherSubjectAssignmentWithDates(ctx context.Context,actorID,schoolID,yearID,sectionID,subjectID,teacherID int64,effectiveFrom time.Time,effectiveTo *time.Time) (*TeacherSubjectAssignment,error) {
	if r==nil||r.db==nil{return nil,ErrAcademicAccessDenied}
	if yearID<=0||sectionID<=0||subjectID<=0||teacherID<=0||(effectiveTo!=nil&&(effectiveFrom.IsZero()||effectiveTo.Before(effectiveFrom))){return nil,ErrInvalidAcademicInput}
	tx,err:=r.db.Begin(ctx);if err!=nil{return nil,fmt.Errorf("begin teacher subject assignment: %w",err)}
	defer func(){_ = tx.Rollback(ctx)}()
	if err=authorizeAcademic(ctx,tx,actorID,schoolID,"teacher_assignments.manage");err!=nil{return nil,err}
	timezone, today, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil { return nil, calendarErr }
	if err = lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil { return nil, err }
	if effectiveFrom.IsZero() {
		effectiveFrom, err = assignmentEffectiveFromForSchoolYear(ctx, tx, schoolID, yearID, today)
		if err != nil { return nil, err }
	}
	var activeSubject bool
	if err=tx.QueryRow(ctx,`SELECT is_active FROM subjects WHERE id=$1 AND school_id=$2 FOR SHARE`,subjectID,schoolID).Scan(&activeSubject);err!=nil{return nil,academicWriteError(err)}
	if !activeSubject{return nil,ErrInactiveSubjectAssignment}
	var id int64
	var effectiveFromValue any
	if !effectiveFrom.IsZero() { effectiveFromValue = effectiveFrom }
	err=tx.QueryRow(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from,effective_to)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,schoolID,yearID,sectionID,subjectID,teacherID,actorID,effectiveFromValue,effectiveTo).Scan(&id)
	if err!=nil{return nil,academicWriteError(err)}
	if _,err=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
		VALUES($1,$2,'school.teacher_subject_assignment.created','teacher_subject_assignment',$3,'success',
		jsonb_build_object('academic_year_id',$4::bigint,'section_id',$5::bigint,'subject_id',$6::bigint,'teacher_principal_id',$7::bigint))`,
		actorID,schoolID,fmt.Sprint(id),yearID,sectionID,subjectID,teacherID);err!=nil{return nil,fmt.Errorf("audit teacher subject assignment: %w",err)}
	var item TeacherSubjectAssignment
	err=tx.QueryRow(ctx,`SELECT a.id,a.school_id,a.academic_year_id,a.section_id,s.name,c.name,
		a.subject_id,sub.name,a.teacher_principal_id,u.username,a.assigned_by_principal_id,a.assigned_at,a.revoked_at,a.effective_from,a.effective_to
		FROM teacher_subject_assignments a
		JOIN sections s ON s.id=a.section_id AND s.school_id=a.school_id
		JOIN classes c ON c.id=s.class_id AND c.school_id=s.school_id
		JOIN subjects sub ON sub.id=a.subject_id AND sub.school_id=a.school_id
		JOIN users u ON u.principal_id=a.teacher_principal_id AND u.school_id=a.school_id
		WHERE a.id=$1 AND a.school_id=$2`,id,schoolID).Scan(
		&item.ID,&item.SchoolID,&item.AcademicYearID,&item.SectionID,&item.SectionName,&item.ClassName,
		&item.SubjectID,&item.SubjectName,&item.TeacherPrincipalID,&item.TeacherUsername,
		&item.AssignedByPrincipalID,&item.AssignedAt,&item.RevokedAt,&item.EffectiveFrom,&item.EffectiveTo)
	if err!=nil{return nil,fmt.Errorf("load created teacher subject assignment: %w",err)}
	if err=tx.Commit(ctx);err!=nil{return nil,fmt.Errorf("commit teacher subject assignment: %w",err)}
	return &item,nil
}

func (r *AcademicRepository) RevokeTeacherSubjectAssignment(ctx context.Context,actorID,schoolID,assignmentID int64)error{
	if r==nil||r.db==nil||assignmentID<=0{return ErrAcademicAccessDenied}
	tx,err:=r.db.Begin(ctx);if err!=nil{return fmt.Errorf("begin teacher subject assignment revocation: %w",err)}
	defer func(){_ = tx.Rollback(ctx)}()
	if err=authorizeAcademic(ctx,tx,actorID,schoolID,"teacher_assignments.manage");err!=nil{return err}
	timezone, today, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil { return calendarErr }
	if err = lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil { return err }
	var yearID,sectionID,subjectID,teacherID int64
	err=tx.QueryRow(ctx,`UPDATE teacher_subject_assignments SET revoked_at=NOW()
		WHERE id=$1 AND school_id=$2 AND revoked_at IS NULL
		  AND (effective_to IS NULL OR effective_to >= $3::date)
		RETURNING academic_year_id,section_id,subject_id,teacher_principal_id`,assignmentID,schoolID,today).Scan(&yearID,&sectionID,&subjectID,&teacherID)
	if err!=nil{return academicWriteError(err)}
	if _,err=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
		VALUES($1,$2,'school.teacher_subject_assignment.revoked','teacher_subject_assignment',$3,'success',
		jsonb_build_object('academic_year_id',$4::bigint,'section_id',$5::bigint,'subject_id',$6::bigint,'teacher_principal_id',$7::bigint))`,
		actorID,schoolID,fmt.Sprint(assignmentID),yearID,sectionID,subjectID,teacherID);err!=nil{return fmt.Errorf("audit teacher subject assignment revocation: %w",err)}
	if err=tx.Commit(ctx);err!=nil{return fmt.Errorf("commit teacher subject assignment revocation: %w",err)}
	return nil
}


 // EndTeacherSubjectAssignment records an inclusive Effective To date without
 // deleting history. Database triggers revalidate overlap and timetable links.
 func (r *AcademicRepository) EndTeacherSubjectAssignment(ctx context.Context, actorID, schoolID, assignmentID int64, effectiveTo time.Time) error {
  if r == nil || r.db == nil || assignmentID <= 0 { return ErrAcademicAccessDenied }
  tx, err := r.db.Begin(ctx); if err != nil { return fmt.Errorf("begin teacher assignment end: %w", err) }
  defer func(){ _ = tx.Rollback(ctx) }()
  if err = authorizeAcademic(ctx, tx, actorID, schoolID, "teacher_assignments.manage"); err != nil { return err }
  timezone, _, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
  if calendarErr != nil { return calendarErr }
  if err = lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil { return err }
  var yearID, sectionID, subjectID, teacherID int64
  err = tx.QueryRow(ctx, `UPDATE teacher_subject_assignments
    SET effective_to=$3
    WHERE id=$1 AND school_id=$2 AND revoked_at IS NULL AND effective_to IS NULL
    RETURNING academic_year_id,section_id,subject_id,teacher_principal_id`,
    assignmentID, schoolID, effectiveTo).Scan(&yearID,&sectionID,&subjectID,&teacherID)
  if err != nil { return academicWriteError(err) }
  if _, err = tx.Exec(ctx, `INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
    VALUES($1,$2,'school.teacher_subject_assignment.ended','teacher_subject_assignment',$3,'success',
    jsonb_build_object('academic_year_id',$4::bigint,'section_id',$5::bigint,'subject_id',$6::bigint,
      'teacher_principal_id',$7::bigint,'effective_to',$8::date))`,
    actorID,schoolID,fmt.Sprint(assignmentID),yearID,sectionID,subjectID,teacherID,effectiveTo); err != nil {
      return fmt.Errorf("audit teacher assignment end: %w",err)
  }
  if err=tx.Commit(ctx); err!=nil { return fmt.Errorf("commit teacher assignment end: %w",err) }
  return nil
}


// academicReplacementAssignmentError treats a missing or no-longer-eligible
// replacement as invalid input, while preserving unexpected database failures.
func academicReplacementAssignmentError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidAcademicInput
	}
	return fmt.Errorf("validate replacement teacher assignment: %w", err)
}

type lockedTeacherAssignmentTimetableEntry struct {
	ID int64
	SectionID int64
	DayOfWeek int
	TimetableVersionID *int64
	VersionStatus string
}

func classifyTeacherAssignmentTimetableEntries(
	ctx context.Context,
	tx pgx.Tx,
	schoolID, yearID, sectionID, assignmentID, teacherID int64,
	effectiveTo time.Time,
	entries []lockedTeacherAssignmentTimetableEntry,
) (map[int64]string, error) {
	classifications := make(map[int64]string, len(entries))
	hasVersionedEntry := false
	for _, entry := range entries {
		if entry.TimetableVersionID != nil {
			hasVersionedEntry = true
		}
	}

	var yearStart, yearEndExclusive string
	var publications []TimetablePublication
	var lifecycleEvents []TimetablePublicationLifecycleEvent
	var err error
	if hasVersionedEntry {
		yearStart, yearEndExclusive, publications, lifecycleEvents, err = loadTimetablePublicationSnapshot(
			ctx, tx, schoolID, yearID, sectionID,
		)
		if err != nil {
			return nil, err
		}
	} else {
		err = tx.QueryRow(ctx, `
			SELECT to_char(starts_on, 'YYYY-MM-DD'),
			       to_char(ends_on + 1, 'YYYY-MM-DD')
			FROM public.academic_years
			WHERE id = $1 AND school_id = $2
		`, yearID, schoolID).Scan(&yearStart, &yearEndExclusive)
		if err != nil {
			return nil, fmt.Errorf("load academic year for assignment dependency classification: %w", err)
		}
	}

	endDate := effectiveTo.Format("2006-01-02")
	parsedEnd, err := parseTimetablePublicationDate(endDate)
	if err != nil {
		return nil, ErrInvalidAcademicInput
	}
	parsedYearStart, err := parseTimetablePublicationDate(yearStart)
	if err != nil {
		return nil, fmt.Errorf("invalid academic-year start for assignment dependency classification: %w", err)
	}
	parsedYearEnd, err := parseTimetablePublicationDate(yearEndExclusive)
	if err != nil {
		return nil, fmt.Errorf("invalid academic-year end for assignment dependency classification: %w", err)
	}
	if parsedEnd.Before(parsedYearStart) || !parsedEnd.Before(parsedYearEnd) {
		return nil, ErrInvalidAcademicInput
	}

	if hasVersionedEntry {
		// Validate the complete ledger even when every linked versioned row is
		// still a draft or its next occurrence is outside the academic year.
		if _, err := ResolveTimetablePublicationForDateFromLifecycle(
			publications, lifecycleEvents, schoolID, yearID, sectionID, endDate, yearStart, yearEndExclusive,
		); err != nil {
			return nil, fmt.Errorf("validate complete timetable publication ledger: %w", err)
		}
	}

	for _, entry := range entries {
		if entry.TimetableVersionID == nil {
			_, inYear, occurrenceErr := nextTimetableEntryOccurrenceAfter(
				endDate, yearEndExclusive, entry.DayOfWeek,
			)
			if occurrenceErr != nil {
				return nil, fmt.Errorf("classify legacy timetable entry %d after assignment end: %w", entry.ID, occurrenceErr)
			}
			if inYear {
				classifications[entry.ID] = "legacy"
			} else {
				classifications[entry.ID] = "out_of_year"
			}
			continue
		}

		versionID := *entry.TimetableVersionID
		switch entry.VersionStatus {
		case "draft":
			classifications[entry.ID] = "draft"
			continue
		case "published":
			// A published version can have more than one immutable episode.
			// Find this exact entry in each episode snapshot, then ask which
			// publication ID wins on its snapshot weekday after assignment end.
		default:
			return nil, fmt.Errorf("linked timetable entry %d references an invalid timetable version state", entry.ID)
		}

		foundEntrySnapshot := false
		foundMatchingAssignment := false
		active := false
		onlyOutOfYear := true
		for _, publication := range publications {
			if publication.TimetableVersionID != versionID {
				continue
			}
			content, loadErr := loadTimetablePublicationContentSnapshot(ctx, tx, schoolID, publication.ID)
			if loadErr != nil {
				return nil, fmt.Errorf("load assignment dependency publication %d snapshot: %w", publication.ID, loadErr)
			}
			projection, decodeErr := decodeTimetablePublicationContentProjection(*content)
			if decodeErr != nil {
				return nil, fmt.Errorf("decode assignment dependency publication %d snapshot: %w", publication.ID, decodeErr)
			}
			for _, allocation := range projection.Allocations {
				if allocation.ID != entry.ID {
					continue
				}
				dayOfWeek, found, matches, inspectErr := inspectTimetablePublicationAssignmentAllocation(
					allocation, entry.ID, sectionID, assignmentID, teacherID,
				)
				if inspectErr != nil {
					return nil, fmt.Errorf("inspect assignment dependency allocation %d: %w", entry.ID, inspectErr)
				}
				if !found { continue }
				foundEntrySnapshot = true
				if !matches { continue }
				foundMatchingAssignment = true
				occurrence, inYear, occurrenceErr := nextTimetableEntryOccurrenceAfter(
					endDate, yearEndExclusive, dayOfWeek,
				)
				if occurrenceErr != nil {
					return nil, fmt.Errorf("resolve snapshot occurrence for timetable entry %d: %w", entry.ID, occurrenceErr)
				}
				if !inYear {
					continue
				}
				onlyOutOfYear = false
				selected, resolveErr := ResolveTimetablePublicationForDateFromLifecycle(
					publications, lifecycleEvents, schoolID, yearID, sectionID,
					occurrence, yearStart, yearEndExclusive,
				)
				if resolveErr != nil {
					return nil, fmt.Errorf("resolve publication episode for timetable entry %d: %w", entry.ID, resolveErr)
				}
				if selected != nil && selected.ID == publication.ID {
					active = true
					break
				}
			}
			if active {
				break
			}
		}
		if !foundEntrySnapshot {
			return nil, fmt.Errorf("published timetable entry %d is missing from every immutable publication snapshot", entry.ID)
		}
		if active {
			classifications[entry.ID] = "published_active"
		} else if foundMatchingAssignment && onlyOutOfYear {
			classifications[entry.ID] = "out_of_year"
		} else {
			classifications[entry.ID] = "published_superseded"
		}
	}
	return classifications, nil
}

// EndTeacherSubjectAssignmentWithResolutions rechecks the complete publication
// ledger in the same locked transaction. Only legacy weekly rows need explicit
// replace/remove resolutions; active published versions block, while
// superseded immutable and draft rows are retained unchanged.
func (r *AcademicRepository) EndTeacherSubjectAssignmentWithResolutions(
	ctx context.Context, actorID, schoolID, assignmentID int64, effectiveTo time.Time,
	resolutions []TeacherAssignmentTimetableResolution,
) (*EndTeacherSubjectAssignmentResult, error) {
	if r == nil || r.db == nil || assignmentID <= 0 || effectiveTo.IsZero() {
		return nil, ErrInvalidAcademicInput
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin teacher assignment resolution: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err = authorizeAcademic(ctx, tx, actorID, schoolID, "teacher_assignments.manage"); err != nil {
		return nil, err
	}
	timezone, today, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil {
		return nil, calendarErr
	}
	if err = lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil {
		return nil, err
	}

	var yearID, sectionID, subjectID, teacherID int64
	err = tx.QueryRow(ctx, `SELECT academic_year_id,section_id,subject_id,teacher_principal_id
		FROM teacher_subject_assignments
		WHERE id=$1 AND school_id=$2 AND revoked_at IS NULL AND effective_to IS NULL
		FOR UPDATE`, assignmentID, schoolID).Scan(&yearID, &sectionID, &subjectID, &teacherID)
	if err != nil {
		return nil, academicWriteError(err)
	}

	rows, err := tx.Query(ctx, `SELECT te.id, te.section_id, te.day_of_week,
			te.timetable_version_id, COALESCE(tv.status,'')
		FROM timetable_entries te
		LEFT JOIN timetable_versions tv
		  ON tv.id=te.timetable_version_id
		 AND tv.school_id=te.school_id
		 AND tv.academic_year_id=te.academic_year_id
		WHERE te.school_id=$1 AND te.academic_year_id=$2
		  AND te.teacher_subject_assignment_id=$3
		ORDER BY te.id
		FOR UPDATE OF te`, schoolID, yearID, assignmentID)
	if err != nil {
		return nil, fmt.Errorf("lock linked timetable entries: %w", err)
	}
	liveEntries := make([]lockedTeacherAssignmentTimetableEntry, 0)
	for rows.Next() {
		var entry lockedTeacherAssignmentTimetableEntry
		if scanErr := rows.Scan(&entry.ID, &entry.SectionID, &entry.DayOfWeek, &entry.TimetableVersionID, &entry.VersionStatus); scanErr != nil {
			rows.Close()
			return nil, scanErr
		}
		liveEntries = append(liveEntries, entry)
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()


	classifications, err := classifyTeacherAssignmentTimetableEntries(
		ctx, tx, schoolID, yearID, sectionID, assignmentID, teacherID, effectiveTo, liveEntries,
	)
	if err != nil {
		return nil, err
	}
	legacyIDs := make([]int64, 0, len(liveEntries))
	for _, entry := range liveEntries {
		switch classifications[entry.ID] {
		case "legacy":
			legacyIDs = append(legacyIDs, entry.ID)
		case "published_active":
			return nil, ErrTimetablePublishedVersionImmutable
		case "published_superseded", "draft", "out_of_year":
			// Immutable historical rows and unpublished draft rows are retained.
		default:
			return nil, ErrAcademicImpactChanged
		}
	}
	if len(legacyIDs) > 0 {
		if effectiveTo.Format("2006-01-02") != today {
			return nil, ErrTimetableAssignmentEndDateMustBeToday
		}
		if err = authorizeAcademic(ctx, tx, actorID, schoolID, "timetable.manage"); err != nil {
			return nil, err
		}
	}

	byID := make(map[int64]TeacherAssignmentTimetableResolution, len(resolutions))
	for _, resolution := range resolutions {
		if resolution.TimetableEntryID <= 0 || (resolution.Remove == (resolution.ReplacementAssignmentID != nil)) {
			return nil, ErrInvalidAcademicInput
		}
		if resolution.ReplacementAssignmentID != nil && (*resolution.ReplacementAssignmentID <= 0 || *resolution.ReplacementAssignmentID == assignmentID) {
			return nil, ErrInvalidAcademicInput
		}
		if _, exists := byID[resolution.TimetableEntryID]; exists {
			return nil, ErrAcademicImpactChanged
		}
		byID[resolution.TimetableEntryID] = resolution
	}
	if len(byID) != len(legacyIDs) {
		return nil, ErrAcademicImpactChanged
	}
	for _, id := range legacyIDs {
		if _, ok := byID[id]; !ok {
			return nil, ErrAcademicImpactChanged
		}
	}

	result := &EndTeacherSubjectAssignmentResult{AssignmentID: assignmentID, EffectiveTo: effectiveTo.Format("2006-01-02")}
	for _, entryID := range legacyIDs {
		resolution := byID[entryID]
		if resolution.Remove {
			tag, deleteErr := tx.Exec(ctx, `DELETE FROM timetable_entries
				WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND teacher_subject_assignment_id=$4`,
				entryID, schoolID, yearID, assignmentID)
			if deleteErr != nil {
				return nil, timetableWriteError(deleteErr)
			}
			if tag.RowsAffected() != 1 {
				return nil, ErrAcademicImpactChanged
			}
			if _, err = tx.Exec(ctx, `INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
				VALUES($1,$2,'school.timetable.entry.deleted_for_assignment_end','timetable_entry',$3,'success',
				jsonb_build_object('teacher_subject_assignment_id',$4::bigint))`, actorID, schoolID, fmt.Sprint(entryID), assignmentID); err != nil {
				return nil, fmt.Errorf("audit timetable removal for assignment end: %w", err)
			}
			result.RemovedEntries++
			continue
		}

		replacementID := *resolution.ReplacementAssignmentID
		var replacementTeacherID int64
		err = tx.QueryRow(ctx, `SELECT a.teacher_principal_id
			FROM teacher_subject_assignments a
			JOIN users u ON u.principal_id=a.teacher_principal_id AND u.school_id=a.school_id AND u.status='active'
			JOIN auth_principals ap ON ap.id=a.teacher_principal_id AND ap.principal_type='staff' AND ap.status='active'
			JOIN staff_profiles sp ON sp.principal_id=a.teacher_principal_id AND sp.school_id=a.school_id
			WHERE a.id=$1 AND a.school_id=$2 AND a.academic_year_id=$3 AND a.section_id=$4 AND a.subject_id=$5
			  AND a.revoked_at IS NULL AND a.effective_to IS NULL
			  AND a.effective_from<=$6::date
			  AND sp.staff_type='teaching' AND sp.employment_status='active'
			  AND EXISTS (SELECT 1 FROM principal_roles pr JOIN roles ro ON ro.id=pr.role_id
				WHERE pr.principal_id=a.teacher_principal_id AND pr.revoked_at IS NULL
				AND ro.school_id=a.school_id AND ro.scope_type='school' AND ro.principal_type='staff'
				AND ro.role_key='teacher' AND ro.is_system=TRUE)
			FOR UPDATE OF a`, replacementID, schoolID, yearID, sectionID, subjectID, today).Scan(&replacementTeacherID)
		if err != nil {
			return nil, academicReplacementAssignmentError(err)
		}
		if replacementTeacherID == teacherID {
			return nil, ErrInvalidAcademicInput
		}
		tag, updateErr := tx.Exec(ctx, `UPDATE timetable_entries
			SET teacher_principal_id=$1,teacher_subject_assignment_id=$2,updated_by_principal_id=$3,updated_at=NOW()
			WHERE id=$4 AND school_id=$5 AND academic_year_id=$6 AND teacher_subject_assignment_id=$7`,
			replacementTeacherID, replacementID, actorID, entryID, schoolID, yearID, assignmentID)
		if updateErr != nil {
			return nil, timetableWriteError(updateErr)
		}
		if tag.RowsAffected() != 1 {
			return nil, ErrAcademicImpactChanged
		}
		if _, err = tx.Exec(ctx, `INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
			VALUES($1,$2,'school.timetable.entry.reassigned_for_assignment_end','timetable_entry',$3,'success',
			jsonb_build_object('previous_assignment_id',$4::bigint,'replacement_assignment_id',$5::bigint,'previous_teacher_principal_id',$6::bigint,'replacement_teacher_principal_id',$7::bigint))`,
			actorID, schoolID, fmt.Sprint(entryID), assignmentID, replacementID, teacherID, replacementTeacherID); err != nil {
			return nil, fmt.Errorf("audit timetable replacement for assignment end: %w", err)
		}
		result.ReplacedEntries++
	}

	_, err = tx.Exec(ctx, `UPDATE teacher_subject_assignments SET effective_to=$3
		WHERE id=$1 AND school_id=$2 AND revoked_at IS NULL AND effective_to IS NULL`, assignmentID, schoolID, effectiveTo)
	if err != nil {
		return nil, academicWriteError(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
		VALUES($1,$2,'school.teacher_subject_assignment.ended','teacher_subject_assignment',$3,'success',
		jsonb_build_object('academic_year_id',$4::bigint,'section_id',$5::bigint,'subject_id',$6::bigint,
		'teacher_principal_id',$7::bigint,'effective_to',$8::date,'replaced_timetable_entries',$9::integer,'removed_timetable_entries',$10::integer))`,
		actorID, schoolID, fmt.Sprint(assignmentID), yearID, sectionID, subjectID, teacherID, effectiveTo, result.ReplacedEntries, result.RemovedEntries); err != nil {
		return nil, fmt.Errorf("audit teacher assignment end: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit teacher assignment resolution: %w", err)
	}
	return result, nil
}

func (r *AcademicRepository) ListClassInchargeAssignments(ctx context.Context,actorID,schoolID,yearID int64)([]ClassInchargeAssignment,error){
	if r==nil||r.db==nil{return nil,ErrAcademicAccessDenied}
	if err:=authorizeAcademic(ctx,r.db,actorID,schoolID,"class_incharge_assignments.read");err!=nil{return nil,err}
	rows,err:=r.db.Query(ctx,`SELECT a.id,a.school_id,a.academic_year_id,a.section_id,s.name,c.name,
		a.teacher_principal_id,u.username,a.assigned_by_principal_id,a.assigned_at,a.revoked_at,a.effective_from,a.effective_to
		FROM class_incharge_assignments a
		JOIN sections s ON s.id=a.section_id AND s.school_id=a.school_id
		JOIN classes c ON c.id=s.class_id AND c.school_id=s.school_id
		JOIN users u ON u.principal_id=a.teacher_principal_id AND u.school_id=a.school_id
		WHERE a.school_id=$1 AND ($2=0 OR a.academic_year_id=$2)
		ORDER BY a.academic_year_id,s.class_id,s.display_order,a.section_id,a.id`,schoolID,yearID)
	if err!=nil{return nil,fmt.Errorf("list class in-charge assignments: %w",err)}
	defer rows.Close();items:=make([]ClassInchargeAssignment,0)
	for rows.Next(){var v ClassInchargeAssignment;if err:=rows.Scan(&v.ID,&v.SchoolID,&v.AcademicYearID,&v.SectionID,&v.SectionName,&v.ClassName,&v.TeacherPrincipalID,&v.TeacherUsername,&v.AssignedByPrincipalID,&v.AssignedAt,&v.RevokedAt,&v.EffectiveFrom,&v.EffectiveTo);err!=nil{return nil,fmt.Errorf("scan class in-charge assignment: %w",err)};items=append(items,v)}
	if err:=rows.Err();err!=nil{return nil,fmt.Errorf("iterate class in-charge assignments: %w",err)}
	return items,nil
}

func (r *AcademicRepository) CreateClassInchargeAssignment(ctx context.Context,actorID,schoolID,yearID,sectionID,teacherID int64)(*ClassInchargeAssignment,error){
	return r.CreateClassInchargeAssignmentWithDates(ctx, actorID, schoolID, yearID, sectionID, teacherID, time.Time{}, nil)
}

func (r *AcademicRepository) CreateClassInchargeAssignmentWithDates(ctx context.Context,actorID,schoolID,yearID,sectionID,teacherID int64,effectiveFrom time.Time,effectiveTo *time.Time)(*ClassInchargeAssignment,error){
	if r==nil||r.db==nil{return nil,ErrAcademicAccessDenied}
	if yearID<=0||sectionID<=0||teacherID<=0||(effectiveTo!=nil&&effectiveFrom.IsZero())||(effectiveTo!=nil&&effectiveTo.Before(effectiveFrom)){return nil,ErrInvalidAcademicInput}
	tx,err:=r.db.Begin(ctx);if err!=nil{return nil,fmt.Errorf("begin class in-charge assignment: %w",err)}
	defer func(){_ = tx.Rollback(ctx)}()
	if err=authorizeAcademic(ctx,tx,actorID,schoolID,"class_incharge_assignments.manage");err!=nil{return nil,err}
	timezone, today, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil { return nil, calendarErr }
	if err = lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil { return nil, err }
	if effectiveFrom.IsZero() {
		effectiveFrom, err = assignmentEffectiveFromForSchoolYear(ctx, tx, schoolID, yearID, today)
		if err != nil { return nil, err }
	}
	var id int64
	err=tx.QueryRow(ctx,`INSERT INTO class_incharge_assignments(school_id,academic_year_id,section_id,teacher_principal_id,assigned_by_principal_id,effective_from,effective_to)
		VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id`,schoolID,yearID,sectionID,teacherID,actorID,effectiveFrom,effectiveTo).Scan(&id)
	if err!=nil{return nil,academicWriteError(err)}
	if _,err=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
		VALUES($1,$2,'school.class_incharge_assignment.created','class_incharge_assignment',$3,'success',
		jsonb_build_object('academic_year_id',$4::bigint,'section_id',$5::bigint,'teacher_principal_id',$6::bigint,'effective_from',$7::date,'effective_to',$8::date))`,
		actorID,schoolID,fmt.Sprint(id),yearID,sectionID,teacherID,effectiveFrom,effectiveTo);err!=nil{return nil,fmt.Errorf("audit class in-charge assignment: %w",err)}
	var item ClassInchargeAssignment
	err=tx.QueryRow(ctx,`SELECT a.id,a.school_id,a.academic_year_id,a.section_id,s.name,c.name,
		a.teacher_principal_id,u.username,a.assigned_by_principal_id,a.assigned_at,a.revoked_at,a.effective_from,a.effective_to
		FROM class_incharge_assignments a
		JOIN sections s ON s.id=a.section_id AND s.school_id=a.school_id
		JOIN classes c ON c.id=s.class_id AND c.school_id=s.school_id
		JOIN users u ON u.principal_id=a.teacher_principal_id AND u.school_id=a.school_id
		WHERE a.id=$1 AND a.school_id=$2`,id,schoolID).Scan(
		&item.ID,&item.SchoolID,&item.AcademicYearID,&item.SectionID,&item.SectionName,&item.ClassName,
		&item.TeacherPrincipalID,&item.TeacherUsername,&item.AssignedByPrincipalID,&item.AssignedAt,&item.RevokedAt,&item.EffectiveFrom,&item.EffectiveTo)
	if err!=nil{return nil,fmt.Errorf("load created class in-charge assignment: %w",err)}
	if err=tx.Commit(ctx);err!=nil{return nil,fmt.Errorf("commit class in-charge assignment: %w",err)}
	return &item,nil
}

func (r *AcademicRepository) RevokeClassInchargeAssignment(ctx context.Context,actorID,schoolID,assignmentID int64)error{
	if r==nil||r.db==nil||assignmentID<=0{return ErrAcademicAccessDenied}
	tx,err:=r.db.Begin(ctx);if err!=nil{return fmt.Errorf("begin class in-charge assignment revocation: %w",err)}
	defer func(){_ = tx.Rollback(ctx)}()
	if err=authorizeAcademic(ctx,tx,actorID,schoolID,"class_incharge_assignments.manage");err!=nil{return err}
	timezone, today, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil { return calendarErr }
	if err = lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil { return err }
	var yearID,sectionID,teacherID int64
	err=tx.QueryRow(ctx,`UPDATE class_incharge_assignments SET revoked_at=NOW()
		WHERE id=$1 AND school_id=$2 AND revoked_at IS NULL
		  AND (effective_to IS NULL OR effective_to >= $3::date)
		RETURNING academic_year_id,section_id,teacher_principal_id`,assignmentID,schoolID,today).Scan(&yearID,&sectionID,&teacherID)
	if err!=nil{return academicWriteError(err)}
	if _,err=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
		VALUES($1,$2,'school.class_incharge_assignment.revoked','class_incharge_assignment',$3,'success',
		jsonb_build_object('academic_year_id',$4::bigint,'section_id',$5::bigint,'teacher_principal_id',$6::bigint))`,
		actorID,schoolID,fmt.Sprint(assignmentID),yearID,sectionID,teacherID);err!=nil{return fmt.Errorf("audit class in-charge assignment revocation: %w",err)}
	if err=tx.Commit(ctx);err!=nil{return fmt.Errorf("commit class in-charge assignment revocation: %w",err)}
	return nil
}


// ReplaceClassInchargeAssignment atomically closes the previous permanent assignment
// on the day before the successor starts, creates the successor, and audits both changes.
func (r *AcademicRepository) ReplaceClassInchargeAssignment(ctx context.Context, actorID, schoolID, assignmentID, replacementTeacherID int64, effectiveFrom time.Time) (*ClassInchargeAssignment, error) {
	if r == nil || r.db == nil || assignmentID <= 0 || replacementTeacherID <= 0 || effectiveFrom.IsZero() {
		return nil, ErrInvalidAcademicInput
	}
	tx, err := r.db.Begin(ctx)
	if err != nil { return nil, fmt.Errorf("begin class in-charge replacement: %w", err) }
	defer func() { _ = tx.Rollback(ctx) }()
	if err = authorizeAcademic(ctx, tx, actorID, schoolID, "class_incharge_assignments.manage"); err != nil { return nil, err }
	timezone, _, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil { return nil, calendarErr }
	if err = lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil { return nil, err }

	var yearID, sectionID, previousTeacherID int64
	var previousFrom, yearEnd time.Time
	err = tx.QueryRow(ctx, `SELECT a.academic_year_id,a.section_id,a.teacher_principal_id,a.effective_from,ay.ends_on
		FROM class_incharge_assignments a
		JOIN academic_years ay ON ay.id=a.academic_year_id AND ay.school_id=a.school_id
		WHERE a.id=$1 AND a.school_id=$2 AND a.revoked_at IS NULL AND a.effective_to IS NULL
		FOR UPDATE OF a`, assignmentID, schoolID).Scan(&yearID,&sectionID,&previousTeacherID,&previousFrom,&yearEnd)
	if err != nil { return nil, academicWriteError(err) }
	if replacementTeacherID == previousTeacherID || !effectiveFrom.After(previousFrom) || effectiveFrom.After(yearEnd) {
		return nil, ErrInvalidAcademicInput
	}
	var eligible bool
	err = tx.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM users u
		JOIN auth_principals ap ON ap.id=u.principal_id AND ap.principal_type='staff' AND ap.status='active'
		JOIN staff_profiles sp ON sp.principal_id=ap.id AND sp.school_id=u.school_id
		JOIN principal_roles pr ON pr.principal_id=ap.id AND pr.revoked_at IS NULL
		JOIN roles ro ON ro.id=pr.role_id AND ro.school_id=u.school_id
		 AND ro.scope_type='school' AND ro.principal_type='staff' AND ro.role_key='teacher' AND ro.is_system=TRUE
		WHERE u.principal_id=$1 AND u.school_id=$2 AND u.status='active'
		  AND sp.staff_type='teaching' AND sp.employment_status='active'
	)`, replacementTeacherID, schoolID).Scan(&eligible)
	if err != nil { return nil, fmt.Errorf("validate replacement class in-charge teacher: %w", err) }
	if !eligible { return nil, ErrInvalidAcademicInput }

	oldEffectiveTo := effectiveFrom.AddDate(0,0,-1)
	_, err = tx.Exec(ctx, `UPDATE class_incharge_assignments SET effective_to=$3
		WHERE id=$1 AND school_id=$2 AND revoked_at IS NULL AND effective_to IS NULL`,
		assignmentID,schoolID,oldEffectiveTo)
	if err != nil { return nil, academicWriteError(err) }
	newID := int64(0)
	err = tx.QueryRow(ctx, `INSERT INTO class_incharge_assignments
		(school_id,academic_year_id,section_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,
		schoolID,yearID,sectionID,replacementTeacherID,actorID,effectiveFrom).Scan(&newID)
	if err != nil { return nil, academicWriteError(err) }

	if _,err=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
		VALUES($1,$2,'school.class_incharge_assignment.ended_for_replacement','class_incharge_assignment',$3,'success',
		jsonb_build_object('academic_year_id',$4::bigint,'section_id',$5::bigint,'previous_teacher_principal_id',$6::bigint,
		'effective_to',$7::date,'replacement_assignment_id',$8::bigint))`,
		actorID,schoolID,fmt.Sprint(assignmentID),yearID,sectionID,previousTeacherID,oldEffectiveTo,newID);err!=nil {
		return nil,fmt.Errorf("audit previous class in-charge assignment end: %w",err)
	}
	if _,err=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
		VALUES($1,$2,'school.class_incharge_assignment.created_as_replacement','class_incharge_assignment',$3,'success',
		jsonb_build_object('academic_year_id',$4::bigint,'section_id',$5::bigint,'previous_assignment_id',$6::bigint,
		'teacher_principal_id',$7::bigint,'effective_from',$8::date))`,
		actorID,schoolID,fmt.Sprint(newID),yearID,sectionID,assignmentID,replacementTeacherID,effectiveFrom);err!=nil {
		return nil,fmt.Errorf("audit successor class in-charge assignment: %w",err)
	}
	var item ClassInchargeAssignment
	err=tx.QueryRow(ctx,`SELECT a.id,a.school_id,a.academic_year_id,a.section_id,s.name,c.name,
		a.teacher_principal_id,u.username,a.assigned_by_principal_id,a.assigned_at,a.revoked_at,a.effective_from,a.effective_to
		FROM class_incharge_assignments a
		JOIN sections s ON s.id=a.section_id AND s.school_id=a.school_id
		JOIN classes c ON c.id=s.class_id AND c.school_id=s.school_id
		JOIN users u ON u.principal_id=a.teacher_principal_id AND u.school_id=a.school_id
		WHERE a.id=$1 AND a.school_id=$2`,newID,schoolID).Scan(
		&item.ID,&item.SchoolID,&item.AcademicYearID,&item.SectionID,&item.SectionName,&item.ClassName,
		&item.TeacherPrincipalID,&item.TeacherUsername,&item.AssignedByPrincipalID,&item.AssignedAt,&item.RevokedAt,&item.EffectiveFrom,&item.EffectiveTo)
	if err!=nil { return nil,fmt.Errorf("load successor class in-charge assignment: %w",err) }
	if err=tx.Commit(ctx);err!=nil { return nil,fmt.Errorf("commit class in-charge replacement: %w",err) }
	return &item,nil
}

 // EndClassInchargeAssignment records the inclusive end date while retaining
 // the permanent assignment row and its audit history.
 func (r *AcademicRepository) EndClassInchargeAssignment(ctx context.Context, actorID, schoolID, assignmentID int64, effectiveTo time.Time) error {
  if r == nil || r.db == nil || assignmentID <= 0 { return ErrAcademicAccessDenied }
  tx, err := r.db.Begin(ctx); if err != nil { return fmt.Errorf("begin class in-charge assignment end: %w",err) }
  defer func(){ _ = tx.Rollback(ctx) }()
  if err=authorizeAcademic(ctx,tx,actorID,schoolID,"class_incharge_assignments.manage"); err!=nil { return err }
  timezone, _, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
  if calendarErr != nil { return calendarErr }
  if err = lockAndVerifySchoolTimezone(ctx, tx, schoolID, timezone); err != nil { return err }
  if err = lockSchoolScheduleWrite(ctx, tx, schoolID); err != nil { return err }
  var yearID,sectionID,teacherID int64
  err=tx.QueryRow(ctx,`UPDATE class_incharge_assignments
    SET effective_to=$3
    WHERE id=$1 AND school_id=$2 AND revoked_at IS NULL AND effective_to IS NULL
    RETURNING academic_year_id,section_id,teacher_principal_id`,
    assignmentID,schoolID,effectiveTo).Scan(&yearID,&sectionID,&teacherID)
  if err!=nil { return academicWriteError(err) }
  if _,err=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
    VALUES($1,$2,'school.class_incharge_assignment.ended','class_incharge_assignment',$3,'success',
    jsonb_build_object('academic_year_id',$4::bigint,'section_id',$5::bigint,
      'teacher_principal_id',$6::bigint,'effective_to',$7::date))`,
    actorID,schoolID,fmt.Sprint(assignmentID),yearID,sectionID,teacherID,effectiveTo);err!=nil {
      return fmt.Errorf("audit class in-charge assignment end: %w",err)
  }
  if err=tx.Commit(ctx);err!=nil { return fmt.Errorf("commit class in-charge assignment end: %w",err) }
  return nil
}


// EligibleTeacher is an active, same-school staff principal with the system Teacher role.
type EligibleTeacher struct {
	PrincipalID int64 `json:"principal_id"`
	Username    string `json:"username"`
}

type TeacherSubjectQualificationReview struct {
	HasSpecializationData bool `json:"has_specialization_data"`
	HasExactSubjectMatch bool `json:"has_exact_subject_match"`
}

// ReviewTeacherSubjectQualification reads only the selected teacher's recorded
// specializations. It is advisory: free-text values are compared conservatively
// after trimming, case-folding and collapsing whitespace.
func (r *AcademicRepository) ReviewTeacherSubjectQualification(ctx context.Context, actorID, schoolID, teacherID, subjectID int64) (*TeacherSubjectQualificationReview, error) {
	if r == nil || r.db == nil || teacherID <= 0 || subjectID <= 0 {
		return nil, ErrInvalidAcademicInput
	}
	if err := authorizeAcademic(ctx, r.db, actorID, schoolID, "teacher_assignments.manage"); err != nil {
		return nil, err
	}
	var eligible bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM users u
			JOIN auth_principals ap ON ap.id=u.principal_id
			JOIN staff_profiles sp ON sp.principal_id=ap.id AND sp.school_id=u.school_id
			JOIN principal_roles pr ON pr.principal_id=ap.id AND pr.revoked_at IS NULL
			JOIN roles role_record ON role_record.id=pr.role_id
			WHERE u.school_id=$1 AND ap.id=$2
			  AND u.status='active' AND ap.principal_type='staff' AND ap.status='active'
			  AND sp.staff_type='teaching' AND sp.employment_status='active'
			  AND role_record.school_id=$1 AND role_record.scope_type='school'
			  AND role_record.principal_type='staff' AND role_record.role_key='teacher' AND role_record.is_system=TRUE
		)`, schoolID, teacherID).Scan(&eligible)
	if err != nil { return nil, fmt.Errorf("validate qualification review teacher: %w", err) }
	if !eligible { return nil, ErrTeacherProfileIneligible }

	var review TeacherSubjectQualificationReview
	err = r.db.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE NULLIF(BTRIM(q.specialization), '') IS NOT NULL) > 0,
			COALESCE(BOOL_OR(
				LOWER(REGEXP_REPLACE(BTRIM(q.specialization), '\s+', ' ', 'g')) =
				LOWER(REGEXP_REPLACE(BTRIM(sub.name), '\s+', ' ', 'g'))
			), FALSE)
		FROM subjects sub
		LEFT JOIN staff_qualifications q
		  ON q.school_id=sub.school_id AND q.staff_principal_id=$1
		 AND NULLIF(BTRIM(q.specialization), '') IS NOT NULL
		WHERE sub.school_id=$2 AND sub.id=$3
		GROUP BY sub.id, sub.name
	`, teacherID, schoolID, subjectID).Scan(&review.HasSpecializationData, &review.HasExactSubjectMatch)
	if err != nil { return nil, academicWriteError(err) }
	return &review, nil
}

func (r *AcademicRepository) ListEligibleTeachers(ctx context.Context, actorID, schoolID int64) ([]EligibleTeacher, error) {
	if r == nil || r.db == nil {
		return nil, ErrAcademicAccessDenied
	}
	if err := authorizeAcademic(ctx, r.db, actorID, schoolID, "teacher_assignments.read"); err != nil {
		if inchargeErr := authorizeAcademic(ctx, r.db, actorID, schoolID, "class_incharge_assignments.read"); inchargeErr != nil {
			return nil, err
		}
	}
	rows, err := r.db.Query(ctx, `
		SELECT ap.id, u.username
		  FROM users u
		  JOIN auth_principals ap ON ap.id = u.principal_id
		  JOIN principal_roles pr ON pr.principal_id = ap.id AND pr.revoked_at IS NULL
		  JOIN roles r ON r.id = pr.role_id
		  JOIN staff_profiles sp ON sp.principal_id = ap.id AND sp.school_id = u.school_id
		 WHERE u.school_id = $1
		   AND u.status = 'active'
		   AND sp.staff_type = 'teaching'
		   AND sp.employment_status = 'active'
		   AND ap.principal_type = 'staff'
		   AND ap.status = 'active'
		   AND r.school_id = $1
		   AND r.scope_type = 'school'
		   AND r.principal_type = 'staff'
		   AND r.role_key = 'teacher'
		   AND r.is_system = TRUE
		 ORDER BY LOWER(u.username), ap.id
	`, schoolID)
	if err != nil {
		return nil, fmt.Errorf("list eligible school teachers: %w", err)
	}
	defer rows.Close()
	items := make([]EligibleTeacher, 0)
	for rows.Next() {
		var item EligibleTeacher
		if err := rows.Scan(&item.PrincipalID, &item.Username); err != nil {
			return nil, fmt.Errorf("scan eligible school teacher: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate eligible school teachers: %w", err)
	}
	return items, nil
}

// TeacherAssignmentTimetableDependency is one weekly timetable entry currently
// linked to a subject-teacher assignment. Weekly entries have no occurrence date.
type TeacherAssignmentTimetableDependency struct {
	ID int64 `json:"id"`
	SectionID int64 `json:"section_id"`
	SectionName string `json:"section_name"`
	ClassName string `json:"class_name"`
	SubjectID int64 `json:"subject_id"`
	SubjectName string `json:"subject_name"`
	DayOfWeek int `json:"day_of_week"`
	PeriodID int64 `json:"period_id"`
	PeriodNumber int `json:"period_number"`
	PeriodName string `json:"period_name"`
	StartsAt string `json:"starts_at"`
	EndsAt string `json:"ends_at"`
	Room *string `json:"room,omitempty"`
	HasSubstitutionHistory bool `json:"has_substitution_history"`
	BlockingSubstitutionCount int `json:"blocking_substitution_count"`
	TimetableVersionID *int64 `json:"timetable_version_id,omitempty"`
	DependencyKind string `json:"dependency_kind"`
	RequiresResolution bool `json:"requires_resolution"`
	BlocksAssignmentEnd bool `json:"blocks_assignment_end"`
}

// TeacherAssignmentTimetableResolution is an explicit decision for one linked
// weekly timetable row. Exactly one of ReplacementAssignmentID or Remove must be set.
type TeacherAssignmentTimetableResolution struct {
	TimetableEntryID int64 `json:"timetable_entry_id"`
	ReplacementAssignmentID *int64 `json:"replacement_assignment_id,omitempty"`
	Remove bool `json:"remove"`
}

type EndTeacherSubjectAssignmentResult struct {
	AssignmentID int64 `json:"assignment_id"`
	EffectiveTo string `json:"effective_to"`
	ReplacedEntries int `json:"replaced_entries"`
	RemovedEntries int `json:"removed_entries"`
}

type TeacherSubjectAssignmentDependencyPreview struct {
	AssignmentID int64 `json:"assignment_id"`
	EffectiveTo string `json:"effective_to"`
	AcademicYearID int64 `json:"academic_year_id"`
	SectionID int64 `json:"section_id"`
	SubjectID int64 `json:"subject_id"`
	TeacherPrincipalID int64 `json:"teacher_principal_id"`
	Dependencies []TeacherAssignmentTimetableDependency `json:"dependencies"`
}

// PreviewTeacherSubjectAssignmentDependencies performs one school-scoped read
// for the selected assignment and all linked weekly timetable entries.
func (r *AcademicRepository) PreviewTeacherSubjectAssignmentDependencies(
	ctx context.Context,
	actorID, schoolID, assignmentID int64,
	effectiveTo time.Time,
) (*TeacherSubjectAssignmentDependencyPreview, error) {
	if r == nil || r.db == nil || assignmentID <= 0 || effectiveTo.IsZero() {
		return nil, ErrAcademicAccessDenied
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin teacher assignment dependency preview: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := authorizeAcademic(ctx, tx, actorID, schoolID, "teacher_assignments.manage"); err != nil {
		return nil, err
	}
	timezone, today, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil {
		return nil, calendarErr
	}
	// The blocking-substitution count is date-sensitive. Keep the school
	// timezone stable until both preview queries and publication resolution end.
	// Publication and timetable writers share this mutex. Holding it through
	// the complete preview prevents a mixed ledger snapshot while a revision
// is being published.
	if err := lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil {
		return nil, err
	}
	var preview TeacherSubjectAssignmentDependencyPreview
	preview.Dependencies = make([]TeacherAssignmentTimetableDependency, 0)
	preview.EffectiveTo = effectiveTo.Format("2006-01-02")
	err = tx.QueryRow(ctx, `SELECT id, academic_year_id, section_id, subject_id, teacher_principal_id
		FROM teacher_subject_assignments
		WHERE id=$1 AND school_id=$2 AND revoked_at IS NULL
		  AND (effective_to IS NULL OR effective_to >= $3::date)`, assignmentID, schoolID, effectiveTo).Scan(
		&preview.AssignmentID, &preview.AcademicYearID, &preview.SectionID, &preview.SubjectID, &preview.TeacherPrincipalID)
	if err != nil {
		return nil, academicWriteError(err)
	}
	_, _, publications, lifecycleEvents, err := loadTimetablePublicationSnapshot(
		ctx, tx, schoolID, preview.AcademicYearID, preview.SectionID,
	)
	if err != nil { return nil, err }

	lockedRows, err := tx.Query(ctx, `
		SELECT te.id,te.section_id,te.day_of_week,te.timetable_version_id,COALESCE(tv.status,'')
		FROM public.timetable_entries te
		LEFT JOIN public.timetable_versions tv
		  ON tv.id=te.timetable_version_id AND tv.school_id=te.school_id
		 AND tv.academic_year_id=te.academic_year_id
		WHERE te.school_id=$1 AND te.academic_year_id=$2
		  AND te.teacher_subject_assignment_id=$3
		ORDER BY te.section_id,te.day_of_week,te.id
	`, schoolID, preview.AcademicYearID, assignmentID)
	if err != nil { return nil, fmt.Errorf("list linked assignment timetable identities: %w", err) }
	entries := make([]lockedTeacherAssignmentTimetableEntry, 0)
	for lockedRows.Next() {
		var entry lockedTeacherAssignmentTimetableEntry
		if err := lockedRows.Scan(&entry.ID,&entry.SectionID,&entry.DayOfWeek,&entry.TimetableVersionID,&entry.VersionStatus); err != nil {
			lockedRows.Close()
			return nil, fmt.Errorf("scan linked assignment timetable identity: %w", err)
		}
		entries = append(entries, entry)
	}
	if err := lockedRows.Err(); err != nil { lockedRows.Close(); return nil, fmt.Errorf("iterate linked assignment timetable identities: %w", err) }
	lockedRows.Close()

	classifications, err := classifyTeacherAssignmentTimetableEntries(
		ctx, tx, schoolID, preview.AcademicYearID, preview.SectionID,
		assignmentID, preview.TeacherPrincipalID, effectiveTo, entries,
	)
	if err != nil { return nil, err }

	dependencyByID := make(map[int64]TeacherAssignmentTimetableDependency, len(entries))
	// Draft and legacy rows are editable/live data. Published rows are populated
	// separately from their immutable publication snapshots below.
	liveRows, err := tx.Query(ctx, `
		SELECT te.id,te.section_id,s.name,c.name,te.subject_id,sub.name,te.day_of_week,
		       te.period_id,p.period_number,p.name,to_char(p.starts_at,'HH24:MI'),
		       to_char(p.ends_at,'HH24:MI'),te.room,
		       EXISTS(SELECT 1 FROM public.staff_substitutions ss WHERE ss.school_id=te.school_id AND ss.timetable_entry_id=te.id),
		       te.timetable_version_id
		FROM public.timetable_entries te
		LEFT JOIN public.timetable_versions tv
		  ON tv.id=te.timetable_version_id AND tv.school_id=te.school_id
		 AND tv.academic_year_id=te.academic_year_id
		JOIN public.sections s ON s.id=te.section_id AND s.school_id=te.school_id AND s.academic_year_id=te.academic_year_id
		JOIN public.classes c ON c.id=s.class_id AND c.school_id=s.school_id
		JOIN public.subjects sub ON sub.id=te.subject_id AND sub.school_id=te.school_id
		JOIN public.timetable_periods p ON p.id=te.period_id AND p.school_id=te.school_id AND p.academic_year_id=te.academic_year_id
		WHERE te.school_id=$1 AND te.academic_year_id=$2 AND te.teacher_subject_assignment_id=$3
		  AND (te.timetable_version_id IS NULL OR tv.status='draft')
		ORDER BY te.section_id,te.day_of_week,p.period_number,te.id
	`, schoolID, preview.AcademicYearID, assignmentID)
	if err != nil { return nil, fmt.Errorf("load live draft/legacy assignment dependency display: %w", err) }
	for liveRows.Next() {
		var item TeacherAssignmentTimetableDependency
		if err := liveRows.Scan(&item.ID,&item.SectionID,&item.SectionName,&item.ClassName,&item.SubjectID,&item.SubjectName,
			&item.DayOfWeek,&item.PeriodID,&item.PeriodNumber,&item.PeriodName,&item.StartsAt,&item.EndsAt,&item.Room,
			&item.HasSubstitutionHistory,&item.TimetableVersionID); err != nil {
			liveRows.Close()
			return nil, fmt.Errorf("scan live draft/legacy assignment dependency: %w", err)
		}
		dependencyByID[item.ID] = item
	}
	if err := liveRows.Err(); err != nil { liveRows.Close(); return nil, fmt.Errorf("iterate live draft/legacy assignment dependencies: %w", err) }
	liveRows.Close()

	publicationByID := make(map[int64]TimetablePublication, len(publications))
	for _, publication := range publications { publicationByID[publication.ID] = publication }
	latestPublicationByVersion := make(map[int64]TimetablePublication)
	latestEventByVersion := make(map[int64]int64)
	for _, event := range lifecycleEvents {
		if event.EventType != "published" { continue }
		publication, ok := publicationByID[event.PublicationID]
		if !ok { return nil, fmt.Errorf("published lifecycle event %d references missing publication %d", event.ID, event.PublicationID) }
		if event.ID > latestEventByVersion[publication.TimetableVersionID] {
			latestEventByVersion[publication.TimetableVersionID] = event.ID
			latestPublicationByVersion[publication.TimetableVersionID] = publication
		}
	}
	loadedPublicationIDs := make(map[int64]struct{})
	for _, entry := range entries {
		if entry.TimetableVersionID == nil || entry.VersionStatus != "published" { continue }
		versionID := *entry.TimetableVersionID
		publication, ok := latestPublicationByVersion[versionID]
		if !ok { return nil, fmt.Errorf("published timetable version %d has no immutable publication episode", versionID) }
		if _, loaded := loadedPublicationIDs[publication.ID]; loaded { continue }
		content, loadErr := loadTimetablePublicationContentSnapshot(ctx, tx, schoolID, publication.ID)
		if loadErr != nil { return nil, fmt.Errorf("load assignment dependency publication %d snapshot: %w", publication.ID, loadErr) }
		projection, decodeErr := decodeTimetablePublicationContentProjection(*content)
		if decodeErr != nil { return nil, fmt.Errorf("decode assignment dependency publication %d snapshot: %w", publication.ID, decodeErr) }
		week, mapErr := buildRecurringOperationalTimetableWeek(ctx, tx, *content, projection, preview.SectionID)
		if mapErr != nil { return nil, fmt.Errorf("map assignment dependency publication %d snapshot: %w", publication.ID, mapErr) }
		for _, publishedEntry := range week.Entries {
			if publishedEntry.TeacherSubjectAssignmentID != assignmentID ||
				publishedEntry.TeacherPrincipalID != preview.TeacherPrincipalID { continue }
			dependencyByID[publishedEntry.ID] = TeacherAssignmentTimetableDependency{
				ID: publishedEntry.ID, SectionID: publishedEntry.SectionID,
				SectionName: publishedEntry.SectionName, ClassName: publishedEntry.ClassName,
				SubjectID: publishedEntry.SubjectID, SubjectName: publishedEntry.SubjectName,
				DayOfWeek: publishedEntry.DayOfWeek, PeriodID: publishedEntry.PeriodID,
				PeriodNumber: publishedEntry.PeriodNumber, PeriodName: publishedEntry.PeriodName,
				StartsAt: publishedEntry.StartsAt, EndsAt: publishedEntry.EndsAt, Room: publishedEntry.Room,
				HasSubstitutionHistory: publishedEntry.HasSubstitutionHistory,
				TimetableVersionID: publishedEntry.TimetableVersionID,
			}
		}
		loadedPublicationIDs[publication.ID] = struct{}{}
	}

	entryIDs := make([]int64, 0, len(entries))
	for _, entry := range entries {
		if _, exists := dependencyByID[entry.ID]; !exists {
			return nil, fmt.Errorf("assignment dependency entry %d is missing from its live row or immutable publication snapshot", entry.ID)
		}
		entryIDs = append(entryIDs, entry.ID)
	}
	if len(entryIDs) > 0 {
		countRows, countErr := tx.Query(ctx, `
			SELECT timetable_entry_id,COUNT(*)::integer
			FROM public.staff_substitutions
			WHERE school_id=$1 AND timetable_entry_id=ANY($2::bigint[])
			  AND status='active' AND cover_date >= $3::date
			  AND public.v135_timetable_entry_is_operational_on_date(school_id,timetable_entry_id,cover_date)
			GROUP BY timetable_entry_id
		`, schoolID, entryIDs, today)
		if countErr != nil { return nil, fmt.Errorf("load assignment dependency blocking substitution counts: %w", countErr) }
		for countRows.Next() {
			var entryID int64
			var count int
			if err := countRows.Scan(&entryID,&count); err != nil {
				countRows.Close()
				return nil, fmt.Errorf("scan assignment dependency substitution count: %w", err)
			}
			item := dependencyByID[entryID]
			item.BlockingSubstitutionCount = count
			dependencyByID[entryID] = item
		}
		if err := countRows.Err(); err != nil { countRows.Close(); return nil, fmt.Errorf("iterate assignment dependency substitution counts: %w", err) }
		countRows.Close()
	}
	for _, entry := range entries {
		item := dependencyByID[entry.ID]
		item.DependencyKind = classifications[entry.ID]
		item.RequiresResolution = item.DependencyKind == "legacy"
		item.BlocksAssignmentEnd = item.DependencyKind == "legacy" || item.DependencyKind == "published_active"
		preview.Dependencies = append(preview.Dependencies, item)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit teacher assignment dependency preview: %w", err)
	}
	return &preview, nil
}
