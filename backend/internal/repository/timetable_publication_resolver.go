package repository

import (
	"fmt"
	"sort"
	"time"
)

// TimetablePublication is the immutable scope snapshot needed by the
// date-resolver. It intentionally excludes mutable timetable-entry data.
type TimetablePublication struct {
	ID                    int64
	SchoolID              int64
	AcademicYearID        int64
	ScopeType             string
	SectionID             *int64
	DayScopeType          string
	WeekdayMask           int
	Priority              int
	TimetableVersionID    int64
	EffectiveFrom         string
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
// Publications are expected to come from one school/year's validated ledger.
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

	// Keep the newest eligible publication in each independent weekday chain.
	latestByChain := make(map[timetablePublicationChainKey]TimetablePublication)
	for _, publication := range publications {
		if publication.SchoolID != schoolID || publication.AcademicYearID != academicYearID {
			continue
		}
		if publication.ID <= 0 || publication.TimetableVersionID <= 0 {
			return nil, fmt.Errorf("publication has invalid identity or timetable version")
		}
		if publication.ScopeType == "school_default" {
			if publication.SectionID != nil {
				return nil, fmt.Errorf("school-default publication %d has a section", publication.ID)
			}
		} else if publication.ScopeType == "section_override" {
			if publication.SectionID == nil || *publication.SectionID <= 0 {
				return nil, fmt.Errorf("section-override publication %d has no section", publication.ID)
			}
			if *publication.SectionID != sectionID {
				continue
			}
		} else {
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
		if publication.WeekdayMask&(1<<(isoWeekday-1)) == 0 {
			continue
		}
		effectiveFrom, parseErr := time.Parse("2006-01-02", publication.EffectiveFrom)
		if parseErr != nil {
			return nil, fmt.Errorf("publication %d has invalid effective date %q: %w", publication.ID, publication.EffectiveFrom, parseErr)
		}
		if effectiveFrom.Before(yearStart) || !effectiveFrom.Before(yearEnd) {
			return nil, fmt.Errorf("publication %d effective date is outside academic year", publication.ID)
		}
		if effectiveFrom.After(targetDate) {
			continue
		}

		sectionKey := int64(0)
		if publication.SectionID != nil {
			sectionKey = *publication.SectionID
		}
		key := timetablePublicationChainKey{
			scopeType: publication.ScopeType, sectionID: sectionKey,
			dayScopeType: publication.DayScopeType, weekdayMask: publication.WeekdayMask,
		}
		current, exists := latestByChain[key]
		if !exists {
			latestByChain[key] = publication
			continue
		}
		currentDate, _ := time.Parse("2006-01-02", current.EffectiveFrom)
		if effectiveFrom.Equal(currentDate) {
			return nil, fmt.Errorf("publication chain has duplicate effective date %s", publication.EffectiveFrom)
		}
		if effectiveFrom.After(currentDate) {
			latestByChain[key] = publication
		}
	}

	candidates := make([]TimetablePublication, 0, len(latestByChain))
	for _, publication := range latestByChain {
		candidates = append(candidates, publication)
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
