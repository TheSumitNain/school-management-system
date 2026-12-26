package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"school-management-system/internal/middleware"
	"school-management-system/internal/repository"
	"school-management-system/internal/services"
	"school-management-system/internal/schooltime"

	"github.com/gin-gonic/gin"
)

type StaffSubstitutionManagementService interface {
	List(context.Context,int64,int64,string,string,int64)([]repository.StaffSubstitution,error)
	Create(context.Context,int64,int64,int64,int64,int64,string,*int64,string)(*repository.StaffSubstitution,error)
	Cancel(context.Context,int64,int64,int64)error
}
type staffSubstitutionPageService interface {
	ListPage(context.Context,int64,int64,string,string,int64,int,int)(repository.StaffSubstitutionPage,error)
}
type staffSubstitutionCandidateService interface {
	EligibleCandidates(context.Context,int64,int64,int64,int64,string)([]repository.StaffSubstitutionCandidate,error)
}
type staffSubstitutionUncoveredService interface {
	MarkUncovered(context.Context,int64,int64,int64,string,string)(*repository.StaffSubstitutionUncoveredPeriod,error)
	ListUncoveredPage(context.Context,int64,int64,string,string,int,int)(repository.StaffSubstitutionUncoveredPage,error)
}
type staffSubstitutionReplacementService interface {
	Replace(context.Context,int64,int64,int64,int64,string)(*repository.StaffSubstitution,error)
}
type StaffSubstitutionHandler struct { service StaffSubstitutionManagementService }
func NewStaffSubstitutionHandler(service StaffSubstitutionManagementService)*StaffSubstitutionHandler{return &StaffSubstitutionHandler{service:service}}
func(h *StaffSubstitutionHandler) ready(c *gin.Context)(int64,int64,bool){
	v,ok:=c.Get(middleware.ContextPrincipalIDKey);actor,aok:=v.(int64)
	v,ok2:=c.Get(middleware.ContextSchoolIDKey);school,sok:=v.(int64)
	if !ok||!ok2||!aok||!sok||actor<=0||school<=0{c.JSON(http.StatusUnauthorized,gin.H{"status":"error","message":"School staff authentication required"});return 0,0,false}
	if h==nil||h.service==nil{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Staff substitution management is unavailable"});return 0,0,false}
	return actor,school,true
}

func staffSubstitutionOperationContext(c *gin.Context) context.Context {
	ctx := c.Request.Context()
	calendar, err := middleware.SchoolCalendarFromContext(c)
	if err != nil {
		return ctx
	}
	operationCtx, err := schooltime.WithCalendar(ctx, calendar)
	if err != nil {
		return ctx
	}
	return operationCtx
}
func staffSubstitutionError(c *gin.Context,err error){
	switch{
	case errors.Is(err,repository.ErrStaffSubstitutionAccessDenied):c.JSON(http.StatusForbidden,gin.H{"status":"error","message":"You are not authorized to manage staff substitutions"})
	case errors.Is(err,repository.ErrStaffSubstitutionNotFound):c.JSON(http.StatusNotFound,gin.H{"status":"error","message":"Staff substitution not found or already cancelled"})
	case errors.Is(err,repository.ErrStaffSubstitutionNotCancellable):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"staff_substitution_completed","message":"Completed substitutions cannot be cancelled; historical coverage is retained."})
	case errors.Is(err,repository.ErrSchoolTimezoneNotConfigured), errors.Is(err,repository.ErrSchoolTimezoneChanged), errors.Is(err,repository.ErrSchoolTimezoneInvalid):
		c.JSON(http.StatusConflict,gin.H{"status":"error","code":"school_timezone_unavailable","message":"Configure the school's timezone or refresh the school session before managing substitutions."})
	case errors.Is(err,repository.ErrStaffSubstitutionUncoveredConflict):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"staff_substitution_uncovered_conflict","message":"This lesson already has active cover or an open uncovered decision. Refresh the page before continuing."})
	case errors.Is(err,repository.ErrStaffSubstitutionConflict):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"staff_substitution_conflict","message":"The substitute is unavailable because of an existing class, approved leave, or another active coverage assignment in this period. Refresh the timetable and choose another substitute."})
	case errors.Is(err,repository.ErrInvalidStaffSubstitution),errors.Is(err,services.ErrInvalidStaffSubstitution):c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid substitution details. Check the timetable entry, date, staff, leave reference and reason."})
	default:c.JSON(http.StatusInternalServerError,gin.H{"status":"error","message":"Unable to process staff substitution"})
	}
}
func(h *StaffSubstitutionHandler) List(c *gin.Context){
	actor,school,ok:=h.ready(c);if !ok{return}
	from,to:=strings.TrimSpace(c.Query("from_date")),strings.TrimSpace(c.Query("to_date"))
	staffID:=int64(0);if raw:=strings.TrimSpace(c.Query("staff_principal_id"));raw!=""{v,err:=strconv.ParseInt(raw,10,64);if err!=nil||v<=0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid staff_principal_id"});return};staffID=v}
	page,size,ok:=parseStaffPage(c);if !ok{return}
	if svc,ok:=h.service.(staffSubstitutionPageService);ok{
		result,err:=svc.ListPage(c.Request.Context(),actor,school,from,to,staffID,page,size);if err!=nil{staffSubstitutionError(c,err);return}
		if result.Items==nil{result.Items=[]repository.StaffSubstitution{}}
		c.JSON(http.StatusOK,gin.H{"status":"success","substitutions":result.Items,"pagination":gin.H{"page":page,"page_size":size,"total":result.Total}});return
	}
	items,err:=h.service.List(staffSubstitutionOperationContext(c),actor,school,from,to,staffID);if err!=nil{staffSubstitutionError(c,err);return};if items==nil{items=[]repository.StaffSubstitution{}}
	total:=len(items);start:=(page-1)*size;if start>total{start=total};end:=start+size;if end>total{end=total}
	c.JSON(http.StatusOK,gin.H{"status":"success","substitutions":items[start:end],"pagination":gin.H{"page":page,"page_size":size,"total":total}})
}
func(h *StaffSubstitutionHandler) EligibleCandidates(c *gin.Context){
	actor,school,ok:=h.ready(c);if !ok{return}
	entryID,err:=strconv.ParseInt(strings.TrimSpace(c.Query("timetable_entry_id")),10,64)
	coverDate:=strings.TrimSpace(c.Query("cover_date"))
	if err!=nil||entryID<=0||coverDate==""{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"A valid timetable_entry_id and cover_date are required"});return}
	svc,ok:=h.service.(staffSubstitutionCandidateService)
	if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Eligible substitute lookup is unavailable"});return}
	excludeID:=int64(0)
	if raw:=strings.TrimSpace(c.Query("exclude_substitution_id"));raw!=""{
		excludeID,err=strconv.ParseInt(raw,10,64)
		if err!=nil||excludeID<0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid exclude_substitution_id"});return}
	}
	items,err:=svc.EligibleCandidates(staffSubstitutionOperationContext(c),actor,school,entryID,excludeID,coverDate)
	if err!=nil{staffSubstitutionError(c,err);return}
	if items==nil{items=[]repository.StaffSubstitutionCandidate{}}
	c.JSON(http.StatusOK,gin.H{"status":"success","candidates":items})
}

func(h *StaffSubstitutionHandler) Create(c *gin.Context){
	actor,school,ok:=h.ready(c);if !ok{return}
	var req struct{TimetableEntryID int64 `json:"timetable_entry_id"`;OriginalTeacherPrincipalID int64 `json:"original_teacher_principal_id"`;SubstituteTeacherPrincipalID int64 `json:"substitute_teacher_principal_id"`;CoverDate string `json:"cover_date"`;ApprovedLeaveRequestID *int64 `json:"approved_leave_request_id"`;Reason string `json:"reason"`}
	if c.ShouldBindJSON(&req)!=nil{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid substitution payload"});return}
	item,err:=h.service.Create(staffSubstitutionOperationContext(c),actor,school,req.TimetableEntryID,req.OriginalTeacherPrincipalID,req.SubstituteTeacherPrincipalID,req.CoverDate,req.ApprovedLeaveRequestID,req.Reason)
	if err!=nil{staffSubstitutionError(c,err);return};if item==nil{c.JSON(http.StatusInternalServerError,gin.H{"status":"error","message":"Unable to create staff substitution"});return}
	c.JSON(http.StatusCreated,gin.H{"status":"success","substitution":item})
}

func(h *StaffSubstitutionHandler) Replace(c *gin.Context){
	actor,school,ok:=h.ready(c);if !ok{return}
	id,err:=strconv.ParseInt(c.Param("substitutionID"),10,64)
	if err!=nil||id<=0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid substitution ID"});return}
	var req struct{SubstituteTeacherPrincipalID int64 `json:"substitute_teacher_principal_id"`;Reason string `json:"reason"`}
	if c.ShouldBindJSON(&req)!=nil{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid replacement payload"});return}
	svc,ok:=h.service.(staffSubstitutionReplacementService)
	if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Substitution replacement is unavailable"});return}
	item,err:=svc.Replace(staffSubstitutionOperationContext(c),actor,school,id,req.SubstituteTeacherPrincipalID,req.Reason)
	if err!=nil{staffSubstitutionError(c,err);return}
	if item==nil{c.JSON(http.StatusInternalServerError,gin.H{"status":"error","message":"Unable to replace staff substitution"});return}
	c.JSON(http.StatusCreated,gin.H{"status":"success","substitution":item})
}

func(h *StaffSubstitutionHandler) Cancel(c *gin.Context){
	actor,school,ok:=h.ready(c);if !ok{return};id,err:=strconv.ParseInt(c.Param("substitutionID"),10,64)
	if err!=nil||id<=0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid substitution ID"});return}
	if err=h.service.Cancel(staffSubstitutionOperationContext(c),actor,school,id);err!=nil{staffSubstitutionError(c,err);return}
	c.JSON(http.StatusOK,gin.H{"status":"success","message":"Substitution cancelled; history has been retained"})
}

func (h *StaffSubstitutionHandler) MarkUncovered(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	var req struct {
		TimetableEntryID int64 `json:"timetable_entry_id"`
		CoverDate string `json:"cover_date"`
		Reason string `json:"reason"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid uncovered-period payload"})
		return
	}
	svc, ok := h.service.(staffSubstitutionUncoveredService)
	if !ok {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Uncovered-period decisions are unavailable"})
		return
	}
	item, err := svc.MarkUncovered(staffSubstitutionOperationContext(c), actor, school, req.TimetableEntryID, req.CoverDate, req.Reason)
	if err != nil { staffSubstitutionError(c, err); return }
	if item == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status":"error","message":"Unable to record uncovered-period decision"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"status":"success","uncovered_period":item})
}

func (h *StaffSubstitutionHandler) ListUncovered(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	from, to := strings.TrimSpace(c.Query("from_date")), strings.TrimSpace(c.Query("to_date"))
	page, size, ok := parseStaffPage(c)
	if !ok { return }
	svc, ok := h.service.(staffSubstitutionUncoveredService)
	if !ok {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Uncovered-period history is unavailable"})
		return
	}
	result, err := svc.ListUncoveredPage(c.Request.Context(), actor, school, from, to, page, size)
	if err != nil { staffSubstitutionError(c, err); return }
	if result.Items == nil { result.Items = []repository.StaffSubstitutionUncoveredPeriod{} }
	c.JSON(http.StatusOK, gin.H{"status":"success","uncovered_periods":result.Items,"pagination":gin.H{"page":page,"page_size":size,"total":result.Total}})
}
