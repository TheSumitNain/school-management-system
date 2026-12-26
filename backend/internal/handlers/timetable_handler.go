package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"school-management-system/internal/middleware"
	"school-management-system/internal/repository"
	"school-management-system/internal/schooltime"

	"github.com/gin-gonic/gin"
)

type TimetableManagementService interface {
	CurrentYear(context.Context,int64,int64)(*repository.AcademicYear,error)
	ListPeriods(context.Context,int64,int64,int64)([]repository.TimetablePeriod,error)
	SavePeriod(context.Context,int64,int64,int64,int64,int,string,string,string,bool)(*repository.TimetablePeriod,error)
	ReorderPeriod(context.Context,int64,int64,int64,int64,string)([]repository.TimetablePeriod,error)
	ListEntries(context.Context,int64,int64,int64,int64,int64)([]repository.TimetableEntry,error)
	WorkloadReport(context.Context,int64,int64,int64)([]repository.TeacherWorkloadReportRow,error)
	SaveEntry(context.Context,int64,int64,int64,int64,int64,int64,int64,int64,int64,int,*string)(*repository.TimetableEntry,error)
	DeleteEntry(context.Context,int64,int64,int64,int64)error
}

type timetableVersionManagementService interface {
	ListVersions(context.Context, int64, int64, int64) ([]repository.TimetableVersion, error)
	CreateVersion(context.Context, int64, int64, repository.CreateTimetableVersionInput) (*repository.TimetableVersion, error)
}


type timetablePublishedEditWorkspaceSnapshotService interface {
	ReadPublishedEditWorkspace(context.Context, int64, int64, string) (*repository.TimetablePublishedEditWorkspaceSnapshot, error)
}

type timetablePublishedEditWorkspaceDiscardService interface {
	DiscardPublishedEditWorkspace(context.Context, int64, int64, string) (*repository.TimetablePublishedEditWorkspaceCloseResult, error)
}


type timetablePublishedEditWorkspaceConfigurationService interface {
	MutatePublishedEditWorkspaceConfiguration(context.Context, int64, int64, string, int64, repository.TimetablePublishedEditWorkspaceConfigurationInput) (json.RawMessage, int64, error)
}

type timetablePublishedEditWorkspacePeriodService interface {
	MutatePublishedEditWorkspacePeriod(context.Context, int64, int64, string, int64, string, int64, int64, int, string, string, string, bool) (json.RawMessage, int64, error)
}

type timetablePublishedEditWorkspaceService interface {
	OpenPublishedEditWorkspace(context.Context, int64, int64, int64, int64) (*repository.TimetablePublishedEditWorkspace, error)
}

type timetableVersionDeleteService interface {
	DeleteTimetableVersion(context.Context, int64, int64, int64) error
}

type timetableVersionUpdateService interface {
	UpdateVersion(context.Context, int64, int64, int64, repository.CreateTimetableVersionInput) (*repository.TimetableVersion, error)
}

type timetableVersionConfigurationService interface {
 ListVersionEntries(context.Context,int64,int64,int64,int64)([]repository.TimetableEntry,error)
 SaveVersionEntry(context.Context,int64,int64,int64,int64,int64,int64,int64,int64,int,*string)(*repository.TimetableEntry,error)
 DeleteVersionEntry(context.Context,int64,int64,int64,int64,int64)error
 ListVersionPeriods(context.Context,int64,int64,int64,int64)([]repository.TimetablePeriod,error)
 SaveTimingSetPeriod(context.Context,int64,int64,int64,int64,int64,int64,int,string,string,string,bool)(*repository.TimetablePeriod,error)
 GetVersionReadiness(context.Context,int64,int64,int64,int64)(*repository.TimetableVersionReadiness,error)
	ListTimingSets(context.Context,int64,int64,int64,int64)([]repository.TimetableTimingSet,error)
	ListVersionWeekdays(context.Context,int64,int64,int64,int64)([]repository.TimetableVersionWeekday,error)
	CreateTimingSet(context.Context,int64,int64,int64,int64,string,int)(*repository.TimetableTimingSet,error)
	SetVersionWeekday(context.Context,int64,int64,int64,int64,int,string,*int64)(*repository.TimetableVersionWeekday,error)
	UpdateTimingSet(context.Context,int64,int64,int64,int64,int64,string,int)(*repository.TimetableTimingSet,error)
}

type timetablePublicationScheduleService interface {
	ScheduleVersionPublication(context.Context, int64, int64, int64, string, string) (*repository.TimetablePublicationScheduleResult, error)
	ListVersionPublicationSchedules(context.Context, int64, int64, int64) ([]repository.TimetablePublicationSchedule, error)
	CancelVersionPublicationSchedule(context.Context, int64, int64, int64) error
	ListTimetablePublicationAlerts(context.Context,int64,int64)([]repository.TimetablePublicationAlert,error)
	AcknowledgeTimetablePublicationAlert(context.Context,int64,int64,int64) error
}

type timetablePublicationWithdrawalService interface {
	MoveVersionToDraft(context.Context, int64, int64, int64) (int64, error)
}

type timetablePublicationManagementService interface {
	PublicationImpact(context.Context, int64, int64, int64, repository.TimetablePublicationImpactInput) (*repository.TimetablePublicationImpactSnapshot, error)
	PublishVersion(context.Context, int64, int64, int64, repository.PublishTimetableVersionInput) (*repository.TimetablePublication, error)
}

type timetableSubstitutionLessonOptionsService interface { SubstitutionLessonOptions(context.Context,int64,int64,int64,string,int,int,int64)(repository.TimetableEntryOptionsPage,error) }

type timetableMySubstitutionCoverService interface {
	MySubstitutionCovers(context.Context, int64, int64, int64, int, int) (repository.StaffSubstitutionPage, error)
}

type timetableResolvedEntriesService interface {
	ResolvedEntriesForDate(context.Context, int64, int64, int64, int64, string) ([]repository.TimetableEntry, error)
}

type timetableOperationalWeekService interface {
	OperationalWeek(context.Context, int64, int64, int64, int64, string) (*repository.OperationalTimetableWeek, error)
}

type timetableOperationalWorkloadService interface {
	OperationalWorkloadReport(context.Context, int64, int64, int64, string) ([]repository.TeacherWorkloadReportRow, error)
}




type timetableTimingSetPeriodReorderService interface {
 ReorderTimingSetPeriod(context.Context, int64, int64, int64, int64, int64, int64, string) ([]repository.TimetablePeriod, error)
}

type TimetableHandler struct{service TimetableManagementService}
func timetableOperationContext(c *gin.Context) context.Context {
	ctx := c.Request.Context()
	calendar, err := middleware.SchoolCalendarFromContext(c)
	if err != nil { return ctx }
	operationCtx, err := schooltime.WithCalendar(ctx, calendar)
	if err != nil { return ctx }
	return operationCtx
}

func NewTimetableHandler(service TimetableManagementService)*TimetableHandler{return &TimetableHandler{service:service}}

func(h *TimetableHandler) ready(c *gin.Context)(int64,int64,bool){
	v,ok:=c.Get(middleware.ContextPrincipalIDKey);actor,aok:=v.(int64)
	v,ok2:=c.Get(middleware.ContextSchoolIDKey);school,sok:=v.(int64)
	if !ok||!ok2||!aok||!sok||actor<=0||school<=0{c.JSON(http.StatusUnauthorized,gin.H{"status":"error","message":"School staff authentication required"});return 0,0,false}
	if h==nil||h.service==nil{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Timetable management is unavailable"});return 0,0,false}
	return actor,school,true
}
var timetableWorkspaceUUIDPattern = regexp.MustCompile("(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")

func timetablePathID(c *gin.Context,key string)(int64,bool){v,e:=strconv.ParseInt(c.Param(key),10,64);return v,e==nil&&v>0}
func timetableQueryID(c *gin.Context,key string)(int64,bool){raw:=strings.TrimSpace(c.Query(key));if raw==""{return 0,false};v,e:=strconv.ParseInt(raw,10,64);return v,e==nil&&v>0}
func timetableError(c *gin.Context,err error,resource string){
	switch{
	case errors.Is(err,repository.ErrTimetableAccessDenied):c.JSON(http.StatusForbidden,gin.H{"status":"error","message":"You are not authorized to manage this timetable"})
	case errors.Is(err, repository.ErrTimetablePublicationAuthorization):
		c.JSON(http.StatusForbidden, gin.H{"status": "error", "code": "timetable_publication_authorization_failed", "message": "You are not authorized to publish this timetable. Reload and try again."})
	case errors.Is(err, repository.ErrTimetablePublisherUnavailable):
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "code": "timetable_publisher_unavailable", "message": "Timetable publication is temporarily unavailable. Please contact your school administrator."})
	case errors.Is(err,repository.ErrTimetableNotFound):c.JSON(http.StatusNotFound,gin.H{"status":"error","message":resource+" not found"})
	case errors.Is(err, repository.ErrTimetableRevisionBlocked):
		c.JSON(http.StatusConflict, gin.H{"status":"error","code":"timetable_revision_blocked","message":err.Error()})
	case errors.Is(err, repository.ErrTimetableVersionHasDependents),
		errors.Is(err, repository.ErrTimetableVersionPublicationNotLatest),
		errors.Is(err, repository.ErrTimetableVersionPublicationProcessing):
		c.JSON(http.StatusConflict, gin.H{"status":"error","code":"timetable_version_delete_blocked","message":err.Error()})
	case errors.Is(err,repository.ErrTimetableTeacherConflict):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"timetable_teacher_conflict","message":"This teacher is already scheduled in another class during the selected period. Choose another teacher or period."})
	case errors.Is(err,repository.ErrTimetableSectionConflict):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"timetable_section_conflict","message":"This section already has a class during the selected period. Choose another period."})
	case errors.Is(err, repository.ErrTimetableAutoPublishOverlap):
		c.JSON(http.StatusConflict, gin.H{"status":"error","code":"timetable_auto_publish_overlap","message":err.Error()})
	case errors.Is(err,repository.ErrTimetableConflict):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"timetable_slot_conflict","message":"This timetable slot conflicts with an existing entry. Refresh the timetable and choose another slot."})
	case errors.Is(err,repository.ErrTimetableSubstitutionConflict):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"timetable_substitution_conflict","message":"A current or future substitute assignment uses this timetable slot. Cancel it before changing the recurring class or period timing."})
	case errors.Is(err,repository.ErrTimetableHistoryProtected):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"timetable_history_protected","message":"This class has substitution history and cannot be removed. Keep the historical record and edit only if no current or future substitution is active."})
	case errors.Is(err,repository.ErrTimetablePeriodBoundary):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"timetable_period_boundary","message":"This period is already at the edge of the period order."})
	case errors.Is(err, repository.ErrTimetablePublicationDateOutsideConfiguredRange):
		c.JSON(http.StatusConflict, gin.H{"status":"error","code":"timetable_publication_outside_configured_dates","message":"Apply Now is allowed only between this timetable's configured Start Date and End Date (inclusive). Edit the dates first if you need to publish outside this range."})
	case errors.Is(err, repository.ErrTimetablePublicationBlocked):
		c.JSON(http.StatusConflict, gin.H{"status":"error","code":"timetable_publication_blocked","message":"Resolve the timetable conflicts and operational blockers before publishing"})
	case errors.Is(err, repository.ErrTimetablePublicationScheduleConflict):
		c.JSON(http.StatusConflict, gin.H{"status":"error","code":"timetable_publication_schedule_conflict","message":"Another timetable is already scheduled for this school on this date. Choose a different Start Date."})
	case errors.Is(err, repository.ErrTimetablePublicationScheduleInvalid):
		c.JSON(http.StatusConflict, gin.H{"status":"error","code":"timetable_publication_schedule_invalid","message":"Auto-publish requires Auto-publish ON, a School Default + All Week timetable, and a schedule date matching its configured Start Date. Update the timetable settings and try again."})
	case errors.Is(err, repository.ErrTimetableScopeUnsupported):
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","code":"timetable_scope_unsupported","message":"Only one School Default + All Week timetable is supported. Include every class and section in that timetable."})
	case errors.Is(err, repository.ErrTimetablePublicationScheduleNotCancellable):
		c.JSON(http.StatusConflict, gin.H{"status":"error","code":"timetable_publication_schedule_not_cancellable","message":"This schedule can no longer be cancelled because the worker has started processing it or it has already completed."})
	case errors.Is(err, repository.ErrTimetablePublicationVersionAlreadyPublished):
		c.JSON(http.StatusConflict, gin.H{"status":"error","code":"timetable_version_already_published","message":"This timetable version is already Published. It cannot be published again as a draft; edit the Published timetable instead."})
	case errors.Is(err, repository.ErrTimetablePublicationConflict):
		var overlap *repository.TimetablePublicationOverlapError
		if errors.As(err, &overlap) {
			c.JSON(http.StatusConflict, gin.H{
				"status":"error",
				"code":"timetable_publication_overlap",
				"message":overlap.Error(),
				"conflict":overlap,
			})
			return
		}
		c.JSON(http.StatusConflict, gin.H{"status":"error","code":"timetable_publication_conflict","message":"The publication chain changed or this version was already published. Reload the impact preview."})
		case errors.Is(err,repository.ErrTimetablePeriodInUse):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"timetable_period_in_use","message":"Move the scheduled classes to another teaching period before converting this period into a break."})
	case errors.Is(err,repository.ErrSchoolTimezoneNotConfigured), errors.Is(err,repository.ErrSchoolTimezoneChanged), errors.Is(err,repository.ErrSchoolTimezoneInvalid), errors.Is(err,schooltime.ErrTimezoneNotConfigured), errors.Is(err,schooltime.ErrInvalidTimeZone):c.JSON(http.StatusConflict,gin.H{"status":"error","message":"School timezone is not configured or has changed. Resolve the school's timezone before retrying"})
	case errors.Is(err,repository.ErrInvalidTimetableInput):c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable data; check the academic year, active assignment, period and time values"})
	default:c.JSON(http.StatusInternalServerError,gin.H{"status":"error","message":"Unable to process timetable request"})
	}
}

func(h *TimetableHandler) CurrentYear(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return}
	year,err:=h.service.CurrentYear(c.Request.Context(),a,s)
	if err!=nil{timetableError(c,err,"Current academic year");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","academic_year":year})
}
func (h *TimetableHandler) MySubstitutionCovers(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	yearID, valid := timetableQueryID(c, "academic_year_id")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"academic_year_id is required"}); return }
	page, err := strconv.Atoi(strings.TrimSpace(c.DefaultQuery("page", "1")))
	if err != nil || page < 1 { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid page"}); return }
	pageSize, err := strconv.Atoi(strings.TrimSpace(c.DefaultQuery("page_size", "50")))
	if err != nil || pageSize < 1 || pageSize > 100 { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid page_size"}); return }
	service, supported := h.service.(timetableMySubstitutionCoverService)
	if !supported { c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Teacher substitution timetable is unavailable"}); return }
	result, err := service.MySubstitutionCovers(timetableOperationContext(c), actor, school, yearID, page, pageSize)
	if err != nil { timetableError(c, err, "Teacher substitution cover"); return }
	if result.Items == nil { result.Items = []repository.StaffSubstitution{} }
	c.JSON(http.StatusOK, gin.H{"status":"success","substitutions":result.Items,"pagination":gin.H{"page":page,"page_size":pageSize,"total":result.Total}})
}

func(h *TimetableHandler) ListPeriods(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return};year,valid:=timetableQueryID(c,"academic_year_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"academic_year_id is required"});return}
	items,err:=h.service.ListPeriods(c.Request.Context(),a,s,year);if err!=nil{timetableError(c,err,"Timetable period");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","periods":items})
}
func(h *TimetableHandler) WorkloadReport(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return}
	year,valid:=timetableQueryID(c,"academic_year_id")
	if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"academic_year_id is required"});return}
	items,err:=h.service.WorkloadReport(c.Request.Context(),a,s,year)
	if err!=nil{timetableError(c,err,"Workload report");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","workloads":items})
}

func(h *TimetableHandler) SavePeriod(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return};var id int64
	if c.Param("periodID")!=""{var valid bool;id,valid=timetablePathID(c,"periodID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid period ID"});return}}
	var req struct{AcademicYearID int64 `json:"academic_year_id"`;PeriodNumber int `json:"period_number"`;Name string `json:"name"`;StartsAt string `json:"starts_at"`;EndsAt string `json:"ends_at"`;IsBreak bool `json:"is_break"`}
	if c.ShouldBindJSON(&req)!=nil{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid period payload"});return}
	item,err:=h.service.SavePeriod(timetableOperationContext(c),a,s,id,req.AcademicYearID,req.PeriodNumber,req.Name,req.StartsAt,req.EndsAt,req.IsBreak)
	if err!=nil{timetableError(c,err,"Timetable period");return};status:=http.StatusOK;if id==0{status=http.StatusCreated};c.JSON(status,gin.H{"status":"success","period":item})
}
func(h *TimetableHandler) ReorderPeriod(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return}
	periodID,valid:=timetablePathID(c,"periodID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid period ID"});return}
	var req struct{AcademicYearID int64 `json:"academic_year_id"`;Direction string `json:"direction"`}
	if c.ShouldBindJSON(&req)!=nil||req.AcademicYearID<=0||(req.Direction!="up"&&req.Direction!="down"){c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"A valid academic year and reorder direction are required"});return}
	items,err:=h.service.ReorderPeriod(timetableOperationContext(c),a,s,req.AcademicYearID,periodID,req.Direction)
	if err!=nil{timetableError(c,err,"Timetable period");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","periods":items})
}
func (h *TimetableHandler) SubstitutionLessonOptions(c *gin.Context) {
	a,s,ok:=h.ready(c);if !ok{return}
	year,valid:=timetableQueryID(c,"academic_year_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"academic_year_id is required"});return}
	page,err:=strconv.Atoi(strings.TrimSpace(c.DefaultQuery("page","1")));if err!=nil||page<1{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid page"});return}
	size,err:=strconv.Atoi(strings.TrimSpace(c.DefaultQuery("page_size","50")));if err!=nil||size<1||size>100{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid page_size"});return}
	search:=strings.TrimSpace(c.Query("search"));entryID:=int64(0);if raw:=strings.TrimSpace(c.Query("entry_id"));raw!=""{parsed,parseErr:=strconv.ParseInt(raw,10,64);if parseErr!=nil||parsed<=0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid entry_id"});return};entryID=parsed};if len(search)>100{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Search must be 100 characters or fewer"});return}
	svc,supported:=h.service.(timetableSubstitutionLessonOptionsService);if !supported{c.JSON(http.StatusForbidden,gin.H{"status":"error","message":"Timetable lesson lookup is unavailable"});return}
	result,err:=svc.SubstitutionLessonOptions(timetableOperationContext(c),a,s,year,search,page,size,entryID);if err!=nil{timetableError(c,err,"Timetable lesson");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","entries":result.Items,"pagination":gin.H{"page":page,"page_size":size,"total":result.Total}})
}

func (h *TimetableHandler) ReorderTimingSetPeriod(c *gin.Context) {
 actor, school, ok := h.ready(c)
 if !ok { return }
 versionID, valid := timetablePathID(c, "versionID")
 if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable version ID"}); return }
 timingSetID, valid := timetablePathID(c, "timingSetID")
 if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timing set ID"}); return }
 periodID, valid := timetablePathID(c, "periodID")
 if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid period ID"}); return }
 var req struct { AcademicYearID int64 `json:"academic_year_id"`; Direction string `json:"direction"` }
 if c.ShouldBindJSON(&req) != nil || req.AcademicYearID <= 0 || (req.Direction != "up" && req.Direction != "down") {
  c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"A valid academic year and reorder direction are required"})
  return
 }
 service, supported := h.service.(timetableTimingSetPeriodReorderService)
 if !supported { c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Version period ordering is unavailable"}); return }
 items, err := service.ReorderTimingSetPeriod(timetableOperationContext(c), actor, school, req.AcademicYearID, versionID, timingSetID, periodID, req.Direction)
 if err != nil { timetableError(c, err, "Version timetable period"); return }
 c.JSON(http.StatusOK, gin.H{"status":"success","periods":items})
}

func (h *TimetableHandler) OperationalWorkloadReport(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok {
		return
	}
	yearID, yearOK := timetableQueryID(c, "academic_year_id")
	if !yearOK {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "academic_year_id is required"})
		return
	}
	weekOf := strings.TrimSpace(c.Query("week_of"))
	service, supported := h.service.(timetableOperationalWorkloadService)
	if !supported {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "message": "Operational workload report is unavailable"})
		return
	}
	items, err := service.OperationalWorkloadReport(timetableOperationContext(c), actor, school, yearID, weekOf)
	if err != nil {
		timetableError(c, err, "Operational workload report")
		return
	}
	if items == nil {
		items = []repository.TeacherWorkloadReportRow{}
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "workloads": items, "week_of": weekOf})
}

// RequireCurrentAcademicYear prevents read-only timetable users from
// requesting another academic year's timetable data by changing URL params.
func (h *TimetableHandler) RequireCurrentAcademicYear() gin.HandlerFunc {
	return func(c *gin.Context) {
		permissionsValue, exists := c.Get(middleware.ContextPermissionsKey)
		permissions, ok := permissionsValue.(map[string]struct{})
		if !exists || !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Authorization context unavailable"})
			c.Abort()
			return
		}
		if _, canManage := permissions["timetable.manage"]; canManage {
			c.Next()
			return
		}
		rawYearID := strings.TrimSpace(c.Query("academic_year_id"))
		if rawYearID == "" {
			c.Next()
			return
		}
		yearID, err := strconv.ParseInt(rawYearID, 10, 64)
		if err != nil || yearID <= 0 {
			c.Next() // Let the endpoint return its normal validation response.
			return
		}
		actor, school, ready := h.ready(c)
		if !ready {
			c.Abort()
			return
		}
		currentYear, err := h.service.CurrentYear(c.Request.Context(), actor, school)
		if err != nil {
			timetableError(c, err, "Current academic year")
			c.Abort()
			return
		}
		if currentYear == nil || currentYear.ID != yearID {
			c.JSON(http.StatusForbidden, gin.H{"status": "error", "code": "timetable_current_year_only", "message": "Only the current academic year's timetable is available"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func (h *TimetableHandler) OperationalWeek(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok {
		return
	}
	yearID, yearOK := timetableQueryID(c, "academic_year_id")
	if !yearOK {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "academic_year_id is required"})
		return
	}
	sectionID := int64(0)
	if raw := strings.TrimSpace(c.Query("section_id")); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid section_id"})
			return
		}
		sectionID = parsed
	}
	teacherID := int64(0)
	if raw := strings.TrimSpace(c.Query("teacher_principal_id")); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid teacher_principal_id"})
			return
		}
		teacherID = parsed
	}
	// Weekly Timetable is a recurring pattern view; calendar week dates are
	// intentionally not accepted as an input.
	service, supported := h.service.(timetableOperationalWeekService)
	if !supported {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "message": "Operational timetable is unavailable"})
		return
	}
	result, err := service.OperationalWeek(timetableOperationContext(c), actor, school, yearID, sectionID, "")
	if err != nil {
		// Keep the driver/repository cause in server logs; the client response remains generic.
		log.Printf("[timetable] OperationalWeek failed: school_id=%d actor_id=%d academic_year_id=%d section_id=%d err=%v", school, actor, yearID, sectionID, err)
		timetableError(c, err, "Operational timetable")
		return
	}
	if teacherID > 0 {
		entries := make([]repository.OperationalTimetableEntry, 0, len(result.Entries))
		periodIDs := make(map[int64]struct{})
		for _, entry := range result.Entries {
			if entry.TeacherPrincipalID == teacherID {
				entries = append(entries, entry)
				periodIDs[entry.PeriodID] = struct{}{}
			}
		}
		periods := make([]repository.OperationalTimetablePeriod, 0, len(periodIDs))
		for _, period := range result.Periods {
			if _, ok := periodIDs[period.ID]; ok {
				periods = append(periods, period)
			}
		}
		result.Entries = entries
		result.Periods = periods
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "timetable": result})
}

func (h *TimetableHandler) ResolvedEntriesForDate(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok {
		return
	}
	yearID, yearOK := timetableQueryID(c, "academic_year_id")
	sectionID, sectionOK := timetableQueryID(c, "section_id")
	schoolLocalDate := strings.TrimSpace(c.Query("date"))
	if !yearOK || !sectionOK || schoolLocalDate == "" {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "academic_year_id, section_id and date are required"})
		return
	}
	service, supported := h.service.(timetableResolvedEntriesService)
	if !supported {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "message": "Date-resolved timetable is unavailable"})
		return
	}
	items, err := service.ResolvedEntriesForDate(timetableOperationContext(c), actor, school, yearID, sectionID, schoolLocalDate)
	if err != nil {
		timetableError(c, err, "Resolved timetable entry")
		return
	}
	if items == nil {
		items = []repository.TimetableEntry{}
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "entries": items, "date": schoolLocalDate})
}

func(h *TimetableHandler) ListEntries(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return};year,valid:=timetableQueryID(c,"academic_year_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"academic_year_id is required"});return}
	section:=int64(0);if raw:=strings.TrimSpace(c.Query("section_id"));raw!=""{v,e:=strconv.ParseInt(raw,10,64);if e!=nil||v<=0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid section_id"});return};section=v}
	teacher:=int64(0);if raw:=strings.TrimSpace(c.Query("teacher_principal_id"));raw!=""{v,e:=strconv.ParseInt(raw,10,64);if e!=nil||v<=0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid teacher_principal_id"});return};teacher=v}
	items,err:=h.service.ListEntries(c.Request.Context(),a,s,year,section,teacher);if err!=nil{timetableError(c,err,"Timetable entry");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","entries":items})
}
func(h *TimetableHandler) SaveEntry(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return};var id int64
	if c.Param("entryID")!=""{var valid bool;id,valid=timetablePathID(c,"entryID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable entry ID"});return}}
	var req struct{AcademicYearID int64 `json:"academic_year_id"`;SectionID int64 `json:"section_id"`;SubjectID int64 `json:"subject_id"`;TeacherPrincipalID int64 `json:"teacher_principal_id"`;TeacherSubjectAssignmentID int64 `json:"teacher_subject_assignment_id"`;PeriodID int64 `json:"period_id"`;DayOfWeek int `json:"day_of_week"`;Room *string `json:"room"`}
	if c.ShouldBindJSON(&req)!=nil{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable entry payload"});return}
	item,err:=h.service.SaveEntry(timetableOperationContext(c),a,s,id,req.AcademicYearID,req.SectionID,req.SubjectID,req.TeacherPrincipalID,req.TeacherSubjectAssignmentID,req.PeriodID,req.DayOfWeek,req.Room)
	if err!=nil{timetableError(c,err,"Timetable entry");return};status:=http.StatusOK;if id==0{status=http.StatusCreated};c.JSON(status,gin.H{"status":"success","entry":item})
}
func(h *TimetableHandler) DeleteEntry(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return};id,valid:=timetablePathID(c,"entryID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable entry ID"});return}
	year,valid:=timetableQueryID(c,"academic_year_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"academic_year_id is required"});return}
	if err:=h.service.DeleteEntry(timetableOperationContext(c),a,s,year,id);err!=nil{timetableError(c,err,"Timetable entry");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","message":"Timetable entry deleted"})
}


func (h *TimetableHandler) ListVersions(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	yearID, valid := timetableQueryID(c, "academic_year_id")
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"academic_year_id is required"})
		return
	}
	service, ok := h.service.(timetableVersionManagementService)
	if !ok {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Timetable version management is unavailable"})
		return
	}
	items, err := service.ListVersions(timetableOperationContext(c), actor, schoolID, yearID)
	if err != nil { timetableError(c, err, "Timetable version"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","versions":items})
}

func (h *TimetableHandler) CreateVersion(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	var input repository.CreateTimetableVersionInput
	if c.ShouldBindJSON(&input) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable version payload"})
		return
	}
	service, ok := h.service.(timetableVersionManagementService)
	if !ok {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Timetable version management is unavailable"})
		return
	}
	item, err := service.CreateVersion(timetableOperationContext(c), actor, schoolID, input)
	if err != nil {
		log.Printf("[timetable] CreateVersion failed: school_id=%d actor_id=%d academic_year_id=%d auto_publish=%t err=%v", schoolID, actor, input.AcademicYearID, input.AutoPublish, err)
		timetableError(c, err, "Timetable version")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"status":"success","version":item})
}


func (h *TimetableHandler) MoveVersionToDraft(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	versionID, valid := timetablePathID(c, "versionID")
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable version ID"})
		return
	}
	service, supported := h.service.(timetablePublicationWithdrawalService)
	if !supported {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Timetable publication withdrawal is unavailable"})
		return
	}
	eventID, err := service.MoveVersionToDraft(timetableOperationContext(c), actor, schoolID, versionID)
	if err != nil {
		// Log the SQLSTATE/repository cause without exposing signing material to clients.
		log.Printf("[timetable] MoveVersionToDraft failed: school_id=%d actor_id=%d version_id=%d err=%v", schoolID, actor, versionID, err)
		timetableError(c, err, "Published timetable")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status":"success","lifecycle_event_id":eventID,"message":"Timetable moved to Draft. Its previous publication history has been preserved."})
}

func (h *TimetableHandler) DeleteVersion(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	versionID, valid := timetablePathID(c, "versionID")
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable version ID"})
		return
	}
	service, supported := h.service.(timetableVersionDeleteService)
	if !supported {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Timetable version deletion is unavailable"})
		return
	}
	if err := service.DeleteTimetableVersion(timetableOperationContext(c), actor, schoolID, versionID); err != nil {
		// Keep the underlying repository/driver error in server logs; the HTTP
		// response intentionally remains generic for clients.
		log.Printf("[timetable] DeleteVersion failed: school_id=%d actor_id=%d version_id=%d err=%v", schoolID, actor, versionID, err)
		timetableError(c, err, "Timetable version")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status":"success","message":"Timetable deleted successfully."})
}

func (h *TimetableHandler) UpdateVersion(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	versionID, valid := timetablePathID(c, "versionID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable version ID"}); return }
	var input repository.CreateTimetableVersionInput
	if c.ShouldBindJSON(&input) != nil || input.AcademicYearID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable version payload"})
		return
	}
	service, ok := h.service.(timetableVersionUpdateService)
	if !ok {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Timetable version editing is unavailable"})
		return
	}
	item, err := service.UpdateVersion(timetableOperationContext(c), actor, schoolID, versionID, input)
	if err != nil {
		log.Printf("[timetable] UpdateVersion failed: school_id=%d actor_id=%d version_id=%d academic_year_id=%d auto_publish=%t start_date=%v end_date=%v err=%v", schoolID, actor, versionID, input.AcademicYearID, input.AutoPublish, input.StartDate, input.EndDate, err)
		timetableError(c, err, "Timetable version")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status":"success","version":item})
}


func (h *TimetableHandler) ListVersionEntries(c *gin.Context) {
 actor,schoolID,ok:=h.ready(c);if !ok{return}
 yearID,valid:=timetableQueryID(c,"academic_year_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"academic_year_id is required"});return}
 versionID,valid:=timetableQueryID(c,"version_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"version_id is required"});return}
 service,ok:=h.service.(timetableVersionConfigurationService);if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Version timetable entries are unavailable"});return}
 items,err:=service.ListVersionEntries(c.Request.Context(),actor,schoolID,yearID,versionID)
 if err!=nil{timetableError(c,err,"Timetable version entries");return}
 c.JSON(http.StatusOK,gin.H{"status":"success","entries":items})
}

func (h *TimetableHandler) SaveVersionEntry(c *gin.Context) {
 actor,schoolID,ok:=h.ready(c);if !ok{return}
 versionID,valid:=timetablePathID(c,"versionID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable version ID"});return}
 entryID:=int64(0)
 if raw:=c.Param("entryID");raw!=""{var err error;entryID,err=strconv.ParseInt(raw,10,64);if err!=nil||entryID<=0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable entry ID"});return}}
 var req struct{AcademicYearID int64 `json:"academic_year_id"`;SectionID int64 `json:"section_id"`;AssignmentID int64 `json:"teacher_subject_assignment_id"`;PeriodID int64 `json:"period_id"`;DayOfWeek int `json:"day_of_week"`;Room *string `json:"room"`}
 if c.ShouldBindJSON(&req)!=nil||req.AcademicYearID<=0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid version timetable entry payload"});return}
 service,ok:=h.service.(timetableVersionConfigurationService);if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Version timetable entries are unavailable"});return}
 item,err:=service.SaveVersionEntry(timetableOperationContext(c),actor,schoolID,entryID,req.AcademicYearID,versionID,req.SectionID,req.AssignmentID,req.PeriodID,req.DayOfWeek,req.Room)
 if err!=nil{timetableError(c,err,"Timetable version entry");return}
 status:=http.StatusOK;if entryID==0{status=http.StatusCreated}
 c.JSON(status,gin.H{"status":"success","entry":item})
}

func (h *TimetableHandler) DeleteVersionEntry(c *gin.Context) {
 actor,schoolID,ok:=h.ready(c);if !ok{return}
 versionID,valid:=timetablePathID(c,"versionID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable version ID"});return}
 entryID,valid:=timetablePathID(c,"entryID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable entry ID"});return}
 yearID,valid:=timetableQueryID(c,"academic_year_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"academic_year_id is required"});return}
 service,ok:=h.service.(timetableVersionConfigurationService);if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Version timetable entries are unavailable"});return}
 if err:=service.DeleteVersionEntry(timetableOperationContext(c),actor,schoolID,yearID,versionID,entryID);err!=nil{timetableError(c,err,"Timetable version entry");return}
 c.JSON(http.StatusOK,gin.H{"status":"success","message":"Timetable version entry deleted"})
}

func (h *TimetableHandler) ListVersionPeriods(c *gin.Context) {
 actor,schoolID,ok:=h.ready(c);if !ok{return}
 yearID,valid:=timetableQueryID(c,"academic_year_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"academic_year_id is required"});return}
 versionID,valid:=timetableQueryID(c,"version_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"version_id is required"});return}
 service,ok:=h.service.(timetableVersionConfigurationService);if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Version period catalogue is unavailable"});return}
 items,err:=service.ListVersionPeriods(c.Request.Context(),actor,schoolID,yearID,versionID)
 if err!=nil{timetableError(c,err,"Timetable version periods");return}
 c.JSON(http.StatusOK,gin.H{"status":"success","periods":items})
}

func (h *TimetableHandler) SaveTimingSetPeriod(c *gin.Context) {
 actor,schoolID,ok:=h.ready(c);if !ok{return}
 versionID,valid:=timetablePathID(c,"versionID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable version ID"});return}
 timingSetID,valid:=timetablePathID(c,"timingSetID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timing set ID"});return}
 periodID:=int64(0)
 if raw:=c.Param("periodID");raw!=""{var err error;periodID,err=strconv.ParseInt(raw,10,64);if err!=nil||periodID<=0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid period ID"});return}}
 var req struct{AcademicYearID int64 `json:"academic_year_id"`;PeriodNumber int `json:"period_number"`;Name string `json:"name"`;StartsAt string `json:"starts_at"`;EndsAt string `json:"ends_at"`;IsBreak bool `json:"is_break"`}
 if c.ShouldBindJSON(&req)!=nil||req.AcademicYearID<=0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid version period payload"});return}
 service,ok:=h.service.(timetableVersionConfigurationService);if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Version period catalogue is unavailable"});return}
 item,err:=service.SaveTimingSetPeriod(timetableOperationContext(c),actor,schoolID,periodID,req.AcademicYearID,versionID,timingSetID,req.PeriodNumber,req.Name,req.StartsAt,req.EndsAt,req.IsBreak)
 if err!=nil{timetableError(c,err,"Timetable period");return}
 status:=http.StatusOK;if periodID==0{status=http.StatusCreated}
 c.JSON(status,gin.H{"status":"success","period":item})
}


type timetableVersionPeriodDeleteService interface {
	DeleteTimingSetPeriod(context.Context, int64, int64, int64, int64, int64, int64) error
}

func (h *TimetableHandler) DeleteTimingSetPeriod(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	versionID, valid := timetablePathID(c, "versionID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable version ID"}); return }
	timingSetID, valid := timetablePathID(c, "timingSetID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timing set ID"}); return }
	periodID, valid := timetablePathID(c, "periodID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid period ID"}); return }
	yearID, valid := timetableQueryID(c, "academic_year_id")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"academic_year_id is required"}); return }
	service, supported := h.service.(timetableVersionPeriodDeleteService)
	if !supported { c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Version period removal is unavailable"}); return }
	if err := service.DeleteTimingSetPeriod(timetableOperationContext(c), actor, schoolID, yearID, versionID, timingSetID, periodID); err != nil {
		timetableError(c, err, "Timetable period")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status":"success","message":"Timetable period removed"})
}

func (h *TimetableHandler) GetVersionReadiness(c *gin.Context) {
 actor,schoolID,ok:=h.ready(c);if !ok{return}
 yearID,valid:=timetableQueryID(c,"academic_year_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"academic_year_id is required"});return}
 versionID,valid:=timetableQueryID(c,"version_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"version_id is required"});return}
 service,ok:=h.service.(timetableVersionConfigurationService);if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Timetable version readiness is unavailable"});return}
 item,err:=service.GetVersionReadiness(c.Request.Context(),actor,schoolID,yearID,versionID)
 if err!=nil{timetableError(c,err,"Timetable version");return}
 c.JSON(http.StatusOK,gin.H{"status":"success","readiness":item})
}

func (h *TimetableHandler) ListTimingSets(c *gin.Context) {
	actor,schoolID,ok:=h.ready(c);if !ok{return}
	yearID,valid:=timetableQueryID(c,"academic_year_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"academic_year_id is required"});return}
	versionID,valid:=timetableQueryID(c,"version_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"version_id is required"});return}
	service,ok:=h.service.(timetableVersionConfigurationService);if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Timetable version configuration is unavailable"});return}
	items,err:=service.ListTimingSets(c.Request.Context(),actor,schoolID,yearID,versionID);if err!=nil{timetableError(c,err,"Timetable timing set");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","timing_sets":items})
}

func (h *TimetableHandler) CreateTimingSet(c *gin.Context) {
	actor,schoolID,ok:=h.ready(c);if !ok{return}
	versionID,valid:=timetablePathID(c,"versionID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable version ID"});return}
	var req struct{AcademicYearID int64 `json:"academic_year_id"`;Name string `json:"name"`;SortOrder int `json:"sort_order"`}
	if c.ShouldBindJSON(&req)!=nil||req.AcademicYearID<=0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timing set payload"});return}
	service,ok:=h.service.(timetableVersionConfigurationService);if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Timetable version configuration is unavailable"});return}
	item,err:=service.CreateTimingSet(timetableOperationContext(c),actor,schoolID,req.AcademicYearID,versionID,req.Name,req.SortOrder)
	if err!=nil{timetableError(c,err,"Timetable timing set");return}
	c.JSON(http.StatusCreated,gin.H{"status":"success","timing_set":item})
}

func (h *TimetableHandler) UpdateTimingSet(c *gin.Context) {
	actor,schoolID,ok:=h.ready(c);if !ok{return}
	versionID,valid:=timetablePathID(c,"versionID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable version ID"});return}
	timingSetID,valid:=timetablePathID(c,"timingSetID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timing set ID"});return}
	var req struct{AcademicYearID int64 `json:"academic_year_id"`;Name string `json:"name"`;SortOrder int `json:"sort_order"`}
	if c.ShouldBindJSON(&req)!=nil||req.AcademicYearID<=0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timing set payload"});return}
	service,ok:=h.service.(timetableVersionConfigurationService);if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Timetable version configuration is unavailable"});return}
	item,err:=service.UpdateTimingSet(timetableOperationContext(c),actor,schoolID,req.AcademicYearID,versionID,timingSetID,req.Name,req.SortOrder)
	if err!=nil{timetableError(c,err,"Timetable timing set");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","timing_set":item})
}

func (h *TimetableHandler) ListVersionWeekdays(c *gin.Context) {
	actor,schoolID,ok:=h.ready(c);if !ok{return}
	yearID,valid:=timetableQueryID(c,"academic_year_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"academic_year_id is required"});return}
	versionID,valid:=timetableQueryID(c,"version_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"version_id is required"});return}
	service,ok:=h.service.(timetableVersionConfigurationService);if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Timetable version configuration is unavailable"});return}
	items,err:=service.ListVersionWeekdays(c.Request.Context(),actor,schoolID,yearID,versionID);if err!=nil{timetableError(c,err,"Timetable weekday");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","weekdays":items})
}

type timetableVersionWeekdayBatchService interface {
	SetVersionWeekdays(context.Context, int64, int64, int64, int64, []repository.TimetableVersionWeekdayUpdate) ([]repository.TimetableVersionWeekday, error)
}

func (h *TimetableHandler) SetVersionWeekdays(c *gin.Context) {
	actor, schoolID, ok := h.ready(c); if !ok { return }
	versionID, valid := timetablePathID(c, "versionID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable version ID"}); return }
	var req struct {
		AcademicYearID int64 `json:"academic_year_id"`
		Weekdays []repository.TimetableVersionWeekdayUpdate `json:"weekdays"`
	}
	if c.ShouldBindJSON(&req) != nil || req.AcademicYearID <= 0 || len(req.Weekdays) != 7 {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Provide an academic year and all seven weekday settings"}); return
	}
	service, supported := h.service.(timetableVersionWeekdayBatchService)
	if !supported { c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Atomic timetable weekday updates are unavailable"}); return }
	items, err := service.SetVersionWeekdays(timetableOperationContext(c), actor, schoolID, req.AcademicYearID, versionID, req.Weekdays)
	if err != nil { timetableError(c, err, "Timetable weekday"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","weekdays":items})
}

func (h *TimetableHandler) SetVersionWeekday(c *gin.Context) {
	actor,schoolID,ok:=h.ready(c);if !ok{return}
	versionID,valid:=timetablePathID(c,"versionID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable version ID"});return}
	weekday,err:=strconv.Atoi(c.Param("weekday"));if err!=nil||weekday<1||weekday>7{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid ISO weekday"});return}
	var req struct{AcademicYearID int64 `json:"academic_year_id"`;DayState string `json:"day_state"`;TimingSetID *int64 `json:"timing_set_id"`}
	if c.ShouldBindJSON(&req)!=nil||req.AcademicYearID<=0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid weekday payload"});return}
	service,ok:=h.service.(timetableVersionConfigurationService);if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Timetable version configuration is unavailable"});return}
	item,err:=service.SetVersionWeekday(timetableOperationContext(c),actor,schoolID,req.AcademicYearID,versionID,weekday,req.DayState,req.TimingSetID)
	if err!=nil{timetableError(c,err,"Timetable weekday");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","weekday":item})
}


func (h *TimetableHandler) PublicationImpact(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	versionID, valid := timetablePathID(c, "versionID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable version ID"}); return }
	var req struct { EffectiveFrom string `json:"effective_from"` }
	if c.ShouldBindJSON(&req) != nil || strings.TrimSpace(req.EffectiveFrom) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"A valid effective_from date is required"})
		return
	}
	service, supported := h.service.(timetablePublicationManagementService)
	if !supported { c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Timetable publication preview is unavailable"}); return }
	snapshot, err := service.PublicationImpact(timetableOperationContext(c), actor, schoolID, versionID,
		repository.TimetablePublicationImpactInput{EffectiveFrom:req.EffectiveFrom, Reason:"Publication impact preview"})
	if err != nil { timetableError(c, err, "Timetable publication preview"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","preview":snapshot})
}

func (h *TimetableHandler) ScheduleVersionPublication(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	versionID, valid := timetablePathID(c, "versionID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable version ID"}); return }
	var req struct {
		EffectiveFrom string `json:"effective_from"`
		Reason string `json:"reason"`
	}
	if c.ShouldBindJSON(&req) != nil || strings.TrimSpace(req.EffectiveFrom) == "" || strings.TrimSpace(req.Reason) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"A valid effective_from date and reason are required"})
		return
	}
	service, supported := h.service.(timetablePublicationScheduleService)
	if !supported { c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Scheduled timetable publication is unavailable"}); return }
	result, err := service.ScheduleVersionPublication(timetableOperationContext(c), actor, schoolID, versionID, req.EffectiveFrom, req.Reason)
	if errors.Is(err, repository.ErrTimetablePublicationBlocked) && result != nil && result.Impact != nil {
		c.JSON(http.StatusConflict, gin.H{"status":"error","code":"timetable_publication_conflict","message":"This timetable cannot be scheduled because its publication preview contains conflicts or blockers.","impact":result.Impact})
		return
	}
	if err != nil { timetableError(c, err, "Timetable publication schedule"); return }
	c.JSON(http.StatusCreated, gin.H{"status":"success","schedule":result.Schedule,"impact":result.Impact,"message":"Timetable publication scheduled successfully"})
}

func (h *TimetableHandler) ListVersionPublicationSchedules(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	versionID, valid := timetablePathID(c, "versionID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable version ID"}); return }
	service, supported := h.service.(timetablePublicationScheduleService)
	if !supported { c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Scheduled timetable publication is unavailable"}); return }
	items, err := service.ListVersionPublicationSchedules(timetableOperationContext(c), actor, schoolID, versionID)
	if err != nil { timetableError(c, err, "Timetable publication schedule"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","schedules":items})
}

func (h *TimetableHandler) CancelVersionPublicationSchedule(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	scheduleID, valid := timetablePathID(c, "scheduleID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable publication schedule ID"}); return }
	service, supported := h.service.(timetablePublicationScheduleService)
	if !supported { c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Scheduled timetable publication is unavailable"}); return }
	if err := service.CancelVersionPublicationSchedule(timetableOperationContext(c), actor, schoolID, scheduleID); err != nil {
		timetableError(c, err, "Timetable publication schedule")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status":"success","message":"Timetable publication schedule cancelled"})
}

func (h *TimetableHandler) PublishVersion(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	versionID, valid := timetablePathID(c, "versionID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable version ID"}); return }
	var req struct {
		EffectiveFrom string `json:"effective_from"`
		Reason string `json:"reason"`
	}
	if c.ShouldBindJSON(&req) != nil || strings.TrimSpace(req.EffectiveFrom) == "" || strings.Trim(req.Reason, " ") == "" {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"A valid effective_from date and reason are required"})
		return
	}
	service, supported := h.service.(timetablePublicationManagementService)
	if !supported { c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Timetable publication is unavailable"}); return }
	publication, err := service.PublishVersion(timetableOperationContext(c), actor, schoolID, versionID,
		repository.PublishTimetableVersionInput{EffectiveFrom:req.EffectiveFrom, Reason:req.Reason})
	if err != nil {
		log.Printf("[timetable] PublishVersion failed: school_id=%d actor_id=%d version_id=%d effective_from=%q err=%v",
			schoolID, actor, versionID, req.EffectiveFrom, err)
		timetableError(c, err, "Timetable publication")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"status":"success","publication":publication,"message":"Timetable version published successfully"})
}

func (h *TimetableHandler) ListPublicationAlerts(c *gin.Context) {
	actor,schoolID,ok:=h.ready(c); if !ok { return }
	service,supported:=h.service.(timetablePublicationScheduleService)
	if !supported { c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Timetable alerts are unavailable"}); return }
	items,err:=service.ListTimetablePublicationAlerts(timetableOperationContext(c),actor,schoolID)
	if err!=nil {
		log.Printf("[timetable] ListPublicationAlerts failed: school_id=%d actor_id=%d err=%v",schoolID,actor,err)
		timetableError(c,err,"Timetable publication alert"); return
	}
	c.JSON(http.StatusOK,gin.H{"status":"success","alerts":items})
}

func (h *TimetableHandler) AcknowledgePublicationAlert(c *gin.Context) {
	actor,schoolID,ok:=h.ready(c); if !ok { return }
	alertID,valid:=timetablePathID(c,"alertID")
	if !valid { c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable publication alert ID"}); return }
	service,supported:=h.service.(timetablePublicationScheduleService)
	if !supported { c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Timetable alerts are unavailable"}); return }
	if err:=service.AcknowledgeTimetablePublicationAlert(timetableOperationContext(c),actor,schoolID,alertID);err!=nil {
		timetableError(c,err,"Timetable publication alert"); return
	}
	c.JSON(http.StatusOK,gin.H{"status":"success","message":"Timetable alert acknowledged"})
}

// Parent notification endpoints use an explicit school selector because a
// Parent principal may be linked to multiple schools and has no staff school
// context in the authentication middleware. The database revalidates the
// live guardian/enrollment chain for every request.
func (h *TimetableHandler) ListParentPublicationAlerts(c *gin.Context) {
	principalValue,exists:=c.Get(middleware.ContextPrincipalIDKey)
	principalID,ok:=principalValue.(int64)
	principalType,_:=c.Get(middleware.ContextPrincipalTypeKey)
	schoolID,valid:=timetablePathID(c,"schoolID")
	if !exists || !ok || principalID<=0 || principalType!="parent" || !valid {
		c.JSON(http.StatusForbidden,gin.H{"status":"error","message":"An authenticated Parent account and valid school are required"})
		return
	}
	service,supported:=h.service.(timetablePublicationScheduleService)
	if !supported { c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Timetable alerts are unavailable"}); return }
	items,err:=service.ListTimetablePublicationAlerts(timetableOperationContext(c),principalID,schoolID)
	if err!=nil { timetableError(c,err,"Timetable publication alert"); return }
	c.JSON(http.StatusOK,gin.H{"status":"success","alerts":items})
}

func (h *TimetableHandler) AcknowledgeParentPublicationAlert(c *gin.Context) {
	principalValue,exists:=c.Get(middleware.ContextPrincipalIDKey)
	principalID,ok:=principalValue.(int64)
	principalType,_:=c.Get(middleware.ContextPrincipalTypeKey)
	schoolID,schoolValid:=timetablePathID(c,"schoolID")
	alertID,alertValid:=timetablePathID(c,"alertID")
	if !exists || !ok || principalID<=0 || principalType!="parent" || !schoolValid || !alertValid {
		c.JSON(http.StatusForbidden,gin.H{"status":"error","message":"An authenticated Parent account and valid school/alert are required"})
		return
	}
	service,supported:=h.service.(timetablePublicationScheduleService)
	if !supported { c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Timetable alerts are unavailable"}); return }
	if err:=service.AcknowledgeTimetablePublicationAlert(timetableOperationContext(c),principalID,schoolID,alertID);err!=nil {
		timetableError(c,err,"Timetable publication alert"); return
	}
	c.JSON(http.StatusOK,gin.H{"status":"success","message":"Timetable alert acknowledged"})
}


func (h *TimetableHandler) OpenPublishedEditWorkspace(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	versionID, valid := timetablePathID(c, "versionID")
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable version ID"})
		return
	}
	var req struct { AcademicYearID int64 `json:"academic_year_id"` }
	if c.ShouldBindJSON(&req) != nil || req.AcademicYearID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"A valid academic_year_id is required"})
		return
	}
	service, supported := h.service.(timetablePublishedEditWorkspaceService)
	if !supported {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Published timetable editing is unavailable"})
		return
	}
	workspace, err := service.OpenPublishedEditWorkspace(timetableOperationContext(c), actor, schoolID, req.AcademicYearID, versionID)
	if err != nil {
		log.Printf("[timetable] OpenPublishedEditWorkspace failed: school_id=%d actor_id=%d version_id=%d academic_year_id=%d err=%v", schoolID, actor, versionID, req.AcademicYearID, err)
		timetableError(c, err, "Published timetable edit workspace")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status":"success","workspace":workspace})
}


func (h *TimetableHandler) ReadPublishedEditWorkspace(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	workspaceID := strings.TrimSpace(c.Param("workspaceID"))
	if !timetableWorkspaceUUIDPattern.MatchString(workspaceID) {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable edit workspace ID"})
		return
	}
	service, supported := h.service.(timetablePublishedEditWorkspaceSnapshotService)
	if !supported {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Published timetable editing is unavailable"})
		return
	}
	snapshot, err := service.ReadPublishedEditWorkspace(timetableOperationContext(c), actor, schoolID, workspaceID)
	if err != nil {
		timetableError(c, err, "Published timetable edit workspace")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status":"success","workspace":snapshot.Payload})
}

func (h *TimetableHandler) DiscardPublishedEditWorkspace(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	workspaceID := strings.TrimSpace(c.Param("workspaceID"))
	if !timetableWorkspaceUUIDPattern.MatchString(workspaceID) {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable edit workspace ID"})
		return
	}
	service, supported := h.service.(timetablePublishedEditWorkspaceDiscardService)
	if !supported {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Published timetable editing is unavailable"})
		return
	}
	result, err := service.DiscardPublishedEditWorkspace(timetableOperationContext(c), actor, schoolID, workspaceID)
	if err != nil {
		timetableError(c, err, "Published timetable edit workspace")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status":"success","state":result.State,"closed_at":result.ClosedAt,"message":"Published timetable edit workspace closed. The Published timetable remains unchanged."})
}



func (h *TimetableHandler) MutatePublishedEditWorkspaceConfiguration(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	workspaceID := strings.TrimSpace(c.Param("workspaceID"))
	if !timetableWorkspaceUUIDPattern.MatchString(workspaceID) {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable edit workspace ID"})
		return
	}
	var req struct {
		ExpectedRevision int64 `json:"expected_content_revision"`
		Operation string `json:"operation"`
		TimingSetID int64 `json:"timing_set_id"`
		Name string `json:"name"`
		SortOrder int `json:"sort_order"`
		ISOWeekday int `json:"iso_weekday"`
		DayState string `json:"day_state"`
		WeekdayTimingSetID *int64 `json:"weekday_timing_set_id"`
	}
	if c.ShouldBindJSON(&req) != nil || req.ExpectedRevision <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid workspace configuration mutation payload"})
		return
	}
	input := repository.TimetablePublishedEditWorkspaceConfigurationInput{
		Operation:req.Operation, TimingSetID:req.TimingSetID, Name:req.Name,
		SortOrder:req.SortOrder, ISOWeekday:req.ISOWeekday, DayState:req.DayState,
		WeekdayTimingSetID:req.WeekdayTimingSetID,
	}
	service, supported := h.service.(timetablePublishedEditWorkspaceConfigurationService)
	if !supported {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Published timetable workspace configuration editing is unavailable"})
		return
	}
	item, revision, err := service.MutatePublishedEditWorkspaceConfiguration(
		timetableOperationContext(c), actor, schoolID, workspaceID, req.ExpectedRevision, input)
	if err != nil {
		timetableError(c, err, "Published timetable workspace configuration")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status":"success","item":item,"content_revision":revision})
}

func (h *TimetableHandler) MutatePublishedEditWorkspacePeriod(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	workspaceID := strings.TrimSpace(c.Param("workspaceID"))
	if !timetableWorkspaceUUIDPattern.MatchString(workspaceID) {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable edit workspace ID"})
		return
	}
	var req struct {
		ExpectedRevision int64 `json:"expected_content_revision"`
		Operation string `json:"operation"`
		PeriodID int64 `json:"period_id"`
		TimingSetID int64 `json:"timing_set_id"`
		PeriodNumber int `json:"period_number"`
		Name string `json:"name"`
		StartsAt string `json:"starts_at"`
		EndsAt string `json:"ends_at"`
		IsBreak bool `json:"is_break"`
	}
	if c.ShouldBindJSON(&req) != nil || req.ExpectedRevision <= 0 ||
		(req.Operation != "create" && req.Operation != "update" && req.Operation != "delete") {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid workspace period mutation payload"})
		return
	}
	service, supported := h.service.(timetablePublishedEditWorkspacePeriodService)
	if !supported {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Published timetable workspace editing is unavailable"})
		return
	}
	period, revision, err := service.MutatePublishedEditWorkspacePeriod(
		timetableOperationContext(c), actor, schoolID, workspaceID, req.ExpectedRevision,
		req.Operation, req.PeriodID, req.TimingSetID, req.PeriodNumber, req.Name,
		req.StartsAt, req.EndsAt, req.IsBreak,
	)
	if err != nil {
		timetableError(c, err, "Published timetable workspace period")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status":"success","period":period,"content_revision":revision})
}


type timetablePublishedEditWorkspaceMetadataService interface {
	MutatePublishedEditWorkspaceMetadata(context.Context, int64, int64, string, int64, repository.TimetablePublishedEditWorkspaceMetadata) (json.RawMessage, int64, error)
}

func (h *TimetableHandler) MutatePublishedEditWorkspaceMetadata(c *gin.Context) {
	actor, schoolID, ok := h.ready(c)
	if !ok { return }
	workspaceID := strings.TrimSpace(c.Param("workspaceID"))
	if !timetableWorkspaceUUIDPattern.MatchString(workspaceID) {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid timetable edit workspace ID"})
		return
	}
	var req struct {
		ExpectedRevision int64 `json:"expected_content_revision"`
		Name string `json:"name"`
		StartDate string `json:"start_date"`
		EndDate string `json:"end_date"`
	}
	if c.ShouldBindJSON(&req) != nil || req.ExpectedRevision <= 0 ||
		strings.TrimSpace(req.Name) == "" || len(strings.TrimSpace(req.Name)) > 120 ||
		len(req.StartDate) != 10 || len(req.EndDate) != 10 {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Enter a timetable name, Start Date and End Date"})
		return
	}
	service, supported := h.service.(timetablePublishedEditWorkspaceMetadataService)
	if !supported {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Published timetable workspace metadata editing is unavailable"})
		return
	}
	item, revision, err := service.MutatePublishedEditWorkspaceMetadata(
		timetableOperationContext(c), actor, schoolID, workspaceID, req.ExpectedRevision,
		repository.TimetablePublishedEditWorkspaceMetadata{Name:req.Name,StartDate:req.StartDate,EndDate:req.EndDate},
	)
	if err != nil { timetableError(c, err, "Published timetable workspace metadata"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","item":item,"content_revision":revision})
}

type timetablePublishedEditWorkspaceAllocationService interface {
	MutatePublishedEditWorkspaceAllocation(context.Context,int64,int64,string,int64,repository.TimetablePublishedEditWorkspaceAllocationInput) (json.RawMessage,int64,error)
}

func (h *TimetableHandler) MutatePublishedEditWorkspaceAllocation(c *gin.Context) {
	actor,schoolID,ok:=h.ready(c)
	if !ok { return }
	workspaceID:=strings.TrimSpace(c.Param("workspaceID"))
	if !timetableWorkspaceUUIDPattern.MatchString(workspaceID) {
		c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable edit workspace ID"}); return
	}
	var req struct {
		ExpectedRevision int64 `json:"expected_content_revision"`
		Operation string `json:"operation"`
		EntryID int64 `json:"entry_id"`
		SectionID int64 `json:"section_id"`
		SubjectID int64 `json:"subject_id"`
		TeacherPrincipalID int64 `json:"teacher_principal_id"`
		TeacherSubjectAssignmentID int64 `json:"teacher_subject_assignment_id"`
		PeriodID int64 `json:"period_id"`
		DayOfWeek int `json:"day_of_week"`
		Room *string `json:"room"`
	}
	if c.ShouldBindJSON(&req)!=nil || req.ExpectedRevision<=0 ||
		(req.Operation!="create" && req.Operation!="update" && req.Operation!="delete") {
		c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable allocation mutation"}); return
	}
	if req.Operation!="delete" && (req.SectionID<=0 || req.SubjectID<=0 || req.TeacherPrincipalID<=0 ||
		req.TeacherSubjectAssignmentID<=0 || req.PeriodID<=0 || req.DayOfWeek<1 || req.DayOfWeek>7) {
		c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Select class, subject, assigned teacher, period and weekday"}); return
	}
	if (req.Operation=="update" || req.Operation=="delete") && req.EntryID<=0 {
		c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Allocation ID is required"}); return
	}
	service,supported:=h.service.(timetablePublishedEditWorkspaceAllocationService)
	if !supported {
		c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Published timetable allocation editing is unavailable"}); return
	}
	item,revision,err:=service.MutatePublishedEditWorkspaceAllocation(
		timetableOperationContext(c),actor,schoolID,workspaceID,req.ExpectedRevision,
		repository.TimetablePublishedEditWorkspaceAllocationInput{
			Operation:req.Operation,EntryID:req.EntryID,SectionID:req.SectionID,SubjectID:req.SubjectID,
			TeacherPrincipalID:req.TeacherPrincipalID,TeacherSubjectAssignmentID:req.TeacherSubjectAssignmentID,
			PeriodID:req.PeriodID,DayOfWeek:req.DayOfWeek,Room:req.Room,
		},
	)
	if err!=nil { timetableError(c,err,"Published timetable allocation"); return }
	c.JSON(http.StatusOK,gin.H{"status":"success","allocation":item,"content_revision":revision})
}

type timetablePublishedEditWorkspaceApplyService interface {
	PublishedEditWorkspaceImpact(context.Context,int64,int64,string,int64,string)(*repository.TimetablePublishedEditWorkspaceImpact,error)
	ApplyPublishedEditWorkspace(context.Context,int64,int64,string,repository.TimetablePublishedEditWorkspaceApplyInput)(*repository.TimetablePublishedEditWorkspaceApplyResult,error)
}

func (h *TimetableHandler) PreviewPublishedEditWorkspaceApply(c *gin.Context) {
	actor,schoolID,ok:=h.ready(c);if !ok{return}
	workspaceID:=strings.TrimSpace(c.Param("workspaceID"))
	if !timetableWorkspaceUUIDPattern.MatchString(workspaceID){c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable edit workspace ID"});return}
	var req struct {
		ExpectedRevision int64 `json:"expected_content_revision"`
		EffectiveFrom string `json:"effective_from"`
	}
	if c.ShouldBindJSON(&req)!=nil || req.ExpectedRevision<=0 || strings.TrimSpace(req.EffectiveFrom)=="" {
		c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"A valid content revision and effective_from date are required"});return
	}
	service,supported:=h.service.(timetablePublishedEditWorkspaceApplyService)
	if !supported{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Published timetable replacement preview is unavailable"});return}
	preview,err:=service.PublishedEditWorkspaceImpact(timetableOperationContext(c),actor,schoolID,workspaceID,req.ExpectedRevision,req.EffectiveFrom)
	if err!=nil{timetableError(c,err,"Published timetable replacement preview");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","preview":preview})
}

func (h *TimetableHandler) ApplyPublishedEditWorkspace(c *gin.Context) {
	actor,schoolID,ok:=h.ready(c);if !ok{return}
	workspaceID:=strings.TrimSpace(c.Param("workspaceID"))
	if !timetableWorkspaceUUIDPattern.MatchString(workspaceID){c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid timetable edit workspace ID"});return}
	var req struct {
		ExpectedRevision int64 `json:"expected_content_revision"`
		EffectiveFrom string `json:"effective_from"`
		Reason string `json:"reason"`
	}
	if c.ShouldBindJSON(&req)!=nil || req.ExpectedRevision<=0 || strings.TrimSpace(req.EffectiveFrom)=="" {
		c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"A valid content revision and effective_from date are required"});return
	}
	reason:=strings.TrimSpace(req.Reason)
	if reason==""{reason="Published timetable edited and applied through SchoolDesk."}
	service,supported:=h.service.(timetablePublishedEditWorkspaceApplyService)
	if !supported{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Published timetable Apply is unavailable"});return}
	result,err:=service.ApplyPublishedEditWorkspace(timetableOperationContext(c),actor,schoolID,workspaceID,
		repository.TimetablePublishedEditWorkspaceApplyInput{ExpectedRevision:req.ExpectedRevision,EffectiveFrom:req.EffectiveFrom,Reason:reason})
	if err!=nil{timetableError(c,err,"Published timetable Apply");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","result":result,"message":"Published timetable updated successfully"})
}
