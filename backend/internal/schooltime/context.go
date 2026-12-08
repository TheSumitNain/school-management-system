package schooltime

import (
	"context"
	"errors"
)

var ErrCalendarContextMissing = errors.New("school calendar is missing from operation context")

type calendarContextKey struct{}

// WithCalendar attaches an already authenticated, validated school calendar
// to an operation context. It performs no lookup and accepts no request data.
func WithCalendar(ctx context.Context, calendar Calendar) (context.Context, error) {
	if ctx == nil {
		return nil, ErrCalendarContextMissing
	}
	if _, err := calendar.Timezone(); err != nil {
		return nil, err
	}
	return context.WithValue(ctx, calendarContextKey{}, calendar), nil
}

// CalendarFromContext retrieves the immutable calendar explicitly attached at
// the authenticated handler boundary. It never infers or falls back to a zone.
func CalendarFromContext(ctx context.Context) (Calendar, error) {
	if ctx == nil {
		return Calendar{}, ErrCalendarContextMissing
	}
	calendar, ok := ctx.Value(calendarContextKey{}).(Calendar)
	if !ok {
		return Calendar{}, ErrCalendarContextMissing
	}
	if _, err := calendar.Timezone(); err != nil {
		return Calendar{}, err
	}
	return calendar, nil
}
