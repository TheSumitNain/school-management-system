package handlers

import (
	"context"
	"errors"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"school-management-system/internal/middleware"
	"school-management-system/internal/repository"
	"school-management-system/internal/services"
)

func TestStaffLeaveHandlersReturnUnavailableWithoutService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	methods := []struct {
		name    string
		handler func(*StaffLeaveHandler, *gin.Context)
	}{
		{"list leave types", (*StaffLeaveHandler).ListTypes},
		{"save leave type", (*StaffLeaveHandler).SaveType},
		{"list leave requests", (*StaffLeaveHandler).ListRequests},
		{"create leave request", (*StaffLeaveHandler).CreateRequest},
		{"approve leave request", (*StaffLeaveHandler).Approve},
		{"reject leave request", (*StaffLeaveHandler).Reject},
		{"cancel leave request", (*StaffLeaveHandler).Cancel},
		{"list holidays", (*StaffLeaveHandler).ListHolidays},
		{"save holiday", (*StaffLeaveHandler).SaveHoliday},
	}

	for _, method := range methods {
		t.Run(method.name+" nil receiver", func(t *testing.T) {
			router := gin.New()
			router.Any("/staff/:requestID/:typeID/:holidayID", func(c *gin.Context) {
                c.Set(middleware.ContextPrincipalIDKey, int64(100))
                c.Set(middleware.ContextSchoolIDKey, int64(10))
        c.Set(middleware.ContextSchoolTimezoneConfiguredKey, true)
        c.Set(middleware.ContextSchoolTimezoneKey, "Asia/Kolkata")
				method.handler(nil, c)
			})
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/staff/42/1/2", nil))
			if recorder.Code != http.StatusServiceUnavailable {
				t.Fatalf("status=%d want=%d body=%s", recorder.Code, http.StatusServiceUnavailable, recorder.Body.String())
			}
			var body map[string]string
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("unavailable response must contain exactly one valid JSON object: %v; body=%s", err, recorder.Body.String())
			}
			if body["message"] != "Staff leave and holiday service is unavailable" {
				t.Fatalf("unexpected unavailable response body: %#v", body)
			}
		})

		t.Run(method.name+" nil service", func(t *testing.T) {
			handler := NewStaffLeaveHandler(nil)
			router := gin.New()
			router.Any("/staff/:requestID/:typeID/:holidayID", func(c *gin.Context) {
                c.Set(middleware.ContextPrincipalIDKey, int64(100))
                c.Set(middleware.ContextSchoolIDKey, int64(10))
        c.Set(middleware.ContextSchoolTimezoneConfiguredKey, true)
        c.Set(middleware.ContextSchoolTimezoneKey, "Asia/Kolkata")
				method.handler(handler, c)
			})
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/staff/42/1/2", nil))
			if recorder.Code != http.StatusServiceUnavailable {
				t.Fatalf("status=%d want=%d body=%s", recorder.Code, http.StatusServiceUnavailable, recorder.Body.String())
			}
			var body map[string]string
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("unavailable response must contain exactly one valid JSON object: %v; body=%s", err, recorder.Body.String())
			}
			if body["message"] != "Staff leave and holiday service is unavailable" {
				t.Fatalf("unexpected unavailable response body: %#v", body)
			}
		})
	}
}


func TestStaffLeaveUnauthenticatedRequestDoesNotExposeServiceAvailability(t *testing.T) {
    gin.SetMode(gin.TestMode)
    router := gin.New()
    router.GET("/staff/leave-types", NewStaffLeaveHandler(nil).ListTypes)
    recorder := httptest.NewRecorder()
    router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/staff/leave-types", nil))
    if recorder.Code != http.StatusUnauthorized {
        t.Fatalf("status=%d want=%d body=%s", recorder.Code, http.StatusUnauthorized, recorder.Body.String())
    }
}


type nilStaffLeaveListService struct { StaffLeaveManagementService }
func (nilStaffLeaveListService) ListTypes(context.Context,int64,int64)([]repository.StaffLeaveType,error){return nil,nil}
func (nilStaffLeaveListService) ListRequests(context.Context,int64,int64,string,int64,string,string,string)([]repository.StaffLeaveRequest,error){return nil,nil}
func (nilStaffLeaveListService) ListHolidays(context.Context,int64,int64,int64,string,string,bool)([]repository.SchoolHoliday,error){return nil,nil}

func TestStaffLeaveListHandlersReturnEmptyArrays(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h:=NewStaffLeaveHandler(nilStaffLeaveListService{})
	r:=gin.New()
	auth:=func(c *gin.Context){c.Set(middleware.ContextPrincipalIDKey,int64(100));c.Set(middleware.ContextSchoolIDKey,int64(10));c.Next()}
	r.GET("/types",auth,h.ListTypes)
	r.GET("/requests",auth,h.ListRequests)
	r.GET("/holidays",auth,h.ListHolidays)
	for _,path:=range []string{"/types","/requests","/holidays?academic_year_id=1&from=2027-01-01&to=2027-12-31"} {
		rec:=httptest.NewRecorder();r.ServeHTTP(rec,httptest.NewRequest(http.MethodGet,path,nil))
		if rec.Code!=http.StatusOK || !strings.Contains(rec.Body.String(),`"data":[]`) {t.Fatalf("%s: status=%d body=%s",path,rec.Code,rec.Body.String())}
	}
}

type nilStaffLeaveWriteResultService struct { StaffLeaveManagementService }
func (nilStaffLeaveWriteResultService) SaveType(context.Context,int64,int64,int64,repository.StaffLeaveType)(*repository.StaffLeaveType,error){return nil,nil}
func (nilStaffLeaveWriteResultService) CreateRequest(context.Context,int64,int64,repository.StaffLeaveRequest)(*repository.StaffLeaveRequest,error){return nil,nil}
func (nilStaffLeaveWriteResultService) SaveHoliday(context.Context,int64,int64,int64,repository.SchoolHoliday)(*repository.SchoolHoliday,error){return nil,nil}

func TestStaffLeaveHandlerBlocksSchoolLeaveTypeMutations(t *testing.T) {
    gin.SetMode(gin.TestMode)
    handler := NewStaffLeaveHandler(nilStaffLeaveWriteResultService{})
    router := gin.New()
    router.POST("/staff/types", func(c *gin.Context) {
        c.Set(middleware.ContextPrincipalIDKey, int64(100))
        c.Set(middleware.ContextSchoolIDKey, int64(10))
        c.Set(middleware.ContextSchoolTimezoneConfiguredKey, true)
        c.Set(middleware.ContextSchoolTimezoneKey, "Asia/Kolkata")
        c.Next()
    }, handler.SaveType)
    recorder := httptest.NewRecorder()
    request := httptest.NewRequest(http.MethodPost, "/staff/types", strings.NewReader(`{"name":"Custom Leave"}`))
    request.Header.Set("Content-Type", "application/json")
    router.ServeHTTP(recorder, request)
    if recorder.Code != http.StatusForbidden {
        t.Fatalf("school leave catalogue mutation must be forbidden: status=%d body=%s", recorder.Code, recorder.Body.String())
    }
    if !strings.Contains(recorder.Body.String(), "maintained by the system") {
        t.Fatalf("unexpected fixed-catalogue response: %s", recorder.Body.String())
    }
}

func TestStaffLeaveHandlersRejectNilSuccessfulWriteResults(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h:=NewStaffLeaveHandler(nilStaffLeaveWriteResultService{})
	auth:=func(c *gin.Context){c.Set(middleware.ContextPrincipalIDKey,int64(100));c.Set(middleware.ContextSchoolIDKey,int64(10));c.Next()}
	tests:=[]struct{name,method,path,body string; handler func(*StaffLeaveHandler,*gin.Context)}{
		{"create leave request",http.MethodPost,"/staff/requests",`{}`,(*StaffLeaveHandler).CreateRequest},
		{"save holiday",http.MethodPost,"/staff/holidays",`{}`,(*StaffLeaveHandler).SaveHoliday},
	}
	for _,tt:=range tests{t.Run(tt.name,func(t *testing.T){
		r:=gin.New();r.Handle(tt.method,tt.path,auth,func(c *gin.Context){tt.handler(h,c)})
		req:=httptest.NewRequest(tt.method,tt.path,strings.NewReader(tt.body));req.Header.Set("Content-Type","application/json")
		rec:=httptest.NewRecorder();r.ServeHTTP(rec,req)
		if rec.Code!=http.StatusInternalServerError{t.Fatalf("nil successful service result must return 500: status=%d body=%s",rec.Code,rec.Body.String())}
	})}
}


type captureStaffLeaveListService struct {
	StaffLeaveManagementService
	actorID, schoolID, staffID int64
	status, onDate, fromDate, toDate string
	called bool
}

func (s *captureStaffLeaveListService) ListRequests(_ context.Context, actorID, schoolID int64, status string, staffID int64, onDate, fromDate, toDate string) ([]repository.StaffLeaveRequest, error) {
	s.called = true
	s.actorID, s.schoolID, s.staffID = actorID, schoolID, staffID
	s.status, s.onDate, s.fromDate, s.toDate = status, onDate, fromDate, toDate
	return []repository.StaffLeaveRequest{}, nil
}

type captureStaffLeavePageService struct {
	StaffLeaveManagementService
	called bool
	status string
	staffID int64
	onDate, fromDate, toDate, search string
	leaveTypeID int64
	page, pageSize int
}
func (s *captureStaffLeavePageService) ListRequestsPage(_ context.Context, _, _ int64, status string, staffID int64, onDate, fromDate, toDate, search string, leaveTypeID int64, page, pageSize int) (repository.StaffLeaveRequestPage, error) {
	s.called = true
	s.status, s.staffID = status, staffID
	s.onDate, s.fromDate, s.toDate, s.search = onDate, fromDate, toDate, search
	s.leaveTypeID, s.page, s.pageSize = leaveTypeID, page, pageSize
	return repository.StaffLeaveRequestPage{Items: []repository.StaffLeaveRequest{}}, nil
}

func TestStaffLeaveListRequestsPassesSearchAndLeaveTypeFiltersToPageService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &captureStaffLeavePageService{}
	handler := NewStaffLeaveHandler(service)
	router := gin.New()
	router.GET("/staff/requests", func(c *gin.Context) {
		c.Set(middleware.ContextPrincipalIDKey, int64(100))
		c.Set(middleware.ContextSchoolIDKey, int64(10))
        c.Set(middleware.ContextSchoolTimezoneConfiguredKey, true)
        c.Set(middleware.ContextSchoolTimezoneKey, "Asia/Kolkata")
		c.Next()
	}, handler.ListRequests)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/staff/requests?search=%20Leave%20Teacher%20&leave_type_id=%202%20&page=2&page_size=25", nil)
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK { t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String()) }
	if !service.called { t.Fatal("paginated leave service was not called") }
	if service.search != "Leave Teacher" || service.leaveTypeID != 2 || service.page != 2 || service.pageSize != 25 {
		t.Fatalf("unexpected forwarded search/type/page filters: search=%q type=%d page=%d size=%d", service.search, service.leaveTypeID, service.page, service.pageSize)
	}
}

func TestStaffLeaveListRequestsRejectsInvalidSearchAndLeaveTypeFilters(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &captureStaffLeavePageService{}
	handler := NewStaffLeaveHandler(service)
	router := gin.New()
	router.GET("/staff/requests", func(c *gin.Context) {
		c.Set(middleware.ContextPrincipalIDKey, int64(100))
		c.Set(middleware.ContextSchoolIDKey, int64(10))
        c.Set(middleware.ContextSchoolTimezoneConfiguredKey, true)
        c.Set(middleware.ContextSchoolTimezoneKey, "Asia/Kolkata")
		c.Next()
	}, handler.ListRequests)

	for _, path := range []string{"/staff/requests?leave_type_id=0", "/staff/requests?leave_type_id=abc", "/staff/requests?search="+strings.Repeat("x", 101)} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusBadRequest { t.Fatalf("path=%s status=%d body=%s", path, recorder.Code, recorder.Body.String()) }
	}
	if service.called { t.Fatal("paginated leave service must not run for invalid filters") }
}

func TestStaffLeaveListRequestsPassesTrimmedFiltersToService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &captureStaffLeaveListService{}
	handler := NewStaffLeaveHandler(service)
	router := gin.New()
	router.GET("/staff/requests", func(c *gin.Context) {
		c.Set(middleware.ContextPrincipalIDKey, int64(100))
		c.Set(middleware.ContextSchoolIDKey, int64(10))
        c.Set(middleware.ContextSchoolTimezoneConfiguredKey, true)
        c.Set(middleware.ContextSchoolTimezoneKey, "Asia/Kolkata")
		c.Next()
	}, handler.ListRequests)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/staff/requests?status=%20pending%20&staff_principal_id=%20321%20&from_date=%202026-11-01%20&to_date=%202026-11-30%20", nil)
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if !service.called {
		t.Fatal("leave list service was not called")
	}
	if service.actorID != 100 || service.schoolID != 10 || service.staffID != 321 {
		t.Fatalf("identity filters actor=%d school=%d staff=%d", service.actorID, service.schoolID, service.staffID)
	}
	if service.status != "pending" || service.onDate != "" || service.fromDate != "2026-11-01" || service.toDate != "2026-11-30" {
		t.Fatalf("unexpected forwarded filters: status=%q onDate=%q fromDate=%q toDate=%q", service.status, service.onDate, service.fromDate, service.toDate)
	}
}

func TestStaffLeaveListRequestsRejectsInvalidStaffPrincipalIDBeforeService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &captureStaffLeaveListService{}
	handler := NewStaffLeaveHandler(service)
	router := gin.New()
	router.GET("/staff/requests", func(c *gin.Context) {
		c.Set(middleware.ContextPrincipalIDKey, int64(100))
		c.Set(middleware.ContextSchoolIDKey, int64(10))
        c.Set(middleware.ContextSchoolTimezoneConfiguredKey, true)
        c.Set(middleware.ContextSchoolTimezoneKey, "Asia/Kolkata")
		c.Next()
	}, handler.ListRequests)

	for _, value := range []string{"0", "-1", "not-a-number"} {
		t.Run(value, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/staff/requests?staff_principal_id="+value, nil))
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status=%d want=%d body=%s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
			}
			if service.called {
				t.Fatal("leave list service must not be called for an invalid staff principal ID")
			}
		})
	}
}

func TestStaffLeaveListRequestsTreatsBlankStaffPrincipalFilterAsUnfiltered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &captureStaffLeaveListService{}
	handler := NewStaffLeaveHandler(service)
	router := gin.New()
	router.GET("/staff/requests", func(c *gin.Context) {
		c.Set(middleware.ContextPrincipalIDKey, int64(100))
		c.Set(middleware.ContextSchoolIDKey, int64(10))
        c.Set(middleware.ContextSchoolTimezoneConfiguredKey, true)
        c.Set(middleware.ContextSchoolTimezoneKey, "Asia/Kolkata")
		c.Next()
	}, handler.ListRequests)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/staff/requests?staff_principal_id=%20%20", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if !service.called || service.staffID != 0 {
		t.Fatalf("blank staff filter should mean all staff: called=%v staffID=%d", service.called, service.staffID)
	}
}


type staffLeaveListErrorService struct {
	StaffLeaveManagementService
	err error
}

func (s staffLeaveListErrorService) ListTypes(context.Context, int64, int64) ([]repository.StaffLeaveType, error) {
	return nil, s.err
}

func TestStaffLeaveHandlerMapsServiceErrorsToStableHTTPStatuses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name string
		err error
		wantStatus int
		wantMessage string
	}{
		{"leave permission denied", repository.ErrStaffLeaveAccessDenied, http.StatusForbidden, "You are not authorized to manage staff leave or holidays"},
		{"role permission denied", repository.ErrRolePermissionDenied, http.StatusForbidden, "You are not authorized to manage staff leave or holidays"},
		{"record not found", repository.ErrStaffLeaveNotFound, http.StatusNotFound, "Staff leave record, leave type or employee not found"},
		{"overlap conflict", repository.ErrStaffLeaveConflict, http.StatusConflict, "An overlapping leave request or substitute assignment conflicts with this date, or a school record with these details already exists"},
		{"repository validation", repository.ErrInvalidStaffLeave, http.StatusBadRequest, "Check the leave or holiday fields"},
		{"service validation", services.ErrInvalidStaffLeave, http.StatusBadRequest, "Check the leave or holiday fields"},
		{"unexpected internal error", errors.New("sensitive database detail"), http.StatusInternalServerError, "Unable to process staff leave or holiday"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewStaffLeaveHandler(staffLeaveListErrorService{err: tt.err})
			router := gin.New()
			router.GET("/staff/leave-types", func(c *gin.Context) {
				c.Set(middleware.ContextPrincipalIDKey, int64(100))
				c.Set(middleware.ContextSchoolIDKey, int64(10))
        c.Set(middleware.ContextSchoolTimezoneConfiguredKey, true)
        c.Set(middleware.ContextSchoolTimezoneKey, "Asia/Kolkata")
				c.Next()
			}, handler.ListTypes)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/staff/leave-types", nil))
			if recorder.Code != tt.wantStatus {
				t.Fatalf("status=%d want=%d body=%s", recorder.Code, tt.wantStatus, recorder.Body.String())
			}
			var body map[string]any
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid JSON response: %v", err)
			}
			if body["message"] != tt.wantMessage {
				t.Fatalf("message=%q want=%q", body["message"], tt.wantMessage)
			}
			if strings.Contains(recorder.Body.String(), "sensitive database detail") {
				t.Fatal("internal error detail leaked to the client")
			}
		})
	}
}


type captureStaffLeaveDecisionService struct {
	StaffLeaveManagementService
	requestID int64
	approve bool
	comment *string
	called bool
}

func (s *captureStaffLeaveDecisionService) Decide(_ context.Context, _ int64, _ int64, requestID int64, approve bool, comment *string) error {
	s.called = true
	s.requestID, s.approve, s.comment = requestID, approve, comment
	return nil
}

func TestStaffLeaveDecisionParsesChunkedJSONComment(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &captureStaffLeaveDecisionService{}
	handler := NewStaffLeaveHandler(service)
	router := gin.New()
	router.POST("/staff/requests/:requestID/approve", func(c *gin.Context) {
		c.Set(middleware.ContextPrincipalIDKey, int64(100))
		c.Set(middleware.ContextSchoolIDKey, int64(10))
        c.Set(middleware.ContextSchoolTimezoneConfiguredKey, true)
        c.Set(middleware.ContextSchoolTimezoneKey, "Asia/Kolkata")
		c.Next()
	}, handler.Approve)

	request := httptest.NewRequest(http.MethodPost, "/staff/requests/42/approve", strings.NewReader(`{"comment":"Reviewed after checking the timetable"}`))
	request.ContentLength = -1
	request.TransferEncoding = []string{"chunked"}
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if !service.called || service.requestID != 42 || !service.approve {
		t.Fatalf("decision was not forwarded: called=%v requestID=%d approve=%v", service.called, service.requestID, service.approve)
	}
	if service.comment == nil || *service.comment != "Reviewed after checking the timetable" {
		t.Fatalf("chunked decision comment was dropped: %#v", service.comment)
	}
}
