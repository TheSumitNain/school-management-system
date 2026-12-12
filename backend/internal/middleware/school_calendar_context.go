package middleware

import (
	"errors"

	"school-management-system/internal/schooltime"

	"github.com/gin-gonic/gin"
)

// SchoolCalendarFromContext returns the validated school calendar populated by
// AuthMiddleware. It performs no database query and never trusts a request
// parameter or JWT claim for timezone selection.
func SchoolCalendarFromContext(c *gin.Context) (schooltime.Calendar, error) {
	if c == nil {
		return schooltime.Calendar{}, schooltime.ErrTimezoneNotConfigured
	}
	configured, exists := c.Get(ContextSchoolTimezoneConfiguredKey)
	if !exists {
		return schooltime.Calendar{}, schooltime.ErrTimezoneNotConfigured
	}
	isConfigured, ok := configured.(bool)
	if !ok || !isConfigured {
		return schooltime.Calendar{}, schooltime.ErrTimezoneNotConfigured
	}
	value, exists := c.Get(ContextSchoolTimezoneKey)
	if !exists {
		return schooltime.Calendar{}, schooltime.ErrTimezoneNotConfigured
	}
	identifier, ok := value.(string)
	if !ok || identifier == "" {
		return schooltime.Calendar{}, schooltime.ErrTimezoneNotConfigured
	}
	calendar, err := schooltime.NewCalendar(identifier)
	if err != nil {
		if errors.Is(err, schooltime.ErrInvalidTimeZone) {
			return schooltime.Calendar{}, err
		}
		return schooltime.Calendar{}, schooltime.ErrInvalidTimeZone
	}
	return calendar, nil
}
