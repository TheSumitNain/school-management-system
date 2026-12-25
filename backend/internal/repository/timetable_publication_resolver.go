package repository

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

// ErrTimetablePublicationVersionAlreadyPublished distinguishes an attempt to
// publish a version that already has Published status from a stale lineage token.
var ErrTimetablePublicationVersionAlreadyPublished = errors.New("timetable version is already published")

// TimetablePublication is the immutable scope snapshot needed by the
// date resolver. It intentionally excludes mutable timetable-entry data.
type TimetablePublication struct {
	ID                      int64  `json:"id"`
	SchoolID                int64  `json:"school_id"`
	AcademicYearID          int64  `json:"academic_year_id"`
	ScopeType               string `json:"scope_type"`
	SectionID               *int64 `json:"section_id,omitempty"`
	DayScopeType            string `json:"day_scope_type"`
	WeekdayMask             int    `json:"weekday_mask"`
	Priority                int    `json:"priority"`
	TimetableVersionID      int64  `json:"timetable_version_id"`
	EffectiveFrom           string    `json:"effective_from"`
	EndDate                 string    `json:"end_date,omitempty"`
	EffectiveUntilExclusive string    `json:"effective_until_exclusive,omitempty"`
	SupersedesPublicationID *int64   `json:"supersedes_publication_id,omitempty"`
	GlobalPredecessorPublicationID *int64 `json:"global_predecessor_publication_id,omitempty"`
	PublishedAt              *time.Time `json:"published_at,omitempty"`
}


// parseTimetablePublicationDate enforces PostgreSQL DATE's supported year
// domain and the single canonical representation used by publication signing.
func parseTimetablePublicationDate(value string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil || parsed.Year() < 1 || parsed.Format("2006-01-02") != value {
		return time.Time{}, fmt.Errorf("invalid canonical publication date")
	}
	return parsed, nil
}

// nextTimetableEntryOccurrenceAfter returns the first ISO-weekday occurrence
// strictly after an inclusive assignment end date. The academic-year end is
// exclusive; an occurrence at or beyond it is not an operational dependency.
func nextTimetableEntryOccurrenceAfter(
	assignmentEnd, academicYearEndExclusive string,
	isoWeekday int,
) (string, bool, error) {
	if isoWeekday < 1 || isoWeekday > 7 {
		return "", false, fmt.Errorf("invalid timetable ISO weekday %d", isoWeekday)
	}
	endDate, err := parseTimetablePublicationDate(assignmentEnd)
	if err != nil {
		return "", false, fmt.Errorf("invalid assignment end date: %w", err)
	}
	yearEnd, err := parseTimetablePublicationDate(academicYearEndExclusive)
	if err != nil {
		return "", false, fmt.Errorf("invalid academic-year end date: %w", err)
	}
	if !endDate.Before(yearEnd) {
		return "", false, fmt.Errorf("assignment end date is outside academic year")
	}
	currentWeekday := int(endDate.Weekday())
	if currentWeekday == 0 {
		currentWeekday = 7
	}
	daysUntilOccurrence := (isoWeekday - currentWeekday + 7) % 7
	if daysUntilOccurrence == 0 {
		daysUntilOccurrence = 7
	}
	occurrence := endDate.AddDate(0, 0, daysUntilOccurrence)
	if !occurrence.Before(yearEnd) {
		return "", false, nil
	}
	return occurrence.Format("2006-01-02"), true, nil
}

 
// timetableEntryVersionIsSelectedAfterAssignmentEnd classifies whether a
// version-owned weekly entry remains operational after an inclusive assignment
// end date. It resolves the publication on the entry's next strictly-future
// school-local occurrence; superseded and out-of-year rows remain untouched.
func timetableEntryVersionIsSelectedAfterAssignmentEnd(
	publications []TimetablePublication,
	events []TimetablePublicationLifecycleEvent,
	schoolID, academicYearID, sectionID, linkedVersionID int64,
	assignmentEnd, academicYearStart, academicYearEndExclusive string,
	isoWeekday int,
) (bool, string, error) {
	if linkedVersionID <= 0 {
		return false, "", fmt.Errorf("invalid linked timetable version")
	}
	occurrence, inYear, err := nextTimetableEntryOccurrenceAfter(
		assignmentEnd, academicYearEndExclusive, isoWeekday,
	)
	if err != nil {
		return false, "", err
	}
	if !inYear {
		return false, "", nil
	}
	selected, err := ResolveTimetablePublicationForDateFromLifecycle(
		publications, events, schoolID, academicYearID, sectionID,
		occurrence, academicYearStart, academicYearEndExclusive,
	)
	if err != nil {
		return false, occurrence, fmt.Errorf("resolve timetable publication for next entry occurrence: %w", err)
	}
	return selected != nil && selected.TimetableVersionID == linkedVersionID, occurrence, nil
}

type timetablePublicationChainKey struct {
	scopeType    string
	sectionID    int64
	dayScopeType string
	weekdayMask  int
}

// publicationGlobalPredecessor reads only the append-only school lineage.
// The academic-year-local supersedes FK is retained for compatibility but is
// never a substitute for the global predecessor.
func publicationGlobalPredecessor(publication TimetablePublication) *int64 {
	return publication.GlobalPredecessorPublicationID
}

// ResolveLatestTimetablePublication returns the current publication-chain
// tip for a school, but only when that tip belongs to the requested academic
// year. Unlike ResolveTimetablePublicationForDate, this is intentionally
// date-independent and is used only by the recurring Weekly Timetable view.
func ResolveLatestTimetablePublication(
	publications []TimetablePublication,
	schoolID, academicYearID int64,
) (*TimetablePublication, error) {
	if schoolID <= 0 || academicYearID <= 0 {
		return nil, fmt.Errorf("invalid timetable resolver scope")
	}
	chain := make([]TimetablePublication, 0, len(publications))
	for _, publication := range publications {
		if publication.SchoolID != schoolID {
			continue
		}
		if publication.ID <= 0 || publication.TimetableVersionID <= 0 {
			return nil, fmt.Errorf("publication has invalid identity or timetable version")
		}
		if publication.ScopeType != "school_default" || publication.SectionID != nil ||
			publication.DayScopeType != "all_week" || publication.WeekdayMask != 127 {
			return nil, fmt.Errorf("publication %d violates school-wide All Week scope", publication.ID)
		}
		effectiveDate, err := parseTimetablePublicationDate(publication.EffectiveFrom)
		if err != nil {
			return nil, fmt.Errorf("publication %d has invalid effective date: %w", publication.ID, err)
		}
		if publication.EndDate != "" {
			endDate, endErr := parseTimetablePublicationDate(publication.EndDate)
			if endErr != nil || endDate.Before(effectiveDate) {
				return nil, fmt.Errorf("publication %d has invalid configured End Date", publication.ID)
			}
		}
		chain = append(chain, publication)
	}
	if len(chain) == 0 {
		return nil, nil
	}
	sort.Slice(chain, func(i, j int) bool {
		if chain[i].EffectiveFrom != chain[j].EffectiveFrom {
			return chain[i].EffectiveFrom < chain[j].EffectiveFrom
		}
		return chain[i].ID < chain[j].ID
	})
	for i := range chain {
		predecessor := publicationGlobalPredecessor(chain[i])
		if i == 0 {
			if predecessor != nil {
				return nil, fmt.Errorf("school-wide publication root %d unexpectedly has a predecessor", chain[i].ID)
			}
			continue
		}
		previous := chain[i-1]
		if chain[i].EffectiveFrom == previous.EffectiveFrom {
			return nil, fmt.Errorf("school-wide publication chain has duplicate effective date %s", chain[i].EffectiveFrom)
		}
		if predecessor == nil || *predecessor != previous.ID {
			return nil, fmt.Errorf("publication %d does not follow global predecessor %d", chain[i].ID, previous.ID)
		}
	}
	tip := chain[len(chain)-1]
	if tip.AcademicYearID != academicYearID {
		return nil, nil
	}
	return &tip, nil
}

// ResolveTimetablePublicationForDate selects the single school-wide timetable
// effective on a school-local date. The global lineage is authoritative across
// academic-year boundaries; a publication owned by another AY never falls back
// to an older publication for the requested AY.
func ResolveTimetablePublicationForDate(
	publications []TimetablePublication,
	schoolID, academicYearID, sectionID int64,
	date, academicYearStart, academicYearEndExclusive string,
) (*TimetablePublication, error) {
	if schoolID <= 0 || academicYearID <= 0 || sectionID <= 0 {
		return nil, fmt.Errorf("invalid timetable resolver scope")
	}
	targetDate, err := parseTimetablePublicationDate(date)
	if err != nil {
		return nil, fmt.Errorf("invalid timetable resolver date %q: %w", date, err)
	}
	yearStart, err := parseTimetablePublicationDate(academicYearStart)
	if err != nil {
		return nil, fmt.Errorf("invalid academic-year start %q: %w", academicYearStart, err)
	}
	yearEnd, err := parseTimetablePublicationDate(academicYearEndExclusive)
	if err != nil {
		return nil, fmt.Errorf("invalid academic-year end %q: %w", academicYearEndExclusive, err)
	}
	if !yearStart.Before(yearEnd) || targetDate.Before(yearStart) || !targetDate.Before(yearEnd) {
		return nil, fmt.Errorf("date %s is outside academic year [%s,%s)", date, academicYearStart, academicYearEndExclusive)
	}

	chain := make([]TimetablePublication, 0, len(publications))
	for _, publication := range publications {
		if publication.SchoolID != schoolID {
			continue
		}
		if publication.ID <= 0 || publication.TimetableVersionID <= 0 {
			return nil, fmt.Errorf("publication has invalid identity or timetable version")
		}
		if publication.ScopeType != "school_default" || publication.SectionID != nil ||
			publication.DayScopeType != "all_week" || publication.WeekdayMask != 127 {
			return nil, fmt.Errorf("publication %d violates school-wide All Week scope", publication.ID)
		}
		effectiveDate, parseErr := parseTimetablePublicationDate(publication.EffectiveFrom)
		if parseErr != nil {
			return nil, fmt.Errorf("publication %d has invalid effective date: %w", publication.ID, parseErr)
		}
		if publication.EndDate == "" {
			chain = append(chain, publication)
			continue
		}
		endDate, endErr := parseTimetablePublicationDate(publication.EndDate)
		if endErr != nil || endDate.Before(effectiveDate) {
			return nil, fmt.Errorf("publication %d has invalid configured End Date", publication.ID)
		}
		chain = append(chain, publication)
	}
	sort.Slice(chain, func(i, j int) bool {
		if chain[i].EffectiveFrom != chain[j].EffectiveFrom {
			return chain[i].EffectiveFrom < chain[j].EffectiveFrom
		}
		return chain[i].ID < chain[j].ID
	})

	var selected *TimetablePublication
	for i := range chain {
		current := chain[i]
		predecessor := publicationGlobalPredecessor(current)
		if i == 0 {
			if predecessor != nil {
				return nil, fmt.Errorf("school-wide publication root %d unexpectedly has a predecessor", current.ID)
			}
		} else {
			previous := chain[i-1]
			if current.EffectiveFrom == previous.EffectiveFrom {
				return nil, fmt.Errorf("school-wide publication chain has duplicate effective date %s", current.EffectiveFrom)
			}
			if predecessor == nil || *predecessor != previous.ID {
				return nil, fmt.Errorf("publication %d does not follow global predecessor %d", current.ID, previous.ID)
			}
		}
		if current.EffectiveFrom <= date {
			item := current
			selected = &item
		}
	}
	if selected == nil || selected.AcademicYearID != academicYearID {
		return nil, nil
	}
	if selected.EndDate == "" {
		return nil, nil
	}
	endDate, endErr := parseTimetablePublicationDate(selected.EndDate)
	if endErr != nil {
		return nil, fmt.Errorf("publication %d has invalid configured End Date: %w", selected.ID, endErr)
	}
	if endDate.Before(targetDate) {
		return nil, nil
	}
	return selected, nil
}

// timetablePublicationExistsForDate reports whether the school-wide chain has
// started by this date, even if its configured End Date has passed. Callers
// use this to distinguish "no publication yet" from "publication expired".
func timetablePublicationExistsForDate(
	publications []TimetablePublication,
	schoolID, academicYearID, sectionID int64,
	date string,
) (bool, error) {
	if _, err := parseTimetablePublicationDate(date); err != nil {
		return false, err
	}
	chain := make([]TimetablePublication, 0, len(publications))
	for _, publication := range publications {
		if publication.SchoolID != schoolID {
			continue
		}
		if publication.ScopeType != "school_default" || publication.SectionID != nil ||
			publication.DayScopeType != "all_week" || publication.WeekdayMask != 127 {
			return false, fmt.Errorf("publication %d violates school-wide All Week scope", publication.ID)
		}
		chain = append(chain, publication)
	}
	sort.Slice(chain, func(i, j int) bool {
		if chain[i].EffectiveFrom != chain[j].EffectiveFrom {
			return chain[i].EffectiveFrom < chain[j].EffectiveFrom
		}
		return chain[i].ID < chain[j].ID
	})
	for i := range chain {
		predecessor := publicationGlobalPredecessor(chain[i])
		if i == 0 && predecessor != nil {
			return false, fmt.Errorf("school-wide publication root has a predecessor")
		}
		if i > 0 && (predecessor == nil || *predecessor != chain[i-1].ID) {
			return false, fmt.Errorf("school-wide publication lineage is disconnected")
		}
	}
	return len(chain) > 0 && chain[len(chain)-1].EffectiveFrom <= date, nil
}

// TimetablePublicationEffectiveUntilExclusive derives the end of a
// publication's half-open interval from its global school-wide successor.
 // The append-only ledger is never updated.
func TimetablePublicationEffectiveUntilExclusive(
	publications []TimetablePublication,
	selected TimetablePublication,
	academicYearEndExclusive string,
) (string, error) {
	yearEnd, err := parseTimetablePublicationDate(academicYearEndExclusive)
	if err != nil {
		return "", fmt.Errorf("invalid academic-year end")
	}
	selectedDate, err := parseTimetablePublicationDate(selected.EffectiveFrom)
	if err != nil {
		return "", fmt.Errorf("publication %d has invalid effective date: %w", selected.ID, err)
	}
	if selected.ID <= 0 || selected.SchoolID <= 0 || selected.AcademicYearID <= 0 || !selectedDate.Before(yearEnd) {
		return "", fmt.Errorf("invalid selected publication interval")
	}
	foundSelected := false
	var successor *TimetablePublication
	for i := range publications {
		candidate := publications[i]
		if candidate.ID == selected.ID {
			if candidate.SchoolID != selected.SchoolID ||
				candidate.AcademicYearID != selected.AcademicYearID ||
				candidate.TimetableVersionID != selected.TimetableVersionID ||
				candidate.EffectiveFrom != selected.EffectiveFrom ||
				candidate.EndDate != selected.EndDate {
				return "", fmt.Errorf("selected publication %d does not match the ledger snapshot", selected.ID)
			}
			foundSelected = true
		}
		predecessor := publicationGlobalPredecessor(candidate)
		if predecessor == nil || *predecessor != selected.ID {
			continue
		}
		if candidate.SchoolID != selected.SchoolID || candidate.ScopeType != "school_default" ||
			candidate.SectionID != nil || candidate.DayScopeType != "all_week" || candidate.WeekdayMask != 127 {
			return "", fmt.Errorf("publication %d has a successor outside the school-wide lineage", selected.ID)
		}
		if successor != nil {
			return "", fmt.Errorf("publication %d has multiple global successors", selected.ID)
		}
		successor = &candidate
	}
	if !foundSelected {
		return "", fmt.Errorf("selected publication %d is absent from the ledger", selected.ID)
	}
	if selected.EndDate == "" {
		return "", fmt.Errorf("publication %d has no configured End Date", selected.ID)
	}
	endDate, endErr := parseTimetablePublicationDate(selected.EndDate)
	if endErr != nil || endDate.Before(selectedDate) {
		return "", fmt.Errorf("publication %d has an invalid configured end date", selected.ID)
	}
	until := academicYearEndExclusive
	configuredUntil := endDate.AddDate(0, 0, 1).Format("2006-01-02")
	if configuredUntil < until {
		until = configuredUntil
	}
	if successor != nil && successor.EffectiveFrom < until {
		if _, parseErr := parseTimetablePublicationDate(successor.EffectiveFrom); parseErr != nil {
			return "", fmt.Errorf("successor publication %d has invalid effective date", successor.ID)
		}
		until = successor.EffectiveFrom
	}
	return until, nil
}

// TimetablePublicationCandidate contains the locked draft snapshot and the
// readiness result used to prepare an append. Actor authorization and the
// transactional recheck remain repository/service responsibilities.
type TimetablePublicationCandidate struct {
	VersionID       int64
	SchoolID        int64
	AcademicYearID  int64
	ScopeType       string
	SectionID       *int64
	DayScopeType    string
	WeekdayMask     int
	Priority        int
	VersionStatus   string
	LegacyCompatibility bool
	IsReady         bool
	EffectiveFrom   string
	EndDate         string
	Reason          string
}

// TimetablePublicationOverlapError identifies the immutable publication
// window that blocks a candidate's effective date. Name is enriched from the
// publication content snapshot by the impact loader.
type TimetablePublicationOverlapError struct {
	PublicationID int64 `json:"publication_id"`
	TimetableVersionID int64 `json:"timetable_version_id"`
	TimetableName string `json:"timetable_name"`
	EffectiveFrom string `json:"effective_from"`
	ConflictingStartDate string `json:"conflicting_start_date"`
	ConflictingEndDate string `json:"conflicting_end_date"`
}

func (e *TimetablePublicationOverlapError) Error() string {
	if e == nil { return "timetable publication overlaps an active publication" }
	name := e.TimetableName
	if name == "" { name = fmt.Sprintf("timetable #%d", e.TimetableVersionID) }
	return fmt.Sprintf("Cannot publish from %s: %q is already published from %s through %s (inclusive).",
		e.EffectiveFrom, name, e.ConflictingStartDate, e.ConflictingEndDate)
}

func (e *TimetablePublicationOverlapError) Unwrap() error { return ErrTimetablePublicationConflict }

// TimetablePublicationAppendPlan is a validated, non-persisted append plan.
// The caller must still revalidate it under the timezone-row-lock -> school
// mutex transaction and must never trust a preview plan as a publish token.
type TimetablePublicationAppendPlan struct {
	Publication             TimetablePublication
	EffectiveUntilExclusive string
	Reason                  string
}

// PrepareTimetablePublicationAppend validates the immutable draft snapshot
// against the current chain tip. A successful append is always the new tip,
// so its initial exclusive end is the academic-year boundary.
func PrepareTimetablePublicationAppend(
	publications []TimetablePublication,
	lifecycleEvents []TimetablePublicationLifecycleEvent,
	candidate TimetablePublicationCandidate,
	academicYearStart, academicYearEndExclusive string,
) (*TimetablePublicationAppendPlan, error) {
	if candidate.VersionID <= 0 || candidate.SchoolID <= 0 || candidate.AcademicYearID <= 0 {
		return nil, fmt.Errorf("invalid timetable publication candidate identity")
	}
	if candidate.Priority < -1000 || candidate.Priority > 1000 {
		return nil, fmt.Errorf("publication priority is outside the supported range")
	}
	if candidate.VersionStatus != "draft" {
		if candidate.VersionStatus == "published" { return nil, ErrTimetablePublicationVersionAlreadyPublished }
		return nil, fmt.Errorf("only a draft timetable version can be published")
	}
	if candidate.LegacyCompatibility {
		return nil, fmt.Errorf("legacy compatibility timetable versions require explicit conversion before publication")
	}
	if !candidate.IsReady { return nil, fmt.Errorf("timetable version configuration is not ready") }
	reason, reasonErr := normalizeTimetablePublicationReason(candidate.Reason)
	if reasonErr != nil {
		return nil, fmt.Errorf("publication reason must contain 1 to 500 UTF-8 bytes after ASCII-space trimming")
	}
	if candidate.ScopeType != "school_default" || candidate.SectionID != nil {
		return nil, fmt.Errorf("only a School Default timetable covering all sections can be published")
	}
	if candidate.DayScopeType != "all_week" || candidate.WeekdayMask != 127 {
		return nil, fmt.Errorf("only an All Week timetable can be published")
	}

	yearStart, err := parseTimetablePublicationDate(academicYearStart)
	if err != nil { return nil, fmt.Errorf("invalid academic-year start") }
	yearEnd, err := parseTimetablePublicationDate(academicYearEndExclusive)
	if err != nil { return nil, fmt.Errorf("invalid academic-year end") }
	effectiveFrom, err := parseTimetablePublicationDate(candidate.EffectiveFrom)
	if err != nil { return nil, fmt.Errorf("invalid publication effective date") }
	if !yearStart.Before(yearEnd) || effectiveFrom.Before(yearStart) || !effectiveFrom.Before(yearEnd) {
		return nil, fmt.Errorf("publication effective date is outside academic year")
	}

	withdrawnDates := make(map[int64]time.Time)
	publishedEventIDs := make(map[int64]int64)
	withdrawalEventIDs := make(map[int64]int64)
	successorEventIDs := make(map[int64]struct{})
	eventCount := 0
	schoolPublicationCount := 0
	for _, publication := range publications {
		if publication.SchoolID == candidate.SchoolID { schoolPublicationCount++ }
	}
	for _, event := range lifecycleEvents {
		if event.SchoolID != candidate.SchoolID { continue }
		eventCount++
		if event.ID <= 0 || event.PublicationID <= 0 {
			return nil, fmt.Errorf("publication lifecycle event contains an invalid identity")
		}
		if event.PredecessorEventID != nil { successorEventIDs[*event.PredecessorEventID] = struct{}{} }
		switch event.EventType {
		case "published":
			if _, exists := publishedEventIDs[event.PublicationID]; exists {
				return nil, fmt.Errorf("publication %d contains duplicate published events", event.PublicationID)
			}
			publishedEventIDs[event.PublicationID] = event.ID
		case "withdrawn":
			withdrawalDate, parseErr := parseTimetablePublicationDate(event.EffectiveSchoolDate)
			if parseErr != nil { return nil, fmt.Errorf("withdrawal event contains an invalid effective date") }
			if _, exists := withdrawnDates[event.PublicationID]; exists {
				return nil, fmt.Errorf("publication %d contains duplicate withdrawal events", event.PublicationID)
			}
			withdrawnDates[event.PublicationID] = withdrawalDate
			withdrawalEventIDs[event.PublicationID] = event.ID
		default:
			return nil, fmt.Errorf("publication lifecycle contains an unknown event type")
		}
	}
	headCount := 0
	for _, event := range lifecycleEvents {
		if event.SchoolID != candidate.SchoolID { continue }
		if _, hasSuccessor := successorEventIDs[event.ID]; hasSuccessor { continue }
		headCount++
	}
	if (eventCount == 0 && schoolPublicationCount > 0) ||
		(eventCount > 0 && (headCount != 1 || schoolPublicationCount == 0)) {
		return nil, fmt.Errorf("publication lifecycle chain has no unique head")
	}

	chain := make([]TimetablePublication, 0, len(publications))
	var localPredecessorID *int64
	var localTipDate string
	candidatePreviousPublicationID := int64(0)
	for _, publication := range publications {
		if publication.SchoolID != candidate.SchoolID { continue }
		if publication.ID <= 0 || publication.TimetableVersionID <= 0 || publication.AcademicYearID <= 0 {
			return nil, fmt.Errorf("publication ledger contains an invalid identity")
		}
		if publication.ScopeType != "school_default" || publication.SectionID != nil ||
			publication.DayScopeType != "all_week" || publication.WeekdayMask != 127 {
			return nil, fmt.Errorf("publication %d violates school-wide All Week scope", publication.ID)
		}
		chain = append(chain, publication)
		if publication.TimetableVersionID == candidate.VersionID && publication.ID > candidatePreviousPublicationID {
			candidatePreviousPublicationID = publication.ID
		}
		if publication.AcademicYearID == candidate.AcademicYearID {
			id := publication.ID
			if localPredecessorID == nil || publication.EffectiveFrom > localTipDate ||
				(publication.EffectiveFrom == localTipDate && publication.ID > *localPredecessorID) {
				localPredecessorID = &id
				localTipDate = publication.EffectiveFrom
			}
		}
	}
	sort.Slice(chain, func(i, j int) bool {
		if chain[i].EffectiveFrom != chain[j].EffectiveFrom { return chain[i].EffectiveFrom < chain[j].EffectiveFrom }
		return chain[i].ID < chain[j].ID
	})

	var globalPredecessorID *int64
	var previousDate time.Time
	for i, publication := range chain {
		publicationDate, parseErr := parseTimetablePublicationDate(publication.EffectiveFrom)
		if parseErr != nil { return nil, fmt.Errorf("school-wide publication chain contains an invalid row") }
		predecessor := publicationGlobalPredecessor(publication)
		if i == 0 {
			if predecessor != nil { return nil, fmt.Errorf("school-wide publication root %d has a predecessor", publication.ID) }
		} else {
			previous := chain[i-1]
			if publicationDate.Before(previousDate) || predecessor == nil || *predecessor != previous.ID {
				return nil, fmt.Errorf("school-wide publication chain is not a single increasing lineage")
			}
			if publicationDate.Equal(previousDate) {
				withdrawalDate, withdrawn := withdrawnDates[previous.ID]
				if !withdrawn || withdrawalDate.After(publicationDate) {
					return nil, fmt.Errorf("same-day publication episodes require the predecessor to be withdrawn on or before the new effective date")
				}
			}
		}
		previousDate = publicationDate
		id := publication.ID
		globalPredecessorID = &id
	}

	if candidatePreviousPublicationID > 0 {
		if _, withdrawn := withdrawalEventIDs[candidatePreviousPublicationID]; !withdrawn {
			return nil, ErrTimetablePublicationConflict
		}
	}
	if globalPredecessorID != nil {
		if effectiveFrom.Before(previousDate) { return nil, ErrTimetablePublicationConflict }
		if effectiveFrom.Equal(previousDate) {
			withdrawalDate, withdrawn := withdrawnDates[*globalPredecessorID]
			if !withdrawn || withdrawalDate.After(effectiveFrom) { return nil, ErrTimetablePublicationConflict }
		}
	}
	for _, publication := range chain {
		endDate, parseErr := parseTimetablePublicationDate(publication.EndDate)
		if parseErr != nil { return nil, fmt.Errorf("publication %d has no valid immutable configured End Date", publication.ID) }
		if endDate.Before(effectiveFrom) { continue }
		if withdrawalDate, withdrawn := withdrawnDates[publication.ID]; withdrawn && !withdrawalDate.After(effectiveFrom) {
			continue
		}
		return nil, &TimetablePublicationOverlapError{
			PublicationID: publication.ID,
			TimetableVersionID: publication.TimetableVersionID,
			EffectiveFrom: candidate.EffectiveFrom,
			ConflictingStartDate: publication.EffectiveFrom,
			ConflictingEndDate: publication.EndDate,
		}
	}

	var sectionSnapshot *int64
	if candidate.SectionID != nil { sectionID := *candidate.SectionID; sectionSnapshot = &sectionID }
	configuredEnd, endErr := parseTimetablePublicationDate(candidate.EndDate)
	if endErr != nil || configuredEnd.Before(effectiveFrom) || !configuredEnd.Before(yearEnd) {
		return nil, fmt.Errorf("publication requires a configured End Date on or after its Start Date within the academic year")
	}
	publication := TimetablePublication{
		SchoolID: candidate.SchoolID, AcademicYearID: candidate.AcademicYearID,
		ScopeType: candidate.ScopeType, SectionID: sectionSnapshot,
		DayScopeType: candidate.DayScopeType, WeekdayMask: candidate.WeekdayMask,
		Priority: candidate.Priority, TimetableVersionID: candidate.VersionID,
		EffectiveFrom: candidate.EffectiveFrom, EndDate: candidate.EndDate,
		SupersedesPublicationID: localPredecessorID, GlobalPredecessorPublicationID: globalPredecessorID,
	}
	configuredUntil := configuredEnd.AddDate(0, 0, 1).Format("2006-01-02")
	if configuredUntil > academicYearEndExclusive { configuredUntil = academicYearEndExclusive }
	return &TimetablePublicationAppendPlan{
		Publication: publication, EffectiveUntilExclusive: configuredUntil, Reason: reason,
	}, nil
}

// TimetablePublicationAffectedDates expands a candidate's half-open effective
// interval into school-local dates selected by its immutable weekday mask.
func TimetablePublicationAffectedDates(
	effectiveFrom, effectiveUntilExclusive, dayScopeType string,
	weekdayMask int,
) ([]string, error) {
	start, err := parseTimetablePublicationDate(effectiveFrom)
	if err != nil {
		return nil, fmt.Errorf("invalid publication effective start: %w", err)
	}
	end, err := parseTimetablePublicationDate(effectiveUntilExclusive)
	if err != nil {
		return nil, fmt.Errorf("invalid publication effective end: %w", err)
	}
	if !start.Before(end) {
		return nil, fmt.Errorf("publication effective interval must be non-empty")
	}
	switch dayScopeType {
	case "all_week":
		if weekdayMask != 127 {
			return nil, fmt.Errorf("invalid all-week weekday mask")
		}
	case "selected_weekdays":
		if weekdayMask < 1 || weekdayMask > 126 {
			return nil, fmt.Errorf("invalid selected-weekday mask")
		}
	default:
		return nil, fmt.Errorf("invalid publication day scope %q", dayScopeType)
	}

	dates := make([]string, 0)
	for current := start; current.Before(end); current = current.AddDate(0, 0, 1) {
		isoWeekday := int(current.Weekday())
		if isoWeekday == 0 {
			isoWeekday = 7
		}
		if weekdayMask&(1<<(isoWeekday-1)) != 0 {
			dates = append(dates, current.Format("2006-01-02"))
		}
	}
	return dates, nil
}
