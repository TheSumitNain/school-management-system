package middleware

import (
	"errors"
	"net/http/httptest"
	"testing"

	"school-management-system/internal/schooltime"

	"github.com/gin-gonic/gin"
)

func TestSchoolCalendarFromContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name       string
		configured any
		timezone   any
		wantErr    error
		wantZone   string
	}{
		{name: "configured", configured: true, timezone: "Asia/Dubai", wantZone: "Asia/Dubai"},
		{name: "unresolved", configured: false, timezone: "", wantErr: schooltime.ErrTimezoneNotConfigured},
		{name: "missing configured flag", timezone: "Asia/Kolkata", wantErr: schooltime.ErrTimezoneNotConfigured},
		{name: "wrong configured flag type", configured: "true", timezone: "Asia/Kolkata", wantErr: schooltime.ErrTimezoneNotConfigured},
		{name: "missing timezone", configured: true, wantErr: schooltime.ErrTimezoneNotConfigured},
		{name: "invalid timezone", configured: true, timezone: " Asia/Kolkata", wantErr: schooltime.ErrInvalidTimeZone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			if tt.configured != nil {
				c.Set(ContextSchoolTimezoneConfiguredKey, tt.configured)
			}
			if tt.timezone != nil {
				c.Set(ContextSchoolTimezoneKey, tt.timezone)
			}
			calendar, err := SchoolCalendarFromContext(c)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got, err := calendar.Timezone(); err != nil || got != tt.wantZone {
				t.Fatalf("Timezone() = %q, %v; want %q", got, err, tt.wantZone)
			}
		})
	}
}

func TestSchoolCalendarFromNilContextFailsClosed(t *testing.T) {
	if _, err := SchoolCalendarFromContext(nil); !errors.Is(err, schooltime.ErrTimezoneNotConfigured) {
		t.Fatalf("error = %v, want ErrTimezoneNotConfigured", err)
	}
}
