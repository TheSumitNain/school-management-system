package handlers

import (
	"net/http/httptest"
	"testing"

	"school-management-system/internal/middleware"
	"school-management-system/internal/schooltime"

	"github.com/gin-gonic/gin"
)

func TestTimetableOperationContextCarriesAuthenticatedSchoolCalendar(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/school/timetable/entries", nil)
	c.Set(middleware.ContextSchoolTimezoneConfiguredKey, true)
	c.Set(middleware.ContextSchoolTimezoneKey, "Asia/Dubai")

	calendar, err := schooltime.CalendarFromContext(timetableOperationContext(c))
	if err != nil {
		t.Fatalf("read school calendar from timetable operation context: %v", err)
	}
	zone, err := calendar.Timezone()
	if err != nil {
		t.Fatalf("read school timezone: %v", err)
	}
	if zone != "Asia/Dubai" {
		t.Fatalf("school timezone = %q, want Asia/Dubai", zone)
	}
}

func TestTimetableOperationContextDoesNotInventTimezone(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/school/timetable/entries", nil)
	c.Set(middleware.ContextSchoolTimezoneConfiguredKey, false)
	c.Set(middleware.ContextSchoolTimezoneKey, "")

	if _, err := schooltime.CalendarFromContext(timetableOperationContext(c)); err == nil {
		t.Fatal("expected unresolved school timezone to remain unresolved")
	}
}
