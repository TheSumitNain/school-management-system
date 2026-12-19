package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"school-management-system/internal/middleware"
	"school-management-system/internal/repository"
	"school-management-system/internal/schooltime"

	"github.com/gin-gonic/gin"
)

func academicOperationContext(c *gin.Context) context.Context {
	ctx := c.Request.Context()
	if calendar, err := middleware.SchoolCalendarFromContext(c); err == nil {
		if operationCtx, contextErr := schooltime.WithCalendar(ctx, calendar); contextErr == nil { return operationCtx }
	}
	return ctx
}

type AcademicManagementService interface {
	ListAcademicYears(context.Context,int64,int64)([]repository.AcademicYear,error)
	SaveAcademicYear(context.Context,int64,int64,int64,string,time.Time,time.Time,string,bool)(*repository.AcademicYear,error)
	ListClasses(context.Context,int64,int64)([]repository.AcademicClass,error)
	SaveClass(context.Context,int64,int64,int64,string,int,bool)(*repository.AcademicClass,error)
	ListSections(context.Context,int64,int64,int64)([]repository.AcademicSection,error)
	SaveSection(context.Context,int64,int64,int64,int64,int64,string,int,bool)(*repository.AcademicSection,error)
	ListSubjects(context.Context,int64,int64)([]repository.AcademicSubject,error)
	SaveSubject(context.Context,int64,int64,int64,string,*string,bool)(*repository.AcademicSubject,error)
	ListEligibleTeachers(context.Context,int64,int64)([]repository.EligibleTeacher,error)
	ListTeacherSubjectAssignments(context.Context,int64,int64,int64,int64)([]repository.TeacherSubjectAssignment,error)
	CreateTeacherSubjectAssignment(context.Context,int64,int64,int64,int64,int64,int64)(*repository.TeacherSubjectAssignment,error)
	RevokeTeacherSubjectAssignment(context.Context,int64,int64,int64)error
	ListClassInchargeAssignments(context.Context,int64,int64,int64)([]repository.ClassInchargeAssignment,error)
	CreateClassInchargeAssignment(context.Context,int64,int64,int64,int64,int64)(*repository.ClassInchargeAssignment,error)
	RevokeClassInchargeAssignment(context.Context,int64,int64,int64)error
	ListStudentEnrollments(context.Context,int64,int64,int64,int64)([]repository.StudentEnrollment,error)
	ListStudentEnrollmentDirectory(context.Context,int64,int64,int64,int,int)([]repository.StudentEnrollment,int64,error)
	ListSectionClassCurricula(context.Context,int64,int64,int64,int64,int64)([]repository.ClassCurriculum,error)
	SaveSectionClassCurriculum(context.Context,int64,int64,int64,int64,int64,[]repository.CurriculumOptionalGroupInput,[]repository.CurriculumSubjectInput)(*repository.ClassCurriculum,error)
	SaveSectionClassCurriculumWithConfirmations(context.Context,int64,int64,int64,int64,int64,[]repository.CurriculumOptionalGroupInput,[]repository.CurriculumSubjectInput,[]repository.CurriculumRemovalConfirmation)(*repository.ClassCurriculum,error)
	PreviewSectionCurriculumRemoval(context.Context,int64,int64,int64,int64,int64,[]int64)([]repository.CurriculumRemovalImpact,error)
	GetStudentEnrollmentCurriculum(context.Context,int64,int64,int64)(*repository.StudentEnrollmentCurriculum,error)
	SaveStudentEnrollmentSubjects(context.Context,int64,int64,int64,int64,[]int64)(*repository.StudentEnrollmentCurriculum,error)
	CreateStudentEnrollment(context.Context,int64,int64,int64,int64,int64,*string,string,time.Time,time.Time)(*repository.StudentEnrollment,error)
	PromoteStudentEnrollment(context.Context,int64,int64,int64,int64,int64,*string,string,time.Time,time.Time)(*repository.StudentEnrollment,error)
	CreateStudentAdmission(context.Context,int64,int64,string,string,int64,int64,*string,time.Time)(*repository.StudentAdmissionResult,error)
	ListStudentLocations(context.Context,int64,int64,*int64,string,string)([]repository.StudentLocation,error)
	CreateStudentLocation(context.Context,int64,int64,*int64,string,string,string,*string)(*repository.StudentLocation,error)
	DeactivateStudentLocation(context.Context,int64,int64,int64)(*repository.StudentLocation,error)
	ListStudentAddresses(context.Context,int64,int64,int64)([]repository.StudentAddress,error)
	SaveStudentAddress(context.Context,int64,int64,int64,string,*string,*string,*string,*string,*string,*int64,bool)(*repository.StudentAddress,error)
	GetStudentContactDetails(context.Context,int64,int64,int64)(*repository.StudentContactDetails,error)
	SaveStudentContactDetails(context.Context,int64,int64,int64,*string,*string,*string)(*repository.StudentContactDetails,error)
	GetStudentBasicDetails(context.Context,int64,int64,int64)(*repository.StudentBasicDetails,error)
	SaveStudentBasicDetails(context.Context,int64,int64,int64,*time.Time,*string,*string,*string,*string,*string,*bool,*string)(*repository.StudentBasicDetails,error)
	GetStudentMedicalDetails(context.Context,int64,int64,int64)(*repository.StudentMedicalDetails,error)
	SaveStudentMedicalDetails(context.Context,int64,int64,int64,*string,*string,*string,*string,*string)(*repository.StudentMedicalDetails,error)
	GetStudentPhysicalDetails(context.Context,int64,int64,int64)(*repository.StudentPhysicalDetails,error)
	SaveStudentPhysicalDetails(context.Context,int64,int64,int64,*float64,*float64,*time.Time,*string,*string)(*repository.StudentPhysicalDetails,error)
	ListStudents(context.Context,int64,int64,int64,string,string,int,int)([]repository.StudentProfile,int64,error)
	GetStudent(context.Context,int64,int64,int64)(*repository.StudentProfile,error)
	CreateStudent(context.Context,int64,int64,string,string)(*repository.StudentProfile,error)
	UpdateStudent(context.Context,int64,int64,int64,string)(*repository.StudentProfile,error)
	ArchiveStudent(context.Context,int64,int64,int64)(*repository.StudentProfile,error)
}

type AcademicHandler struct { service AcademicManagementService }
func NewAcademicHandler(service AcademicManagementService)*AcademicHandler{return &AcademicHandler{service:service}}

func academicActor(c *gin.Context)(int64,int64,bool){
	a,ao:=c.Get(middleware.ContextPrincipalIDKey);s,so:=c.Get(middleware.ContextSchoolIDKey)
	actor,aok:=a.(int64);school,sok:=s.(int64)
	return actor,school,ao&&so&&aok&&sok&&actor>0&&school>0
}
func academicID(c *gin.Context,key string)(int64,bool){v,e:=strconv.ParseInt(c.Param(key),10,64);return v,e==nil&&v>0}
func validateStudentFullNameRequest(c *gin.Context, fullName string) bool {
	length := len([]rune(strings.TrimSpace(fullName)))
	if length < 2 || length > 200 {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Student name must contain 2–200 characters","field_errors":gin.H{"full_name":"Enter a student name containing 2–200 characters."}})
		return false
	}
	return true
}
func academicError(c *gin.Context,err error,resource string){
	switch{
	case errors.Is(err,repository.ErrAcademicAccessDenied):c.JSON(http.StatusForbidden,gin.H{"status":"error","message":"Academic operation is not authorized"})
	case errors.Is(err,repository.ErrAcademicNotFound):c.JSON(http.StatusNotFound,gin.H{"status":"error","message":resource+" not found"})
	case errors.Is(err,repository.ErrTeacherSubjectAssignmentOverlap):c.JSON(http.StatusConflict,gin.H{"status":"error","message":"This teacher already has an overlapping assignment for the selected subject and section","field_errors":gin.H{"teacher_principal_id":"This teacher is already assigned to this subject and section for an overlapping date range."}})
	case errors.Is(err,repository.ErrClassInchargeAssignmentOverlap):c.JSON(http.StatusConflict,gin.H{"status":"error","message":"This section already has an overlapping permanent class in-charge assignment","field_errors":gin.H{"section_id":"This section already has a permanent class in-charge for an overlapping date range."}})
	case errors.Is(err,repository.ErrAcademicAdmissionNumberConflict):c.JSON(http.StatusConflict,gin.H{"status":"error","message":"Admission number is already used in this academic year","field_errors":gin.H{"admission_number":"This admission number is already in use for the selected academic year."}})
	case errors.Is(err,repository.ErrAcademicRollNumberConflict):c.JSON(http.StatusConflict,gin.H{"status":"error","message":"Roll number is already used in this section","field_errors":gin.H{"roll_number":"This roll number is already assigned to an active student in the selected section."}})
	case errors.Is(err,repository.ErrStudentRegistrationNumberConflict):c.JSON(http.StatusConflict,gin.H{"status":"error","message":"School registration number is already used by another student","field_errors":gin.H{"school_registration_number":"This registration number is already in use for another student in this school."}})
	case errors.Is(err,repository.ErrPromotionBeforeAttendance):c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Promotion date cannot be earlier than attendance already recorded for this enrollment","field_errors":gin.H{"admission_date":"Choose a promotion date on or after the latest attendance recorded for this enrollment."}})
	case errors.Is(err,repository.ErrSchoolTimezoneNotConfigured), errors.Is(err,repository.ErrSchoolTimezoneChanged), errors.Is(err,repository.ErrSchoolTimezoneInvalid):c.JSON(http.StatusConflict,gin.H{"status":"error","message":"School timezone is not configured or has changed. Resolve the school's timezone before retrying"})
	case errors.Is(err,repository.ErrAdmissionAfterEnrollmentDate):c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Admission date cannot be after the enrollment start date","field_errors":gin.H{"admission_date":"Admission date must be on or before the enrollment start date."}})
	case errors.Is(err,repository.ErrInvalidStudentContactEmail):c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Enter a valid student email address","field_errors":gin.H{"email_address":"Enter a valid email address using one address only."}})
	case errors.Is(err,repository.ErrInvalidStudentDateOfBirth):c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Enter a valid date of birth","field_errors":gin.H{"date_of_birth":"Date of birth must be within the past 130 years and cannot be in the future."}})
	case errors.Is(err,repository.ErrInvalidStudentMeasurementDate):c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Enter a valid measurement date","field_errors":gin.H{"measured_on":"Measurement date is required and cannot be in the future."}})
	case errors.Is(err,repository.ErrCurriculumRemovalConfirmationRequired):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"curriculum_removal_confirmation_required","message":"Review the affected-student count and confirm each removed subject."})
	case errors.Is(err,repository.ErrCurriculumRemovalImpactChanged):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"curriculum_removal_impact_changed","message":"The affected students changed. Review the updated impact before saving again."})
	case errors.Is(err,repository.ErrSectionDeactivationConfirmationRequired):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"section_deactivation_confirmation_required","message":"Review the section dependency impact and confirm before deactivating this section."})
	case errors.Is(err,repository.ErrClassDeactivationConfirmationRequired):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"class_deactivation_confirmation_required","message":"Review the class dependency impact and confirm before deactivating this class."})
	case errors.Is(err,repository.ErrSubjectDeactivationConfirmationRequired):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"subject_deactivation_confirmation_required","message":"Review the affected curriculum, teacher assignments and student selections before deactivating this subject."})
	case errors.Is(err,repository.ErrInactiveSubjectInCurriculum):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"inactive_subject_in_curriculum","message":"This curriculum contains an inactive subject. Update the curriculum before assigning it to a new student enrollment."})
	case errors.Is(err,repository.ErrInactiveSubjectSelection):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"inactive_subject_selection","message":"An inactive subject cannot be newly selected. Keep only existing choices or ask the School Admin to update the curriculum."})
	case errors.Is(err,repository.ErrInactiveSubjectAssignment):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"inactive_subject_assignment","message":"An inactive subject cannot receive a new teacher assignment."})
	case errors.Is(err,repository.ErrTeacherProfileIneligible):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"teacher_profile_ineligible","message":"Only active employees classified as Teaching can receive teacher or class in-charge assignments."})
	case errors.Is(err,repository.ErrAcademicImpactChanged):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"academic_impact_changed","message":"Academic dependencies changed after preview. Review the updated impact before confirming again."})
	case errors.Is(err,repository.ErrTimetableAssignmentEndDateMustBeToday):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"timetable_assignment_end_date_must_be_today","message":"Because weekly timetable entries have no occurrence dates, resolve them only when the assignment ends effective today."})
	case errors.Is(err,repository.ErrTimetablePublishedVersionImmutable):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"published_timetable_revision_required","message":"This assignment is linked to a published timetable. Publish a revised timetable before changing its recurring entry."})
	case errors.Is(err,repository.ErrTimetableTeacherConflict), errors.Is(err,repository.ErrTimetableSectionConflict), errors.Is(err,repository.ErrTimetableConflict):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"timetable_conflict","message":"The timetable has a slot conflict. No assignment or timetable changes were saved."})
	case errors.Is(err,repository.ErrTimetableAccessDenied):c.JSON(http.StatusForbidden,gin.H{"status":"error","message":"Timetable changes are not authorized"})
	case errors.Is(err,repository.ErrCurriculumSubjectRuleConflict):c.JSON(http.StatusConflict,gin.H{"status":"error","code":"curriculum_subject_rule_conflict","message":"This edit would invalidate existing student subject choices. Keep the current subject/group rules or remove the subject with confirmation first."})
	case errors.Is(err,repository.ErrAcademicConflict):c.JSON(http.StatusConflict,gin.H{"status":"error","message":resource+" conflicts with an existing record"})
	case errors.Is(err,repository.ErrInvalidAcademicInput):c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid academic data"})
	default:c.JSON(http.StatusInternalServerError,gin.H{"status":"error","message":"Unable to process "+strings.ToLower(resource)+" request"})
	}
}
func(h *AcademicHandler) ready(c *gin.Context)(int64,int64,bool){
	actor,school,ok:=academicActor(c);if !ok{c.JSON(http.StatusUnauthorized,gin.H{"status":"error","message":"School staff authentication required"});return 0,0,false}
	if h==nil||h.service==nil{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Academic management is unavailable"});return 0,0,false}
	return actor,school,true
}

func(h *AcademicHandler) ListAcademicYears(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return};items,err:=h.service.ListAcademicYears(academicOperationContext(c),a,s);if err!=nil{academicError(c,err,"Academic year");return};c.JSON(http.StatusOK,gin.H{"status":"success","academic_years":items})
}
func(h *AcademicHandler) SaveAcademicYear(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return};var id int64
	if c.Param("yearID")!=""{var valid bool;id,valid=academicID(c,"yearID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid academic year ID"});return}}
	var req struct{Name string `json:"name"`;StartsOn string `json:"starts_on"`;EndsOn string `json:"ends_on"`;Status string `json:"status"`;IsCurrent bool `json:"is_current"`}
	if c.ShouldBindJSON(&req)!=nil{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid request body"});return};if len([]rune(strings.TrimSpace(req.Name)))<4||len([]rune(strings.TrimSpace(req.Name)))>80{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Academic year name must contain 4–80 characters","field_errors":gin.H{"name":"Enter an academic year name containing 4–80 characters."}});return}
	start,e1:=time.Parse("2006-01-02",req.StartsOn);end,e2:=time.Parse("2006-01-02",req.EndsOn)
	if e1!=nil||e2!=nil{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Dates must use YYYY-MM-DD"});return}
	v,err:=h.service.SaveAcademicYear(academicOperationContext(c),a,s,id,req.Name,start,end,req.Status,req.IsCurrent);if err!=nil{academicError(c,err,"Academic year");return}
	code:=http.StatusOK;if id==0{code=http.StatusCreated};c.JSON(code,gin.H{"status":"success","academic_year":v})
}
func(h *AcademicHandler) ListClasses(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return};items,err:=h.service.ListClasses(academicOperationContext(c),a,s);if err!=nil{academicError(c,err,"Class");return};c.JSON(http.StatusOK,gin.H{"status":"success","classes":items})
}
func(h *AcademicHandler) PreviewClassDeactivation(c *gin.Context) {
	actor,school,ok:=h.ready(c);if !ok{return}
	classID,valid:=academicID(c,"classID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid class ID"});return}
	previewer,ok:=h.service.(interface{PreviewClassDeactivation(context.Context,int64,int64,int64)(*repository.ClassDeactivationImpact,error)})
	if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Class dependency preview is unavailable"});return}
	impact,err:=previewer.PreviewClassDeactivation(academicOperationContext(c),actor,school,classID)
	if err!=nil{academicError(c,err,"Class");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","impact":impact})
}
func(h *AcademicHandler) SaveClass(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return};var id int64;if c.Param("classID")!=""{var valid bool;id,valid=academicID(c,"classID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid class ID"});return}}
	var req struct{Name string `json:"name"`;DisplayOrder int `json:"display_order"`;IsActive *bool `json:"is_active"`;ImpactFingerprint string `json:"impact_fingerprint"`}
	if c.ShouldBindJSON(&req)!=nil{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid request body"});return};if n:=len([]rune(strings.TrimSpace(req.Name)));n<2||n>100{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Class name must contain 2–100 characters","field_errors":gin.H{"name":"Enter a class name containing 2–100 characters."}});return};active:=true;if req.IsActive!=nil{active=*req.IsActive}
	var v *repository.AcademicClass
	var err error
	if !active && id>0 && strings.TrimSpace(req.ImpactFingerprint)!="" {
		if saver,ok:=h.service.(interface{SaveClassWithDeactivationConfirmation(context.Context,int64,int64,int64,string,int,string)(*repository.AcademicClass,error)});ok { v,err=saver.SaveClassWithDeactivationConfirmation(academicOperationContext(c),a,s,id,req.Name,req.DisplayOrder,req.ImpactFingerprint) } else { err=repository.ErrAcademicAccessDenied }
	}else{ v,err=h.service.SaveClass(academicOperationContext(c),a,s,id,req.Name,req.DisplayOrder,active) }
	if err!=nil{academicError(c,err,"Class");return};code:=http.StatusOK;if id==0{code=http.StatusCreated};c.JSON(code,gin.H{"status":"success","class":v})
}
func(h *AcademicHandler) ListSections(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return};yearID:=int64(0);if c.Query("academic_year_id")!=""{v,e:=strconv.ParseInt(c.Query("academic_year_id"),10,64);if e!=nil||v<=0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid academic_year_id"});return};yearID=v}
	items,err:=h.service.ListSections(academicOperationContext(c),a,s,yearID);if err!=nil{academicError(c,err,"Section");return};c.JSON(http.StatusOK,gin.H{"status":"success","sections":items})
}
func(h *AcademicHandler) PreviewSectionDeactivation(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	sectionID, valid := academicID(c, "sectionID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid section ID"}); return }
	previewer, ok := h.service.(interface {
		PreviewSectionDeactivation(context.Context, int64, int64, int64) (*repository.SectionDeactivationImpact, error)
	})
	if !ok { c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Section dependency preview is unavailable"}); return }
	impact, err := previewer.PreviewSectionDeactivation(academicOperationContext(c), actor, school, sectionID)
	if err != nil { academicError(c, err, "Section"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","impact":impact})
}

func(h *AcademicHandler) SaveSection(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return};var id int64;if c.Param("sectionID")!=""{var valid bool;id,valid=academicID(c,"sectionID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid section ID"});return}}
	var req struct{AcademicYearID int64 `json:"academic_year_id"`;ClassID int64 `json:"class_id"`;Name string `json:"name"`;Medium *string `json:"medium"`;DisplayOrder int `json:"display_order"`;IsActive *bool `json:"is_active"`;ImpactFingerprint string `json:"impact_fingerprint"`}
	if c.ShouldBindJSON(&req)!=nil{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid request body"});return};if n:=len([]rune(strings.TrimSpace(req.Name)));n<1||n>40{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Section name must contain 1–40 characters","field_errors":gin.H{"name":"Enter a section name containing 1–40 characters."}});return};active:=true;if req.IsActive!=nil{active=*req.IsActive}
	var v *repository.AcademicSection
	var err error
	if !active && id>0 && strings.TrimSpace(req.ImpactFingerprint)!="" {
		if saver,ok:=h.service.(interface{SaveSectionWithDeactivationConfirmation(context.Context,int64,int64,int64,int64,int64,string,*string,int,string)(*repository.AcademicSection,error)});ok {
			v,err=saver.SaveSectionWithDeactivationConfirmation(academicOperationContext(c),a,s,id,req.AcademicYearID,req.ClassID,req.Name,req.Medium,req.DisplayOrder,req.ImpactFingerprint)
		}else{err=repository.ErrAcademicAccessDenied}
	}else if saver,ok:=h.service.(interface{SaveSectionWithMedium(context.Context,int64,int64,int64,int64,int64,string,*string,int,bool)(*repository.AcademicSection,error)});ok{
		v,err=saver.SaveSectionWithMedium(academicOperationContext(c),a,s,id,req.AcademicYearID,req.ClassID,req.Name,req.Medium,req.DisplayOrder,active)
	}else if req.Medium==nil||strings.TrimSpace(*req.Medium)==""{
		v,err=h.service.SaveSection(academicOperationContext(c),a,s,id,req.AcademicYearID,req.ClassID,req.Name,req.DisplayOrder,active)
	}else{err=repository.ErrInvalidAcademicInput}
	if err!=nil{academicError(c,err,"Section");return};code:=http.StatusOK;if id==0{code=http.StatusCreated};c.JSON(code,gin.H{"status":"success","section":v})
}
func(h *AcademicHandler) ListSubjects(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return};items,err:=h.service.ListSubjects(academicOperationContext(c),a,s);if err!=nil{academicError(c,err,"Subject");return};c.JSON(http.StatusOK,gin.H{"status":"success","subjects":items})
}
func(h *AcademicHandler) PreviewSubjectDeactivation(c *gin.Context) {
	actor,school,ok:=h.ready(c);if !ok{return}
	subjectID,valid:=academicID(c,"subjectID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid subject ID"});return}
	previewer,ok:=h.service.(interface{PreviewSubjectDeactivation(context.Context,int64,int64,int64)(*repository.SubjectDeactivationImpact,error)})
	if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Subject dependency preview is unavailable"});return}
	impact,err:=previewer.PreviewSubjectDeactivation(academicOperationContext(c),actor,school,subjectID)
	if err!=nil{academicError(c,err,"Subject");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","impact":impact})
}
func(h *AcademicHandler) SaveSubject(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return};var id int64
	if c.Param("subjectID")!=""{var valid bool;id,valid=academicID(c,"subjectID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid subject ID"});return}}
	var req struct{Name string `json:"name"`;Code *string `json:"subject_code"`;IsActive *bool `json:"is_active"`;ImpactFingerprint string `json:"impact_fingerprint"`}
	if c.ShouldBindJSON(&req)!=nil{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid request body"});return}
	if n:=len([]rune(strings.TrimSpace(req.Name)));n<2||n>120{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Subject name must contain 2–120 characters","field_errors":gin.H{"name":"Enter a subject name containing 2–120 characters."}});return}
	active:=true;if req.IsActive!=nil{active=*req.IsActive}
	var v *repository.AcademicSubject;var err error
	if !active&&id>0&&strings.TrimSpace(req.ImpactFingerprint)!="" {
		if saver,ok:=h.service.(interface{SaveSubjectWithDeactivationConfirmation(context.Context,int64,int64,int64,string,*string,string)(*repository.AcademicSubject,error)});ok {
			v,err=saver.SaveSubjectWithDeactivationConfirmation(academicOperationContext(c),a,s,id,req.Name,req.Code,req.ImpactFingerprint)
		}else{err=repository.ErrAcademicAccessDenied}
	}else{v,err=h.service.SaveSubject(academicOperationContext(c),a,s,id,req.Name,req.Code,active)}
	if err!=nil{academicError(c,err,"Subject");return}
	code:=http.StatusOK;if id==0{code=http.StatusCreated};c.JSON(code,gin.H{"status":"success","subject":v})
}

func queryPositiveID(c *gin.Context,key string)(int64,bool){
	raw:=c.Query(key);if raw==""{return 0,true};v,err:=strconv.ParseInt(raw,10,64);return v,err==nil&&v>0
}

func(h *AcademicHandler) ListEligibleTeachers(c *gin.Context) {
	a, s, ok := h.ready(c)
	if !ok { return }
	items, err := h.service.ListEligibleTeachers(academicOperationContext(c), a, s)
	if err != nil { academicError(c, err, "Teacher"); return }
	c.JSON(http.StatusOK, gin.H{"status": "success", "teachers": items})
}

func (h *AcademicHandler) ReviewTeacherSubjectQualification(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	teacherID, validTeacher := queryPositiveID(c, "teacher_principal_id")
	subjectID, validSubject := queryPositiveID(c, "subject_id")
	if !validTeacher || !validSubject {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"A valid teacher and subject are required"})
		return
	}
	reviewer, ok := h.service.(interface {
		ReviewTeacherSubjectQualification(context.Context, int64, int64, int64, int64) (*repository.TeacherSubjectQualificationReview, error)
	})
	if !ok {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"Qualification review is unavailable"})
		return
	}
	review, err := reviewer.ReviewTeacherSubjectQualification(academicOperationContext(c), actor, school, teacherID, subjectID)
	if err != nil { academicError(c, err, "Teacher qualification"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","review":review})
}

func(h *AcademicHandler) ListTeacherSubjectAssignments(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return}
	yearID,valid:=queryPositiveID(c,"academic_year_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid academic_year_id"});return}
	sectionID,valid:=queryPositiveID(c,"section_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid section_id"});return}
	subjectID,valid:=queryPositiveID(c,"subject_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid subject_id"});return}
	teacherID,valid:=queryPositiveID(c,"teacher_principal_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid teacher_principal_id"});return}
	// Preserve the legacy teacher-scoped profile lookup contract.
	if teacherID>0 {
		items,err:=h.service.ListTeacherSubjectAssignments(academicOperationContext(c),a,s,yearID,sectionID);if err!=nil{academicError(c,err,"Teacher assignment");return}
		filtered:=make([]repository.TeacherSubjectAssignment,0);for _,item:=range items{if item.TeacherPrincipalID==teacherID&&(subjectID==0||item.SubjectID==subjectID){filtered=append(filtered,item)}}
		c.JSON(http.StatusOK,gin.H{"status":"success","assignments":filtered});return
	}
	limit,offset:=0,0
	if raw:=c.Query("limit");raw!=""{v,e:=strconv.Atoi(raw);if e!=nil||v<1||v>100{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid limit"});return};limit=v}
	if raw:=c.Query("offset");raw!=""{v,e:=strconv.Atoi(raw);if e!=nil||v<0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid offset"});return};offset=v}
	if limit==0 {
		items,err:=h.service.ListTeacherSubjectAssignments(academicOperationContext(c),a,s,yearID,sectionID);if err!=nil{academicError(c,err,"Teacher assignment");return}
		if subjectID>0{filtered:=make([]repository.TeacherSubjectAssignment,0);for _,item:=range items{if item.SubjectID==subjectID{filtered=append(filtered,item)}};items=filtered}
		c.JSON(http.StatusOK,gin.H{"status":"success","assignments":items});return
	}
	pager,ok:=h.service.(interface{ListTeacherSubjectAssignmentsPage(context.Context,int64,int64,int64,int64,int64,int,int)([]repository.TeacherSubjectAssignment,int64,error)})
	if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Assignment pagination is unavailable"});return}
	items,total,err:=pager.ListTeacherSubjectAssignmentsPage(academicOperationContext(c),a,s,yearID,sectionID,subjectID,limit,offset)
	if err!=nil{academicError(c,err,"Teacher assignment");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","assignments":items,"pagination":gin.H{"limit":limit,"offset":offset,"total":total}})
}
func(h *AcademicHandler) CreateTeacherSubjectAssignment(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return}
	var req struct{AcademicYearID int64 `json:"academic_year_id"`;SectionID int64 `json:"section_id"`;SubjectID int64 `json:"subject_id"`;TeacherPrincipalID int64 `json:"teacher_principal_id"`;EffectiveFrom string `json:"effective_from"`;EffectiveTo *string `json:"effective_to"`}
	if c.ShouldBindJSON(&req)!=nil{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid request body"});return}
	from,parseErr:=parseEnrollmentDate(req.EffectiveFrom)
	if parseErr!=nil{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Effective From is required and must be a valid date","field_errors":gin.H{"effective_from":"Select a valid effective start date."}});return}
	var to *time.Time
	if req.EffectiveTo!=nil&&strings.TrimSpace(*req.EffectiveTo)!=""{parsed,err:=parseEnrollmentDate(*req.EffectiveTo);if err!=nil{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Effective To must be a valid date","field_errors":gin.H{"effective_to":"Select a valid effective end date."}});return};to=&parsed;if to.Before(from){c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Effective To cannot be before Effective From","field_errors":gin.H{"effective_to":"End date must be on or after the start date."}});return}}
	creator,ok:=h.service.(interface{CreateTeacherSubjectAssignmentWithDates(context.Context,int64,int64,int64,int64,int64,int64,time.Time,*time.Time)(*repository.TeacherSubjectAssignment,error)})
	if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Date-based teacher assignment is unavailable"});return}
	item,err:=creator.CreateTeacherSubjectAssignmentWithDates(academicOperationContext(c),a,s,req.AcademicYearID,req.SectionID,req.SubjectID,req.TeacherPrincipalID,from,to)
	if err!=nil{academicError(c,err,"Teacher assignment");return}
	c.JSON(http.StatusCreated,gin.H{"status":"success","assignment":item})
}
func(h *AcademicHandler) EndTeacherSubjectAssignment(c *gin.Context) {
 a,s,ok:=h.ready(c); if !ok{return}
 id,valid:=academicID(c,"assignmentID"); if !valid { c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid assignment ID"}); return }
 var req struct {
  EffectiveTo string `json:"effective_to"`
  Resolutions []repository.TeacherAssignmentTimetableResolution `json:"resolutions"`
 }
 if c.ShouldBindJSON(&req)!=nil { c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid request body"}); return }
 end,err:=parseEnrollmentDate(req.EffectiveTo)
 if err!=nil { c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Effective To is required and must be a valid date","field_errors":gin.H{"effective_to":"Select a valid end date."}}); return }
 svc,ok:=h.service.(interface {
  EndTeacherSubjectAssignmentWithResolutions(context.Context,int64,int64,int64,time.Time,[]repository.TeacherAssignmentTimetableResolution)(*repository.EndTeacherSubjectAssignmentResult,error)
 })
 if !ok { c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Assignment end operation is unavailable"}); return }
 result,err:=svc.EndTeacherSubjectAssignmentWithResolutions(academicOperationContext(c),a,s,id,end,req.Resolutions)
 if err!=nil { academicError(c,err,"Teacher assignment");return }
 c.JSON(http.StatusOK,gin.H{"status":"success","message":"Teacher assignment ended","result":result})
}

func(h *AcademicHandler) RevokeTeacherSubjectAssignment(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return};id,valid:=academicID(c,"assignmentID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid assignment ID"});return}
	if err:=h.service.RevokeTeacherSubjectAssignment(academicOperationContext(c),a,s,id);err!=nil{academicError(c,err,"Teacher assignment");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","message":"Teacher assignment revoked"})
}
func(h *AcademicHandler) ListClassInchargeAssignments(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return}
	yearID,valid:=queryPositiveID(c,"academic_year_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid academic_year_id"});return}
	teacherID,valid:=queryPositiveID(c,"teacher_principal_id");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid teacher_principal_id"});return}
	if teacherID>0 {
		items,err:=h.service.ListClassInchargeAssignments(academicOperationContext(c),a,s,yearID);if err!=nil{academicError(c,err,"Class in-charge assignment");return}
		filtered:=make([]repository.ClassInchargeAssignment,0);for _,item:=range items{if item.TeacherPrincipalID==teacherID{filtered=append(filtered,item)}}
		c.JSON(http.StatusOK,gin.H{"status":"success","assignments":filtered});return
	}
	limit,offset:=0,0
	if raw:=c.Query("limit");raw!=""{v,e:=strconv.Atoi(raw);if e!=nil||v<1||v>100{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid limit"});return};limit=v}
	if raw:=c.Query("offset");raw!=""{v,e:=strconv.Atoi(raw);if e!=nil||v<0{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid offset"});return};offset=v}
	if limit==0 {
		items,err:=h.service.ListClassInchargeAssignments(academicOperationContext(c),a,s,yearID);if err!=nil{academicError(c,err,"Class in-charge assignment");return}
		c.JSON(http.StatusOK,gin.H{"status":"success","assignments":items});return
	}
	pager,ok:=h.service.(interface{ListClassInchargeAssignmentsPage(context.Context,int64,int64,int64,int,int)([]repository.ClassInchargeAssignment,int64,error)})
	if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Assignment pagination is unavailable"});return}
	items,total,err:=pager.ListClassInchargeAssignmentsPage(academicOperationContext(c),a,s,yearID,limit,offset)
	if err!=nil{academicError(c,err,"Class in-charge assignment");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","assignments":items,"pagination":gin.H{"limit":limit,"offset":offset,"total":total}})
}
func(h *AcademicHandler) CreateClassInchargeAssignment(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return}
	var req struct{
		AcademicYearID int64 `json:"academic_year_id"`
		SectionID int64 `json:"section_id"`
		TeacherPrincipalID int64 `json:"teacher_principal_id"`
		EffectiveFrom string `json:"effective_from"`
		EffectiveTo *string `json:"effective_to"`
	}
	if c.ShouldBindJSON(&req)!=nil{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid request body"});return}
	from,parseErr:=parseEnrollmentDate(req.EffectiveFrom)
	if parseErr!=nil{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Effective From is required and must be a valid date","field_errors":gin.H{"effective_from":"Select a valid effective start date."}});return}
	var to *time.Time
	if req.EffectiveTo!=nil&&strings.TrimSpace(*req.EffectiveTo)!=""{
		parsed,err:=parseEnrollmentDate(*req.EffectiveTo)
		if err!=nil{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Effective To must be a valid date","field_errors":gin.H{"effective_to":"Select a valid effective end date."}});return}
		to=&parsed
		if to.Before(from){c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Effective To cannot be before Effective From","field_errors":gin.H{"effective_to":"End date must be on or after the start date."}});return}
	}
	creator,ok:=h.service.(interface{
		CreateClassInchargeAssignmentWithDates(context.Context,int64,int64,int64,int64,int64,time.Time,*time.Time)(*repository.ClassInchargeAssignment,error)
	})
	if !ok{c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Date-based class in-charge assignment is unavailable"});return}
	item,err:=creator.CreateClassInchargeAssignmentWithDates(academicOperationContext(c),a,s,req.AcademicYearID,req.SectionID,req.TeacherPrincipalID,from,to)
	if err!=nil{academicError(c,err,"Class in-charge assignment");return}
	c.JSON(http.StatusCreated,gin.H{"status":"success","assignment":item})
}
func(h *AcademicHandler) ReplaceClassInchargeAssignment(c *gin.Context) {
	a,s,ok:=h.ready(c); if !ok{return}
	id,valid:=academicID(c,"assignmentID"); if !valid { c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid assignment ID"}); return }
	var req struct { TeacherPrincipalID int64 `json:"teacher_principal_id"`; EffectiveFrom string `json:"effective_from"` }
	if c.ShouldBindJSON(&req)!=nil || req.TeacherPrincipalID<=0 { c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Select a valid replacement teacher"}); return }
	start,err:=parseEnrollmentDate(req.EffectiveFrom)
	if err!=nil { c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Effective From is required and must be a valid date","field_errors":gin.H{"effective_from":"Select a valid start date."}}); return }
	svc,ok:=h.service.(interface{ReplaceClassInchargeAssignment(context.Context,int64,int64,int64,int64,time.Time)(*repository.ClassInchargeAssignment,error)})
	if !ok { c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Class in-charge replacement is unavailable"}); return }
	item,err:=svc.ReplaceClassInchargeAssignment(academicOperationContext(c),a,s,id,req.TeacherPrincipalID,start)
	if err!=nil { academicError(c,err,"Class in-charge replacement"); return }
	c.JSON(http.StatusCreated,gin.H{"status":"success","assignment":item,"message":"Class in-charge replacement saved"})
}

func(h *AcademicHandler) EndClassInchargeAssignment(c *gin.Context) {
 a,s,ok:=h.ready(c); if !ok{return}
 id,valid:=academicID(c,"assignmentID"); if !valid { c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid assignment ID"}); return }
 var req struct { EffectiveTo string `json:"effective_to"` }
 if c.ShouldBindJSON(&req)!=nil { c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid request body"}); return }
 end,err:=parseEnrollmentDate(req.EffectiveTo)
 if err!=nil { c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Effective To is required and must be a valid date","field_errors":gin.H{"effective_to":"Select a valid end date."}}); return }
 svc,ok:=h.service.(interface{EndClassInchargeAssignment(context.Context,int64,int64,int64,time.Time)error})
 if !ok { c.JSON(http.StatusServiceUnavailable,gin.H{"status":"error","message":"Assignment end operation is unavailable"}); return }
 if err=svc.EndClassInchargeAssignment(academicOperationContext(c),a,s,id,end);err!=nil { academicError(c,err,"Class in-charge assignment");return }
 c.JSON(http.StatusOK,gin.H{"status":"success","message":"Class in-charge assignment ended","effective_to":end.Format("2006-01-02")})
}

func(h *AcademicHandler) RevokeClassInchargeAssignment(c *gin.Context){
	a,s,ok:=h.ready(c);if !ok{return};id,valid:=academicID(c,"assignmentID");if !valid{c.JSON(http.StatusBadRequest,gin.H{"status":"error","message":"Invalid assignment ID"});return}
	if err:=h.service.RevokeClassInchargeAssignment(academicOperationContext(c),a,s,id);err!=nil{academicError(c,err,"Class in-charge assignment");return}
	c.JSON(http.StatusOK,gin.H{"status":"success","message":"Class in-charge assignment revoked"})
}

func parseEnrollmentDate(raw string) (time.Time, error) {
	value, err := time.Parse("2006-01-02", strings.TrimSpace(raw))
	if err != nil { return time.Time{}, repository.ErrInvalidAcademicInput }
	return value, nil
}

func (h *AcademicHandler) ListStudentEnrollments(c *gin.Context) {
	actor, school, ok := h.ready(c); if !ok { return }
	yearID, valid := queryPositiveID(c, "academic_year_id"); if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid academic_year_id"}); return }
	items, err := h.service.ListStudentEnrollments(academicOperationContext(c), actor, school, yearID, 0)
	if err != nil { academicError(c, err, "Student enrollment"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","enrollments":items})
}

func (h *AcademicHandler) ListStudentEnrollmentDirectory(c *gin.Context) {
	actor, school, ok := h.ready(c); if !ok { return }
	yearID, valid := queryPositiveID(c, "academic_year_id"); if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid academic_year_id"}); return }
	limit := 20
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 100 { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid limit"}); return }
		limit = parsed
	}
	offset := 0
	if raw := c.Query("offset"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid offset"}); return }
		offset = parsed
	}
	items, total, err := h.service.ListStudentEnrollmentDirectory(academicOperationContext(c), actor, school, yearID, limit, offset)
	if err != nil { academicError(c, err, "Student enrollment"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","enrollments":items,"pagination":gin.H{"limit":limit,"offset":offset,"total":total}})
}

func (h *AcademicHandler) ListStudentEnrollmentHistory(c *gin.Context) {
	actor, school, ok := h.ready(c); if !ok { return }
	studentID, valid := academicID(c, "studentID"); if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid student ID"}); return }
	items, err := h.service.ListStudentEnrollments(academicOperationContext(c), actor, school, 0, studentID)
	if err != nil { academicError(c, err, "Student enrollment"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","enrollments":items})
}

func (h *AcademicHandler) CreateStudentAdmission(c *gin.Context) {
	actor, school, ok := h.ready(c); if !ok { return }
	var req struct {
		FullName string `json:"full_name"`
		AdmissionNumber string `json:"admission_number"`
		AcademicYearID int64 `json:"academic_year_id"`
		SectionID int64 `json:"section_id"`
		RollNumber *string `json:"roll_number"`
		AdmissionDate string `json:"admission_date"`
	}
	if c.ShouldBindJSON(&req) != nil { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid request body"}); return }
	if !validateStudentFullNameRequest(c, req.FullName) { return }
	admissionDate, err := parseEnrollmentDate(req.AdmissionDate)
	if err != nil { academicError(c, err, "Student admission"); return }
	result, err := h.service.CreateStudentAdmission(academicOperationContext(c), actor, school,
		req.FullName, req.AdmissionNumber, req.AcademicYearID, req.SectionID, req.RollNumber, admissionDate)
	if err != nil { academicError(c, err, "Student admission"); return }
	c.JSON(http.StatusCreated, gin.H{"status":"success","student":result.Student,"enrollment":result.Enrollment})
}

func (h *AcademicHandler) CreateStudentEnrollment(c *gin.Context) {
	actor, school, ok := h.ready(c); if !ok { return }
	var req struct {
		StudentID int64 `json:"student_id"`
		AcademicYearID int64 `json:"academic_year_id"`
		SectionID int64 `json:"section_id"`
		RollNumber *string `json:"roll_number"`
		AdmissionNumber string `json:"admission_number"`
		AdmissionDate string `json:"admission_date"`
		EnrolledAt string `json:"enrolled_at"`
	}
	if c.ShouldBindJSON(&req) != nil { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid request body"}); return }
	admissionDate, err := parseEnrollmentDate(req.AdmissionDate); if err != nil { academicError(c, err, "Student enrollment"); return }
	enrolledAt, err := parseEnrollmentDate(req.EnrolledAt); if err != nil { academicError(c, err, "Student enrollment"); return }
	item, err := h.service.CreateStudentEnrollment(academicOperationContext(c), actor, school, req.StudentID, req.AcademicYearID, req.SectionID, req.RollNumber, req.AdmissionNumber, admissionDate, enrolledAt)
	if err != nil { academicError(c, err, "Student enrollment"); return }
	c.JSON(http.StatusCreated, gin.H{"status":"success","enrollment":item})
}

func (h *AcademicHandler) PromoteStudentEnrollment(c *gin.Context) {
	actor, school, ok := h.ready(c); if !ok { return }
	sourceID, valid := academicID(c, "enrollmentID"); if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid enrollment ID"}); return }
	var req struct {
		AcademicYearID int64 `json:"academic_year_id"`
		SectionID int64 `json:"section_id"`
		RollNumber *string `json:"roll_number"`
		AdmissionNumber string `json:"admission_number"`
		AdmissionDate string `json:"admission_date"`
		EnrolledAt string `json:"enrolled_at"`
	}
	if c.ShouldBindJSON(&req) != nil { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid request body"}); return }
	admissionDate, err := parseEnrollmentDate(req.AdmissionDate); if err != nil { academicError(c, err, "Student promotion"); return }
	enrolledAt, err := parseEnrollmentDate(req.EnrolledAt); if err != nil { academicError(c, err, "Student promotion"); return }
	item, err := h.service.PromoteStudentEnrollment(academicOperationContext(c), actor, school, sourceID, req.AcademicYearID, req.SectionID, req.RollNumber, req.AdmissionNumber, admissionDate, enrolledAt)
	if err != nil { academicError(c, err, "Student promotion"); return }
	c.JSON(http.StatusCreated, gin.H{"status":"success","enrollment":item})
}

func (h *AcademicHandler) ListStudentLocations(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	var parentID *int64
	if raw := c.Query("parent_id"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || value <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid parent location ID"})
			return
		}
		parentID = &value
	}
	items, err := h.service.ListStudentLocations(academicOperationContext(c), actor, school, parentID, c.Query("level"), c.Query("q"))
	if err != nil { academicError(c, err, "Student location"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","locations":items})
}

func (h *AcademicHandler) CreateStudentLocation(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	var req struct {
		ParentID *int64 `json:"parent_id"`
		CountryCode string `json:"country_code"`
		Level string `json:"level"`
		Name string `json:"name"`
		LocalityType *string `json:"locality_type"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid request body"})
		return
	}
	item, err := h.service.CreateStudentLocation(academicOperationContext(c), actor, school,
		req.ParentID, req.CountryCode, req.Level, req.Name, req.LocalityType)
	if err != nil { academicError(c, err, "Student location"); return }
	c.JSON(http.StatusCreated, gin.H{"status":"success","location":item})
}

func (h *AcademicHandler) DeactivateStudentLocation(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	locationID, valid := academicID(c, "locationID")
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid location ID"})
		return
	}
	item, err := h.service.DeactivateStudentLocation(academicOperationContext(c), actor, school, locationID)
	if err != nil { academicError(c, err, "Student location"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","location":item})
}

func (h *AcademicHandler) ListStudentAddresses(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	studentID, valid := academicID(c, "studentID")
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid student ID"})
		return
	}
	items, err := h.service.ListStudentAddresses(academicOperationContext(c), actor, school, studentID)
	if err != nil { academicError(c, err, "Student address"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","addresses":items})
}

func (h *AcademicHandler) SaveStudentAddress(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	studentID, valid := academicID(c, "studentID")
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid student ID"})
		return
	}
	var req struct {
		AddressLine1 *string `json:"address_line_1"`
		AddressLine2 *string `json:"address_line_2"`
		AreaMohalla *string `json:"area_mohalla"`
		Landmark *string `json:"landmark"`
		PostalCode *string `json:"postal_code"`
		LocationID *int64 `json:"location_id"`
		SameAsCurrent bool `json:"same_as_current"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid request body"})
		return
	}
	item, err := h.service.SaveStudentAddress(academicOperationContext(c), actor, school, studentID,
		c.Param("addressType"), req.AddressLine1, req.AddressLine2, req.AreaMohalla,
		req.Landmark, req.PostalCode, req.LocationID, req.SameAsCurrent)
	if err != nil { academicError(c, err, "Student address"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","address":item})
}

func (h *AcademicHandler) GetStudentBasicDetails(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	studentID, valid := academicID(c, "studentID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid student ID"}); return }
	item, err := h.service.GetStudentBasicDetails(academicOperationContext(c), actor, school, studentID)
	if err != nil { academicError(c, err, "Student basic details"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","basic_details":item})
}

func (h *AcademicHandler) SaveStudentBasicDetails(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	studentID, valid := academicID(c, "studentID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid student ID"}); return }
	var req struct {
		DateOfBirth *string `json:"date_of_birth"`
		PlaceOfBirth *string `json:"place_of_birth"`
		Gender *string `json:"gender"`
		Nationality *string `json:"nationality"`
		Religion *string `json:"religion"`
		SocialCategory *string `json:"social_category"`
		EWSStatus *bool `json:"ews_status"`
		SchoolRegistrationNumber *string `json:"school_registration_number"`
	}
	if c.ShouldBindJSON(&req) != nil { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid request body"}); return }
	var dateOfBirth *time.Time
	if req.DateOfBirth != nil && strings.TrimSpace(*req.DateOfBirth) != "" {
		parsed, parseErr := parseEnrollmentDate(*req.DateOfBirth)
		if parseErr != nil { academicError(c, parseErr, "Student basic details"); return }
		dateOfBirth = &parsed
	}
	item, err := h.service.SaveStudentBasicDetails(academicOperationContext(c), actor, school, studentID,
		dateOfBirth, req.PlaceOfBirth, req.Gender, req.Nationality, req.Religion,
		req.SocialCategory, req.EWSStatus, req.SchoolRegistrationNumber)
	if err != nil { academicError(c, err, "Student basic details"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","basic_details":item})
}

func (h *AcademicHandler) GetStudentContactDetails(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	studentID, valid := academicID(c, "studentID")
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid student ID"})
		return
	}
	item, err := h.service.GetStudentContactDetails(academicOperationContext(c), actor, school, studentID)
	if err != nil { academicError(c, err, "Student contact details"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","contact_details":item})
}

func (h *AcademicHandler) SaveStudentContactDetails(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	studentID, valid := academicID(c, "studentID")
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid student ID"})
		return
	}
	var req struct {
		PrimaryPhone *string `json:"primary_phone"`
		AlternatePhone *string `json:"alternate_phone"`
		EmailAddress *string `json:"email_address"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid request body"})
		return
	}
	item, err := h.service.SaveStudentContactDetails(academicOperationContext(c), actor, school, studentID,
		req.PrimaryPhone, req.AlternatePhone, req.EmailAddress)
	if err != nil { academicError(c, err, "Student contact details"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","contact_details":item})
}

func (h *AcademicHandler) GetStudentMedicalDetails(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	studentID, valid := academicID(c, "studentID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid student ID"}); return }
	item, err := h.service.GetStudentMedicalDetails(academicOperationContext(c), actor, school, studentID)
	if err != nil { academicError(c, err, "Student medical details"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","medical_details":item})
}

func (h *AcademicHandler) SaveStudentMedicalDetails(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	studentID, valid := academicID(c, "studentID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid student ID"}); return }
	var req struct {
		BloodGroup *string `json:"blood_group"`
		Allergies *string `json:"allergies"`
		KnownConditions *string `json:"known_conditions"`
		OngoingMedications *string `json:"ongoing_medications"`
		EmergencyMedicalNotes *string `json:"emergency_medical_notes"`
	}
	if c.ShouldBindJSON(&req) != nil { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid request body"}); return }
	item, err := h.service.SaveStudentMedicalDetails(academicOperationContext(c), actor, school, studentID,
		req.BloodGroup, req.Allergies, req.KnownConditions, req.OngoingMedications, req.EmergencyMedicalNotes)
	if err != nil { academicError(c, err, "Student medical details"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","medical_details":item})
}

func (h *AcademicHandler) GetStudentPhysicalDetails(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	studentID, valid := academicID(c, "studentID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid student ID"}); return }
	item, err := h.service.GetStudentPhysicalDetails(academicOperationContext(c), actor, school, studentID)
	if err != nil { academicError(c, err, "Student physical details"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","physical_details":item})
}

func (h *AcademicHandler) SaveStudentPhysicalDetails(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	studentID, valid := academicID(c, "studentID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid student ID"}); return }
	var req struct {
		HeightCM *float64 `json:"height_cm"`
		WeightKG *float64 `json:"weight_kg"`
		MeasuredOn *string `json:"measured_on"`
		VisionNotes *string `json:"vision_notes"`
		PhysicalNotes *string `json:"physical_notes"`
	}
	if c.ShouldBindJSON(&req) != nil { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid request body"}); return }
	var measuredOn *time.Time
	if req.MeasuredOn != nil && strings.TrimSpace(*req.MeasuredOn) != "" {
		parsed, parseErr := parseEnrollmentDate(*req.MeasuredOn)
		if parseErr != nil { academicError(c, parseErr, "Student physical details"); return }
		measuredOn = &parsed
	}
	item, err := h.service.SaveStudentPhysicalDetails(academicOperationContext(c), actor, school, studentID,
		req.HeightCM, req.WeightKG, measuredOn, req.VisionNotes, req.PhysicalNotes)
	if err != nil { academicError(c, err, "Student physical details"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","physical_details":item})
}

func (h *AcademicHandler) ListStudents(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	limit := 50
	offset := 0
	if raw := c.Query("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid limit"}); return }
		limit = value
	}
	if raw := c.Query("offset"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid offset"}); return }
		offset = value
	}
	yearID, valid := queryPositiveID(c, "academic_year_id")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid academic_year_id"}); return }
	items, total, err := h.service.ListStudents(academicOperationContext(c), actor, school, yearID,
		c.Query("q"), c.Query("status"), limit, offset)
	if err != nil { academicError(c, err, "Student"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","students":items,"pagination":gin.H{
		"limit":limit,"offset":offset,"total":total,
	}})
}

func (h *AcademicHandler) GetStudent(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	studentID, valid := academicID(c, "studentID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid student ID"}); return }
	item, err := h.service.GetStudent(academicOperationContext(c), actor, school, studentID)
	if err != nil { academicError(c, err, "Student"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","student":item})
}

func (h *AcademicHandler) CreateStudent(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	var req struct {
		AdmissionNumber string `json:"admission_number"`
		FullName string `json:"full_name"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid request body"})
		return
	}
	if !validateStudentFullNameRequest(c, req.FullName) { return }
	item, err := h.service.CreateStudent(academicOperationContext(c), actor, school, req.AdmissionNumber, req.FullName)
	if err != nil { academicError(c, err, "Student"); return }
	c.JSON(http.StatusCreated, gin.H{"status":"success","student":item})
}

func (h *AcademicHandler) UpdateStudent(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	studentID, valid := academicID(c, "studentID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid student ID"}); return }
	var req struct { FullName string `json:"full_name"` }
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid request body"})
		return
	}
	if !validateStudentFullNameRequest(c, req.FullName) { return }
	item, err := h.service.UpdateStudent(academicOperationContext(c), actor, school, studentID, req.FullName)
	if err != nil { academicError(c, err, "Student"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","student":item})
}

func (h *AcademicHandler) ArchiveStudent(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok { return }
	studentID, valid := academicID(c, "studentID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid student ID"}); return }
	item, err := h.service.ArchiveStudent(academicOperationContext(c), actor, school, studentID)
	if err != nil { academicError(c, err, "Student"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","student":item})
}

func (h *AcademicHandler) ListClassCurricula(c *gin.Context) {
	actor, school, ok := h.ready(c); if !ok { return }
	yearID, valid := queryPositiveID(c, "academic_year_id")
	if !valid || yearID == 0 { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Valid academic_year_id is required"}); return }
	classID, valid := queryPositiveID(c, "class_id")
	if !valid || classID == 0 { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Valid class_id is required"}); return }
	sectionID, valid := queryPositiveID(c, "section_id")
	if !valid || sectionID == 0 { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Valid section_id is required"}); return }
	items, err := h.service.ListSectionClassCurricula(academicOperationContext(c), actor, school, yearID, classID, sectionID)
	if err != nil { academicError(c, err, "Class curriculum"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","curricula":items})
}
func (h *AcademicHandler) PreviewClassCurriculumRemoval(c *gin.Context) {
	actor, school, ok := h.ready(c); if !ok { return }
	var req struct {
		AcademicYearID int64 `json:"academic_year_id"`
		ClassID int64 `json:"class_id"`
		SectionID int64 `json:"section_id"`
		SubjectIDs []int64 `json:"subject_ids"`
	}
	if c.ShouldBindJSON(&req) != nil { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid request body"}); return }
	items, err := h.service.PreviewSectionCurriculumRemoval(academicOperationContext(c), actor, school, req.AcademicYearID, req.ClassID, req.SectionID, req.SubjectIDs)
	if err != nil { academicError(c, err, "Class curriculum"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","impacts":items})
}
func (h *AcademicHandler) SaveClassCurriculum(c *gin.Context) {
	actor, school, ok := h.ready(c); if !ok { return }
	var req struct {
		AcademicYearID int64 `json:"academic_year_id"`
		ClassID int64 `json:"class_id"`
		SectionID int64 `json:"section_id"`
		Groups []repository.CurriculumOptionalGroupInput `json:"optional_groups"`
		Subjects []repository.CurriculumSubjectInput `json:"subjects"`
		RemovalConfirmations []repository.CurriculumRemovalConfirmation `json:"removal_confirmations"`
	}
	if c.ShouldBindJSON(&req) != nil { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid request body"}); return }
	item, err := h.service.SaveSectionClassCurriculumWithConfirmations(academicOperationContext(c), actor, school, req.AcademicYearID, req.ClassID, req.SectionID, req.Groups, req.Subjects, req.RemovalConfirmations)
	if err != nil { academicError(c, err, "Class curriculum"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","curriculum":item})
}
func (h *AcademicHandler) GetStudentEnrollmentCurriculum(c *gin.Context) {
	actor, school, ok := h.ready(c); if !ok { return }
	enrollmentID, valid := academicID(c, "enrollmentID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid enrollment ID"}); return }
	item, err := h.service.GetStudentEnrollmentCurriculum(academicOperationContext(c), actor, school, enrollmentID)
	if err != nil { academicError(c, err, "Student enrollment curriculum"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","enrollment_curriculum":item})
}
func (h *AcademicHandler) SaveStudentEnrollmentSubjects(c *gin.Context) {
	actor, school, ok := h.ready(c); if !ok { return }
	enrollmentID, valid := academicID(c, "enrollmentID")
	if !valid { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid enrollment ID"}); return }
	var req struct {
		CurriculumID int64 `json:"curriculum_id"`
		SelectedOptionalSubjectIDs []int64 `json:"selected_optional_subject_ids"`
	}
	if c.ShouldBindJSON(&req) != nil { c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid request body"}); return }
	item, err := h.service.SaveStudentEnrollmentSubjects(academicOperationContext(c), actor, school, enrollmentID, req.CurriculumID, req.SelectedOptionalSubjectIDs)
	if err != nil { academicError(c, err, "Student subject selection"); return }
	c.JSON(http.StatusOK, gin.H{"status":"success","enrollment_curriculum":item})
}

// PreviewTeacherSubjectAssignmentDependencies returns all linked weekly timetable
// entries in one read so the admin can review impact before ending an assignment.
func (h *AcademicHandler) PreviewTeacherSubjectAssignmentDependencies(c *gin.Context) {
	actor, school, ok := h.ready(c)
	if !ok {
		return
	}
	id, valid := academicID(c, "assignmentID")
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid assignment ID"})
		return
	}
	effectiveTo, err := parseEnrollmentDate(strings.TrimSpace(c.Query("effective_to")))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"message": "Effective To is required and must be a valid date",
			"field_errors": gin.H{"effective_to": "Select a valid end date."},
		})
		return
	}
	previewer, ok := h.service.(interface {
		PreviewTeacherSubjectAssignmentDependencies(context.Context, int64, int64, int64, time.Time) (*repository.TeacherSubjectAssignmentDependencyPreview, error)
	})
	if !ok {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "message": "Assignment dependency preview is unavailable"})
		return
	}
	preview, err := previewer.PreviewTeacherSubjectAssignmentDependencies(
		academicOperationContext(c), actor, school, id, effectiveTo,
	)
	if err != nil {
		academicError(c, err, "Teacher assignment")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "preview": preview})
}
