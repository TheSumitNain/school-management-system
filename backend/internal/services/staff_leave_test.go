package services

import (
	"context"
	"errors"
	"testing"

	"school-management-system/internal/repository"
)

type staffLeaveRepositoryStub struct {
	createCalls int
	created     repository.StaffLeaveRequest
	saveHolidayCalls int
	savedHoliday repository.SchoolHoliday
	listRequestsCalls int
	listPageCalls int
	pageStatus string
	pageStaffID int64
	pageNumber int
	pageSize int
	listHolidaysCalls int
	listedHolidayAcademicYearID int64
	listedHolidayFrom string
	listedHolidayTo string
	listedHolidayIncludeInactive bool
}

func (s *staffLeaveRepositoryStub) ListTypes(context.Context, int64, int64) ([]repository.StaffLeaveType, error) {
	return nil, nil
}
func (s *staffLeaveRepositoryStub) SaveType(context.Context, int64, int64, int64, repository.StaffLeaveType) (*repository.StaffLeaveType, error) {
	return nil, nil
}
func (s *staffLeaveRepositoryStub) ListRequests(context.Context, int64, int64, string, int64, string, string, string) ([]repository.StaffLeaveRequest, error) {
	s.listRequestsCalls++
	return nil, nil
}
func (s *staffLeaveRepositoryStub) ListRequestsPage(_ context.Context, _, _ int64, status string, staffID int64, _, _, _, search string, leaveTypeID int64, page, size int) (repository.StaffLeaveRequestPage, error) {
	s.listPageCalls++
	s.pageStatus, s.pageStaffID, s.pageNumber, s.pageSize = status, staffID, page, size
	return repository.StaffLeaveRequestPage{Items: []repository.StaffLeaveRequest{}}, nil
}
func (s *staffLeaveRepositoryStub) CreateRequest(_ context.Context, _, _ int64, item repository.StaffLeaveRequest) (*repository.StaffLeaveRequest, error) {
	s.createCalls++
	s.created = item
	return &item, nil
}
func (s *staffLeaveRepositoryStub) Decide(context.Context, int64, int64, int64, bool, *string) error {
	return nil
}
func (s *staffLeaveRepositoryStub) Cancel(context.Context, int64, int64, int64, ...string) error {
	return nil
}
func (s *staffLeaveRepositoryStub) ListHolidays(_ context.Context, _, _, academicYearID int64, from, to string, includeInactive bool) ([]repository.SchoolHoliday, error) {
	s.listHolidaysCalls++
	s.listedHolidayAcademicYearID = academicYearID
	s.listedHolidayFrom, s.listedHolidayTo, s.listedHolidayIncludeInactive = from, to, includeInactive
	return []repository.SchoolHoliday{}, nil
}
func (s *staffLeaveRepositoryStub) SaveHoliday(_ context.Context, _, _ , _ int64, item repository.SchoolHoliday) (*repository.SchoolHoliday, error) {
	s.saveHolidayCalls++
	s.savedHoliday = item
	return &item, nil
}

func TestStaffLeaveServiceRejectsInvalidRequestBeforeRepository(t *testing.T) {
	repo := &staffLeaveRepositoryStub{}
	service := NewStaffLeaveService(repo)
	firstHalf := "first_half"

	tests := []struct {
		name string
		item repository.StaffLeaveRequest
	}{
		{"invalid start date", repository.StaffLeaveRequest{StaffPrincipalID: 2, LeaveTypeID: 3, StartDate: "22-11-2026", EndDate: "2026-11-22", DurationType: "full_day", Reason: "Personal"}},
		{"year zero start date", repository.StaffLeaveRequest{StaffPrincipalID: 2, LeaveTypeID: 3, StartDate: "0000-01-01", EndDate: "0000-01-01", DurationType: "full_day", Reason: "Personal"}},
		{"end before start", repository.StaffLeaveRequest{StaffPrincipalID: 2, LeaveTypeID: 3, StartDate: "2026-11-23", EndDate: "2026-11-22", DurationType: "full_day", Reason: "Personal"}},
		{"missing reason", repository.StaffLeaveRequest{StaffPrincipalID: 2, LeaveTypeID: 3, StartDate: "2026-11-22", EndDate: "2026-11-22", DurationType: "full_day"}},
		{"unknown duration", repository.StaffLeaveRequest{StaffPrincipalID: 2, LeaveTypeID: 3, StartDate: "2026-11-22", EndDate: "2026-11-22", DurationType: "hourly", Reason: "Personal"}},
		{"half day spans multiple dates", repository.StaffLeaveRequest{StaffPrincipalID: 2, LeaveTypeID: 3, StartDate: "2026-11-22", EndDate: "2026-11-23", DurationType: "half_day", HalfDaySession: &firstHalf, Reason: "Personal"}},
		{"half day missing session", repository.StaffLeaveRequest{StaffPrincipalID: 2, LeaveTypeID: 3, StartDate: "2026-11-22", EndDate: "2026-11-22", DurationType: "half_day", Reason: "Personal"}},
	} 

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := service.CreateRequest(context.Background(), 1, 1, test.item)
			if !errors.Is(err, ErrInvalidStaffLeave) {
				t.Fatalf("expected ErrInvalidStaffLeave, got %v", err)
			}
		})
	}
	if repo.createCalls != 0 {
		t.Fatalf("invalid requests reached repository %d times", repo.createCalls)
	}
}

func TestStaffLeaveServiceNormalizesValidRequest(t *testing.T) {
	repo := &staffLeaveRepositoryStub{}
	service := NewStaffLeaveService(repo)
	session := " first_half "
	item := repository.StaffLeaveRequest{
		StaffPrincipalID: 2, LeaveTypeID: 3,
		StartDate: "2026-11-22", EndDate: "2026-11-22",
		DurationType: "half_day", HalfDaySession: &session, Reason: "  Personal leave  ",
	}
	_, err := service.CreateRequest(context.Background(), 1, 1, item)
	if err != nil {
		t.Fatalf("CreateRequest returned error: %v", err)
	}
	if repo.createCalls != 1 || repo.created.Reason != "Personal leave" || repo.created.HalfDaySession == nil || *repo.created.HalfDaySession != "first_half" {
		t.Fatalf("request was not normalized before repository call: %+v", repo.created)
	}
}

func TestStaffLeaveServiceValidatesHolidayInput(t *testing.T) {
	repo := &staffLeaveRepositoryStub{}
	service := NewStaffLeaveService(repo)
	description := "  School annual day  "
	item := repository.SchoolHoliday{AcademicYearID: 1, HolidayDate: "2026-11-22", Name: "  Annual Day  ", Description: &description}

	_, err := service.SaveHoliday(context.Background(), 1, 1, 0, item)
	if err != nil {
		t.Fatalf("SaveHoliday returned error: %v", err)
	}
	if repo.saveHolidayCalls != 1 || repo.savedHoliday.Name != "Annual Day" || repo.savedHoliday.Description == nil || *repo.savedHoliday.Description != "School annual day" {
		t.Fatalf("holiday was not normalized before repository call: %+v", repo.savedHoliday)
	}

	item.HolidayDate = "0000-01-01"
	if _, err := service.SaveHoliday(context.Background(), 1, 1, 0, item); !errors.Is(err, ErrInvalidStaffLeave) {
		t.Fatalf("expected invalid date error, got %v", err)
	}
	if repo.saveHolidayCalls != 1 {
		t.Fatalf("invalid holiday reached repository; calls=%d", repo.saveHolidayCalls)
	}
}

func TestStaffLeaveServiceAcceptsConfiguredHolidayCategories(t *testing.T) {
	repo := &staffLeaveRepositoryStub{}
	service := NewStaffLeaveService(repo)
	categories := []string{
		"national_public",
		"state_regional",
		"religious_festival",
		"vacation_break",
		"school_closure_special",
		"other",
	}
	for _, category := range categories {
		t.Run(category, func(t *testing.T) {
			item := repository.SchoolHoliday{
				AcademicYearID: 1,
				StartDate: "2026-11-22",
				EndDate: "2026-11-22",
				Name: "Annual Day",
				Category: category,
			}
			if _, err := service.SaveHoliday(context.Background(), 1, 1, 7, item); err != nil {
				t.Fatalf("configured category %q was rejected: %v", category, err)
			}
			if repo.savedHoliday.Category != category {
				t.Fatalf("saved category=%q want %q", repo.savedHoliday.Category, category)
			}
		})
	}
	for _, category := range []string{"summer_vacation", "winter_vacation", "autumn_midterm_break", "unknown"} {
		item := repository.SchoolHoliday{AcademicYearID: 1, StartDate: "2026-11-22", EndDate: "2026-11-22", Name: "Annual Day", Category: category}
		before := repo.saveHolidayCalls
		if _, err := service.SaveHoliday(context.Background(), 1, 1, 7, item); !errors.Is(err, ErrInvalidStaffLeave) {
			t.Errorf("legacy/unknown category %q: error=%v want ErrInvalidStaffLeave", category, err)
		}
		if repo.saveHolidayCalls != before {
			t.Errorf("invalid category %q reached repository", category)
		}
	}
}

func TestStaffLeaveServiceRequiresCommentForRejection(t *testing.T) {
	repo := &staffLeaveRepositoryStub{}
	service := NewStaffLeaveService(repo)
	if err := service.Decide(context.Background(), 1, 1, 4, false, nil); !errors.Is(err, ErrInvalidStaffLeave) {
		t.Fatalf("expected rejection without comment to fail, got %v", err)
	}
	if err := service.Decide(context.Background(), 1, 1, 4, false, new(string)); !errors.Is(err, ErrInvalidStaffLeave) {
		t.Fatalf("expected blank rejection comment to fail, got %v", err)
	}
}

func TestStaffLeaveServiceValidatesReportDateRange(t *testing.T) {
 repo := &staffLeaveRepositoryStub{}
 service := NewStaffLeaveService(repo)
 tests := []struct{name string; onDate,fromDate,toDate string; wantErr bool}{
  {"valid range","", "2026-11-01","2026-11-30",false},
  {"reversed range","", "2026-11-30","2026-11-01",true},
  {"missing range end","", "2026-11-01","",true},
  {"invalid date","", "2026-11-01","2026-11-31",true},
  {"year zero date","0000-01-01","","",true},
  {"range mixed with single date","2026-11-15","2026-11-01","2026-11-30",true},
  {"valid single date","2026-11-15","","",false},
 }
 for _,tt:=range tests { t.Run(tt.name,func(t *testing.T){
  callsBefore:=repo.listRequestsCalls
  _,err:=service.ListRequests(context.Background(),1,1,"approved",0,tt.onDate,tt.fromDate,tt.toDate)
  if tt.wantErr&&!errors.Is(err,ErrInvalidStaffLeave){t.Fatalf("error=%v want invalid leave",err)}
  if !tt.wantErr&&err!=nil{t.Fatalf("unexpected error: %v",err)}
  wantCalls:=callsBefore
  if !tt.wantErr { wantCalls++ }
  if repo.listRequestsCalls!=wantCalls { t.Fatalf("repository calls=%d want=%d (invalid filters must be rejected before database access)",repo.listRequestsCalls,wantCalls) }
 })}
}

func TestStaffLeaveServiceRejectsUnknownRequestStatusBeforeRepository(t *testing.T) {
 repo:=&staffLeaveRepositoryStub{}
 service:=NewStaffLeaveService(repo)
 for _,status:=range []string{"PENDING","unknown","pending unexpected"} {
  if _,err:=service.ListRequests(context.Background(),1,1,status,0,"","","");!errors.Is(err,ErrInvalidStaffLeave) {
   t.Errorf("status %q: error=%v want ErrInvalidStaffLeave",status,err)
  }
 }
 if repo.listRequestsCalls!=0 { t.Fatalf("invalid statuses reached repository %d times",repo.listRequestsCalls) }
}

func TestStaffLeaveServiceEnforcesFilterRangeLimitAndStaffID(t *testing.T) {
	repo := &staffLeaveRepositoryStub{}
	service := NewStaffLeaveService(repo)

	tests := []struct {
		name    string
		staffID int64
		from    string
		to      string
		wantErr bool
	}{
		{"range spanning 366 days", 0, "2026-01-01", "2027-01-02", false},
		{"range longer than 366 days", 0, "2026-01-01", "2027-01-03", false},
		{"negative staff principal ID", -1, "", "", true},
		{"zero staff principal ID means all staff", 0, "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := repo.listRequestsCalls
			_, err := service.ListRequests(context.Background(), 1, 1, "", tt.staffID, "", tt.from, tt.to)
			if tt.wantErr && !errors.Is(err, ErrInvalidStaffLeave) {
				t.Fatalf("error=%v want ErrInvalidStaffLeave", err)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			wantCalls := before
			if !tt.wantErr {
				wantCalls++
			}
			if repo.listRequestsCalls != wantCalls {
				t.Fatalf("repository calls=%d want=%d", repo.listRequestsCalls, wantCalls)
			}
		})
	}
}

func TestStaffLeaveServiceValidatesHolidayCalendarRangeBeforeRepository(t *testing.T) {
	repo := &staffLeaveRepositoryStub{}
	service := NewStaffLeaveService(repo)
	tests := []struct {
		name, from, to string
		wantErr bool
	}{
		{"valid 366-day range", "2026-01-01", "2027-01-02", false},
		{"valid range longer than 366 days", "2026-01-01", "2027-06-01", false},
		{"reversed range", "2026-11-30", "2026-11-01", true},
		{"invalid start date", "2026-02-30", "2026-03-01", true},
		{"invalid end date", "2026-11-01", "2026-11-31", true},
		{"year zero", "0000-01-01", "0000-01-02", true},
		{"missing start date", "", "2026-11-30", true},
		{"missing end date", "2026-11-01", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := repo.listHolidaysCalls
			_, err := service.ListHolidays(context.Background(), 1, 2, 1, tt.from, tt.to, false)
			if tt.wantErr && !errors.Is(err, ErrInvalidStaffLeave) {
				t.Fatalf("error=%v want ErrInvalidStaffLeave", err)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			wantCalls := before
			if !tt.wantErr { wantCalls++ }
			if repo.listHolidaysCalls != wantCalls {
				t.Fatalf("repository calls=%d want=%d; invalid ranges must not reach database", repo.listHolidaysCalls, wantCalls)
			}
		})
	}
}

func TestStaffLeaveServiceForwardsHolidayCalendarScope(t *testing.T) {
	repo := &staffLeaveRepositoryStub{}
	service := NewStaffLeaveService(repo)
	_, err := service.ListHolidays(context.Background(), 17, 29, 4, "2026-11-01", "2026-11-30", true)
	if err != nil { t.Fatalf("ListHolidays returned error: %v", err) }
	if repo.listHolidaysCalls != 1 || repo.listedHolidayAcademicYearID != 4 || repo.listedHolidayFrom != "2026-11-01" || repo.listedHolidayTo != "2026-11-30" || !repo.listedHolidayIncludeInactive {
		t.Fatalf("holiday query forwarding mismatch: calls=%d from=%q to=%q includeInactive=%v", repo.listHolidaysCalls, repo.listedHolidayFrom, repo.listedHolidayTo, repo.listedHolidayIncludeInactive)
	}
}

// Reject an offset that cannot be represented before it reaches PostgreSQL.
func TestStaffLeavePaginationRejectsInvalidSearchAndLeaveTypeBeforeRepository(t *testing.T) {
	repo := &staffLeaveRepositoryStub{}
	service := NewStaffLeaveService(repo)
	tests := []struct {
		name string
		search string
		leaveTypeID int64
	}{
		{name: "search too long", search: string(make([]rune, 101))},
		{name: "negative leave type", leaveTypeID: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.ListRequestsPage(context.Background(), 1, 1, "", 0, "", "", "", tt.search, tt.leaveTypeID, 1, 50)
			if !errors.Is(err, ErrInvalidStaffLeave) { t.Fatalf("error=%v, want invalid leave request filters", err) }
			if repo.listPageCalls != 0 { t.Fatal("invalid filters must not reach the repository") }
		})
	}
}

func TestStaffLeavePaginationRejectsOffsetOverflowBeforeRepository(t *testing.T) {
	repo := &staffLeaveRepositoryStub{}
	service := NewStaffLeaveService(repo)
	maxInt := int(^uint(0) >> 1)
	if _, err := service.ListRequestsPage(context.Background(), 1, 1, "", 0, "", "", "", "", 0, maxInt, 100); !errors.Is(err, ErrInvalidStaffLeave) {
		t.Fatalf("expected oversized page to be rejected, got %v", err)
	}
	if repo.listPageCalls != 0 {
		t.Fatalf("oversized page reached repository %d times", repo.listPageCalls)
	}
}


func TestStaffLeavePaginationValidatesFiltersAndForwardsPage(t *testing.T) {
	repo := &staffLeaveRepositoryStub{}
	service := NewStaffLeaveService(repo)
	tests := []struct {
		name, status, onDate, from, to string
		staffID int64
		page, size int
		wantErr bool
	}{
		{name: "valid filtered page", status: "approved", staffID: 17, from: "2026-11-01", to: "2026-11-30", page: 2, size: 25},
		{name: "unknown status", status: "PENDING", page: 1, size: 50, wantErr: true},
		{name: "negative staff ID", staffID: -1, page: 1, size: 50, wantErr: true},
		{name: "mixed date filters", onDate: "2026-11-15", from: "2026-11-01", to: "2026-11-30", page: 1, size: 50, wantErr: true},
		{name: "invalid calendar date", onDate: "2026-02-30", page: 1, size: 50, wantErr: true},
		{name: "incomplete range", from: "2026-11-01", page: 1, size: 50, wantErr: true},
		{name: "range exceeds limit", from: "2026-01-01", to: "2027-01-03", page: 1, size: 50, wantErr: true},
		{name: "zero page", page: 0, size: 50, wantErr: true},
		{name: "page size above maximum", page: 1, size: 101, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := repo.listPageCalls
			_, err := service.ListRequestsPage(context.Background(), 1, 2, tt.status, tt.staffID, tt.onDate, tt.from, tt.to, "", 0, tt.page, tt.size)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidStaffLeave) { t.Fatalf("error=%v want ErrInvalidStaffLeave", err) }
				if repo.listPageCalls != before { t.Fatal("invalid pagination/filter reached repository") }
				return
			}
			if err != nil { t.Fatalf("valid page rejected: %v", err) }
			if repo.listPageCalls != before+1 || repo.pageStatus != tt.status || repo.pageStaffID != tt.staffID || repo.pageNumber != tt.page || repo.pageSize != tt.size {
				t.Fatalf("page forwarding mismatch: calls=%d status=%q staff=%d page=%d size=%d", repo.listPageCalls, repo.pageStatus, repo.pageStaffID, repo.pageNumber, repo.pageSize)
			}
		})
	}
}
