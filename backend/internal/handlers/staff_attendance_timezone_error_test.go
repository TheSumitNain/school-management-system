package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"school-management-system/internal/repository"
	"school-management-system/internal/schooltime"

	"github.com/gin-gonic/gin"
)

func TestWriteStaffAttendanceErrorMapsSchoolTimezoneFailures(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name       string
		err        error
		status     int
		message    string
	}{
		{
			name:    "repository timezone unresolved",
			err:     repository.ErrSchoolTimezoneNotConfigured,
			status:  http.StatusConflict,
			message: "School timezone must be configured",
		},
		{
			name:    "authenticated context timezone unresolved",
			err:     schooltime.ErrTimezoneNotConfigured,
			status:  http.StatusConflict,
			message: "School timezone must be configured",
		},
		{
			name:    "stored timezone identifier invalid",
			err:     repository.ErrSchoolTimezoneInvalid,
			status:  http.StatusConflict,
			message: "School timezone is invalid",
		},
		{
			name:    "authenticated timezone became stale",
			err:     repository.ErrSchoolTimezoneChanged,
			status:  http.StatusConflict,
			message: "School timezone changed",
		},
		{
			name:    "school row missing",
			err:     repository.ErrSchoolTimezoneSchoolNotFound,
			status:  http.StatusNotFound,
			message: "School not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			writeStaffAttendanceError(ctx, errors.Join(errors.New("operation failed"), tt.err))
			if recorder.Code != tt.status {
				t.Fatalf("status=%d want=%d body=%s", recorder.Code, tt.status, recorder.Body.String())
			}
			if !strings.Contains(recorder.Body.String(), tt.message) {
				t.Fatalf("body=%s does not contain %q", recorder.Body.String(), tt.message)
			}
		})
	}
}
