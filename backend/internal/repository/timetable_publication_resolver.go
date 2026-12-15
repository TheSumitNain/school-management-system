package repository

import (
	"fmt"
	"sort"
	"time"
)

// TimetablePublication is the immutable scope snapshot needed by the
// date resolver. It intentionally excludes mutable timetable-entry data.
type TimetablePublication struct {
	ID                      int64
	SchoolID                int64
	AcademicYearID          int64
	ScopeType               string
	SectionID               *int64
	DayScopeType            string
	WeekdayMask             int
	Priority                int
	TimetableVersionID      int64
	EffectiveFrom           string
	SupersedesPublicationID *int64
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
	targetDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, fmt.Errorf("invalid timetable resolver date %q: %w", date, err)
	}
	yearStart, err := time.Parse("2006-01-02", academicYearStart)
	if err != nil {
		return nil, fmt.Errorf("invalid academic-year start %q: %w", academicYearStart, err)
	}
	yearEnd, err := time.Parse("2006-01-02", academicYearEndExclusive)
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
		effectiveFrom, parseErr := time.Parse("2006-01-02", publication.EffectiveFrom)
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
			left, _ := time.Parse("2006-01-02", chain[i].EffectiveFrom)
			right, _ := time.Parse("2006-01-02", chain[j].EffectiveFrom)
			if !left.Equal(right) {
				return left.Before(right)
			}
			return chain[i].ID < chain[j].ID
		})

		var latestEligible *TimetablePublication
		for i := range chain {
			current := chain[i]
			currentDate, _ := time.Parse("2006-01-02", current.EffectiveFrom)
			if i == 0 {
				if current.SupersedesPublicationID != nil {
					return nil, fmt.Errorf("publication chain root %d unexpectedly has a predecessor", current.ID)
				}
			} else {
				previous := chain[i-1]
				previousDate, _ := time.Parse("2006-01-02", previous.EffectiveFrom)
				if currentDate.Equal(previousDate) {
					return nil, fmt.Errorf("publication chain has duplicate effective date %s", current.EffectiveFrom)
				}
				if current.SupersedesPublicationID == nil || *current.SupersedesPublicationID != previous.ID {
					return nil, fmt.Errorf("publication %d does not supersede the previous chain tip %d", current.ID, previous.ID)
				}
			}
			if currentDate.After(targetDate) {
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
		left, _ := time.Parse("2006-01-02", candidates[i].EffectiveFrom)
		right, _ := time.Parse("2006-01-02", candidates[j].EffectiveFrom)
		if !left.Equal(right) {
			return left.After(right)
		}
		return candidates[i].ID > candidates[j].ID
	})
	selected := candidates[0]
	return &selected, nil
}

 
// TimetablePublicationEffectiveUntilExclusive derives the end of a
// publication's half-open effective interval from its immediate successor in
// the same scope/day chain. The append-only ledger is never updated.
func TimetablePublicationEffectiveUntilExclusive(
	publications []TimetablePublication,
	selected TimetablePublication,
	academicYearEndExclusive string,
) (string, error) {
	yearEnd, err := time.Parse("2006-01-02", academicYearEndExclusive)
	if err != nil {
		return "", fmt.Errorf("invalid academic-year end %q: %w", academicYearEndExclusive, err)
	}
	selectedDate, err := time.Parse("2006-01-02", selected.EffectiveFrom)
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
				candidate.EffectiveFrom != selected.EffectiveFrom {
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
	if successor == nil {
		return academicYearEndExclusive, nil
	}
	successorDate, err := time.Parse("2006-01-02", successor.EffectiveFrom)
	if err != nil {
		return "", fmt.Errorf("successor publication %d has invalid effective date: %w", successor.ID, err)
	}
	if !successorDate.After(selectedDate) || !successorDate.Before(yearEnd) {
		return "", fmt.Errorf("successor publication %d has an invalid effective date", successor.ID)
	}
	return successor.EffectiveFrom, nil
}
