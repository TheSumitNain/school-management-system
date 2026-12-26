package repository

import (
	"fmt"
	"sort"
)

// TimetablePublicationLifecycleEvent is one immutable node in the V169
// school-wide event stream. Event order is defined only by predecessor IDs;
// generated IDs are not treated as timestamps.
type TimetablePublicationLifecycleEvent struct {
	ID                  int64
	SchoolID            int64
	EventType           string
	PublicationID       int64
	PredecessorEventID  *int64
	EffectiveSchoolDate string
}

// validateTimetablePublicationLifecycleStream proves a single, complete
// predecessor chain and builds episode publication/withdrawal indexes.
func validateTimetablePublicationLifecycleStream(
	publications []TimetablePublication,
	events []TimetablePublicationLifecycleEvent,
	schoolID int64,
) ([]TimetablePublicationLifecycleEvent, map[int64]TimetablePublication, map[int64]string, error) {
	if schoolID <= 0 {
		return nil, nil, nil, fmt.Errorf("invalid lifecycle school")
	}
	known := make(map[int64]TimetablePublication, len(publications))
	for _, publication := range publications {
		if publication.SchoolID != schoolID || publication.ID <= 0 || publication.TimetableVersionID <= 0 {
			continue
		}
		if _, duplicate := known[publication.ID]; duplicate {
			return nil, nil, nil, fmt.Errorf("duplicate publication episode %d", publication.ID)
		}
		known[publication.ID] = publication
	}
	if len(events) == 0 {
		return nil, known, map[int64]string{}, nil
	}

	byID := make(map[int64]TimetablePublicationLifecycleEvent, len(events))
	successor := make(map[int64]int64, len(events))
	published := make(map[int64]struct{})
	withdrawn := make(map[int64]string)
	var rootID int64
	for _, event := range events {
		if event.ID <= 0 || event.SchoolID != schoolID || event.PublicationID <= 0 {
			return nil, nil, nil, fmt.Errorf("lifecycle event has invalid identity or school")
		}
		if _, duplicate := byID[event.ID]; duplicate {
			return nil, nil, nil, fmt.Errorf("duplicate lifecycle event %d", event.ID)
		}
		if _, exists := known[event.PublicationID]; !exists {
			return nil, nil, nil, fmt.Errorf("lifecycle event %d references unknown publication %d", event.ID, event.PublicationID)
		}
		if _, err := parseTimetablePublicationDate(event.EffectiveSchoolDate); err != nil {
			return nil, nil, nil, fmt.Errorf("lifecycle event %d has invalid effective school date", event.ID)
		}
		switch event.EventType {
		case "published":
			if _, duplicate := published[event.PublicationID]; duplicate {
				return nil, nil, nil, fmt.Errorf("publication %d has multiple published events", event.PublicationID)
			}
			published[event.PublicationID] = struct{}{}
		case "withdrawn":
			if _, duplicate := withdrawn[event.PublicationID]; duplicate {
				return nil, nil, nil, fmt.Errorf("publication %d has multiple withdrawal events", event.PublicationID)
			}
			withdrawn[event.PublicationID] = event.EffectiveSchoolDate
		default:
			return nil, nil, nil, fmt.Errorf("lifecycle event %d has unknown type %q", event.ID, event.EventType)
		}
		byID[event.ID] = event
		if event.PredecessorEventID == nil {
			if rootID != 0 {
				return nil, nil, nil, fmt.Errorf("lifecycle stream has multiple roots")
			}
			rootID = event.ID
		} else {
			predecessor := *event.PredecessorEventID
			if predecessor <= 0 || predecessor == event.ID {
				return nil, nil, nil, fmt.Errorf("lifecycle event %d has invalid predecessor", event.ID)
			}
			if _, duplicate := successor[predecessor]; duplicate {
				return nil, nil, nil, fmt.Errorf("lifecycle stream forks after event %d", predecessor)
			}
			successor[predecessor] = event.ID
		}
	}
	if rootID == 0 {
		return nil, nil, nil, fmt.Errorf("lifecycle stream has no root")
	}

	ordered := make([]TimetablePublicationLifecycleEvent, 0, len(events))
	visited := make(map[int64]struct{}, len(events))
	for id := rootID; id != 0; id = successor[id] {
		event, exists := byID[id]
		if !exists {
			return nil, nil, nil, fmt.Errorf("lifecycle predecessor references missing event %d", id)
		}
		if _, duplicate := visited[id]; duplicate {
			return nil, nil, nil, fmt.Errorf("lifecycle stream contains a cycle")
		}
		visited[id] = struct{}{}
		ordered = append(ordered, event)
	}
	if len(visited) != len(events) {
		return nil, nil, nil, fmt.Errorf("lifecycle stream is disconnected")
	}
	for publicationID, withdrawalDate := range withdrawn {
		if _, exists := published[publicationID]; !exists {
			return nil, nil, nil, fmt.Errorf("withdrawal references publication %d without a publish event", publicationID)
		}
		publication := known[publicationID]
		publishedDate, publishedErr := parseTimetablePublicationDate(publication.EffectiveFrom)
		withdrawnDate, withdrawnErr := parseTimetablePublicationDate(withdrawalDate)
		if publishedErr != nil || withdrawnErr != nil || withdrawnDate.Before(publishedDate) {
			return nil, nil, nil, fmt.Errorf("withdrawal for publication %d predates its publication episode", publicationID)
		}
	}
	return ordered, known, withdrawn, nil
}

// ResolveTimetablePublicationForDateFromLifecycle resolves the V169 episode
// stream without relying on mutable version status or the legacy V152 chain.
// A withdrawal is inclusive and never falls back to an earlier publication.
func ResolveTimetablePublicationForDateFromLifecycle(
	publications []TimetablePublication,
	events []TimetablePublicationLifecycleEvent,
	schoolID, academicYearID, sectionID int64,
	date, academicYearStart, academicYearEndExclusive string,
) (*TimetablePublication, error) {
	if schoolID <= 0 || academicYearID <= 0 || sectionID <= 0 {
		return nil, fmt.Errorf("invalid timetable resolver scope")
	}
	target, err := parseTimetablePublicationDate(date)
	if err != nil {
		return nil, fmt.Errorf("invalid resolver date: %w", err)
	}
	start, err := parseTimetablePublicationDate(academicYearStart)
	if err != nil {
		return nil, fmt.Errorf("invalid academic-year start: %w", err)
	}
	end, err := parseTimetablePublicationDate(academicYearEndExclusive)
	if err != nil || !start.Before(end) || target.Before(start) || !target.Before(end) {
		return nil, fmt.Errorf("date %s is outside academic year [%s,%s)", date, academicYearStart, academicYearEndExclusive)
	}
	ordered, known, withdrawn, err := validateTimetablePublicationLifecycleStream(publications, events, schoolID)
	if err != nil {
		return nil, err
	}
	type episode struct {
		publication TimetablePublication
		start       string
		eventOrder  int
	}
	episodes := make([]episode, 0)
	withdrawalOrder := make(map[int64]int, len(withdrawn))
	for eventOrder, event := range ordered {
		if event.EventType == "withdrawn" {
			withdrawalOrder[event.PublicationID] = eventOrder
			continue
		}
		if event.EventType != "published" {
			continue
		}
		publication := known[event.PublicationID]
		if publication.ScopeType != "school_default" || publication.SectionID != nil ||
			publication.DayScopeType != "all_week" || publication.WeekdayMask != 127 {
			return nil, fmt.Errorf("publication %d violates school-wide All Week scope", publication.ID)
		}
		if _, parseErr := parseTimetablePublicationDate(publication.EffectiveFrom); parseErr != nil {
			return nil, fmt.Errorf("publication %d has invalid configured Start Date", publication.ID)
		}
		if publication.EndDate == "" {
			return nil, fmt.Errorf("publication %d has no configured End Date", publication.ID)
		}
		endDate, parseErr := parseTimetablePublicationDate(publication.EndDate)
		startDate, _ := parseTimetablePublicationDate(publication.EffectiveFrom)
		if parseErr != nil || endDate.Before(startDate) {
			return nil, fmt.Errorf("publication %d has invalid configured End Date", publication.ID)
		}
		if event.EffectiveSchoolDate != publication.EffectiveFrom {
			return nil, fmt.Errorf("publication %d lifecycle date differs from immutable publication date", publication.ID)
		}
		episodes = append(episodes, episode{publication: publication, start: event.EffectiveSchoolDate, eventOrder: eventOrder})
	}
	sort.Slice(episodes, func(i, j int) bool {
		if episodes[i].start != episodes[j].start {
			return episodes[i].start < episodes[j].start
		}
		// Lifecycle order is the predecessor chain, not generated row IDs.
		return episodes[i].eventOrder < episodes[j].eventOrder
	})
	var selected *episode
	for i := range episodes {
		current := episodes[i]
		if current.start > date {
			break
		}
		if selected != nil && selected.start == current.start {
			withdrawalDate, wasWithdrawn := withdrawn[selected.publication.ID]
			withdrawalPosition, withdrawalExists := withdrawalOrder[selected.publication.ID]
			if !wasWithdrawn || withdrawalDate > current.start ||
				!withdrawalExists || withdrawalPosition >= current.eventOrder {
				return nil, fmt.Errorf("same-day publication %d does not follow a valid prior withdrawal of publication %d",
					current.publication.ID, selected.publication.ID)
			}
		}
		selected = &current
	}
	if selected == nil || selected.publication.AcademicYearID != academicYearID {
		return nil, nil
	}
	selectedEnd, _ := parseTimetablePublicationDate(selected.publication.EndDate)
	if target.After(selectedEnd) {
		return nil, nil
	}
	if withdrawalDate, exists := withdrawn[selected.publication.ID]; exists && date >= withdrawalDate {
		return nil, nil
	}
	result := selected.publication
	return &result, nil
}

// ResolveLatestTimetablePublicationFromLifecycle returns the latest published
// episode in event order, unless that episode has been withdrawn. It never
// falls back to an earlier episode.
func ResolveLatestTimetablePublicationFromLifecycle(
	publications []TimetablePublication,
	events []TimetablePublicationLifecycleEvent,
	schoolID, academicYearID int64,
) (*TimetablePublication, error) {
	ordered, known, withdrawn, err := validateTimetablePublicationLifecycleStream(publications, events, schoolID)
	if err != nil {
		return nil, err
	}
	var latest *TimetablePublication
	for _, event := range ordered {
		if event.EventType != "published" {
			continue
		}
		publication := known[event.PublicationID]
		copy := publication
		latest = &copy
	}
	if latest == nil || latest.AcademicYearID != academicYearID {
		return nil, nil
	}
	if _, closed := withdrawn[latest.ID]; closed {
		return nil, nil
	}
	return latest, nil
}

// timetableLifecycleHasPublishedEpisodeOnOrBefore distinguishes the legacy
// pre-first-publication baseline from a real lifecycle gap after publication,
// withdrawal, or configured expiry.
func timetableLifecycleHasPublishedEpisodeOnOrBefore(
	events []TimetablePublicationLifecycleEvent,
	schoolID int64,
	date string,
) (bool, error) {
	if _, err := parseTimetablePublicationDate(date); err != nil {
		return false, fmt.Errorf("invalid lifecycle lookup date: %w", err)
	}
	for _, event := range events {
		if event.SchoolID != schoolID {
			return false, fmt.Errorf("lifecycle event belongs to another school")
		}
		if event.EventType != "published" {
			continue
		}
		if _, err := parseTimetablePublicationDate(event.EffectiveSchoolDate); err != nil {
			return false, fmt.Errorf("lifecycle event %d has invalid effective date", event.ID)
		}
		if event.EffectiveSchoolDate <= date {
			return true, nil
		}
	}
	return false, nil
}
