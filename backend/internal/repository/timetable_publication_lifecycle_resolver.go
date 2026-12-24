package repository

import "fmt"

// TimetablePublicationWithdrawal is an append-only lifecycle event. The
// publication row remains immutable; EffectiveFrom is the first school-local
// date on which that publication must no longer be operational.
type TimetablePublicationWithdrawal struct {
	ID            int64
	PublicationID int64
	SchoolID      int64
	EffectiveFrom string
}

// validateTimetablePublicationWithdrawals validates event identity and
// ownership before a resolver uses the events to close publication episodes.
func validateTimetablePublicationWithdrawals(
	publications []TimetablePublication,
	withdrawals []TimetablePublicationWithdrawal,
	schoolID int64,
) (map[int64]string, error) {
	known := make(map[int64]TimetablePublication, len(publications))
	for _, publication := range publications {
		if publication.SchoolID != schoolID {
			continue
		}
		if publication.ID <= 0 {
			return nil, fmt.Errorf("publication has invalid identity")
		}
		known[publication.ID] = publication
	}
	closed := make(map[int64]string, len(withdrawals))
	eventIDs := make(map[int64]struct{}, len(withdrawals))
	for _, event := range withdrawals {
		if event.ID <= 0 || event.PublicationID <= 0 || event.SchoolID != schoolID {
			return nil, fmt.Errorf("publication withdrawal has invalid identity or school")
		}
		if _, duplicate := eventIDs[event.ID]; duplicate {
			return nil, fmt.Errorf("duplicate publication withdrawal event %d", event.ID)
		}
		eventIDs[event.ID] = struct{}{}
		publication, exists := known[event.PublicationID]
		if !exists {
			return nil, fmt.Errorf("withdrawal event %d references an unknown publication", event.ID)
		}
		if _, duplicate := closed[event.PublicationID]; duplicate {
			return nil, fmt.Errorf("publication %d has multiple withdrawal events", event.PublicationID)
		}
		withdrawalDate, err := parseTimetablePublicationDate(event.EffectiveFrom)
		if err != nil {
			return nil, fmt.Errorf("withdrawal event %d has invalid effective date", event.ID)
		}
		publicationDate, err := parseTimetablePublicationDate(publication.EffectiveFrom)
		if err != nil || withdrawalDate.Before(publicationDate) {
			return nil, fmt.Errorf("withdrawal event %d predates its publication", event.ID)
		}
		closed[event.PublicationID] = event.EffectiveFrom
	}
	return closed, nil
}

// ResolveTimetablePublicationForDateWithWithdrawals resolves the immutable
// publication chain and then applies append-only withdrawal events. A
// withdrawal closes that publication's operational episode inclusively from
// its EffectiveFrom date; it never restores an older publication.
func ResolveTimetablePublicationForDateWithWithdrawals(
	publications []TimetablePublication,
	withdrawals []TimetablePublicationWithdrawal,
	schoolID, academicYearID, sectionID int64,
	date, academicYearStart, academicYearEndExclusive string,
) (*TimetablePublication, error) {
	closed, err := validateTimetablePublicationWithdrawals(publications, withdrawals, schoolID)
	if err != nil {
		return nil, err
	}
	selected, err := ResolveTimetablePublicationForDate(
		publications, schoolID, academicYearID, sectionID,
		date, academicYearStart, academicYearEndExclusive,
	)
	if err != nil || selected == nil {
		return selected, err
	}
	if withdrawnFrom, ok := closed[selected.ID]; ok && date >= withdrawnFrom {
		return nil, nil
	}
	return selected, nil
}

// ResolveLatestTimetablePublicationWithWithdrawals resolves the current
// publication-chain tip for the recurring Weekly Timetable view. If the tip
// has been withdrawn, it returns nil rather than falling back to an older
// publication. A later republish is represented by a new publication row.
func ResolveLatestTimetablePublicationWithWithdrawals(
	publications []TimetablePublication,
	withdrawals []TimetablePublicationWithdrawal,
	schoolID, academicYearID int64,
) (*TimetablePublication, error) {
	closed, err := validateTimetablePublicationWithdrawals(publications, withdrawals, schoolID)
	if err != nil {
		return nil, err
	}
	latest, err := ResolveLatestTimetablePublication(publications, schoolID, academicYearID)
	if err != nil || latest == nil {
		return latest, err
	}
	if _, withdrawn := closed[latest.ID]; withdrawn {
		return nil, nil
	}
	return latest, nil
}
