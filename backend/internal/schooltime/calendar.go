package schooltime

import (
	"errors"
	"time"
)

var ErrTimezoneNotConfigured = errors.New("school timezone is not configured")

// Calendar is an immutable school-local calendar. It can only be created from
// an explicitly supplied, validated IANA timezone identifier.
type Calendar struct {
	identifier string
	location   *time.Location
}

// NewCalendar constructs a calendar for an exact IANA timezone identifier.
// It does not infer a timezone, consult the process timezone, or canonicalize
// aliases.
func NewCalendar(identifier string) (Calendar, error) {
	if err := ValidateIdentifier(identifier); err != nil {
		return Calendar{}, err
	}
	location, err := time.LoadLocation(identifier)
	if err != nil {
		return Calendar{}, ErrInvalidTimeZone
	}
	return Calendar{identifier: identifier, location: location}, nil
}

// CalendarForTimezone rejects an unresolved school timezone. Callers must not
// substitute the legacy global timezone or a client/browser timezone.
func CalendarForTimezone(identifier *string) (Calendar, error) {
	if identifier == nil || *identifier == "" {
		return Calendar{}, ErrTimezoneNotConfigured
	}
	return NewCalendar(*identifier)
}

// Timezone returns the exact configured IANA identifier.
func (c Calendar) Timezone() (string, error) {
	if c.location == nil || c.identifier == "" {
		return "", ErrTimezoneNotConfigured
	}
	return c.identifier, nil
}

// DateAt returns the YYYY-MM-DD calendar date at an instant in this school.
func (c Calendar) DateAt(instant time.Time) (string, error) {
	if c.location == nil {
		return "", ErrTimezoneNotConfigured
	}
	return instant.In(c.location).Format("2006-01-02"), nil
}

// TodayDateAt derives the school's current calendar date from an explicitly
// supplied instant. The caller chooses the instant once per operation.
func (c Calendar) TodayDateAt(instant time.Time) (string, error) {
	return c.DateAt(instant)
}

// StartOfDayAt returns midnight at the start of the school-local date
// containing instant. It is useful for calendar calculations, not for
// changing persisted DATE values into timestamps.
func (c Calendar) StartOfDayAt(instant time.Time) (time.Time, error) {
	if c.location == nil {
		return time.Time{}, ErrTimezoneNotConfigured
	}
	local := instant.In(c.location)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, c.location), nil
}
