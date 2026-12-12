package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"school-management-system/internal/middleware"
	"school-management-system/internal/repository"
	"school-management-system/internal/schooltime"
	"school-management-system/internal/services"
	"github.com/gin-gonic/gin"
)

type StaffLeaveManagementService interface {
	ListTypes(context.Context,int64,int64)([]repository.StaffLeaveType,error)
	SaveType(context.Context,int64,int64,int64,repository.StaffLeaveType)(*repository.StaffLeaveType,error)
	ListRequests(context.Context,int64,int64,string,int64,string,string,string)([]repository.StaffLeaveRequest,error)
	CreateRequest(context.Context,int64,int64,repository.StaffLeaveRequest)(*repository.StaffLeaveRequest,error)
	Decide(context.Context,int64,int64,int64,bool,*string)error
	Cancel(context.Context,int64,int64,int64,...string)error
	ListHolidays(context.Context,int64,int64,int64,string,string,bool)([]repository.SchoolHoliday,error)
	SaveHoliday(context.Context,int64,int64,int64,repository.SchoolHoliday)(*repository.SchoolHoliday,error)
}
type staffLeavePageService interface {
	ListRequestsPage(context.Context,int64,int64,string,int64,string,string,string,string,int64,int,int)(repository.StaffLeaveRequestPage,error)
}

func staffLeaveCalendarContext(c *gin.Context) (context.Context, error) {
    calendar, err := middleware.SchoolCalendarFromContext(c)
    if err != nil { return nil, err }
    return schooltime.WithCalendar(c.Request.Context(), calendar)
}

type StaffLeaveHandler struct{ service StaffLeaveManagementService }
func NewStaffLeaveHandler(s StaffLeaveManagementService)*StaffLeaveHandler{return &StaffLeaveHandler{service:s}}
func(h *StaffLeaveHandler) actor(c *gin.Context)(int64,int64,bool){
	actorID,schoolID,ok:=staffRecordActor(c)
	if !ok { c.JSON(http.StatusUnauthorized,gin.H{"status":"error","message":"School staff authentication required"});return 0,0,false }
	if h==nil||h.service==nil { c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Staff leave and holiday service is unavailable"});return 0,0,false }
	return actorID,schoolID,true
}
func(h *StaffLeaveHandler) fail(c *gin.Context,e error){
	switch{
	case errors.Is(e, repository.ErrSchoolTimezoneNotConfigured), errors.Is(e, repository.ErrSchoolTimezoneChanged), errors.Is(e, repository.ErrSchoolTimezoneInvalid), errors.Is(e, schooltime.ErrTimezoneNotConfigured), errors.Is(e, schooltime.ErrInvalidTimeZone):
        c.JSON(http.StatusConflict, gin.H{"status":"error","message":"School timezone is not configured or has changed. Refresh the school context and resolve timezone settings before retrying."})

	case errors.Is(e,repository.ErrStaffLeaveAccessDenied),errors.Is(e,repository.ErrRolePermissionDenied):
		c.JSON(http.StatusForbidden,gin.H{"status":"error","message":"You are not authorized to manage staff leave or holidays"})
	case errors.Is(e,repository.ErrStaffLeaveNotFound):
		c.JSON(http.StatusNotFound,gin.H{"status":"error","message":"Staff leave record, leave type or employee not found"})
	case errors.Is(e,repository.ErrStaffLeaveCancellationNotAllowed):
		c.JSON(http.StatusConflict,gin.H{"status":"error","message":"Past approved leave dates cannot be cancelled. Only today and future dates can be cancelled."})
	case errors.Is(e,repository.ErrStaffLeaveConflict):
		c.JSON(http.StatusConflict,gin.H{"status":"error","message":"An overlapping leave request or substitute assignment conflicts with this date, or a school record with these details already exists"})
	case errors.Is(e,repository.ErrInvalidStaffLeave),errors.Is(e,repository.ErrStaffAttendanceBeforeJoiningDate),errors.Is(e,repository.ErrStaffAttendanceAfterEmploymentEndDate),errors.Is(e,services.ErrInvalidStaffLeave):
		message:="Check the leave or holiday fields"
		if errors.Is(e,repository.ErrStaffAttendanceBeforeJoiningDate){message="Leave dates cannot be before the employee's joining date"}
        if errors.Is(e,repository.ErrStaffAttendanceAfterEmploymentEndDate){message="Leave dates cannot be after the employee's relieving or termination date"}
		c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":message})
	default:c.JSON(http.StatusInternalServerError,gin.H{"status":"error","message":"Unable to process staff leave or holiday"})
	}
}
func(h *StaffLeaveHandler) ListTypes(c *gin.Context){a,s,ok:=h.actor(c);if !ok{return};v,e:=h.service.ListTypes(c,a,s);if e!=nil{h.fail(c,e);return};if v==nil{v=[]repository.StaffLeaveType{}};c.JSON(200,gin.H{"status":"success","data":v})}
func(h *StaffLeaveHandler) SaveType(c *gin.Context) {
    if _, _, ok := h.actor(c); !ok { return }
    c.JSON(http.StatusForbidden, gin.H{"status":"error","message":"Leave types are maintained by the system and cannot be changed by schools"})
}
func parseStaffPage(c *gin.Context)(int,int,bool){
	page,size:=1,50
	if raw:=strings.TrimSpace(c.Query("page"));raw!=""{v,e:=strconv.Atoi(raw);if e!=nil||v<1{c.JSON(400,gin.H{"status":"error","message":"Invalid page"});return 0,0,false};page=v}
	if raw:=strings.TrimSpace(c.Query("page_size"));raw!=""{v,e:=strconv.Atoi(raw);if e!=nil||v<1||v>100{c.JSON(400,gin.H{"status":"error","message":"page_size must be between 1 and 100"});return 0,0,false};size=v}
	if page-1 > int(^uint(0)>>1)/size || (page-1)*size > 1000000 {
		c.JSON(400,gin.H{"status":"error","message":"Page offset must not exceed 1000000"});return 0,0,false
	}
	return page,size,true
}
func(h *StaffLeaveHandler) ListRequests(c *gin.Context){
	a,s,ok:=h.actor(c);if !ok{return}
	staff:=int64(0);if raw:=strings.TrimSpace(c.Query("staff_principal_id"));raw!=""{v,e:=strconv.ParseInt(raw,10,64);if e!=nil||v<=0{c.JSON(400,gin.H{"status":"error","message":"Invalid staff principal ID"});return};staff=v}
	page,size,ok:=parseStaffPage(c);if !ok{return}
	status,onDate,fromDate,toDate:=strings.TrimSpace(c.Query("status")),strings.TrimSpace(c.Query("on_date")),strings.TrimSpace(c.Query("from_date")),strings.TrimSpace(c.Query("to_date"))
	search:=strings.TrimSpace(c.Query("search"))
	if len([]rune(search))>100{c.JSON(400,gin.H{"status":"error","message":"search must be 100 characters or fewer"});return}
	leaveTypeID:=int64(0)
	if raw:=strings.TrimSpace(c.Query("leave_type_id"));raw!=""{v,e:=strconv.ParseInt(raw,10,64);if e!=nil||v<=0{c.JSON(400,gin.H{"status":"error","message":"Invalid leave type ID"});return};leaveTypeID=v}
	if svc,ok:=h.service.(staffLeavePageService);ok{
		result,e:=svc.ListRequestsPage(c,a,s,status,staff,onDate,fromDate,toDate,search,leaveTypeID,page,size);if e!=nil{h.fail(c,e);return}
		if result.Items==nil{result.Items=[]repository.StaffLeaveRequest{}}
		c.JSON(200,gin.H{"status":"success","data":result.Items,"pagination":gin.H{"page":page,"page_size":size,"total":result.Total}});return
	}
	if search!=""||leaveTypeID>0{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Filtered leave request listing is unavailable"});return}
	items,e:=h.service.ListRequests(c,a,s,status,staff,onDate,fromDate,toDate);if e!=nil{h.fail(c,e);return};if items==nil{items=[]repository.StaffLeaveRequest{}}
	total:=len(items);start:=(page-1)*size;if start>total{start=total};end:=start+size;if end>total{end=total}
	c.JSON(200,gin.H{"status":"success","data":items[start:end],"pagination":gin.H{"page":page,"page_size":size,"total":total}})
}
func(h *StaffLeaveHandler) CreateRequest(c *gin.Context){a,s,ok:=h.actor(c);if !ok{return};operationCtx:=c.Request.Context();if calendar,calendarErr:=middleware.SchoolCalendarFromContext(c);calendarErr==nil{operationCtx,_=schooltime.WithCalendar(operationCtx,calendar)};var x repository.StaffLeaveRequest;if c.ShouldBindJSON(&x)!=nil{c.JSON(400,gin.H{"status":"error","message":"Invalid leave request payload"});return};v,e:=h.service.CreateRequest(operationCtx,a,s,x);if e!=nil{h.fail(c,e);return};if v==nil{c.JSON(http.StatusInternalServerError,gin.H{"status":"error","message":"Unable to create staff leave request"});return};c.JSON(201,gin.H{"status":"success","data":v})}
func(h *StaffLeaveHandler) decision(c *gin.Context,approve bool){a,s,ok:=h.actor(c);if !ok{return};operationCtx:=c.Request.Context();if calendar,calendarErr:=middleware.SchoolCalendarFromContext(c);calendarErr==nil{operationCtx,_=schooltime.WithCalendar(operationCtx,calendar)};id,e:=strconv.ParseInt(c.Param("requestID"),10,64);if e!=nil||id<=0{c.JSON(400,gin.H{"status":"error","message":"Invalid leave request ID"});return};var body struct{Comment *string `json:"comment"`};if c.Request.ContentLength!=0&&c.ShouldBindJSON(&body)!=nil{c.JSON(400,gin.H{"status":"error","message":"Invalid decision payload"});return};if e=h.service.Decide(operationCtx,a,s,id,approve,body.Comment);e!=nil{h.fail(c,e);return};c.JSON(200,gin.H{"status":"success","message":"Leave request decision saved"})}
func(h *StaffLeaveHandler) Approve(c *gin.Context){h.decision(c,true)}
func(h *StaffLeaveHandler) Reject(c *gin.Context){h.decision(c,false)}
func(h *StaffLeaveHandler) Cancel(c *gin.Context){a,s,ok:=h.actor(c);if !ok{return};operationCtx:=c.Request.Context();if calendar,calendarErr:=middleware.SchoolCalendarFromContext(c);calendarErr==nil{operationCtx,_=schooltime.WithCalendar(operationCtx,calendar)};id,e:=strconv.ParseInt(c.Param("requestID"),10,64);if e!=nil||id<=0{c.JSON(400,gin.H{"status":"error","message":"Invalid leave request ID"});return};var body struct{Reason string `json:"reason"`};if c.Request.ContentLength!=0&&c.ShouldBindJSON(&body)!=nil{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid cancellation payload"});return};if e=h.service.Cancel(operationCtx,a,s,id,body.Reason);e!=nil{h.fail(c,e);return};c.JSON(200,gin.H{"status":"success","message":"Leave request cancellation saved"})}
func(h *StaffLeaveHandler) ListHolidayAcademicYears(c *gin.Context) {
 a, school, ok := h.actor(c); if !ok { return }
 reader, ok := h.service.(interface {
  ListHolidayAcademicYears(context.Context, int64, int64) ([]repository.HolidayAcademicYear, error)
 })
 if !ok { c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Holiday Academic Year options are unavailable"}); return }
 items, err := reader.ListHolidayAcademicYears(c, a, school)
 if err != nil { h.fail(c, err); return }
 if items == nil { items = []repository.HolidayAcademicYear{} }
 c.JSON(http.StatusOK, gin.H{"status":"success","data":items})
}

func(h *StaffLeaveHandler) ListHolidays(c *gin.Context){a,s,ok:=h.actor(c);if !ok{return};academicYearID,parseErr:=strconv.ParseInt(strings.TrimSpace(c.Query("academic_year_id")),10,64);if parseErr!=nil||academicYearID<=0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"A valid Academic Year is required"});return};from,to:=strings.TrimSpace(c.Query("from")),strings.TrimSpace(c.Query("to"));includeInactive:=strings.EqualFold(strings.TrimSpace(c.Query("include_inactive")),"true");v,e:=h.service.ListHolidays(c,a,s,academicYearID,from,to,includeInactive);if e!=nil{h.fail(c,e);return};if v==nil{v=[]repository.SchoolHoliday{}};c.JSON(200,gin.H{"status":"success","data":v})}
func(h *StaffLeaveHandler) SaveHoliday(c *gin.Context){a,s,ok:=h.actor(c);if !ok{return};id:=int64(0);if c.Param("holidayID")!=""{v,e:=strconv.ParseInt(c.Param("holidayID"),10,64);if e!=nil||v<=0{c.JSON(400,gin.H{"status":"error","message":"Invalid holiday ID"});return};id=v};var x repository.SchoolHoliday;if c.ShouldBindJSON(&x)!=nil{c.JSON(400,gin.H{"status":"error","message":"Invalid holiday payload"});return};v,e:=h.service.SaveHoliday(c,a,s,id,x);if e!=nil{h.fail(c,e);return};if v==nil{c.JSON(http.StatusInternalServerError,gin.H{"status":"error","message":"Unable to save school holiday"});return};c.JSON(200,gin.H{"status":"success","data":v})}
