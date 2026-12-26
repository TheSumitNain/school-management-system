package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"
)

type TimetablePublicationImpactInput struct {
	EffectiveFrom string
	Reason        string
}

type TimetablePublicationImpactSelection struct {
	Date            string `json:"date"`
	SectionID       int64  `json:"section_id"`
	PublicationID   int64  `json:"publication_id"`
	VersionID       int64  `json:"version_id"`
	ScopeType       string `json:"scope_type"`
	Priority        int    `json:"priority"`
}

type TimetablePublicationOperationalBlocker struct {
	Date                  string `json:"date"`
	EntryID               int64  `json:"timetable_entry_id"`
	RelatedEntryID        int64  `json:"related_timetable_entry_id,omitempty"`
	SectionID             int64  `json:"section_id,omitempty"`
	Kind                  string `json:"kind"`
	Code                  string `json:"code"`
	OperationalRecordType string `json:"operational_record_type,omitempty"`
	OperationalRecordID   int64  `json:"operational_record_id,omitempty"`
	Message               string `json:"message"`
}

type TimetablePublicationCurrentSummary struct {
	PublicationID      int64  `json:"publication_id"`
	TimetableVersionID int64  `json:"timetable_version_id"`
	Name               string `json:"name"`
	EffectiveFrom      string `json:"effective_from"`
	EndDate            string `json:"end_date,omitempty"`
}

type TimetablePublicationImpactSnapshot struct {
	Version                  TimetableVersion                           `json:"version"`
	Plan                   TimetablePublicationAppendPlan           `json:"plan"`
	CurrentPublication     *TimetablePublicationCurrentSummary     `json:"current_publication,omitempty"`
	EffectiveFrom          string                                    `json:"effective_from"`
	EffectiveUntilExclusive string                                   `json:"effective_until_exclusive"`
	AffectedDates          []string                                  `json:"affected_dates"`
	AffectedSections       []int64                                   `json:"affected_sections"`
	AffectedTeachers       []int64                                   `json:"affected_teachers"`
	AffectedRooms          []string                                  `json:"affected_rooms"`
	Selections             []TimetablePublicationImpactSelection    `json:"selections"`
	Entries                []TimetableEntry                         `json:"-"`
	Conflicts              []TimetablePublicationDateConflict        `json:"conflicts"`
	Blockers               []TimetablePublicationOperationalBlocker `json:"blockers"`
	Warnings               []string                                  `json:"warnings"`
	CanPublish             bool                                      `json:"can_publish"`
	Readiness              TimetableVersionReadiness                `json:"readiness"`
}



// effectiveTimetableEntriesForPublicationEpisodeDate filters published rows by
// immutable publication ID, not timetable_version_id. Multiple episodes may
// share one version ID while carrying different immutable content.
const timetablePublicationImpactEntryColumns = `te.id,te.school_id,te.academic_year_id,te.section_id,s.name,c.name,
	te.subject_id,sub.name,te.teacher_principal_id,u.username,te.teacher_subject_assignment_id,
	te.period_id,p.period_number,p.name,to_char(p.starts_at,'HH24:MI'),to_char(p.ends_at,'HH24:MI'),
	te.day_of_week,te.room,
	EXISTS(SELECT 1 FROM public.staff_substitutions ss WHERE ss.timetable_entry_id=te.id AND ss.school_id=te.school_id),
	te.created_by_principal_id,te.updated_by_principal_id,te.created_at,te.updated_at`

func effectiveTimetableEntriesForPublicationEpisodeDate(
	entries []TimetableEntry,
	selectedPublicationBySection map[int64]int64,
	date string,
) ([]TimetableEntry, error) {
	parsed, err := parseTimetablePublicationDate(date)
	if err != nil { return nil, fmt.Errorf("invalid publication impact date %q: %w", date, err) }
	weekday := int(parsed.Weekday())
	if weekday == 0 { weekday = 7 }
	effective := make([]TimetableEntry, 0)
	for _, entry := range entries {
		if entry.DayOfWeek != weekday { continue }
		publicationID, ok := selectedPublicationBySection[entry.SectionID]
		if !ok || publicationID < 0 { continue }
		if entry.publicationEpisodeID != publicationID { continue }
		if publicationID == 0 && entry.TimetableVersionID != nil { continue }
		effective = append(effective, entry)
	}
	return effective, nil
}

func effectiveTimetableEntriesForPublicationDate(
	entries []TimetableEntry,
	selectedVersionBySection map[int64]int64,
	date string,
) ([]TimetableEntry, error) {
	parsed, err := parseTimetablePublicationDate(date)
	if err != nil {
		return nil, fmt.Errorf("invalid publication impact date %q: %w", date, err)
	}
	weekday := int(parsed.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	effective := make([]TimetableEntry, 0)
	for _, entry := range entries {
		if entry.DayOfWeek != weekday {
			continue
		}
		selectedVersionID, ok := selectedVersionBySection[entry.SectionID]
		if !ok {
			continue
		}
		if selectedVersionID < 0 {
			continue // a publication expired: no version or legacy baseline is active
		} else if selectedVersionID == 0 {
			if entry.TimetableVersionID != nil { continue }
		} else if entry.TimetableVersionID == nil || *entry.TimetableVersionID != selectedVersionID {
			continue
		}
		effective = append(effective, entry)
	}
	return effective, nil
}

// LoadTimetablePublicationImpact builds a read-only, hypothetical publication
// view. It resolves the candidate together with every existing publication for
// every school section/date affected by its weekday scope, then checks the
// resulting effective entries (including competing scopes) for allocation
// conflicts. It does not write a ledger row or change version status.
func (r *AcademicRepository) LoadTimetablePublicationImpact(
	ctx context.Context,
	actorID, schoolID, academicYearID, versionID int64,
	input TimetablePublicationImpactInput,
) (*TimetablePublicationImpactSnapshot, error) {
	if r == nil || r.db == nil { return nil, ErrInvalidTimetableInput }
	if !isTimetablePublishedEditApplyContext(ctx,schoolID,academicYearID,versionID) {
		if err := rejectTimetableWorkspaceChild(ctx,r.db,schoolID,academicYearID,versionID); err != nil { return nil,err }
	}
	return r.loadTimetablePublicationImpact(ctx, actorID, schoolID, academicYearID, versionID, 0, 0, input)
}

// LoadTimetablePublicationReplacementImpact previews replacing a currently
// Published source episode without mutating it. The hypothetical signed
// withdrawal is appended only to the in-memory lifecycle stream before the
// normal append planner and operational resolver run.
func (r *AcademicRepository) LoadTimetablePublicationReplacementImpact(
	ctx context.Context,
	actorID, schoolID, academicYearID, versionID, sourceVersionID, sourcePublicationID int64,
	input TimetablePublicationImpactInput,
) (*TimetablePublicationImpactSnapshot, error) {
	if sourceVersionID <= 0 || sourcePublicationID <= 0 || sourceVersionID == versionID {
		return nil, ErrInvalidTimetableInput
	}
	return r.loadTimetablePublicationImpact(
		ctx, actorID, schoolID, academicYearID, versionID, sourceVersionID, sourcePublicationID, input,
	)
}

func (r *AcademicRepository) loadTimetablePublicationImpact(
	ctx context.Context,
	actorID, schoolID, academicYearID, versionID, sourceVersionID, sourcePublicationID int64,
	input TimetablePublicationImpactInput,
) (*TimetablePublicationImpactSnapshot, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || academicYearID <= 0 || versionID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.manage"); err != nil {
		return nil, err
	}

	_, schoolToday, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil {
		return nil, calendarErr
	}

	var yearStart, yearEnd string
	if err := r.db.QueryRow(ctx, `
		SELECT to_char(starts_on,'YYYY-MM-DD'),to_char(ends_on_exclusive,'YYYY-MM-DD')
		FROM public.get_timetable_academic_year_bounds($1,$2)`,
		academicYearID, schoolID).Scan(&yearStart, &yearEnd); err != nil {
		return nil, timetableWriteError(err)
	}

	version, err := scanTimetableVersion(r.db.QueryRow(ctx, `
		SELECT `+timetableVersionColumns+`
		FROM public.timetable_versions
		WHERE id=$1 AND school_id=$2 AND academic_year_id=$3
	`, versionID, schoolID, academicYearID))
	if err != nil {
		return nil, err
	}
	if _, dateErr := parseTimetablePublicationDate(input.EffectiveFrom); dateErr != nil {
		return nil, ErrInvalidTimetableInput
	}
	reason, reasonErr := normalizeTimetablePublicationReason(input.Reason)
	if reasonErr != nil {
		return nil, ErrInvalidTimetableInput
	}
	if input.EffectiveFrom < yearStart || input.EffectiveFrom >= yearEnd {
		return nil, ErrInvalidTimetableInput
	}
	if err := validateTimetablePublicationConfiguredDateRange(version.StartDate, version.EndDate, input.EffectiveFrom); err != nil {
		return nil, err
	}

	var candidate TimetablePublicationCandidate
	if err := r.db.QueryRow(ctx, `
		SELECT id,school_id,academic_year_id,scope_type,section_id,
		       day_scope_type,weekday_mask,priority,status,legacy_compatibility,
		       COALESCE(to_char(end_date,'YYYY-MM-DD'),'')
		FROM public.timetable_versions
		WHERE id=$1 AND school_id=$2 AND academic_year_id=$3`,
		versionID, schoolID, academicYearID).Scan(
		&candidate.VersionID, &candidate.SchoolID, &candidate.AcademicYearID,
		&candidate.ScopeType, &candidate.SectionID, &candidate.DayScopeType,
		&candidate.WeekdayMask, &candidate.Priority, &candidate.VersionStatus,
		&candidate.LegacyCompatibility, &candidate.EndDate,
	); err != nil {
		return nil, timetableWriteError(err)
	}
	readiness := TimetableVersionReadiness{Blockers: []string{}}
	if err := r.db.QueryRow(ctx, `
		SELECT is_ready,weekday_count,unresolved_weekday_count,scope_mismatch_count,
		       working_weekday_count,invalid_timing_set_count,missing_period_count,blockers
		FROM public.get_timetable_version_readiness($1,$2,$3)`,
		schoolID, academicYearID, versionID).Scan(
		&readiness.IsReady, &readiness.WeekdayCount, &readiness.UnresolvedWeekdayCount,
		&readiness.ScopeMismatchCount, &readiness.WorkingWeekdayCount,
		&readiness.InvalidTimingSetCount, &readiness.MissingPeriodCount, &readiness.Blockers,
	); err != nil {
		return nil, fmt.Errorf("load candidate timetable readiness: %w", timetableWriteError(err))
	}
	candidate.IsReady = readiness.IsReady
	candidate.EffectiveFrom = input.EffectiveFrom
	candidate.Reason = reason


	publications, lifecycleEvents, err := loadTimetablePublicationLifecycleSnapshot(ctx, r.db, schoolID)
	if err != nil {
		return nil, fmt.Errorf("load timetable publication impact lifecycle: %w", err)
	}
	existingPublications := append([]TimetablePublication(nil), publications...)
	existingLifecycleEvents := append([]TimetablePublicationLifecycleEvent(nil), lifecycleEvents...)

	if sourcePublicationID > 0 {
		if input.EffectiveFrom < schoolToday {
			return nil, ErrTimetablePublicationConflict
		}
		var sourceStatus string
		if err := r.db.QueryRow(ctx, `
			SELECT status FROM public.timetable_versions
			 WHERE id=$1 AND school_id=$2
		`, sourceVersionID, schoolID).Scan(&sourceStatus); err != nil {
			return nil, timetableWriteError(err)
		}
		if sourceStatus != "published" {
			return nil, ErrTimetablePublicationConflict
		}
		ordered, known, withdrawn, validateErr := validateTimetablePublicationLifecycleStream(
			publications, lifecycleEvents, schoolID,
		)
		if validateErr != nil {
			return nil, fmt.Errorf("validate Published source lifecycle before replacement preview: %w", validateErr)
		}
		sourcePublication, sourceExists := known[sourcePublicationID]
		if !sourceExists || sourcePublication.TimetableVersionID != sourceVersionID ||
			sourcePublication.AcademicYearID != academicYearID {
			return nil, ErrTimetablePublicationConflict
		}
		if _, alreadyWithdrawn := withdrawn[sourcePublicationID]; alreadyWithdrawn {
			return nil, ErrTimetablePublicationConflict
		}
		if len(ordered) == 0 {
			return nil, ErrTimetablePublicationConflict
		}
		head := ordered[len(ordered)-1]
		if head.EventType != "published" || head.PublicationID != sourcePublicationID {
			return nil, ErrTimetablePublicationConflict
		}
		headID := head.ID
		lifecycleEvents = append(lifecycleEvents, TimetablePublicationLifecycleEvent{
			ID: int64(1<<63 - 3), SchoolID: schoolID, EventType: "withdrawn",
			PublicationID: sourcePublicationID, PredecessorEventID: &headID,
			EffectiveSchoolDate: input.EffectiveFrom,
		})
	}

	plan, err := PrepareTimetablePublicationAppend(publications, lifecycleEvents, candidate, yearStart, yearEnd)
	if err != nil {
		var overlap *TimetablePublicationOverlapError
		if errors.As(err, &overlap) {
			for _, publication := range existingPublications {
				if publication.ID != overlap.PublicationID { continue }
				content, contentErr := loadTimetablePublicationContentSnapshot(ctx, r.db, schoolID, publication.ID)
				if contentErr != nil {
					return nil, fmt.Errorf("load overlapping timetable name snapshot: %w", contentErr)
				}
				var versionSnapshot struct {
					Version struct { Name string `json:"name"` } `json:"version"`
				}
				if decodeErr := json.Unmarshal(content.Content, &versionSnapshot); decodeErr != nil {
					return nil, fmt.Errorf("decode overlapping timetable name snapshot: %w", decodeErr)
				}
				overlap.TimetableName = versionSnapshot.Version.Name
				break
			}
		}
		return nil, err
	}
	var currentPublication *TimetablePublicationCurrentSummary
	if predecessorID := plan.Publication.GlobalPredecessorPublicationID; predecessorID != nil {
		current := &TimetablePublicationCurrentSummary{}
		var priorPublication *TimetablePublication
		for i := range existingPublications {
			if existingPublications[i].ID == *predecessorID {
				priorPublication = &existingPublications[i]
				break
			}
		}
		if priorPublication == nil {
			return nil, fmt.Errorf("current timetable publication %d is missing from the immutable lifecycle snapshot", *predecessorID)
		}
		current.PublicationID = priorPublication.ID
		current.TimetableVersionID = priorPublication.TimetableVersionID
		current.EffectiveFrom = priorPublication.EffectiveFrom
		current.EndDate = priorPublication.EndDate
		priorContent, contentErr := loadTimetablePublicationContentSnapshot(ctx, r.db, schoolID, priorPublication.ID)
		if contentErr != nil {
			return nil, fmt.Errorf("load predecessor timetable name snapshot: %w", contentErr)
		}
		var priorVersionSnapshot struct {
			Version struct { Name string `json:"name"` } `json:"version"`
		}
		if err := json.Unmarshal(priorContent.Content, &priorVersionSnapshot); err != nil {
			return nil, fmt.Errorf("decode predecessor timetable name snapshot: %w", err)
		}
		current.Name = priorVersionSnapshot.Version.Name
		// The previous timetable remains the current schedule through its
		// inclusive End Date. A successor that starts the following day is a
		// direct replacement even though the configured date windows do not overlap.
		previousActiveThrough, dateErr := parseTimetablePublicationDate(plan.Publication.EffectiveFrom)
		if dateErr != nil { return nil, dateErr }
		previousActiveThrough = previousActiveThrough.AddDate(0, 0, -1)
		if current.EndDate == "" || current.EndDate >= previousActiveThrough.Format("2006-01-02") {
			currentPublication = current
		}
	}
	affectedDates, err := TimetablePublicationAffectedDates(
		plan.Publication.EffectiveFrom, plan.EffectiveUntilExclusive,
		plan.Publication.DayScopeType, plan.Publication.WeekdayMask,
	)
	if err != nil {
		return nil, err
	}
	if len(affectedDates) == 0 {
		return nil, fmt.Errorf("candidate publication has no affected school-local dates in the academic year")
	}

	// Use a non-persisted sentinel identity only for hypothetical resolution.
	// It cannot collide with a real identity sequence value.
	hypothetical := plan.Publication
	hypothetical.ID = int64(1<<63 - 1)
	publications = append(publications, hypothetical)

	// Extend the in-memory lifecycle chain with the hypothetical publication.
	// This event is never persisted; it lets the impact preview use exactly the
	// same episode resolver as operational reads.
	var lifecyclePredecessor *int64
	if len(lifecycleEvents) > 0 {
		predecessors := make(map[int64]struct{}, len(lifecycleEvents))
		for _, event := range lifecycleEvents {
			if event.PredecessorEventID != nil {
				predecessors[*event.PredecessorEventID] = struct{}{}
			}
		}
		var tipID int64
		for _, event := range lifecycleEvents {
			if _, hasSuccessor := predecessors[event.ID]; !hasSuccessor {
				if tipID != 0 { return nil, fmt.Errorf("timetable publication lifecycle has multiple tips") }
				tipID = event.ID
			}
		}
		if tipID == 0 { return nil, fmt.Errorf("timetable publication lifecycle has no tip") }
		lifecyclePredecessor = &tipID
	}
	hypotheticalEvent := TimetablePublicationLifecycleEvent{
		ID: int64(1<<63 - 2), SchoolID: schoolID, EventType: "published",
		PublicationID: hypothetical.ID, PredecessorEventID: lifecyclePredecessor,
		EffectiveSchoolDate: hypothetical.EffectiveFrom,
	}
	lifecycleEvents = append(lifecycleEvents, hypotheticalEvent)

	sectionRows, err := r.db.Query(ctx, `
		SELECT section.id
		  FROM public.sections section
		  JOIN public.classes class
		    ON class.id=section.class_id AND class.school_id=section.school_id
		 WHERE section.school_id=$1 AND section.academic_year_id=$2
		 ORDER BY section.display_order,section.name,section.id`, schoolID, academicYearID)
	if err != nil {
		return nil, fmt.Errorf("list sections for timetable publication impact: %w", err)
	}
	sectionIDs := make([]int64, 0)
	for sectionRows.Next() {
		var id int64
		if err := sectionRows.Scan(&id); err != nil {
			sectionRows.Close()
			return nil, fmt.Errorf("scan publication impact section: %w", err)
		}
		sectionIDs = append(sectionIDs, id)
	}
	if err := sectionRows.Err(); err != nil {
		sectionRows.Close()
		return nil, fmt.Errorf("iterate publication impact sections: %w", err)
	}
	sectionRows.Close()
	if len(sectionIDs) == 0 {
		return nil, ErrTimetableNotFound
	}

	snapshot := &TimetablePublicationImpactSnapshot{
		Version: *version, Plan: *plan, CurrentPublication: currentPublication,
		EffectiveFrom: plan.Publication.EffectiveFrom,
		EffectiveUntilExclusive: plan.EffectiveUntilExclusive,
		AffectedDates: affectedDates, AffectedSections: make([]int64, 0),
		AffectedTeachers: make([]int64, 0), AffectedRooms: make([]string, 0),
		Selections: make([]TimetablePublicationImpactSelection, 0),
		Entries: make([]TimetableEntry, 0), Conflicts: make([]TimetablePublicationDateConflict, 0),
		Blockers: make([]TimetablePublicationOperationalBlocker, 0), Warnings: []string{}, Readiness: readiness,
	}
	candidatePublicationID := int64(1<<63 - 1)
	selectedPublicationByDate := make(map[string]map[int64]int64, len(affectedDates))
	previousPublicationByDate := make(map[string]map[int64]int64, len(affectedDates))
	changedByDate := make(map[string]map[int64]bool, len(affectedDates))
	previousPublicationIDs := make(map[int64]struct{})
	for _, date := range affectedDates {
		bySection := make(map[int64]int64, len(sectionIDs))
		previousBySection := make(map[int64]int64, len(sectionIDs))
		changedSections := make(map[int64]bool, len(sectionIDs))
		for _, sectionID := range sectionIDs {
			selected, resolveErr := ResolveTimetablePublicationForDateFromLifecycle(
				publications, lifecycleEvents, schoolID, academicYearID, sectionID, date, yearStart, yearEnd,
			)
			if resolveErr != nil {
				return nil, fmt.Errorf("resolve candidate timetable for section %d on %s: %w", sectionID, date, resolveErr)
			}
			previous, previousErr := ResolveTimetablePublicationForDateFromLifecycle(
				existingPublications, existingLifecycleEvents, schoolID, academicYearID, sectionID, date, yearStart, yearEnd,
			)
			if previousErr != nil {
				return nil, fmt.Errorf("resolve existing timetable for section %d on %s: %w", sectionID, date, previousErr)
			}
			if selected == nil {
				currentExpired, expiredErr := timetableLifecycleHasPublishedEpisodeOnOrBefore(lifecycleEvents, schoolID, date)
				if expiredErr != nil { return nil, expiredErr }
				previousExpired, previousExpiredErr := timetableLifecycleHasPublishedEpisodeOnOrBefore(existingLifecycleEvents, schoolID, date)
				if previousExpiredErr != nil { return nil, previousExpiredErr }
				if currentExpired { bySection[sectionID] = -1 } else { bySection[sectionID] = 0 }
				if previous != nil {
					previousBySection[sectionID] = previous.ID
					previousPublicationIDs[previous.ID] = struct{}{}
				} else if previousExpired {
					previousBySection[sectionID] = -1
				} else {
					previousBySection[sectionID] = 0
				}
				changedSections[sectionID] = bySection[sectionID] != previousBySection[sectionID]
				scope := "legacy"
				if currentExpired { scope = "expired" }
				snapshot.Selections = append(snapshot.Selections, TimetablePublicationImpactSelection{
					Date: date, SectionID: sectionID, ScopeType: scope,
				})
				continue
			}
			bySection[sectionID] = selected.ID
			if previous != nil {
				previousBySection[sectionID] = previous.ID
				previousPublicationIDs[previous.ID] = struct{}{}
			} else {
				previousExpired, previousExpiredErr := timetableLifecycleHasPublishedEpisodeOnOrBefore(existingLifecycleEvents, schoolID, date)
				if previousExpiredErr != nil { return nil, previousExpiredErr }
				if previousExpired { previousBySection[sectionID] = -1 } else { previousBySection[sectionID] = 0 }
			}
			changedSections[sectionID] = bySection[sectionID] != previousBySection[sectionID]
			snapshot.Selections = append(snapshot.Selections, TimetablePublicationImpactSelection{
				Date: date, SectionID: sectionID, PublicationID: selected.ID,
				VersionID: selected.TimetableVersionID, ScopeType: selected.ScopeType, Priority: selected.Priority,
			})
		}
		selectedPublicationByDate[date] = bySection
		previousPublicationByDate[date] = previousBySection
		changedByDate[date] = changedSections
	}

	// Candidate content is still a mutable Draft and is intentionally read
	// live for this hypothetical preview. Existing published content is loaded
	// only from its exact immutable publication episode snapshot.
	candidateRows, err := r.db.Query(ctx, `
		SELECT `+timetablePublicationImpactEntryColumns+`,te.timetable_version_id
		FROM public.timetable_entries te
		JOIN public.sections s ON s.id=te.section_id AND s.school_id=te.school_id AND s.academic_year_id=te.academic_year_id
		JOIN public.classes c ON c.id=s.class_id AND c.school_id=s.school_id
		JOIN public.subjects sub ON sub.id=te.subject_id AND sub.school_id=te.school_id
		JOIN public.users u ON u.principal_id=te.teacher_principal_id AND u.school_id=te.school_id
		JOIN public.timetable_periods p ON p.id=te.period_id AND p.school_id=te.school_id AND p.academic_year_id=te.academic_year_id
		WHERE te.school_id=$1 AND te.academic_year_id=$2 AND te.timetable_version_id=$3
		ORDER BY te.day_of_week,p.period_number,s.display_order,s.name,te.id
	`, schoolID, academicYearID, candidate.VersionID)
	if err != nil { return nil, fmt.Errorf("load hypothetical candidate timetable entries: %w", err) }
	for candidateRows.Next() {
		var item TimetableEntry
		var entryVersionID int64
		if err := candidateRows.Scan(
			&item.ID,&item.SchoolID,&item.AcademicYearID,&item.SectionID,&item.SectionName,&item.ClassName,
			&item.SubjectID,&item.SubjectName,&item.TeacherPrincipalID,&item.TeacherUsername,&item.TeacherSubjectAssignmentID,
			&item.PeriodID,&item.PeriodNumber,&item.PeriodName,&item.StartsAt,&item.EndsAt,&item.DayOfWeek,&item.Room,
			&item.HasSubstitutionHistory,&item.CreatedByPrincipalID,&item.UpdatedByPrincipalID,&item.CreatedAt,&item.UpdatedAt,
			&entryVersionID); err != nil {
			candidateRows.Close()
			return nil, fmt.Errorf("scan hypothetical candidate timetable entry: %w", err)
		}
		item.TimetableVersionID = &entryVersionID
		item.publicationEpisodeID = candidatePublicationID
		snapshot.Entries = append(snapshot.Entries, item)
	}
	if err := candidateRows.Err(); err != nil { candidateRows.Close(); return nil, fmt.Errorf("iterate candidate timetable entries: %w", err) }
	candidateRows.Close()

	previousIDs := make([]int64, 0, len(previousPublicationIDs))
	for publicationID := range previousPublicationIDs { previousIDs = append(previousIDs, publicationID) }
	sort.Slice(previousIDs, func(i, j int) bool { return previousIDs[i] < previousIDs[j] })
	for _, publicationID := range previousIDs {
		content, loadErr := loadTimetablePublicationContentSnapshot(ctx, r.db, schoolID, publicationID)
		if loadErr != nil { return nil, fmt.Errorf("load predecessor publication %d content snapshot: %w", publicationID, loadErr) }
		projection, decodeErr := decodeTimetablePublicationContentProjection(*content)
		if decodeErr != nil { return nil, fmt.Errorf("decode predecessor publication %d content snapshot: %w", publicationID, decodeErr) }
		week, mapErr := buildRecurringOperationalTimetableWeek(ctx, r.db, *content, projection, 0)
		if mapErr != nil { return nil, fmt.Errorf("map predecessor publication %d content snapshot: %w", publicationID, mapErr) }
		for _, item := range week.Entries {
			entry := item.TimetableEntry
			entry.publicationEpisodeID = publicationID
			snapshot.Entries = append(snapshot.Entries, entry)
		}
	}

	// Legacy timetable entries are relevant only before the first published
	// episode. Their IDs are grouped under publication ID zero.
	legacyRows, legacyErr := r.db.Query(ctx, `
		SELECT `+timetableEntryColumns+`,NULL::bigint
		FROM public.timetable_entries te
		JOIN public.sections s ON s.id=te.section_id AND s.school_id=te.school_id AND s.academic_year_id=te.academic_year_id
		JOIN public.classes c ON c.id=s.class_id AND c.school_id=s.school_id
		JOIN public.subjects sub ON sub.id=te.subject_id AND sub.school_id=te.school_id
		JOIN public.users u ON u.principal_id=te.teacher_principal_id AND u.school_id=te.school_id
		JOIN public.timetable_periods p ON p.id=te.period_id AND p.school_id=te.school_id AND p.academic_year_id=te.academic_year_id
		WHERE te.school_id=$1 AND te.academic_year_id=$2 AND te.timetable_version_id IS NULL
		ORDER BY te.day_of_week,p.period_number,s.display_order,s.name,te.id
	`, schoolID, academicYearID)
	if legacyErr != nil { return nil, fmt.Errorf("load legacy timetable entries for publication detachment: %w", legacyErr) }
	for legacyRows.Next() {
		var item TimetableEntry
		var legacyVersionID *int64
		if err := legacyRows.Scan(
			&item.ID,&item.SchoolID,&item.AcademicYearID,&item.SectionID,&item.SectionName,&item.ClassName,
			&item.SubjectID,&item.SubjectName,&item.TeacherPrincipalID,&item.TeacherUsername,&item.TeacherSubjectAssignmentID,
			&item.PeriodID,&item.PeriodNumber,&item.PeriodName,&item.StartsAt,&item.EndsAt,&item.DayOfWeek,&item.Room,
			&item.HasSubstitutionHistory,&item.CreatedByPrincipalID,&item.UpdatedByPrincipalID,&item.CreatedAt,&item.UpdatedAt,
			&legacyVersionID); err != nil {
			legacyRows.Close()
			return nil, fmt.Errorf("scan legacy timetable entry: %w", err)
		}
		item.TimetableVersionID = legacyVersionID
		item.publicationEpisodeID = 0
		snapshot.Entries = append(snapshot.Entries, item)
	}
	if err := legacyRows.Err(); err != nil { legacyRows.Close(); return nil, fmt.Errorf("iterate legacy timetable entries: %w", err) }
	legacyRows.Close()


	// Validate assignments for new candidate allocations and identify old
	// effective entries that would be detached by the hypothetical append.
	impactDates := make([]string, 0)
	impactEntryIDs := make([]int64, 0)
	impactSectionIDs := make([]int64, 0)
	impactAssignmentIDs := make([]int64, 0)
	impactSubjectIDs := make([]int64, 0)
	impactTeacherIDs := make([]int64, 0)
	futureImpactDates := make([]string, 0)
	futureImpactEntryIDs := make([]int64, 0)
	futureImpactSectionIDs := make([]int64, 0)
	for _, date := range affectedDates {
		effectiveEntries, filterErr := effectiveTimetableEntriesForPublicationEpisodeDate(snapshot.Entries, selectedPublicationByDate[date], date)
		if filterErr != nil { return nil, filterErr }
		afterIDsBySection := make(map[int64]map[int64]struct{})
		for _, entry := range effectiveEntries {
			if afterIDsBySection[entry.SectionID] == nil { afterIDsBySection[entry.SectionID] = make(map[int64]struct{}) }
			afterIDsBySection[entry.SectionID][entry.ID] = struct{}{}
			if entry.TimetableVersionID == nil || *entry.TimetableVersionID != candidate.VersionID { continue }
			impactDates = append(impactDates, date)
			impactEntryIDs = append(impactEntryIDs, entry.ID)
			impactSectionIDs = append(impactSectionIDs, entry.SectionID)
			impactAssignmentIDs = append(impactAssignmentIDs, entry.TeacherSubjectAssignmentID)
			impactSubjectIDs = append(impactSubjectIDs, entry.SubjectID)
			impactTeacherIDs = append(impactTeacherIDs, entry.TeacherPrincipalID)
		}
		previousEntries, previousErr := effectiveTimetableEntriesForPublicationEpisodeDate(snapshot.Entries, previousPublicationByDate[date], date)
		if previousErr != nil { return nil, previousErr }
		for _, oldEntry := range previousEntries {
			if !changedByDate[date][oldEntry.SectionID] { continue }
			if _, stillPresent := afterIDsBySection[oldEntry.SectionID][oldEntry.ID]; stillPresent { continue }
			if date >= schoolToday {
				futureImpactDates = append(futureImpactDates, date)
				futureImpactEntryIDs = append(futureImpactEntryIDs, oldEntry.ID)
				futureImpactSectionIDs = append(futureImpactSectionIDs, oldEntry.SectionID)
			}
		}
	}
	// Assignment validation needs candidate entries, while detached future
	// operational records can exist even when the candidate intentionally has
	// no entries. Keep the shared guard open for either kind of impact.
	if len(impactEntryIDs) > 0 || len(futureImpactEntryIDs) > 0 {
		assignmentRows, queryErr := r.db.Query(ctx, `
			SELECT impact.cover_date::text,impact.timetable_entry_id,impact.section_id
			FROM unnest($2::text[],$3::bigint[],$4::bigint[],$5::bigint[],$6::bigint[],$7::bigint[])
			  AS impact(cover_date,timetable_entry_id,section_id,assignment_id,subject_id,teacher_principal_id)
			LEFT JOIN public.teacher_subject_assignments a
			  ON a.id=impact.assignment_id AND a.school_id=$1
			 AND a.academic_year_id=$8 AND a.section_id=impact.section_id
			 AND a.subject_id=impact.subject_id AND a.teacher_principal_id=impact.teacher_principal_id
			 AND a.revoked_at IS NULL AND a.effective_from<=impact.cover_date::date
			 AND (a.effective_to IS NULL OR a.effective_to>=impact.cover_date::date)
			LEFT JOIN public.staff_profiles sp
			  ON sp.principal_id=impact.teacher_principal_id AND sp.school_id=$1
			LEFT JOIN public.users u
			  ON u.principal_id=impact.teacher_principal_id AND u.school_id=$1
			WHERE a.id IS NULL OR sp.principal_id IS NULL
			   OR sp.employment_status<>'active'
			   OR (sp.employment_end_date IS NOT NULL AND sp.employment_end_date<impact.cover_date::date)
			   OR u.status IS DISTINCT FROM 'active'
			ORDER BY impact.cover_date,impact.timetable_entry_id`,
			schoolID, impactDates, impactEntryIDs, impactSectionIDs, impactAssignmentIDs,
			impactSubjectIDs, impactTeacherIDs, academicYearID)
		if queryErr != nil {
			return nil, fmt.Errorf("validate effective teacher assignments for publication impact: %w", queryErr)
		}
		for assignmentRows.Next() {
			var date string
			var entryID, sectionID int64
			if scanErr := assignmentRows.Scan(&date, &entryID, &sectionID); scanErr != nil {
				assignmentRows.Close()
				return nil, fmt.Errorf("scan publication assignment blocker: %w", scanErr)
			}
			snapshot.Blockers = append(snapshot.Blockers, TimetablePublicationOperationalBlocker{Date: date, EntryID: entryID, SectionID: sectionID, Kind: "teacher_assignment_ineligible", Code: "teacher_assignment_ineligible", Message: "The selected teacher is not eligible for this lesson on the effective date"})
		}
		if queryErr = assignmentRows.Err(); queryErr != nil {
			assignmentRows.Close()
			return nil, fmt.Errorf("iterate publication assignment blockers: %w", queryErr)
		}
		assignmentRows.Close()

		if len(futureImpactEntryIDs) > 0 {
		for _, kind := range []struct {
			name string
			table string
			status string
		}{
			{name: "active_substitution", table: "staff_substitutions", status: "active"},
			{name: "open_uncovered_period", table: "staff_substitution_uncovered_periods", status: "open"},
		} {
			// The signed source withdrawal is part of replacement Apply and V177
			// cancels these future active covers atomically. They are not preview
			// blockers for this replacement-only path; uncovered periods remain.
			if sourcePublicationID > 0 && kind.name == "active_substitution" {
				continue
			}
			query := fmt.Sprintf(`
				SELECT impact.cover_date::text,impact.timetable_entry_id,impact.section_id,record.id
				FROM unnest($2::date[],$3::bigint[],$4::bigint[]) AS impact(cover_date,timetable_entry_id,section_id)
				JOIN public.%s record
				  ON record.school_id=$1
				 AND record.timetable_entry_id=impact.timetable_entry_id
				 AND record.cover_date=impact.cover_date::date
				 AND record.status=$5
				ORDER BY impact.cover_date,impact.timetable_entry_id,record.id`, kind.table)
			rows, blockerErr := r.db.Query(ctx, query, schoolID, futureImpactDates, futureImpactEntryIDs, futureImpactSectionIDs, kind.status)
			if blockerErr != nil {
				return nil, fmt.Errorf("load %s publication blockers: %w", kind.name, blockerErr)
			}
			for rows.Next() {
				var date string
				var entryID, sectionID, recordID int64
				if scanErr := rows.Scan(&date, &entryID, &sectionID, &recordID); scanErr != nil {
					rows.Close()
					return nil, fmt.Errorf("scan %s publication blocker: %w", kind.name, scanErr)
				}
				snapshot.Blockers = append(snapshot.Blockers, TimetablePublicationOperationalBlocker{
					Date: date, EntryID: entryID, SectionID: sectionID, Kind: kind.name, Code: kind.name,
					OperationalRecordType: kind.table, OperationalRecordID: recordID,
					Message: "An existing future operational cover record would be detached by this publication",
				})
			}
			if blockerErr = rows.Err(); blockerErr != nil {
				rows.Close()
				return nil, fmt.Errorf("iterate %s publication blockers: %w", kind.name, blockerErr)
			}
			rows.Close()
		}
		}
	}
	for _, conflict := range snapshot.Conflicts {
		snapshot.Blockers = append(snapshot.Blockers, TimetablePublicationOperationalBlocker{
			Date: conflict.Date, EntryID: conflict.Conflict.FirstEntryID,
			RelatedEntryID: conflict.Conflict.SecondEntryID,
			Kind: "timetable_allocation_conflict", Code: "timetable_allocation_conflict",
			Message: "The effective timetable contains overlapping teacher, section or room allocations",
		})
	}
	sort.Slice(snapshot.Blockers, func(i, j int) bool {
		if snapshot.Blockers[i].Date != snapshot.Blockers[j].Date {
			return snapshot.Blockers[i].Date < snapshot.Blockers[j].Date
		}
		if snapshot.Blockers[i].EntryID != snapshot.Blockers[j].EntryID {
			return snapshot.Blockers[i].EntryID < snapshot.Blockers[j].EntryID
		}
		return snapshot.Blockers[i].Kind < snapshot.Blockers[j].Kind
	})

	affectedSectionSet := make(map[int64]struct{})
	affectedTeacherSet := make(map[int64]struct{})
	affectedRoomSet := make(map[string]struct{})
	for _, date := range affectedDates {
		for sectionID, selectedPublicationID := range selectedPublicationByDate[date] {
			if selectedPublicationID == candidatePublicationID {
				affectedSectionSet[sectionID] = struct{}{}
			}
		}
		effectiveEntries, filterErr := effectiveTimetableEntriesForPublicationEpisodeDate(
			snapshot.Entries, selectedPublicationByDate[date], date,
		)
		if filterErr != nil {
			return nil, filterErr
		}
		if len(effectiveEntries) == 0 {
			continue
		}
		dayConflicts, conflictErr := findTimetableAllocationConflicts(effectiveEntries)
		if conflictErr != nil {
			return nil, fmt.Errorf("evaluate effective timetable allocations on %s: %w", date, conflictErr)
		}
		for _, conflict := range dayConflicts {
			snapshot.Conflicts = append(snapshot.Conflicts, TimetablePublicationDateConflict{Date: date, Conflict: conflict})
		}
		for _, entry := range effectiveEntries {
			if entry.TimetableVersionID == nil || *entry.TimetableVersionID != candidate.VersionID {
				continue
			}
			affectedTeacherSet[entry.TeacherPrincipalID] = struct{}{}
			if entry.Room != nil && *entry.Room != "" {
				affectedRoomSet[*entry.Room] = struct{}{}
			}
		}
	}
	for id := range affectedSectionSet { snapshot.AffectedSections = append(snapshot.AffectedSections, id) }
	for id := range affectedTeacherSet { snapshot.AffectedTeachers = append(snapshot.AffectedTeachers, id) }
	for room := range affectedRoomSet { snapshot.AffectedRooms = append(snapshot.AffectedRooms, room) }
	sort.Slice(snapshot.AffectedSections, func(i,j int) bool { return snapshot.AffectedSections[i] < snapshot.AffectedSections[j] })
	sort.Slice(snapshot.AffectedTeachers, func(i,j int) bool { return snapshot.AffectedTeachers[i] < snapshot.AffectedTeachers[j] })
	sort.Strings(snapshot.AffectedRooms)
	snapshot.CanPublish = len(snapshot.Conflicts) == 0 && len(snapshot.Blockers) == 0
	return snapshot, nil
}


// LoadTimetablePublicationImpactForVersion resolves the academic year from
// the school-scoped version row; clients never choose the publication year.
func (r *AcademicRepository) LoadTimetablePublicationImpactForVersion(
	ctx context.Context, actorID, schoolID, versionID int64, input TimetablePublicationImpactInput,
) (*TimetablePublicationImpactSnapshot, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || versionID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	// Authorize before resolving the version's academic year so callers without
	// timetable access cannot use version IDs to distinguish existing resources.
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.manage"); err != nil {
		return nil, err
	}
	var academicYearID int64
	if err := r.db.QueryRow(ctx, `
		SELECT academic_year_id FROM public.timetable_versions
		WHERE id=$1 AND school_id=$2
	`, versionID, schoolID).Scan(&academicYearID); err != nil {
		return nil, timetableWriteError(err)
	}
	return r.LoadTimetablePublicationImpact(ctx, actorID, schoolID, academicYearID, versionID, input)
}
