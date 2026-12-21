package repository

import (
	"fmt"
	"sort"
	"time"
)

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
	selected, err := ResolveTimetablePublicationForDate(
		publications, schoolID, academicYearID, sectionID,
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

// ResolveTimetablePublicationForDate returns the publication that supplies
// one section's complete timetable on a school-local ISO date. An applicable
// section override always replaces the school default; it is never merged.
// Pass the complete append-only ledger for this school and academic year.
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

	isoWeekday := int(targetDate.Weekday())
	if isoWeekday == 0 {
		isoWeekday = 7
	}

	chains := make(map[timetablePublicationChainKey][]TimetablePublication)
	for _, publication := range publications {
		if publication.SchoolID != schoolID || publication.AcademicYearID != academicYearID {
			continue
		}
		if publication.ID <= 0 || publication.TimetableVersionID <= 0 {
			return nil, fmt.Errorf("publication has invalid identity or timetable version")
		}

		sectionKey := int64(0)
		switch publication.ScopeType {
		case "school_default":
			if publication.SectionID != nil {
				return nil, fmt.Errorf("school-default publication %d has a section", publication.ID)
			}
		case "section_override":
			if publication.SectionID == nil || *publication.SectionID <= 0 {
				return nil, fmt.Errorf("section-override publication %d has no section", publication.ID)
			}
			sectionKey = *publication.SectionID
			if sectionKey != sectionID {
				continue
			}
		default:
			return nil, fmt.Errorf("publication %d has invalid scope type %q", publication.ID, publication.ScopeType)
		}

		switch publication.DayScopeType {
		case "all_week":
			if publication.WeekdayMask != 127 {
				return nil, fmt.Errorf("publication %d has invalid all-week mask", publication.ID)
			}
		case "selected_weekdays":
			if publication.WeekdayMask < 1 || publication.WeekdayMask > 126 {
				return nil, fmt.Errorf("publication %d has invalid selected-weekday mask", publication.ID)
			}
		default:
			return nil, fmt.Errorf("publication %d has invalid day scope %q", publication.ID, publication.DayScopeType)
		}
		effectiveFrom, parseErr := parseTimetablePublicationDate(publication.EffectiveFrom)
		if parseErr != nil {
			return nil, fmt.Errorf("publication %d has invalid effective date %q: %w", publication.ID, publication.EffectiveFrom, parseErr)
		}
		if effectiveFrom.Before(yearStart) || !effectiveFrom.Before(yearEnd) {
			return nil, fmt.Errorf("publication %d effective date is outside academic year", publication.ID)
		}

		key := timetablePublicationChainKey{
			scopeType: publication.ScopeType, sectionID: sectionKey,
			dayScopeType: publication.DayScopeType, weekdayMask: publication.WeekdayMask,
		}
		chains[key] = append(chains[key], publication)
	}

	candidates := make([]TimetablePublication, 0, len(chains))
	for _, chain := range chains {
		sort.Slice(chain, func(i, j int) bool {
			// Canonical YYYY-MM-DD strings sort in chronological order.
			if chain[i].EffectiveFrom != chain[j].EffectiveFrom {
				return chain[i].EffectiveFrom < chain[j].EffectiveFrom
			}
			return chain[i].ID < chain[j].ID
		})

		var latestEligible *TimetablePublication
		for i := range chain {
			current := chain[i]
			currentDate := current.EffectiveFrom
			if i == 0 {
				if current.SupersedesPublicationID != nil {
					return nil, fmt.Errorf("publication chain root %d unexpectedly has a predecessor", current.ID)
				}
			} else {
				previous := chain[i-1]
				previousDate := previous.EffectiveFrom
				if currentDate == previousDate {
					return nil, fmt.Errorf("publication chain has duplicate effective date %s", current.EffectiveFrom)
				}
				if current.SupersedesPublicationID == nil || *current.SupersedesPublicationID != previous.ID {
					return nil, fmt.Errorf("publication %d does not supersede the previous chain tip %d", current.ID, previous.ID)
				}
			}
			if currentDate > date {
				continue
			}
			if current.WeekdayMask&(1<<(isoWeekday-1)) != 0 {
				selected := current
				latestEligible = &selected
			}
		}
		if latestEligible != nil {
			candidates = append(candidates, *latestEligible)
		}
	}

	// Scope precedence is absolute: an override replaces the default before
	// priority/date ordering is considered.
	hasOverride := false
	for _, candidate := range candidates {
		if candidate.ScopeType == "section_override" {
			hasOverride = true
			break
		}
	}
	if hasOverride {
		filtered := candidates[:0]
		for _, candidate := range candidates {
			if candidate.ScopeType == "section_override" {
				filtered = append(filtered, candidate)
			}
		}
		candidates = filtered
	}
	if len(candidates) == 0 {
		return nil, nil
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Priority != candidates[j].Priority {
			return candidates[i].Priority > candidates[j].Priority
		}
		left, right := candidates[i].EffectiveFrom, candidates[j].EffectiveFrom
		if left != right {
			return left > right
		}
		return candidates[i].ID > candidates[j].ID
	})
	selected := candidates[0]
	if selected.EndDate == "" {
		return nil, nil
	}
	if selected.EndDate != "" {
		endDate, endErr := parseTimetablePublicationDate(selected.EndDate)
		if endErr != nil {
			return nil, fmt.Errorf("publication %d has invalid configured End Date: %w", selected.ID, endErr)
		}
		if endDate.Before(targetDate) {
			return nil, nil
		}
	}
	return &selected, nil
}

 
// timetablePublicationExistsForDate reports whether a publication has already
// taken effect for this section/day, even if its configured End Date has passed.
// Callers use this to distinguish "no publication yet" (legacy baseline may
// remain) from "publication expired" (no timetable is active).
func timetablePublicationExistsForDate(
	publications []TimetablePublication,
	schoolID, academicYearID, sectionID int64,
	date string,
) (bool, error) {
	targetDate, err := parseTimetablePublicationDate(date)
	if err != nil { return false, err }
	weekday := int(targetDate.Weekday())
	if weekday == 0 { weekday = 7 }
	for _, publication := range publications {
		if publication.SchoolID != schoolID || publication.AcademicYearID != academicYearID ||
			publication.EffectiveFrom > date {
			continue
		}
		if publication.ScopeType == "section_override" &&
			(publication.SectionID == nil || *publication.SectionID != sectionID) {
			continue
		}
		if publication.ScopeType != "school_default" && publication.ScopeType != "section_override" {
			return false, fmt.Errorf("publication %d has invalid scope type %q", publication.ID, publication.ScopeType)
		}
		if publication.WeekdayMask&(1<<(weekday-1)) != 0 { return true, nil }
	}
	return false, nil
}

// TimetablePublicationEffectiveUntilExclusive derives the end of a
// publication's half-open effective interval from its immediate successor in
// the same scope/day chain. The append-only ledger is never updated.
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

	sectionKey := int64(0)
	if selected.SectionID != nil {
		sectionKey = *selected.SectionID
	}
	foundSelected := false
	var successor *TimetablePublication
	for i := range publications {
		candidate := publications[i]
		if candidate.ID == selected.ID {
			candidateSection := int64(0)
			if candidate.SectionID != nil {
				candidateSection = *candidate.SectionID
			}
			if candidate.SchoolID != selected.SchoolID ||
				candidate.AcademicYearID != selected.AcademicYearID ||
				candidate.ScopeType != selected.ScopeType ||
				candidateSection != sectionKey ||
				candidate.DayScopeType != selected.DayScopeType ||
				candidate.WeekdayMask != selected.WeekdayMask ||
				candidate.Priority != selected.Priority ||
				candidate.TimetableVersionID != selected.TimetableVersionID ||
				candidate.EffectiveFrom != selected.EffectiveFrom ||
				candidate.EndDate != selected.EndDate {
				return "", fmt.Errorf("selected publication %d does not match the ledger snapshot", selected.ID)
			}
			foundSelected = true
		}
		if candidate.SupersedesPublicationID == nil || *candidate.SupersedesPublicationID != selected.ID {
			continue
		}
		candidateSection := int64(0)
		if candidate.SectionID != nil {
			candidateSection = *candidate.SectionID
		}
		if candidate.SchoolID != selected.SchoolID ||
			candidate.AcademicYearID != selected.AcademicYearID ||
			candidate.ScopeType != selected.ScopeType ||
			candidateSection != sectionKey ||
			candidate.DayScopeType != selected.DayScopeType ||
			candidate.WeekdayMask != selected.WeekdayMask {
			return "", fmt.Errorf("publication %d has a successor outside its chain", selected.ID)
		}
		if successor != nil {
			return "", fmt.Errorf("publication %d has multiple successors", selected.ID)
		}
		successor = &candidate
	}
	if !foundSelected {
		return "", fmt.Errorf("selected publication %d is absent from the ledger", selected.ID)
	}
	if selected.EndDate == "" {
		return "", fmt.Errorf("publication %d has no configured End Date", selected.ID)
	}
	until := academicYearEndExclusive
	if selected.EndDate != "" {
		endDate, endErr := parseTimetablePublicationDate(selected.EndDate)
		if endErr != nil || endDate.Before(selectedDate) {
			return "", fmt.Errorf("publication %d has an invalid configured end date", selected.ID)
		}
		configuredUntil := endDate.AddDate(0, 0, 1).Format("2006-01-02")
		if configuredUntil < until {
			until = configuredUntil
		}
	}
	if successor == nil {
		return until, nil
	}
	successorDate, err := parseTimetablePublicationDate(successor.EffectiveFrom)
	if err != nil {
		return "", fmt.Errorf("successor publication %d has invalid effective date: %w", successor.ID, err)
	}
	if !successorDate.After(selectedDate) || !successorDate.Before(yearEnd) {
		return "", fmt.Errorf("successor publication %d has an invalid effective date", successor.ID)
	}
	if successor.EffectiveFrom < until {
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
		if candidate.VersionStatus == "published" {
			return nil, ErrTimetablePublicationConflict
		}
		return nil, fmt.Errorf("only a draft timetable version can be published")
	}
	if candidate.LegacyCompatibility {
		return nil, fmt.Errorf("legacy compatibility timetable versions require explicit conversion before publication")
	}
	if !candidate.IsReady {
		return nil, fmt.Errorf("timetable version configuration is not ready")
	}
	reason, reasonErr := normalizeTimetablePublicationReason(candidate.Reason)
	if reasonErr != nil {
		return nil, fmt.Errorf("publication reason must contain 1 to 500 UTF-8 bytes after ASCII-space trimming")
	}
	switch candidate.ScopeType {
	case "school_default":
		if candidate.SectionID != nil {
			return nil, fmt.Errorf("school-default candidate cannot name a section")
		}
	case "section_override":
		if candidate.SectionID == nil || *candidate.SectionID <= 0 {
			return nil, fmt.Errorf("section-override candidate requires a section")
		}
	default:
		return nil, fmt.Errorf("invalid timetable publication scope %q", candidate.ScopeType)
	}
	switch candidate.DayScopeType {
	case "all_week":
		if candidate.WeekdayMask != 127 {
			return nil, fmt.Errorf("invalid all-week weekday mask")
		}
	case "selected_weekdays":
		if candidate.WeekdayMask < 1 || candidate.WeekdayMask > 126 {
			return nil, fmt.Errorf("invalid selected-weekday mask")
		}
	default:
		return nil, fmt.Errorf("invalid timetable publication day scope %q", candidate.DayScopeType)
	}

	yearStart, err := parseTimetablePublicationDate(academicYearStart)
	if err != nil {
		return nil, fmt.Errorf("invalid academic-year start")
	}
	yearEnd, err := parseTimetablePublicationDate(academicYearEndExclusive)
	if err != nil {
		return nil, fmt.Errorf("invalid academic-year end")
	}
	effectiveFrom, err := parseTimetablePublicationDate(candidate.EffectiveFrom)
	if err != nil {
		return nil, fmt.Errorf("invalid publication effective date")
	}
	if !yearStart.Before(yearEnd) || effectiveFrom.Before(yearStart) || !effectiveFrom.Before(yearEnd) {
		return nil, fmt.Errorf("publication effective date is outside academic year")
	}

	sectionKey := int64(0)
	if candidate.SectionID != nil {
		sectionKey = *candidate.SectionID
	}
	chain := make([]TimetablePublication, 0)
	for _, publication := range publications {
		if publication.SchoolID != candidate.SchoolID || publication.AcademicYearID != candidate.AcademicYearID {
			continue
		}
		if publication.TimetableVersionID == candidate.VersionID {
			return nil, ErrTimetablePublicationConflict
		}
		publicationSection := int64(0)
		if publication.SectionID != nil {
			publicationSection = *publication.SectionID
		}
		if publication.ScopeType == candidate.ScopeType &&
			publicationSection == sectionKey &&
			publication.DayScopeType == candidate.DayScopeType &&
			publication.WeekdayMask == candidate.WeekdayMask {
			chain = append(chain, publication)
		}
	}

	sort.Slice(chain, func(i, j int) bool {
		// Canonical YYYY-MM-DD strings sort in chronological order.
		if chain[i].EffectiveFrom != chain[j].EffectiveFrom {
			return chain[i].EffectiveFrom < chain[j].EffectiveFrom
		}
		return chain[i].ID < chain[j].ID
	})

	var predecessorID *int64
	var previousDate time.Time
	for i, publication := range chain {
		publicationDate, parseErr := parseTimetablePublicationDate(publication.EffectiveFrom)
		if parseErr != nil || publication.ID <= 0 {
			return nil, fmt.Errorf("publication chain contains an invalid row")
		}
		if publicationDate.Before(yearStart) || !publicationDate.Before(yearEnd) {
			return nil, fmt.Errorf("publication chain contains an out-of-year date")
		}
		if i == 0 {
			if publication.SupersedesPublicationID != nil {
				return nil, fmt.Errorf("publication chain root %d has a predecessor", publication.ID)
			}
		} else {
			previous := chain[i-1]
			if !publicationDate.After(previousDate) ||
				publication.SupersedesPublicationID == nil ||
				*publication.SupersedesPublicationID != previous.ID {
				return nil, fmt.Errorf("publication chain is not a single increasing lineage")
			}
		}
		previousDate = publicationDate
		id := publication.ID
		predecessorID = &id
	}
	if len(chain) > 0 {
		tipDate, _ := parseTimetablePublicationDate(chain[len(chain)-1].EffectiveFrom)
		if !effectiveFrom.After(tipDate) {
			return nil, ErrTimetablePublicationConflict
		}
	}

	var sectionSnapshot *int64
	if candidate.SectionID != nil {
		sectionID := *candidate.SectionID
		sectionSnapshot = &sectionID
	}
	configuredEnd, endErr := parseTimetablePublicationDate(candidate.EndDate)
	if endErr != nil || configuredEnd.Before(effectiveFrom) || !configuredEnd.Before(yearEnd) {
		return nil, fmt.Errorf("publication requires a configured End Date on or after its Start Date within the academic year")
	}
	publication := TimetablePublication{
		SchoolID: candidate.SchoolID, AcademicYearID: candidate.AcademicYearID,
		ScopeType: candidate.ScopeType, SectionID: sectionSnapshot,
		DayScopeType: candidate.DayScopeType, WeekdayMask: candidate.WeekdayMask,
		Priority: candidate.Priority, TimetableVersionID: candidate.VersionID,
		EffectiveFrom: candidate.EffectiveFrom, EndDate: candidate.EndDate, SupersedesPublicationID: predecessorID,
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
