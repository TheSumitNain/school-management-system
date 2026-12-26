package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"school-management-system/internal/middleware"
	"school-management-system/internal/repository"
	"school-management-system/internal/schooltime"

	"github.com/gin-gonic/gin"
)

type timetableListEntriesTestService struct {
	gotActor, gotSchool, gotYear, gotSection, gotTeacher int64
	gotPeriodID int64
	gotDirection string
	gotMyCoverYear int64
	gotMyCoverPage int
	gotMyCoverSize int
	gotLessonSearch string
	gotLessonPage int
	gotLessonSize int
	gotLessonEntryID int64
	gotVersionYearID int64
	gotCreateVersion repository.CreateTimetableVersionInput
	gotPublicationYearID int64
	gotPublicationVersionID int64
	gotWithdrawVersionID int64
	gotWithdrawReason string
	gotImpactInput repository.TimetablePublicationImpactInput
	gotPublishInput repository.PublishTimetableVersionInput
	gotResolvedYearID int64
	gotResolvedSectionID int64
	gotResolvedDate string
	gotDeleteTimezone string
	gotOperationalYearID int64
	gotOperationalSectionID int64
	gotOperationalWeekOf string
	gotOperationalWorkloadYearID int64
	gotOperationalWorkloadWeekOf string
}

func (s *timetableListEntriesTestService) ListVersions(_ context.Context, actor, school, year int64) ([]repository.TimetableVersion, error) {
	s.gotActor, s.gotSchool, s.gotVersionYearID = actor, school, year
	return []repository.TimetableVersion{{ID: 501, AcademicYearID: year, ScopeType: "school_default", DayScopeType: "all_week", WeekdayMask: 127, RevisionNumber: 1, Status: "draft", Name: "Regular"}}, nil
}
func (s *timetableListEntriesTestService) CreateVersion(_ context.Context, actor, school int64, input repository.CreateTimetableVersionInput) (*repository.TimetableVersion, error) {
	s.gotActor, s.gotSchool, s.gotCreateVersion = actor, school, input
	return &repository.TimetableVersion{ID: 502, AcademicYearID: input.AcademicYearID, ScopeType: input.ScopeType, DayScopeType: input.DayScopeType, WeekdayMask: input.WeekdayMask, RevisionNumber: 1, Status: "draft", Name: input.Name}, nil
}
func (s *timetableListEntriesTestService) MoveVersionToDraft(_ context.Context, actor, school, version int64) (int64, error) {
	s.gotActor, s.gotSchool, s.gotWithdrawVersionID = actor, school, version
	return 801, nil
}
func (s *timetableListEntriesTestService) PublicationImpact(_ context.Context, actor, school, version int64, input repository.TimetablePublicationImpactInput) (*repository.TimetablePublicationImpactSnapshot, error) {
	s.gotActor, s.gotSchool, s.gotPublicationYearID, s.gotPublicationVersionID, s.gotImpactInput = actor, school, 0, version, input
	return &repository.TimetablePublicationImpactSnapshot{EffectiveFrom:"2026-12-21", AffectedDates: []string{"2026-12-21"}, AffectedSections:[]int64{8}, AffectedTeachers:[]int64{41}, AffectedRooms:[]string{"Lab"}, CanPublish:true, Conflicts: []repository.TimetablePublicationDateConflict{}, Blockers: []repository.TimetablePublicationOperationalBlocker{}}, nil
}
func (s *timetableListEntriesTestService) PublishVersion(_ context.Context, actor, school, version int64, input repository.PublishTimetableVersionInput) (*repository.TimetablePublication, error) {
	s.gotActor, s.gotSchool, s.gotPublicationYearID, s.gotPublicationVersionID, s.gotPublishInput = actor, school, 0, version, input
	return &repository.TimetablePublication{ID: 77, SchoolID: school, AcademicYearID: 12, TimetableVersionID: version, EffectiveFrom: input.EffectiveFrom}, nil
}

func (s *timetableListEntriesTestService) ScheduleVersionPublication(_ context.Context, actor, school, version int64, effectiveFrom, reason string) (*repository.TimetablePublicationScheduleResult, error) {
	s.gotActor, s.gotSchool, s.gotPublicationVersionID = actor, school, version
	return &repository.TimetablePublicationScheduleResult{
		Schedule: &repository.TimetablePublicationSchedule{ID: 91, SchoolID: school, TimetableVersionID: version, EffectiveFrom: effectiveFrom, Status: "scheduled", Reason: reason},
		Impact: &repository.TimetablePublicationImpactSnapshot{EffectiveFrom: effectiveFrom, CanPublish: true},
	}, nil
}
func (s *timetableListEntriesTestService) ListVersionPublicationSchedules(_ context.Context, actor, school, version int64) ([]repository.TimetablePublicationSchedule, error) {
	s.gotActor, s.gotSchool, s.gotPublicationVersionID = actor, school, version
	return []repository.TimetablePublicationSchedule{{ID: 91, SchoolID: school, TimetableVersionID: version, EffectiveFrom: "2026-12-21", Status: "scheduled"}}, nil
}

func (s *timetableListEntriesTestService) CancelVersionPublicationSchedule(_ context.Context, actor, school, scheduleID int64) error {
	s.gotActor, s.gotSchool, s.gotPublicationVersionID = actor, school, scheduleID
	return nil
}
func (s *timetableListEntriesTestService) ListTimetablePublicationAlerts(_ context.Context, actor, school int64) ([]repository.TimetablePublicationAlert,error) {
	s.gotActor,s.gotSchool=actor,school
	return []repository.TimetablePublicationAlert{},nil
}
func (s *timetableListEntriesTestService) AcknowledgeTimetablePublicationAlert(_ context.Context,actor,school,alertID int64) error {
	s.gotActor,s.gotSchool,s.gotPublicationVersionID=actor,school,alertID
	return nil
}

func (s *timetableListEntriesTestService) CurrentYear(context.Context, int64, int64) (*repository.AcademicYear, error) {
	return &repository.AcademicYear{ID: 12}, nil
}
func (s *timetableListEntriesTestService) ListPeriods(context.Context, int64, int64, int64) ([]repository.TimetablePeriod, error) {
	return nil, nil
}
func (s *timetableListEntriesTestService) SavePeriod(context.Context, int64, int64, int64, int64, int, string, string, string, bool) (*repository.TimetablePeriod, error) {
	return nil, nil
}
func (s *timetableListEntriesTestService) ReorderPeriod(_ context.Context, actor, school, year, periodID int64, direction string) ([]repository.TimetablePeriod, error) {
	s.gotActor, s.gotSchool, s.gotYear, s.gotPeriodID, s.gotDirection = actor, school, year, periodID, direction
	return []repository.TimetablePeriod{{ID: periodID, PeriodNumber: 2}}, nil
}
func (s *timetableListEntriesTestService) SubstitutionLessonOptions(_ context.Context, actor, school, year int64, search string, page, pageSize int, entryID int64) (repository.TimetableEntryOptionsPage, error) {
	s.gotActor, s.gotSchool, s.gotYear = actor, school, year
	s.gotLessonSearch, s.gotLessonPage, s.gotLessonSize, s.gotLessonEntryID = search, page, pageSize, entryID
	return repository.TimetableEntryOptionsPage{Items: []repository.TimetableEntry{{ID: 987}}, Total: 51}, nil
}
func (s *timetableListEntriesTestService) MySubstitutionCovers(_ context.Context, actor, school, year int64, page, pageSize int) (repository.StaffSubstitutionPage, error) {
	s.gotActor, s.gotSchool, s.gotMyCoverYear, s.gotMyCoverPage, s.gotMyCoverSize = actor, school, year, page, pageSize
	return repository.StaffSubstitutionPage{Items: []repository.StaffSubstitution{{ID: 123, SubstituteTeacherPrincipalID: actor}}, Total: 1}, nil
}
func (s *timetableListEntriesTestService) OperationalWorkloadReport(_ context.Context, actor, school, year int64, weekOf string) ([]repository.TeacherWorkloadReportRow, error) {
	s.gotActor, s.gotSchool, s.gotOperationalWorkloadYearID, s.gotOperationalWorkloadWeekOf = actor, school, year, weekOf
	return []repository.TeacherWorkloadReportRow{{TeacherPrincipalID: actor, DayOfWeek: 1, ScheduledPeriods: 2}}, nil
}
func (s *timetableListEntriesTestService) OperationalWeek(_ context.Context, actor, school, year, section int64, weekOf string) (*repository.OperationalTimetableWeek, error) {
	s.gotActor, s.gotSchool, s.gotOperationalYearID, s.gotOperationalSectionID, s.gotOperationalWeekOf = actor, school, year, section, weekOf
	return &repository.OperationalTimetableWeek{
		WeekStart: "2026-12-21",
		Periods: []repository.OperationalTimetablePeriod{
			{TimetablePeriod: repository.TimetablePeriod{ID: 77, PeriodNumber: 1}, DayOfWeek: 1},
			{TimetablePeriod: repository.TimetablePeriod{ID: 78, PeriodNumber: 2}, DayOfWeek: 2},
		},
		Entries: []repository.OperationalTimetableEntry{
			{TimetableEntry: repository.TimetableEntry{ID: 201, TeacherPrincipalID: 41, PeriodID: 77, DayOfWeek: 1}},
			{TimetableEntry: repository.TimetableEntry{ID: 202, TeacherPrincipalID: 42, PeriodID: 78, DayOfWeek: 2}},
		},
	}, nil
}
func (s *timetableListEntriesTestService) ResolvedEntriesForDate(_ context.Context, actor, school, year, section int64, date string) ([]repository.TimetableEntry, error) {
	s.gotActor, s.gotSchool, s.gotResolvedYearID, s.gotResolvedSectionID, s.gotResolvedDate = actor, school, year, section, date
	return []repository.TimetableEntry{{ID: 199, DayOfWeek: 1}}, nil
}
func (s *timetableListEntriesTestService) ListEntries(_ context.Context, actor, school, year, section, teacher int64) ([]repository.TimetableEntry, error) {
	s.gotActor, s.gotSchool, s.gotYear, s.gotSection, s.gotTeacher = actor, school, year, section, teacher
	return []repository.TimetableEntry{{ID: 99, HasSubstitutionHistory: true}}, nil
}
func (s *timetableListEntriesTestService) WorkloadReport(_ context.Context, actor, school, year int64) ([]repository.TeacherWorkloadReportRow, error) {
	s.gotActor, s.gotSchool, s.gotYear = actor, school, year
	return []repository.TeacherWorkloadReportRow{}, nil
}
func (s *timetableListEntriesTestService) SaveEntry(context.Context, int64, int64, int64, int64, int64, int64, int64, int64, int64, int, *string) (*repository.TimetableEntry, error) {
	return nil, nil
}
func (s *timetableListEntriesTestService) DeleteEntry(ctx context.Context, actor, school, year, entry int64) error {
	calendar, err := schooltime.CalendarFromContext(ctx)
	if err != nil {
		s.gotDeleteTimezone = ""
		return nil
	}
	s.gotDeleteTimezone, _ = calendar.Timezone()
	return nil
}

func newTimetableListEntriesTestContext(query string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest("GET", "/school/timetable/entries?"+query, nil)
	ctx.Set(middleware.ContextPrincipalIDKey, int64(41))
	ctx.Set(middleware.ContextSchoolIDKey, int64(7))
	return ctx, recorder
}


func TestTimetableDeleteEntryPassesAuthenticatedSchoolCalendar(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("academic_year_id=12")
	ctx.Request = httptest.NewRequest(http.MethodDelete, "/school/timetable/entries/99?academic_year_id=12", nil)
	ctx.Params = gin.Params{{Key: "entryID", Value: "99"}}
	ctx.Set(middleware.ContextSchoolTimezoneConfiguredKey, true)
	ctx.Set(middleware.ContextSchoolTimezoneKey, "Asia/Kolkata")

	handler.DeleteEntry(ctx)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if service.gotDeleteTimezone != "Asia/Kolkata" {
		t.Fatalf("delete operation timezone = %q, want Asia/Kolkata", service.gotDeleteTimezone)
	}
}

func TestTimetableWorkloadReportPassesAcademicYearScope(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("academic_year_id=12")

	handler.WorkloadReport(ctx)

	if recorder.Code != 200 {
		t.Fatalf("expected status 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if service.gotActor != 41 || service.gotSchool != 7 || service.gotYear != 12 {
		t.Fatalf("unexpected workload scope: actor=%d school=%d year=%d", service.gotActor, service.gotSchool, service.gotYear)
	}
}

func TestTimetableMySubstitutionCoversAreScopedToAuthenticatedTeacher(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("academic_year_id=12&page=2&page_size=25")
	handler.MySubstitutionCovers(ctx)
	if recorder.Code != 200 { t.Fatalf("expected status 200, got %d: %s", recorder.Code, recorder.Body.String()) }
	if !strings.Contains(recorder.Body.String(), `"substitute_teacher_principal_id":41`) { t.Fatalf("own teacher cover missing: %s", recorder.Body.String()) }
	if service.gotActor != 41 || service.gotSchool != 7 || service.gotMyCoverYear != 12 || service.gotMyCoverPage != 2 || service.gotMyCoverSize != 25 {
		t.Fatalf("unexpected own-cover scope: %+v", service)
	}
}

func TestTimetableMySubstitutionCoversRejectsInvalidPagination(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("academic_year_id=12&page=0")
	handler.MySubstitutionCovers(ctx)
	if recorder.Code != 400 { t.Fatalf("expected status 400, got %d: %s", recorder.Code, recorder.Body.String()) }
	if service.gotMyCoverYear != 0 { t.Fatal("service must not run with invalid pagination") }
}


func TestTimetableSubstitutionLessonOptionsPassesSearchPaginationAndExactEntryScope(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("academic_year_id=12&search=%20math%20&page=3&page_size=25&entry_id=987")
	handler.SubstitutionLessonOptions(ctx)
	if recorder.Code != 200 { t.Fatalf("expected status 200, got %d: %s", recorder.Code, recorder.Body.String()) }
	if !strings.Contains(recorder.Body.String(), `"page_size":25`) || !strings.Contains(recorder.Body.String(), `"total":51`) || !strings.Contains(recorder.Body.String(), `"id":987`) {
		t.Fatalf("expected bounded page metadata and lesson row: %s", recorder.Body.String())
	}
	if service.gotActor != 41 || service.gotSchool != 7 || service.gotYear != 12 || service.gotLessonSearch != "math" || service.gotLessonPage != 3 || service.gotLessonSize != 25 || service.gotLessonEntryID != 987 {
		t.Fatalf("unexpected lesson lookup scope: %+v", service)
	}
}

func TestTimetableSubstitutionLessonOptionsRejectsInvalidPaginationAndEntryID(t *testing.T) {
	for _, query := range []string{"academic_year_id=12&page=0", "academic_year_id=12&page_size=101", "academic_year_id=12&entry_id=0"} {
		service := &timetableListEntriesTestService{}
		handler := NewTimetableHandler(service)
		ctx, recorder := newTimetableListEntriesTestContext(query)
		handler.SubstitutionLessonOptions(ctx)
		if recorder.Code != 400 { t.Fatalf("query %q: expected status 400, got %d: %s", query, recorder.Code, recorder.Body.String()) }
		if service.gotLessonPage != 0 { t.Fatalf("query %q: service must not run for invalid lookup arguments", query) }
	}
}

func TestTimetableListEntriesPassesTeacherScope(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("academic_year_id=12&section_id=8&teacher_principal_id=55")

	handler.ListEntries(ctx)

	if recorder.Code != 200 {
		t.Fatalf("expected status 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), `"has_substitution_history":true`) { t.Fatalf("history flag missing from timetable response: %s", recorder.Body.String()) }
	if service.gotActor != 41 || service.gotSchool != 7 || service.gotYear != 12 || service.gotSection != 8 || service.gotTeacher != 55 {
		t.Fatalf("unexpected scoped arguments: actor=%d school=%d year=%d section=%d teacher=%d",
			service.gotActor, service.gotSchool, service.gotYear, service.gotSection, service.gotTeacher)
	}
}

func TestTimetableReorderPeriodPassesScopedSwapRequest(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("")
	ctx.Request = httptest.NewRequest("POST", "/school/timetable/periods/73/reorder", strings.NewReader(`{"academic_year_id":12,"direction":"up"}`))
	ctx.Params = gin.Params{{Key:"periodID",Value:"73"}}
	handler.ReorderPeriod(ctx)
	if recorder.Code != 200 { t.Fatalf("expected status 200, got %d: %s",recorder.Code,recorder.Body.String()) }
	if service.gotActor!=41 || service.gotSchool!=7 || service.gotYear!=12 || service.gotPeriodID!=73 || service.gotDirection!="up" {
		t.Fatalf("unexpected reorder scope: %+v",service)
	}
}
func TestTimetableReorderPeriodRejectsInvalidDirection(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("")
	ctx.Request = httptest.NewRequest("POST", "/school/timetable/periods/73/reorder", strings.NewReader(`{"academic_year_id":12,"direction":"sideways"}`))
	ctx.Params = gin.Params{{Key:"periodID",Value:"73"}}
	handler.ReorderPeriod(ctx)
	if recorder.Code != 400 { t.Fatalf("expected status 400, got %d: %s",recorder.Code,recorder.Body.String()) }
	if service.gotPeriodID!=0 { t.Fatal("service must not be called for invalid reorder direction") }
}

func TestTimetableListEntriesRejectsInvalidTeacherScope(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("academic_year_id=12&teacher_principal_id=0")

	handler.ListEntries(ctx)

	if recorder.Code != 400 {
		t.Fatalf("expected status 400, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if service.gotYear != 0 || service.gotTeacher != 0 {
		t.Fatalf("service must not be called for invalid teacher filter: %+v", service)
	}
}

func TestTimetableErrorExplainsSpecificSlotConflict(t *testing.T) {
	tests := []struct {
		name string
		err error
		code string
		message string
	}{
		{
			name: "teacher conflict",
			err: repository.ErrTimetableTeacherConflict,
			code: "timetable_teacher_conflict",
			message: "This teacher is already scheduled in another class during the selected period. Choose another teacher or period.",
		},
		{
			name: "section conflict",
			err: repository.ErrTimetableSectionConflict,
			code: "timetable_section_conflict",
			message: "This section already has a class during the selected period. Choose another period.",
		},
		{
			name: "active substitution protects period timing",
			err: repository.ErrTimetableSubstitutionConflict,
			code: "timetable_substitution_conflict",
			message: "A current or future substitute assignment uses this timetable slot.",
		},
		{
			name: "period is already at ordering boundary",
			err: repository.ErrTimetablePeriodBoundary,
			code: "timetable_period_boundary",
			message: "This period is already at the edge of the period order.",
		},
		{
			name: "occupied period cannot become break",
			err: repository.ErrTimetablePeriodInUse,
			code: "timetable_period_in_use",
			message: "Move the scheduled classes to another teaching period before converting this period into a break.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, recorder := newTimetableListEntriesTestContext("")
			timetableError(ctx, tt.err, "Timetable entry")
			if recorder.Code != 409 {
				t.Fatalf("expected status 409, got %d: %s", recorder.Code, recorder.Body.String())
			}
			body := recorder.Body.String()
			if !strings.Contains(body, tt.code) || !strings.Contains(body, tt.message) {
				t.Fatalf("response does not explain the conflict: %s", body)
			}
		})
	}
}


func TestTimetablePublicationOverlapReturnsNamedInclusiveDateRange(t *testing.T) {
	ctx, recorder := newTimetableListEntriesTestContext("")
	err := &repository.TimetablePublicationOverlapError{
		PublicationID: 91,
		TimetableVersionID: 42,
		TimetableName: "March timetable",
		EffectiveFrom: "2027-03-31",
		ConflictingStartDate: "2027-03-01",
		ConflictingEndDate: "2027-03-31",
	}
	timetableError(ctx, err, "Timetable publication")
	if recorder.Code != http.StatusConflict {
		t.Fatalf("status=%d body=%s; want HTTP 409", recorder.Code, recorder.Body.String())
	}
	body := recorder.Body.String()
	for _, expected := range []string{
		"timetable_publication_overlap", "March timetable", "2027-03-31",
		"2027-03-01", "conflicting_start_date", "conflicting_end_date",
	} {
		if !strings.Contains(body, expected) {
			t.Fatalf("overlap response omits %q: %s", expected, body)
		}
	}
}

func TestTimetableHistoryProtectedDeletionReturnsConflict(t *testing.T) {
	ctx, recorder := newTimetableListEntriesTestContext("")
	timetableError(ctx, repository.ErrTimetableHistoryProtected, "Timetable entry")
	if recorder.Code != 409 {
		t.Fatalf("expected status 409, got %d: %s", recorder.Code, recorder.Body.String())
	}
	body := recorder.Body.String()
	if !strings.Contains(body, "timetable_history_protected") || !strings.Contains(body, "has substitution history and cannot be removed") {
		t.Fatalf("history-protection response is unclear: %s", body)
	}
}


func TestTimetableListVersionsUsesAuthenticatedSchoolAndYear(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("academic_year_id=2027")
	handler.ListVersions(ctx)
	if recorder.Code != 200 { t.Fatalf("expected status 200, got %d: %s", recorder.Code, recorder.Body.String()) }
	if service.gotActor != 41 || service.gotSchool != 7 || service.gotVersionYearID != 2027 {
		t.Fatalf("unexpected timetable version scope actor=%d school=%d year=%d", service.gotActor, service.gotSchool, service.gotVersionYearID)
	}
	if !strings.Contains(recorder.Body.String(), `"revision_number":1`) { t.Fatalf("version metadata missing: %s", recorder.Body.String()) }
}

func TestTimetableCreateVersionPassesDraftMetadata(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("")
	ctx.Request = httptest.NewRequest("POST", "/school/timetable/versions", strings.NewReader(`{"academic_year_id":2027,"scope_type":"school_default","day_scope_type":"selected_weekdays","weekday_mask":63,"priority":10,"name":"Saturday pattern"}`))
	ctx.Request.Header.Set("Content-Type", "application/json")
	handler.CreateVersion(ctx)
	if recorder.Code != 201 { t.Fatalf("expected status 201, got %d: %s", recorder.Code, recorder.Body.String()) }
	got := service.gotCreateVersion
	if service.gotActor != 41 || service.gotSchool != 7 || got.AcademicYearID != 2027 || got.ScopeType != "school_default" || got.DayScopeType != "selected_weekdays" || got.WeekdayMask != 63 || got.Priority != 10 || got.Name != "Saturday pattern" {
		t.Fatalf("unexpected draft metadata passed to service: actor=%d school=%d input=%+v", service.gotActor, service.gotSchool, got)
	}
}

func TestTimetableListVersionsRejectsMissingAcademicYear(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("")
	handler.ListVersions(ctx)
	if recorder.Code != 400 { t.Fatalf("expected status 400, got %d: %s", recorder.Code, recorder.Body.String()) }
	if service.gotVersionYearID != 0 { t.Fatal("version service must not run without an academic year") }
}


func TestTimetablePublicationImpactPassesAuthenticatedScopeAndPreviewInput(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("")
	ctx.Request = httptest.NewRequest("POST", "/school/timetable/versions/502/publication-preview", strings.NewReader(`{"effective_from":"2026-12-21"}`))
	ctx.Params = gin.Params{{Key:"versionID", Value:"502"}}
	handler.PublicationImpact(ctx)
	if recorder.Code != 200 { t.Fatalf("expected status 200, got %d: %s", recorder.Code, recorder.Body.String()) }
	if !strings.Contains(recorder.Body.String(), `"affected_dates":["2026-12-21"]`) || !strings.Contains(recorder.Body.String(), `"can_publish":true`) || !strings.Contains(recorder.Body.String(), `"affected_sections":[8]`) {
		t.Fatalf("publication preview summary missing fields: %s", recorder.Body.String())
	}
	if service.gotActor != 41 || service.gotSchool != 7 || service.gotPublicationYearID != 0 || service.gotPublicationVersionID != 502 ||
		service.gotImpactInput.EffectiveFrom != "2026-12-21" || service.gotImpactInput.Reason != "Publication impact preview" {
		t.Fatalf("unexpected publication impact arguments: %+v", service)
	}
}

func TestTimetablePublishVersionPassesAuthenticatedScopeAndReason(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("")
	ctx.Request = httptest.NewRequest("POST", "/school/timetable/versions/502/publish", strings.NewReader(`{"effective_from":"2026-12-21","reason":"Approved timetable"}`))
	ctx.Params = gin.Params{{Key:"versionID", Value:"502"}}
	handler.PublishVersion(ctx)
	if recorder.Code != 201 { t.Fatalf("expected status 201, got %d: %s", recorder.Code, recorder.Body.String()) }
	if !strings.Contains(recorder.Body.String(), `"timetable_version_id":502`) { t.Fatalf("publication response missing version identity: %s", recorder.Body.String()) }
	if service.gotActor != 41 || service.gotSchool != 7 || service.gotPublicationYearID != 0 || service.gotPublicationVersionID != 502 ||
		service.gotPublishInput.EffectiveFrom != "2026-12-21" || service.gotPublishInput.Reason != "Approved timetable" {
		t.Fatalf("unexpected publication arguments: %+v", service)
	}
}

func TestTimetablePublishVersionAcceptsNonASCIISpaceReasonPerDatabaseContract(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("")
	ctx.Request = httptest.NewRequest("POST", "/school/timetable/versions/502/publish", strings.NewReader(`{"effective_from":"2026-12-21","reason":"\u00a0"}`))
	ctx.Params = gin.Params{{Key:"versionID", Value:"502"}}
	handler.PublishVersion(ctx)
	if recorder.Code != 201 {
		t.Fatalf("expected status 201 for a non-ASCII whitespace reason accepted by PostgreSQL btrim contract, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if service.gotPublishInput.Reason != "\u00a0" {
		t.Fatalf("handler changed non-ASCII reason: got %q", service.gotPublishInput.Reason)
	}
}

func TestTimetableErrorDistinguishesAlreadyPublishedVersion(t *testing.T) {
	ctx, recorder := newTimetableListEntriesTestContext("")
	timetableError(ctx, repository.ErrTimetablePublicationVersionAlreadyPublished, "Timetable publication")
	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d; want %d: %s", recorder.Code, http.StatusConflict, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), `"code":"timetable_version_already_published"`) ||
		!strings.Contains(recorder.Body.String(), "already Published") {
		t.Fatalf("response must explain that this version is already Published, not report a stale chain: %s", recorder.Body.String())
	}
}

func TestTimetablePublicationEndpointsRejectInvalidPayloadBeforeService(t *testing.T) {
	for _, tc := range []struct{name, path, body string; impact bool}{
		{name:"preview missing effective date", path:"/school/timetable/versions/502/publication-preview", body:`{}`, impact:true},
		{name:"publish malformed payload", path:"/school/timetable/versions/502/publish", body:`{"effective_from":"2026-12-21"}`},
	} {
		service := &timetableListEntriesTestService{}
		handler := NewTimetableHandler(service)
		ctx, recorder := newTimetableListEntriesTestContext("")
		ctx.Request = httptest.NewRequest("POST", tc.path, strings.NewReader(tc.body))
		ctx.Params = gin.Params{{Key:"versionID", Value:"502"}}
		if tc.impact { handler.PublicationImpact(ctx) } else { handler.PublishVersion(ctx) }
		if recorder.Code != 400 { t.Fatalf("%s: expected status 400, got %d: %s", tc.name, recorder.Code, recorder.Body.String()) }
		if service.gotPublicationVersionID != 0 { t.Fatalf("%s: service ran for invalid payload", tc.name) }
	}
}


func TestTimetablePublicationEndpointsRejectInvalidVersionPathBeforeService(t *testing.T) {
	for _, tc := range []struct {
		name string
		path string
		body string
		impact bool
		versionID string
	}{
		{name: "preview nonnumeric version", path: "/school/timetable/versions/not-a-number/publication-preview", body: `{"effective_from":"2026-12-21"}`, impact: true, versionID: "not-a-number"},
		{name: "preview zero version", path: "/school/timetable/versions/0/publication-preview", body: `{"effective_from":"2026-12-21"}`, impact: true, versionID: "0"},
		{name: "preview negative version", path: "/school/timetable/versions/-1/publication-preview", body: `{"effective_from":"2026-12-21"}`, impact: true, versionID: "-1"},
		{name: "publish nonnumeric version", path: "/school/timetable/versions/not-a-number/publish", body: `{"effective_from":"2026-12-21","reason":"Approved timetable"}`, versionID: "not-a-number"},
		{name: "publish zero version", path: "/school/timetable/versions/0/publish", body: `{"effective_from":"2026-12-21","reason":"Approved timetable"}`, versionID: "0"},
		{name: "publish negative version", path: "/school/timetable/versions/-1/publish", body: `{"effective_from":"2026-12-21","reason":"Approved timetable"}`, versionID: "-1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := &timetableListEntriesTestService{}
			handler := NewTimetableHandler(service)
			ctx, recorder := newTimetableListEntriesTestContext("")
			ctx.Request = httptest.NewRequest("POST", tc.path, strings.NewReader(tc.body))
			ctx.Params = gin.Params{{Key: "versionID", Value: tc.versionID}}
			if tc.impact {
				handler.PublicationImpact(ctx)
			} else {
				handler.PublishVersion(ctx)
			}
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, recorder.Code, recorder.Body.String())
			}
			if service.gotPublicationVersionID != 0 {
				t.Fatalf("publication service must not run for invalid version path %q", tc.versionID)
			}
		})
	}
}


func TestTimetablePublicationEndpointsRequireAuthenticatedMiddlewareScope(t *testing.T) {
	for _, tc := range []struct {
		name string
		path string
		body string
		impact bool
	}{
		{name: "preview", path: "/school/timetable/versions/502/publication-preview", body: `{"effective_from":"2026-12-21"}`, impact: true},
		{name: "publish", path: "/school/timetable/versions/502/publish", body: `{"effective_from":"2026-12-21","reason":"Approved timetable"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := &timetableListEntriesTestService{}
			handler := NewTimetableHandler(service)
			ctx, recorder := newTimetableListEntriesTestContext("")
			ctx.Request = httptest.NewRequest("POST", tc.path, strings.NewReader(tc.body))
			ctx.Params = gin.Params{{Key: "versionID", Value: "502"}}
			ctx.Keys = nil
			if tc.impact {
				handler.PublicationImpact(ctx)
			} else {
				handler.PublishVersion(ctx)
			}
			if recorder.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d: %s", http.StatusUnauthorized, recorder.Code, recorder.Body.String())
			}
			if service.gotPublicationVersionID != 0 {
				t.Fatal("publication service must not run without authenticated middleware scope")
			}
		})
	}
}

func TestTimetablePublicationAssertionFailureReturnsGenericForbidden(t *testing.T) {
	ctx, recorder := newTimetableListEntriesTestContext("")
	timetableError(ctx, repository.ErrTimetablePublicationAuthorization, "Timetable")
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusForbidden, recorder.Body.String())
	}
	body := recorder.Body.String()
	if !strings.Contains(body, "timetable_publication_authorization_failed") ||
		!strings.Contains(body, "not authorized to publish") {
		t.Fatalf("generic publication authorization response missing: %s", body)
	}
	for _, secret := range []string{"sensitive verifier detail", "MAC", "nonce", "key bytes"} {
		if strings.Contains(body, secret) {
			t.Fatalf("response leaked verifier detail %q: %s", secret, body)
		}
	}
}


// Embedding the management interface keeps the handler's base dependency
// satisfied while deliberately omitting the optional publication capability.
type timetablePublicationUnavailableService struct {
	TimetableManagementService
}

func TestTimetablePublicationEndpointsFailClosedWhenCapabilityIsUnavailable(t *testing.T) {
	tests := []struct {
		name   string
		method func(*TimetableHandler, *gin.Context)
		path   string
		body   string
	}{
		{
			name: "publication preview",
			method: (*TimetableHandler).PublicationImpact,
			path: "/school/timetable/versions/502/publication-preview",
			body: `{"effective_from":"2026-12-21"}`,
		},
		{
			name: "publish",
			method: (*TimetableHandler).PublishVersion,
			path: "/school/timetable/versions/502/publish",
			body: `{"effective_from":"2026-12-21","reason":"Approved timetable"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewTimetableHandler(timetablePublicationUnavailableService{})
			ctx, recorder := newTimetableListEntriesTestContext("")
			ctx.Request = httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body))
			ctx.Request.Header.Set("Content-Type", "application/json")
			ctx.Params = gin.Params{{Key: "versionID", Value: "502"}}

			tt.method(handler, ctx)

			if recorder.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusServiceUnavailable, recorder.Body.String())
			}
			if !strings.Contains(recorder.Body.String(), "Timetable publication") &&
				!strings.Contains(recorder.Body.String(), "publication") {
				t.Fatalf("response does not identify the unavailable capability: %s", recorder.Body.String())
			}
		})
	}
}


func TestTimetablePublisherUnavailableReturnsServiceUnavailable(t *testing.T) {
	ctx, recorder := newTimetableListEntriesTestContext("")
	timetableError(ctx, repository.ErrTimetablePublisherUnavailable, "Timetable publication")

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusServiceUnavailable, recorder.Body.String())
	}
	body := recorder.Body.String()
	if !strings.Contains(body, `"code":"timetable_publisher_unavailable"`) {
		t.Fatalf("stable publisher-unavailable code missing: %s", body)
	}
	if strings.Contains(body, "database") || strings.Contains(body, "connection") {
		t.Fatalf("internal publisher connection details leaked: %s", body)
	}
}

func TestTimetableResolvedEntriesRequiresDateAndPassesAuthenticatedScope(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("academic_year_id=12&section_id=8&date=2026-12-21")
	handler.ResolvedEntriesForDate(ctx)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), `"id":199`) || !strings.Contains(recorder.Body.String(), `"date":"2026-12-21"`) {
		t.Fatalf("resolved entry response missing: %s", recorder.Body.String())
	}
	if service.gotActor != 41 || service.gotSchool != 7 || service.gotResolvedYearID != 12 ||
		service.gotResolvedSectionID != 8 || service.gotResolvedDate != "2026-12-21" {
		t.Fatalf("unexpected resolved timetable scope: %+v", service)
	}
}

func TestTimetableResolvedEntriesRejectsMissingDate(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("academic_year_id=12&section_id=8")
	handler.ResolvedEntriesForDate(ctx)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}
	if service.gotResolvedYearID != 0 {
		t.Fatal("resolved timetable service must not run without a requested school-local date")
	}
}

func TestTimetableOperationalWeekIgnoresCalendarWeekAnchor(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("academic_year_id=12&section_id=8&week_of=2026-12-23")
	handler.OperationalWeek(ctx)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if service.gotActor != 41 || service.gotSchool != 7 || service.gotOperationalYearID != 12 ||
		service.gotOperationalSectionID != 8 || service.gotOperationalWeekOf != "" {
		t.Fatalf("unexpected recurring operational week scope: %+v", service)
	}
}

func TestTimetableOperationalWeekFiltersTeacherEntriesAndPeriods(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("academic_year_id=12&teacher_principal_id=42")
	handler.OperationalWeek(ctx)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	body := recorder.Body.String()
	if !strings.Contains(body, `"id":202`) || strings.Contains(body, `"id":201`) ||
		!strings.Contains(body, `"teacher_principal_id":42`) || strings.Contains(body, `"teacher_principal_id":41`) ||
		!strings.Contains(body, `"id":78`) || strings.Contains(body, `"id":77`) {
		t.Fatalf("operational week was not filtered to the requested teacher and their periods: %s", body)
	}
}

func TestTimetableOperationalWeekRejectsInvalidTeacher(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("academic_year_id=12&teacher_principal_id=0")
	handler.OperationalWeek(ctx)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}
	if service.gotOperationalYearID != 0 {
		t.Fatal("operational week service must not run with an invalid teacher filter")
	}
}

func TestTimetableOperationalWeekRejectsInvalidSection(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("academic_year_id=12&section_id=-1")
	handler.OperationalWeek(ctx)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}
	if service.gotOperationalYearID != 0 {
		t.Fatal("operational week service must not run with an invalid section filter")
	}
}

func TestTimetableOperationalWorkloadReportPassesWeekAnchorAndAuthenticatedScope(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("academic_year_id=12&week_of=2026-12-21")
	handler.OperationalWorkloadReport(ctx)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), `"scheduled_periods":2`) {
		t.Fatalf("operational workload response missing: %s", recorder.Body.String())
	}
	if service.gotActor != 41 || service.gotSchool != 7 || service.gotOperationalWorkloadYearID != 12 ||
		service.gotOperationalWorkloadWeekOf != "2026-12-21" {
		t.Fatalf("unexpected operational workload scope: %+v", service)
	}
}

func TestTimetableOperationalWorkloadReportRequiresAcademicYear(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("week_of=2026-12-21")
	handler.OperationalWorkloadReport(ctx)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}
	if service.gotOperationalWorkloadYearID != 0 {
		t.Fatal("operational workload service must not run without an academic year")
	}
}


func TestTimetableScheduleVersionPublicationValidatesPayloadAndReturnsSchedule(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("")
	ctx.Request.Method = http.MethodPost
	ctx.Request = httptest.NewRequest(http.MethodPost, "/school/timetable/versions/502/publication-schedules", strings.NewReader(`{"effective_from":"2026-12-21","reason":"Start new timetable"}`))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Params = gin.Params{{Key:"versionID",Value:"502"}}
	handler.ScheduleVersionPublication(ctx)
	if recorder.Code != http.StatusCreated || !strings.Contains(recorder.Body.String(), `"status":"scheduled"`) {
		t.Fatalf("unexpected schedule response (%d): %s", recorder.Code, recorder.Body.String())
	}
	if service.gotActor != 41 || service.gotSchool != 7 || service.gotPublicationVersionID != 502 {
		t.Fatalf("unexpected authenticated schedule scope: %+v", service)
	}
}

func TestTimetableScheduleVersionPublicationRejectsMissingReason(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("")
	ctx.Request = httptest.NewRequest(http.MethodPost, "/school/timetable/versions/502/publication-schedules", strings.NewReader(`{"effective_from":"2026-12-21"}`))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Params = gin.Params{{Key:"versionID",Value:"502"}}
	handler.ScheduleVersionPublication(ctx)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}
}

func TestTimetableListVersionPublicationSchedulesUsesAuthenticatedVersion(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("")
	ctx.Request = httptest.NewRequest(http.MethodGet, "/school/timetable/versions/502/publication-schedules", nil)
	ctx.Params = gin.Params{{Key:"versionID",Value:"502"}}
	handler.ListVersionPublicationSchedules(ctx)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"status":"scheduled"`) {
		t.Fatalf("unexpected schedule list response (%d): %s", recorder.Code, recorder.Body.String())
	}
	if service.gotActor != 41 || service.gotSchool != 7 || service.gotPublicationVersionID != 502 {
		t.Fatalf("unexpected authenticated schedule-list scope: %+v", service)
	}
}


func TestTimetableCancelVersionPublicationScheduleUsesAuthenticatedSchool(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("")
	ctx.Request = httptest.NewRequest(http.MethodPost, "/school/timetable/publication-schedules/91/cancel", nil)
	ctx.Params = gin.Params{{Key: "scheduleID", Value: "91"}}

	handler.CancelVersionPublicationSchedule(ctx)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if service.gotActor != 41 || service.gotSchool != 7 || service.gotPublicationVersionID != 91 {
		t.Fatalf("unexpected cancellation scope: actor=%d school=%d schedule=%d", service.gotActor, service.gotSchool, service.gotPublicationVersionID)
	}
}


func TestTimetableErrorMapsSchoolWideAutoPublishScheduleRules(t *testing.T) {
	for _, tt := range []struct{err error; code string}{
		{repository.ErrTimetablePublicationScheduleConflict,"timetable_publication_schedule_conflict"},
		{repository.ErrTimetablePublicationScheduleInvalid,"timetable_publication_schedule_invalid"},
	} {
		recorder:=httptest.NewRecorder()
		ctx,_:=gin.CreateTestContext(recorder)
		timetableError(ctx,tt.err,"Timetable publication schedule")
		if recorder.Code!=http.StatusConflict || !strings.Contains(recorder.Body.String(),tt.code) {
			t.Fatalf("error %v response status=%d body=%s; want 409 and %s",tt.err,recorder.Code,recorder.Body.String(),tt.code)
		}
	}
}


func TestTimetableListPublicationAlertsUsesAuthenticatedSchool(t *testing.T) {
	service:=&timetableListEntriesTestService{}
	handler:=NewTimetableHandler(service)
	ctx,recorder:=newTimetableListEntriesTestContext("")
	ctx.Request=httptest.NewRequest(http.MethodGet,"/school/timetable/publication-alerts",nil)
	handler.ListPublicationAlerts(ctx)
	if recorder.Code!=http.StatusOK || !strings.Contains(recorder.Body.String(),`"alerts":[]`) {
		t.Fatalf("unexpected alert list response (%d): %s",recorder.Code,recorder.Body.String())
	}
	if service.gotActor!=41 || service.gotSchool!=7 {
		t.Fatalf("alert list did not use authenticated scope: actor=%d school=%d",service.gotActor,service.gotSchool)
	}
}

func TestTimetableAcknowledgePublicationAlertUsesAuthenticatedSchool(t *testing.T) {
	service:=&timetableListEntriesTestService{}
	handler:=NewTimetableHandler(service)
	ctx,recorder:=newTimetableListEntriesTestContext("")
	ctx.Request=httptest.NewRequest(http.MethodPost,"/school/timetable/publication-alerts/73/acknowledge",nil)
	ctx.Params=gin.Params{{Key:"alertID",Value:"73"}}
	handler.AcknowledgePublicationAlert(ctx)
	if recorder.Code!=http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s",recorder.Code,http.StatusOK,recorder.Body.String())
	}
	if service.gotActor!=41 || service.gotSchool!=7 || service.gotPublicationVersionID!=73 {
		t.Fatalf("alert acknowledgement did not use authenticated scope: %+v",service)
	}
}


func TestTimetableErrorMapsUnsupportedTimetableScope(t *testing.T) {
	recorder:=httptest.NewRecorder()
	ctx,_:=gin.CreateTestContext(recorder)
	timetableError(ctx,repository.ErrTimetableScopeUnsupported,"Timetable version")
	if recorder.Code!=http.StatusBadRequest || !strings.Contains(recorder.Body.String(),"timetable_scope_unsupported") {
		t.Fatalf("unsupported scope response status=%d body=%s",recorder.Code,recorder.Body.String())
	}
}


func TestTimetableCurrentYearReadMiddleware(t *testing.T) {
	for _, testCase := range []struct {
		name string
		yearID string
		permissions map[string]struct{}
		wantStatus int
	}{
		{name: "read-only current year allowed", yearID: "12", permissions: map[string]struct{}{}, wantStatus: http.StatusNoContent},
		{name: "read-only other year denied", yearID: "11", permissions: map[string]struct{}{}, wantStatus: http.StatusForbidden},
		{name: "manager may read another year", yearID: "11", permissions: map[string]struct{}{"timetable.manage": {}}, wantStatus: http.StatusNoContent},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			handler := NewTimetableHandler(&timetableListEntriesTestService{})
			router := gin.New()
			router.Use(func(c *gin.Context) {
				c.Set(middleware.ContextPrincipalIDKey, int64(41))
				c.Set(middleware.ContextSchoolIDKey, int64(7))
				c.Set(middleware.ContextPermissionsKey, testCase.permissions)
				c.Next()
			})
			router.GET("/school/timetable/operational-week", handler.RequireCurrentAcademicYear(), func(c *gin.Context) {
				c.Status(http.StatusNoContent)
			})
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/school/timetable/operational-week?academic_year_id="+testCase.yearID, nil)
			router.ServeHTTP(recorder, request)
			if recorder.Code != testCase.wantStatus {
				t.Fatalf("status = %d, want %d: %s", recorder.Code, testCase.wantStatus, recorder.Body.String())
			}
		})
	}
}

type timetableDeleteVersionTestService struct {
	*timetableListEntriesTestService
	gotDeleteActor, gotDeleteSchool, gotDeleteVersion int64
}

func (s *timetableDeleteVersionTestService) DeleteTimetableVersion(_ context.Context, actor, school, version int64) error {
	s.gotDeleteActor, s.gotDeleteSchool, s.gotDeleteVersion = actor, school, version
	return nil
}

type timetableUpdateVersionTestService struct {
	*timetableListEntriesTestService
	gotUpdateActor, gotUpdateSchool, gotUpdateVersion int64
	gotUpdateInput repository.CreateTimetableVersionInput
}

func (s *timetableUpdateVersionTestService) UpdateVersion(_ context.Context, actor, school, version int64, input repository.CreateTimetableVersionInput) (*repository.TimetableVersion, error) {
	s.gotUpdateActor, s.gotUpdateSchool, s.gotUpdateVersion, s.gotUpdateInput = actor, school, version, input
	return &repository.TimetableVersion{ID: version, AcademicYearID: input.AcademicYearID, Name: input.Name, Status: "draft"}, nil
}

func TestTimetableUpdateVersionUsesAuthenticatedSchoolAndVersion(t *testing.T) {
	service := &timetableUpdateVersionTestService{timetableListEntriesTestService: &timetableListEntriesTestService{}}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("")
	ctx.Request = httptest.NewRequest(http.MethodPatch, "/school/timetable/versions/501", strings.NewReader(`{"academic_year_id":2027,"scope_type":"school_default","day_scope_type":"all_week","weekday_mask":127,"name":"Updated timetable","start_date":"2027-03-01","end_date":"2027-03-31"}`))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Params = gin.Params{{Key: "versionID", Value: "501"}}

	handler.UpdateVersion(ctx)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if service.gotUpdateActor != 41 || service.gotUpdateSchool != 7 || service.gotUpdateVersion != 501 {
		t.Fatalf("unexpected update scope: actor=%d school=%d version=%d", service.gotUpdateActor, service.gotUpdateSchool, service.gotUpdateVersion)
	}
	if service.gotUpdateInput.AcademicYearID != 2027 || service.gotUpdateInput.Name != "Updated timetable" ||
		service.gotUpdateInput.StartDate == nil || *service.gotUpdateInput.StartDate != "2027-03-01" ||
		service.gotUpdateInput.EndDate == nil || *service.gotUpdateInput.EndDate != "2027-03-31" {
		t.Fatalf("unexpected update payload forwarded to service: %+v", service.gotUpdateInput)
	}
}

func TestTimetableUpdateVersionRejectsInvalidIDAndPayloadBeforeService(t *testing.T) {
	for _, tc := range []struct {
		name, versionID, body string
	}{
		{name: "invalid version ID", versionID: "nope", body: `{"academic_year_id":2027}`},
		{name: "missing academic year", versionID: "501", body: `{"name":"Updated timetable"}`},
		{name: "malformed JSON", versionID: "501", body: `{"academic_year_id":`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := &timetableUpdateVersionTestService{timetableListEntriesTestService: &timetableListEntriesTestService{}}
			handler := NewTimetableHandler(service)
			ctx, recorder := newTimetableListEntriesTestContext("")
			ctx.Request = httptest.NewRequest(http.MethodPatch, "/school/timetable/versions/"+tc.versionID, strings.NewReader(tc.body))
			ctx.Request.Header.Set("Content-Type", "application/json")
			ctx.Params = gin.Params{{Key: "versionID", Value: tc.versionID}}

			handler.UpdateVersion(ctx)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
			}
			if service.gotUpdateVersion != 0 {
				t.Fatal("update service must not run for invalid ID or payload")
			}
		})
	}
}

func TestTimetableVersionMutationReturnsUnavailableWhenServiceCapabilityMissing(t *testing.T) {
	for _, tc := range []struct {
		name, method, path string
		handler func(*TimetableHandler, *gin.Context)
	}{
		{
			name: "update",
			method: http.MethodPut,
			path: "/school/timetable/versions/501",
			handler: (*TimetableHandler).UpdateVersion,
		},
		{
			name: "delete",
			method: http.MethodDelete,
			path: "/school/timetable/versions/501",
			handler: (*TimetableHandler).DeleteVersion,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := NewTimetableHandler(&timetableListEntriesTestService{})
			ctx, recorder := newTimetableListEntriesTestContext("")
			ctx.Request = httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"academic_year_id":2027}`))
			ctx.Request.Header.Set("Content-Type", "application/json")
			ctx.Params = gin.Params{{Key: "versionID", Value: "501"}}

			tc.handler(handler, ctx)

			if recorder.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusServiceUnavailable, recorder.Body.String())
			}
		})
	}
}

func TestTimetableDeleteVersionUsesAuthenticatedSchoolAndVersion(t *testing.T) {
	service := &timetableDeleteVersionTestService{timetableListEntriesTestService: &timetableListEntriesTestService{}}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("")
	ctx.Request = httptest.NewRequest(http.MethodDelete, "/school/timetable/versions/501", nil)
	ctx.Params = gin.Params{{Key: "versionID", Value: "501"}}

	handler.DeleteVersion(ctx)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if service.gotDeleteActor != 41 || service.gotDeleteSchool != 7 || service.gotDeleteVersion != 501 {
		t.Fatalf("unexpected deletion scope: actor=%d school=%d version=%d", service.gotDeleteActor, service.gotDeleteSchool, service.gotDeleteVersion)
	}
}

func TestTimetableDeleteVersionRejectsInvalidVersionID(t *testing.T) {
	service := &timetableDeleteVersionTestService{timetableListEntriesTestService: &timetableListEntriesTestService{}}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("")
	ctx.Request = httptest.NewRequest(http.MethodDelete, "/school/timetable/versions/nope", nil)
	ctx.Params = gin.Params{{Key: "versionID", Value: "nope"}}

	handler.DeleteVersion(ctx)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}
	if service.gotDeleteVersion != 0 {
		t.Fatal("delete service must not run for an invalid version ID")
	}
}

func TestTimetableMoveVersionToDraftUsesAuthenticatedSchoolAndVersion(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("")
	ctx.Request = httptest.NewRequest(http.MethodPost, "/school/timetable/versions/501/move-to-draft", nil)
	ctx.Params = gin.Params{{Key:"versionID", Value:"501"}}

	handler.MoveVersionToDraft(ctx)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if service.gotActor != 41 || service.gotSchool != 7 || service.gotWithdrawVersionID != 501 {
		t.Fatalf("unexpected withdrawal scope: actor=%d school=%d version=%d", service.gotActor, service.gotSchool, service.gotWithdrawVersionID)
	}
	if !strings.Contains(recorder.Body.String(), "lifecycle_event_id") {
		t.Fatalf("expected lifecycle event receipt: %s", recorder.Body.String())
	}
}

func TestTimetableMoveVersionToDraftRejectsInvalidVersionID(t *testing.T) {
	service := &timetableListEntriesTestService{}
	handler := NewTimetableHandler(service)
	ctx, recorder := newTimetableListEntriesTestContext("")
	ctx.Request = httptest.NewRequest(http.MethodPost, "/school/timetable/versions/nope/move-to-draft", nil)
	ctx.Params = gin.Params{{Key:"versionID", Value:"nope"}}

	handler.MoveVersionToDraft(ctx)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}
	if service.gotWithdrawVersionID != 0 {
		t.Fatal("service must not run for an invalid version ID")
	}
}


func TestParentTimetablePublicationAlertHandlersUseExplicitSchoolAndParentPrincipal(t *testing.T) {
	service:=&timetableListEntriesTestService{}
	handler:=NewTimetableHandler(service)

	gin.SetMode(gin.TestMode)
	listRecorder:=httptest.NewRecorder()
	listCtx,_:=gin.CreateTestContext(listRecorder)
	listCtx.Request=httptest.NewRequest(http.MethodGet,"/parent/schools/17/timetable/publication-alerts",nil)
	listCtx.Params=gin.Params{{Key:"schoolID",Value:"17"}}
	listCtx.Set(middleware.ContextPrincipalIDKey,int64(41))
	listCtx.Set(middleware.ContextPrincipalTypeKey,"parent")
	handler.ListParentPublicationAlerts(listCtx)
	if listRecorder.Code!=http.StatusOK {
		t.Fatalf("Parent alert list status=%d body=%s",listRecorder.Code,listRecorder.Body.String())
	}
	if service.gotActor!=41 || service.gotSchool!=17 {
		t.Fatalf("Parent alert list scope actor=%d school=%d, want 41/17",service.gotActor,service.gotSchool)
	}

	ackRecorder:=httptest.NewRecorder()
	ackCtx,_:=gin.CreateTestContext(ackRecorder)
	ackCtx.Request=httptest.NewRequest(http.MethodPost,"/parent/schools/17/timetable/publication-alerts/88/acknowledge",nil)
	ackCtx.Params=gin.Params{{Key:"schoolID",Value:"17"},{Key:"alertID",Value:"88"}}
	ackCtx.Set(middleware.ContextPrincipalIDKey,int64(41))
	ackCtx.Set(middleware.ContextPrincipalTypeKey,"parent")
	handler.AcknowledgeParentPublicationAlert(ackCtx)
	if ackRecorder.Code!=http.StatusOK {
		t.Fatalf("Parent alert acknowledgement status=%d body=%s",ackRecorder.Code,ackRecorder.Body.String())
	}
	if service.gotActor!=41 || service.gotSchool!=17 || service.gotPublicationVersionID!=88 {
		t.Fatalf("Parent acknowledgement scope actor=%d school=%d alert=%d, want 41/17/88",
			service.gotActor,service.gotSchool,service.gotPublicationVersionID)
	}
}

func TestParentTimetablePublicationAlertHandlersRejectStaffPrincipal(t *testing.T) {
	service:=&timetableListEntriesTestService{}
	handler:=NewTimetableHandler(service)
	gin.SetMode(gin.TestMode)
	recorder:=httptest.NewRecorder()
	ctx,_:=gin.CreateTestContext(recorder)
	ctx.Request=httptest.NewRequest(http.MethodGet,"/parent/schools/17/timetable/publication-alerts",nil)
	ctx.Params=gin.Params{{Key:"schoolID",Value:"17"}}
	ctx.Set(middleware.ContextPrincipalIDKey,int64(41))
	ctx.Set(middleware.ContextPrincipalTypeKey,"staff")
	handler.ListParentPublicationAlerts(ctx)
	if recorder.Code!=http.StatusForbidden {
		t.Fatalf("staff principal Parent endpoint status=%d, want %d: %s",recorder.Code,http.StatusForbidden,recorder.Body.String())
	}
}
