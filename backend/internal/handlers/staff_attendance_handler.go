package handlers

import (
    "context"
    "errors"
    "net/http"
    "strconv"
    "strings"
    "time"

    "school-management-system/internal/repository"
    "school-management-system/internal/middleware"
    "school-management-system/internal/schooltime"
    "school-management-system/internal/services"

    "github.com/gin-gonic/gin"
)

type StaffAttendanceManagementService interface {
    ListDaily(context.Context, int64, int64, time.Time) ([]repository.StaffAttendanceRecord, error)
    ListMonthly(context.Context, int64, int64, time.Time) ([]repository.StaffAttendanceMonthlySummary, error)
    ListDailyPage(context.Context, int64, int64, time.Time, int, int) ([]repository.StaffAttendanceRecord, int, error)
    ListDailyFilteredPage(context.Context, int64, int64, time.Time, repository.StaffAttendanceDailyFilter, int, int) ([]repository.StaffAttendanceRecord, int, error)
    ListMonthlyPage(context.Context, int64, int64, time.Time, int, int) ([]repository.StaffAttendanceMonthlySummary, int, error)
    Mark(context.Context, int64, int64, int64, time.Time, string, *string) (*repository.StaffAttendanceRecord, error)
    MarkBulk(context.Context, int64, int64, []int64, time.Time, string, *string) (int, error)
    MarkBulkMixed(context.Context, int64, int64, []repository.StaffAttendanceBulkEntry, time.Time) (int, error)
    Update(context.Context, int64, int64, int64, string, *string) (*repository.StaffAttendanceRecord, error)
}

func parseStaffAttendanceDate(value string) (time.Time, bool) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil || parsed.Year() < 1 || parsed.Format("2006-01-02") != value {
		return time.Time{}, false
	}
	return parsed, true
}

func parseStaffAttendanceMonth(value string) (time.Time, bool) {
	parsed, err := time.Parse("2006-01", value)
	if err != nil || parsed.Year() < 1 || parsed.Format("2006-01") != value {
		return time.Time{}, false
	}
	return parsed, true
}

type staffAttendanceLeaveWriter interface {
    MarkLeave(context.Context, int64, int64, int64, time.Time, string, string, *string, *string) (*repository.StaffAttendanceRecord, error)
    UpdateLeave(context.Context, int64, int64, int64, string, string, *string, *string) (*repository.StaffAttendanceRecord, error)
}


func staffAttendanceCalendarContext(c *gin.Context) (context.Context, schooltime.Calendar, error) {
    calendar, err := middleware.SchoolCalendarFromContext(c)
    if err != nil { return nil, schooltime.Calendar{}, err }
    operationCtx, err := schooltime.WithCalendar(c.Request.Context(), calendar)
    if err != nil { return nil, schooltime.Calendar{}, err }
    return operationCtx, calendar, nil
}

func staffAttendanceDefaultDate(calendar schooltime.Calendar, instant time.Time) (string, error) {
    return calendar.DateAt(instant.UTC())
}

type StaffAttendanceHandler struct { service StaffAttendanceManagementService }

func NewStaffAttendanceHandler(service StaffAttendanceManagementService) *StaffAttendanceHandler {
    return &StaffAttendanceHandler{service: service}
}

func (h *StaffAttendanceHandler) unavailable(c *gin.Context) bool {
    if h == nil || h.service == nil {
        c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Staff attendance service is unavailable"})
        return true
    }
    return false
}

func parseStaffAttendancePagination(c *gin.Context) (int, int, bool) {
    limit, offset := 50, 0
    if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
        n, err := strconv.Atoi(raw); if err != nil || n < 1 || n > 50 { return 0,0,false }; limit=n
    }
    if raw := strings.TrimSpace(c.Query("offset")); raw != "" {
        n, err := strconv.Atoi(raw); if err != nil || n < 0 || n > 1000000 { return 0,0,false }; offset=n
    }
    return limit,offset,true
}

func (h *StaffAttendanceHandler) ListDaily(c *gin.Context) {
    actor, school, ok := staffRecordActor(c)
    if !ok { c.JSON(http.StatusUnauthorized, gin.H{"status":"error","message":"School staff authentication required"}); return }
    if h.unavailable(c) { return }
    operationCtx, calendar, contextErr := staffAttendanceCalendarContext(c)
    if contextErr != nil { writeStaffAttendanceError(c, contextErr); return }
    raw := strings.TrimSpace(c.Query("date"))
    if raw == "" {
        var dateErr error
        raw, dateErr = staffAttendanceDefaultDate(calendar, time.Now().UTC())
        if dateErr != nil { writeStaffAttendanceError(c, dateErr); return }
    }
    day, valid := parseStaffAttendanceDate(raw)
    if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"date must use YYYY-MM-DD"}); return }
    limit, offset, ok := parseStaffAttendancePagination(c)
    if !ok { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"limit must be 1-50 and offset must be between 0 and 1000000"}); return }
    filter := repository.StaffAttendanceDailyFilter{
        Search: strings.TrimSpace(c.Query("search")),
        Status: strings.TrimSpace(c.Query("status")),
    }
    items, total, err := h.service.ListDailyFilteredPage(operationCtx, actor, school, day, filter, limit, offset)
    if err != nil { writeStaffAttendanceError(c, err); return }
    if items == nil { items = []repository.StaffAttendanceRecord{} }
    c.JSON(http.StatusOK, gin.H{"status":"success","date":raw,"data":items,"pagination":gin.H{"limit":limit,"offset":offset,"total":total}})
}

func (h *StaffAttendanceHandler) ListMonthly(c *gin.Context) {
    actor, school, ok := staffRecordActor(c)
    if !ok { c.JSON(http.StatusUnauthorized, gin.H{"status":"error","message":"School staff authentication required"}); return }
    if h.unavailable(c) { return }
    operationCtx, calendar, contextErr := staffAttendanceCalendarContext(c)
    if contextErr != nil { writeStaffAttendanceError(c, contextErr); return }
    raw := strings.TrimSpace(c.Query("month"))
    if raw == "" {
        localDate, dateErr := staffAttendanceDefaultDate(calendar, time.Now().UTC())
        if dateErr != nil { writeStaffAttendanceError(c, dateErr); return }
        raw = localDate[:7]
    }
    month, valid := parseStaffAttendanceMonth(raw)
    if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"month must use YYYY-MM"}); return }
    limit, offset, ok := parseStaffAttendancePagination(c)
    if !ok { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"limit must be 1-50 and offset must be a non-negative integer"}); return }
    items, total, err := h.service.ListMonthlyPage(operationCtx, actor, school, month, limit, offset)
    if err != nil { writeStaffAttendanceError(c, err); return }
    if items == nil { items = []repository.StaffAttendanceMonthlySummary{} }
    c.JSON(http.StatusOK, gin.H{"status":"success","month":raw,"data":items,"pagination":gin.H{"limit":limit,"offset":offset,"total":total}})
}

type staffAttendanceMarkRequest struct {
    StaffPrincipalID int64 `json:"staff_principal_id"`
    AttendanceDate string `json:"attendance_date"`
    Status string `json:"status"`
    LeaveTypeCode string `json:"leave_type_code"`
    LeaveDurationType string `json:"leave_duration_type"`
    HalfDaySession *string `json:"half_day_session"`
    Remarks *string `json:"remarks"`
}

func (h *StaffAttendanceHandler) Mark(c *gin.Context) {
    actor, school, ok := staffRecordActor(c)
    if !ok { c.JSON(http.StatusUnauthorized, gin.H{"status":"error","message":"School staff authentication required"}); return }
    if h.unavailable(c) { return }
    var req staffAttendanceMarkRequest
    if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid staff attendance payload"}); return }
    day, valid := parseStaffAttendanceDate(req.AttendanceDate)
    if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"attendance_date must use YYYY-MM-DD"}); return }
    operationCtx, _, contextErr := staffAttendanceCalendarContext(c)
    if contextErr != nil { writeStaffAttendanceError(c, contextErr); return }
    var item *repository.StaffAttendanceRecord
    var err error
    if req.Status == "leave" {
        writer, ok := h.service.(staffAttendanceLeaveWriter)
        if !ok { c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Staff leave attendance is unavailable"}); return }
        item, err = writer.MarkLeave(operationCtx, actor, school, req.StaffPrincipalID, day, req.LeaveTypeCode, req.LeaveDurationType, req.HalfDaySession, req.Remarks)
    } else {
        if req.LeaveTypeCode != "" || req.LeaveDurationType != "" || req.HalfDaySession != nil { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Leave details are only valid for Leave attendance"}); return }
        item, err = h.service.Mark(operationCtx, actor, school, req.StaffPrincipalID, day, req.Status, req.Remarks)
    }
    if err != nil { writeStaffAttendanceError(c, err); return }
    if item == nil { c.JSON(http.StatusInternalServerError, gin.H{"status":"error","message":"Unable to mark staff attendance"}); return }
    c.JSON(http.StatusCreated, gin.H{"status":"success","data":item})
}

type staffAttendanceBulkMarkRequest struct {
    StaffPrincipalIDs []int64 `json:"staff_principal_ids"`
    AttendanceDate string `json:"attendance_date"`
    Status string `json:"status"`
    Remarks *string `json:"remarks"`
    Entries []repository.StaffAttendanceBulkEntry `json:"entries"`
}

func (h *StaffAttendanceHandler) MarkBulk(c *gin.Context) {
    actor, school, ok := staffRecordActor(c)
    if !ok { c.JSON(http.StatusUnauthorized, gin.H{"status":"error","message":"School staff authentication required"}); return }
    if h.unavailable(c) { return }
    var req staffAttendanceBulkMarkRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid bulk staff attendance payload"})
        return
    }
    day, valid := parseStaffAttendanceDate(req.AttendanceDate)
    if !valid {
        c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"attendance_date must use YYYY-MM-DD"})
        return
    }
    operationCtx, _, contextErr := staffAttendanceCalendarContext(c)
    if contextErr != nil { writeStaffAttendanceError(c, contextErr); return }
    if len(req.Entries)>0 {
        created,err:=h.service.MarkBulkMixed(operationCtx,actor,school,req.Entries,day)
        if err!=nil{writeStaffAttendanceError(c,err);return}
        c.JSON(http.StatusCreated,gin.H{"status":"success","created":created});return
    }
    created, err := h.service.MarkBulk(operationCtx, actor, school, req.StaffPrincipalIDs, day, req.Status, req.Remarks)
    if err != nil { writeStaffAttendanceError(c, err); return }
    c.JSON(http.StatusCreated, gin.H{"status":"success","created":created})
}

type staffAttendanceUpdateRequest struct {
    Status string `json:"status"`
    LeaveTypeCode string `json:"leave_type_code"`
    LeaveDurationType string `json:"leave_duration_type"`
    HalfDaySession *string `json:"half_day_session"`
    Remarks *string `json:"remarks"`
}

func (h *StaffAttendanceHandler) Update(c *gin.Context) {
    actor, school, ok := staffRecordActor(c)
    if !ok { c.JSON(http.StatusUnauthorized, gin.H{"status":"error","message":"School staff authentication required"}); return }
    if h.unavailable(c) { return }
    recordID, err := strconv.ParseInt(c.Param("recordID"), 10, 64)
    if err != nil || recordID <= 0 { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid staff attendance record ID"}); return }
    var req staffAttendanceUpdateRequest
    if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid staff attendance payload"}); return }
    operationCtx, _, contextErr := staffAttendanceCalendarContext(c)
    if contextErr != nil { writeStaffAttendanceError(c, contextErr); return }
    var item *repository.StaffAttendanceRecord
    if req.Status == "leave" {
        writer, ok := h.service.(staffAttendanceLeaveWriter)
        if !ok { c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Staff leave attendance is unavailable"}); return }
        item, err = writer.UpdateLeave(operationCtx, actor, school, recordID, req.LeaveTypeCode, req.LeaveDurationType, req.HalfDaySession, req.Remarks)
    } else {
        if req.LeaveTypeCode != "" || req.LeaveDurationType != "" || req.HalfDaySession != nil { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Leave details are only valid for Leave attendance"}); return }
        item, err = h.service.Update(operationCtx, actor, school, recordID, req.Status, req.Remarks)
    }
    if err != nil { writeStaffAttendanceError(c, err); return }
    if item == nil { c.JSON(http.StatusInternalServerError, gin.H{"status":"error","message":"Unable to update staff attendance"}); return }
    c.JSON(http.StatusOK, gin.H{"status":"success","data":item})
}

func writeStaffAttendanceError(c *gin.Context, err error) {
    switch {
    case errors.Is(err, repository.ErrSchoolTimezoneNotConfigured), errors.Is(err, schooltime.ErrTimezoneNotConfigured):
        c.JSON(http.StatusConflict, gin.H{"status":"error","message":"School timezone must be configured before date-sensitive attendance operations"})
    case errors.Is(err, repository.ErrSchoolTimezoneInvalid), errors.Is(err, schooltime.ErrInvalidTimeZone):
        c.JSON(http.StatusConflict, gin.H{"status":"error","message":"School timezone is invalid. Contact the Platform Admin to correct the school configuration"})
    case errors.Is(err, repository.ErrSchoolTimezoneChanged):
        c.JSON(http.StatusConflict, gin.H{"status":"error","message":"School timezone changed. Refresh the school session and retry the operation"})
    case errors.Is(err, repository.ErrSchoolTimezoneSchoolNotFound):
        c.JSON(http.StatusNotFound, gin.H{"status":"error","message":"School not found"})
    case errors.Is(err, repository.ErrStaffAttendanceAccessDenied):
        c.JSON(http.StatusForbidden, gin.H{"status":"error","message":"You are not authorized to access staff attendance"})
    case errors.Is(err, repository.ErrStaffAttendanceNotFound):
        c.JSON(http.StatusNotFound, gin.H{"status":"error","message":"Staff attendance record or employee not found"})
    case errors.Is(err, repository.ErrStaffAttendanceConflict):
        c.JSON(http.StatusConflict, gin.H{"status":"error","message":"Attendance is already marked for this employee and date"})
    case errors.Is(err, repository.ErrStaffAttendanceLinkedLeaveRange):
        c.JSON(http.StatusConflict, gin.H{"status":"error","message":"This date belongs to a multi-day leave request. Correct or cancel the full request from Leave management."})
    case errors.Is(err, repository.ErrStaffAttendanceApprovedLeaveConflict):
        c.JSON(http.StatusConflict, gin.H{"status":"error","message":"Approved leave covers this date. Attendance cannot be marked or corrected; manage eligible leave cancellation from Leave management first."})
    case errors.Is(err, repository.ErrStaffAttendanceFutureDate):
        c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Attendance date cannot be later than the school's current date"})
    case errors.Is(err, repository.ErrStaffAttendanceBeforeJoiningDate):
        c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Attendance date cannot be before the employee's joining date"})
    case errors.Is(err, repository.ErrStaffAttendanceAfterEmploymentEndDate):
        c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Attendance date cannot be after the employee's relieving or termination date"})
    case errors.Is(err, repository.ErrStaffAttendanceRemarkTooLong):
        c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Attendance remark must be 500 characters or fewer"})
    case errors.Is(err, repository.ErrInvalidStaffAttendance), errors.Is(err, services.ErrInvalidStaffAttendance):
        c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Check the staff attendance fields"})
    default:
        c.JSON(http.StatusInternalServerError, gin.H{"status":"error","message":"Unable to process staff attendance"})
    }
}
