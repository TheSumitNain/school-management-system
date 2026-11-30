package services

import (
    "context"
    "errors"
    "strings"
    "time"

    "school-management-system/internal/repository"
)

var ErrInvalidStaffAttendance = errors.New("invalid staff attendance input")

type staffAttendanceLeaveRepository interface {
    MarkLeave(context.Context, int64, int64, int64, time.Time, string, string, *string, *string) (*repository.StaffAttendanceRecord, error)
    UpdateLeave(context.Context, int64, int64, int64, string, string, *string, *string) (*repository.StaffAttendanceRecord, error)
}

type staffAttendanceRepository interface {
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

type StaffAttendanceService struct { repository staffAttendanceRepository }

func validStaffAttendanceWriteStatus(status string) bool {
    return status == "present" || status == "absent" || status == "half_day"
}

func NewStaffAttendanceService(repo staffAttendanceRepository) *StaffAttendanceService {
    return &StaffAttendanceService{repository: repo}
}

func (s *StaffAttendanceService) ListDaily(ctx context.Context, actor, school int64, day time.Time) ([]repository.StaffAttendanceRecord, error) {
    if s == nil || s.repository == nil || actor <= 0 || school <= 0 || day.Year() < 1 { return nil, ErrInvalidStaffAttendance }
    return s.repository.ListDaily(ctx, actor, school, day)
}

func (s *StaffAttendanceService) ListDailyPage(ctx context.Context, actor, school int64, day time.Time, limit, offset int) ([]repository.StaffAttendanceRecord, int, error) {
    if s == nil || s.repository == nil || actor <= 0 || school <= 0 || day.Year() < 1 || limit < 1 || limit > 100 || offset < 0 || offset > 1_000_000 { return nil, 0, ErrInvalidStaffAttendance }
    return s.repository.ListDailyPage(ctx, actor, school, day, limit, offset)
}

func (s *StaffAttendanceService) ListDailyFilteredPage(ctx context.Context, actor, school int64, day time.Time, filter repository.StaffAttendanceDailyFilter, limit, offset int) ([]repository.StaffAttendanceRecord, int, error) {
    if s == nil || s.repository == nil || actor <= 0 || school <= 0 || day.Year() < 1 || limit < 1 || limit > 100 || offset < 0 || offset > 1_000_000 {
        return nil, 0, ErrInvalidStaffAttendance
    }
    filter.Search = strings.TrimSpace(filter.Search)
    if filter.Status == "" { filter.Status = "all" }
    if len([]rune(filter.Search)) > 100 ||
        (filter.Status != "all" && filter.Status != "unmarked" && filter.Status != "present" &&
            filter.Status != "absent" && filter.Status != "late" && filter.Status != "half_day" && filter.Status != "leave") {
        return nil, 0, ErrInvalidStaffAttendance
    }
    return s.repository.ListDailyFilteredPage(ctx, actor, school, day, filter, limit, offset)
}

func (s *StaffAttendanceService) ListMonthly(ctx context.Context, actor, school int64, month time.Time) ([]repository.StaffAttendanceMonthlySummary, error) {
    if s == nil || s.repository == nil || actor <= 0 || school <= 0 || month.Year() < 1 { return nil, ErrInvalidStaffAttendance }
    return s.repository.ListMonthly(ctx, actor, school, month)
}

func (s *StaffAttendanceService) ListMonthlyPage(ctx context.Context, actor, school int64, month time.Time, limit, offset int) ([]repository.StaffAttendanceMonthlySummary, int, error) {
    if s == nil || s.repository == nil || actor <= 0 || school <= 0 || month.Year() < 1 || limit < 1 || limit > 100 || offset < 0 || offset > 1_000_000 { return nil, 0, ErrInvalidStaffAttendance }
    return s.repository.ListMonthlyPage(ctx, actor, school, month, limit, offset)
}

func (s *StaffAttendanceService) Mark(ctx context.Context, actor, school, staff int64, day time.Time, status string, remarks *string) (*repository.StaffAttendanceRecord, error) {
    if s == nil || s.repository == nil || actor <= 0 || school <= 0 || staff <= 0 || day.Year() < 1 { return nil, ErrInvalidStaffAttendance }
    status = strings.TrimSpace(status)
    if !validStaffAttendanceWriteStatus(status) { return nil, ErrInvalidStaffAttendance }
    if remarks != nil && len([]rune(strings.TrimSpace(*remarks))) > 500 { return nil, repository.ErrStaffAttendanceRemarkTooLong }
    return s.repository.Mark(ctx, actor, school, staff, day, status, remarks)
}

func (s *StaffAttendanceService) MarkLeave(ctx context.Context, actor, school, staff int64, day time.Time, leaveCode, duration string, halfDaySession *string, remarks *string) (*repository.StaffAttendanceRecord, error) {
    if s == nil || s.repository == nil || actor <= 0 || school <= 0 || staff <= 0 || day.Year() < 1 ||
        (duration != "full_day" && duration != "half_day") || (duration == "half_day" && (halfDaySession == nil || (*halfDaySession != "first_half" && *halfDaySession != "second_half"))) { return nil, ErrInvalidStaffAttendance }
    if duration == "full_day" { halfDaySession = nil }
    if remarks != nil && len([]rune(strings.TrimSpace(*remarks))) > 500 { return nil, repository.ErrStaffAttendanceRemarkTooLong }
    writer, ok := s.repository.(staffAttendanceLeaveRepository)
    if !ok { return nil, ErrInvalidStaffAttendance }
    return writer.MarkLeave(ctx, actor, school, staff, day, leaveCode, duration, halfDaySession, remarks)
}

func (s *StaffAttendanceService) UpdateLeave(ctx context.Context, actor, school, record int64, leaveCode, duration string, halfDaySession *string, remarks *string) (*repository.StaffAttendanceRecord, error) {
    if s == nil || s.repository == nil || actor <= 0 || school <= 0 || record <= 0 ||
        (duration != "full_day" && duration != "half_day") || (duration == "half_day" && (halfDaySession == nil || (*halfDaySession != "first_half" && *halfDaySession != "second_half"))) { return nil, ErrInvalidStaffAttendance }
    if duration == "full_day" { halfDaySession = nil }
    if remarks != nil && len([]rune(strings.TrimSpace(*remarks))) > 500 { return nil, repository.ErrStaffAttendanceRemarkTooLong }
    writer, ok := s.repository.(staffAttendanceLeaveRepository)
    if !ok { return nil, ErrInvalidStaffAttendance }
    return writer.UpdateLeave(ctx, actor, school, record, leaveCode, duration, halfDaySession, remarks)
}

func (s *StaffAttendanceService) Update(ctx context.Context, actor, school, record int64, status string, remarks *string) (*repository.StaffAttendanceRecord, error) {
    if s == nil || s.repository == nil || actor <= 0 || school <= 0 || record <= 0 { return nil, ErrInvalidStaffAttendance }
    status = strings.TrimSpace(status)
    if !validStaffAttendanceWriteStatus(status) { return nil, ErrInvalidStaffAttendance }
    if remarks != nil && len([]rune(strings.TrimSpace(*remarks))) > 500 { return nil, repository.ErrStaffAttendanceRemarkTooLong }
    return s.repository.Update(ctx, actor, school, record, status, remarks)
}

func (s *StaffAttendanceService) MarkBulk(ctx context.Context, actor, school int64, staffIDs []int64, day time.Time, status string, remarks *string) (int, error) {
    if s == nil || s.repository == nil || actor <= 0 || school <= 0 || len(staffIDs) == 0 || len(staffIDs) > 1000 || day.Year() < 1 {
        return 0, ErrInvalidStaffAttendance
    }
    status = strings.TrimSpace(status)
    if !validStaffAttendanceWriteStatus(status) {
        return 0, ErrInvalidStaffAttendance
    }
    if remarks != nil && len([]rune(strings.TrimSpace(*remarks))) > 500 {
        return 0, repository.ErrStaffAttendanceRemarkTooLong
    }
    seen := make(map[int64]struct{}, len(staffIDs))
    for _, staffID := range staffIDs {
        if staffID <= 0 { return 0, ErrInvalidStaffAttendance }
        if _, exists := seen[staffID]; exists { return 0, ErrInvalidStaffAttendance }
        seen[staffID] = struct{}{}
    }
    return s.repository.MarkBulk(ctx, actor, school, staffIDs, day, status, remarks)
}

func (s *StaffAttendanceService) MarkBulkMixed(ctx context.Context, actor, school int64, entries []repository.StaffAttendanceBulkEntry, day time.Time) (int,error) {
 if s==nil||s.repository==nil||actor<=0||school<=0||len(entries)==0||len(entries)>1000||day.Year()<1{return 0,ErrInvalidStaffAttendance}
 seen:=make(map[int64]struct{},len(entries))
 for _,e:=range entries {
  status:=strings.TrimSpace(e.Status)
  if e.StaffPrincipalID<=0||(!validStaffAttendanceWriteStatus(status)){return 0,ErrInvalidStaffAttendance}
  if _,ok:=seen[e.StaffPrincipalID];ok{return 0,ErrInvalidStaffAttendance};seen[e.StaffPrincipalID]=struct{}{}
  if e.Remarks!=nil&&len([]rune(strings.TrimSpace(*e.Remarks)))>500{return 0,ErrInvalidStaffAttendance}
 }
 return s.repository.MarkBulkMixed(ctx,actor,school,entries,day)
}
