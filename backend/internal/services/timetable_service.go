package services

import (
	"context"
	"encoding/json"

	"school-management-system/internal/repository"
)

type timetableRepository interface {
	ReorderTimetablePeriod(context.Context,int64,int64,int64,int64,string)([]repository.TimetablePeriod,error)
	GetCurrentTimetableYear(context.Context,int64,int64)(*repository.AcademicYear,error)
	ListTimetablePeriods(context.Context,int64,int64,int64)([]repository.TimetablePeriod,error)
	SaveTimetablePeriod(context.Context,int64,int64,int64,int64,int,string,string,string,bool)(*repository.TimetablePeriod,error)
	ListTimetableEntries(context.Context,int64,int64,int64,int64,int64)([]repository.TimetableEntry,error)
	ListTeacherWorkloadReport(context.Context,int64,int64,int64)([]repository.TeacherWorkloadReportRow,error)
	SaveTimetableEntry(context.Context,int64,int64,int64,int64,int64,int64,int64,int64,int64,int,*string)(*repository.TimetableEntry,error)
	DeleteTimetableEntry(context.Context,int64,int64,int64,int64)error
}

type timetableSubstitutionLessonOptionsRepository interface { ListTimetableEntryOptions(context.Context,int64,int64,int64,string,int,int,int64)(repository.TimetableEntryOptionsPage,error) }

type timetableTimingSetPeriodReorderRepository interface {
 ReorderTimetableTimingSetPeriod(context.Context, int64, int64, int64, int64, int64, int64, string) ([]repository.TimetablePeriod, error)
}

func (s *TimetableService) ReorderTimingSetPeriod(ctx context.Context, actorID, schoolID, yearID, versionID, timingSetID, periodID int64, direction string) ([]repository.TimetablePeriod, error) {
 if s == nil || s.repository == nil { return nil, repository.ErrTimetableAccessDenied }
 repo, ok := s.repository.(timetableTimingSetPeriodReorderRepository)
 if !ok { return nil, repository.ErrTimetableAccessDenied }
 return repo.ReorderTimetableTimingSetPeriod(ctx, actorID, schoolID, yearID, versionID, timingSetID, periodID, direction)
}

type timetableMySubstitutionCoverRepository interface {
	ListMyTimetableSubstitutionCovers(context.Context, int64, int64, int64, int, int) (repository.StaffSubstitutionPage, error)
}

type timetableResolvedEntriesRepository interface {
	ListPublishedTimetableEntriesForDate(context.Context, int64, int64, int64, int64, string) ([]repository.TimetableEntry, error)
}

type timetableOperationalWeekRepository interface {
	ListOperationalTimetableWeek(context.Context, int64, int64, int64, int64, string) (*repository.OperationalTimetableWeek, error)
}

type timetableOperationalWorkloadRepository interface {
	ListOperationalTeacherWorkloadReport(context.Context, int64, int64, int64, string) ([]repository.TeacherWorkloadReportRow, error)
}

func (s *TimetableService) OperationalWorkloadReport(ctx context.Context, actorID, schoolID, yearID int64, weekOf string) ([]repository.TeacherWorkloadReportRow, error) {
	if s == nil || s.repository == nil {
		return nil, repository.ErrTimetableAccessDenied
	}
	repo, ok := s.repository.(timetableOperationalWorkloadRepository)
	if !ok {
		return nil, repository.ErrTimetableAccessDenied
	}
	return repo.ListOperationalTeacherWorkloadReport(ctx, actorID, schoolID, yearID, weekOf)
}


func (s *TimetableService) OperationalWeek(ctx context.Context, actorID, schoolID, yearID, sectionID int64, weekOf string) (*repository.OperationalTimetableWeek, error) {
	if s == nil || s.repository == nil {
		return nil, repository.ErrTimetableAccessDenied
	}
	repo, ok := s.repository.(timetableOperationalWeekRepository)
	if !ok {
		return nil, repository.ErrTimetableAccessDenied
	}
	return repo.ListOperationalTimetableWeek(ctx, actorID, schoolID, yearID, sectionID, weekOf)
}


func (s *TimetableService) ResolvedEntriesForDate(ctx context.Context, actorID, schoolID, yearID, sectionID int64, schoolLocalDate string) ([]repository.TimetableEntry, error) {
	if s == nil || s.repository == nil {
		return nil, repository.ErrTimetableAccessDenied
	}
	repo, ok := s.repository.(timetableResolvedEntriesRepository)
	if !ok {
		return nil, repository.ErrTimetableAccessDenied
	}
	return repo.ListPublishedTimetableEntriesForDate(ctx, actorID, schoolID, yearID, sectionID, schoolLocalDate)
}


type TimetableService struct { repository timetableRepository }

func (s *TimetableService) SubstitutionLessonOptions(ctx context.Context, actorID, schoolID, yearID int64, search string, page, pageSize int, entryID int64) (repository.TimetableEntryOptionsPage, error) {
	empty:=repository.TimetableEntryOptionsPage{Items:[]repository.TimetableEntry{}}
	if s==nil||s.repository==nil{return empty,repository.ErrTimetableAccessDenied}
	repo,ok:=s.repository.(timetableSubstitutionLessonOptionsRepository);if !ok{return empty,repository.ErrTimetableAccessDenied}
	return repo.ListTimetableEntryOptions(ctx,actorID,schoolID,yearID,search,page,pageSize,entryID)
}

func (s *TimetableService) MySubstitutionCovers(ctx context.Context, actorID, schoolID, yearID int64, page, pageSize int) (repository.StaffSubstitutionPage, error) {
	empty := repository.StaffSubstitutionPage{Items: []repository.StaffSubstitution{}}
	if s == nil || s.repository == nil { return empty, repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetableMySubstitutionCoverRepository)
	if !ok { return empty, repository.ErrTimetableAccessDenied }
	return repo.ListMyTimetableSubstitutionCovers(ctx, actorID, schoolID, yearID, page, pageSize)
}

func NewTimetableService(repo timetableRepository)*TimetableService{return &TimetableService{repository:repo}}

func(s *TimetableService) CurrentYear(ctx context.Context,actorID,schoolID int64)(*repository.AcademicYear,error){
	if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
	return s.repository.GetCurrentTimetableYear(ctx,actorID,schoolID)
}
func(s *TimetableService) ListPeriods(ctx context.Context,actorID,schoolID,yearID int64)([]repository.TimetablePeriod,error){
	if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
	return s.repository.ListTimetablePeriods(ctx,actorID,schoolID,yearID)
}
func(s *TimetableService) SavePeriod(ctx context.Context,actorID,schoolID,id,yearID int64,number int,name,startsAt,endsAt string,isBreak bool)(*repository.TimetablePeriod,error){
	if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
	return s.repository.SaveTimetablePeriod(ctx,actorID,schoolID,id,yearID,number,name,startsAt,endsAt,isBreak)
}
func(s *TimetableService) ReorderPeriod(ctx context.Context,actorID,schoolID,yearID,periodID int64,direction string)([]repository.TimetablePeriod,error){
	if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
	return s.repository.ReorderTimetablePeriod(ctx,actorID,schoolID,yearID,periodID,direction)
}
func(s *TimetableService) ListEntries(ctx context.Context,actorID,schoolID,yearID,sectionID,teacherID int64)([]repository.TimetableEntry,error){
	if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
	return s.repository.ListTimetableEntries(ctx,actorID,schoolID,yearID,sectionID,teacherID)
}
func(s *TimetableService) WorkloadReport(ctx context.Context,actorID,schoolID,yearID int64)([]repository.TeacherWorkloadReportRow,error){
	if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
	return s.repository.ListTeacherWorkloadReport(ctx,actorID,schoolID,yearID)
}
func(s *TimetableService) SaveEntry(ctx context.Context,actorID,schoolID,id,yearID,sectionID,subjectID,teacherID,assignmentID,periodID int64,day int,room *string)(*repository.TimetableEntry,error){
	if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
	return s.repository.SaveTimetableEntry(ctx,actorID,schoolID,id,yearID,sectionID,subjectID,teacherID,assignmentID,periodID,day,room)
}
func(s *TimetableService) DeleteEntry(ctx context.Context,actorID,schoolID,yearID,id int64)error{
	if s==nil||s.repository==nil{return repository.ErrTimetableAccessDenied}
	return s.repository.DeleteTimetableEntry(ctx,actorID,schoolID,yearID,id)
}



type timetablePublishedEditWorkspaceConfigurationRepository interface {
	MutateTimetablePublishedEditWorkspaceConfiguration(context.Context, int64, int64, string, int64, repository.TimetablePublishedEditWorkspaceConfigurationInput) (json.RawMessage, int64, error)
}

func (s *TimetableService) MutatePublishedEditWorkspaceConfiguration(
	ctx context.Context, actorID, schoolID int64, workspaceID string, expectedRevision int64,
	input repository.TimetablePublishedEditWorkspaceConfigurationInput,
) (json.RawMessage, int64, error) {
	if s == nil || s.repository == nil { return nil, 0, repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetablePublishedEditWorkspaceConfigurationRepository)
	if !ok { return nil, 0, repository.ErrTimetableAccessDenied }
	return repo.MutateTimetablePublishedEditWorkspaceConfiguration(ctx, actorID, schoolID,
		workspaceID, expectedRevision, input)
}

type timetablePublishedEditWorkspacePeriodRepository interface {
	MutateTimetablePublishedEditWorkspacePeriod(context.Context, int64, int64, string, int64, string, int64, int64, int, string, string, string, bool) (json.RawMessage, int64, error)
}

func (s *TimetableService) MutatePublishedEditWorkspacePeriod(
	ctx context.Context, actorID, schoolID int64, workspaceID string, expectedRevision int64,
	operation string, periodID, timingSetID int64, number int, name, startsAt, endsAt string, isBreak bool,
) (json.RawMessage, int64, error) {
	if s == nil || s.repository == nil { return nil, 0, repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetablePublishedEditWorkspacePeriodRepository)
	if !ok { return nil, 0, repository.ErrTimetableAccessDenied }
	return repo.MutateTimetablePublishedEditWorkspacePeriod(ctx, actorID, schoolID, workspaceID,
		expectedRevision, operation, periodID, timingSetID, number, name, startsAt, endsAt, isBreak)
}

type timetableVersionRepository interface {
	ListTimetableVersions(context.Context, int64, int64, int64) ([]repository.TimetableVersion, error)
	CreateTimetableVersion(context.Context, int64, int64, repository.CreateTimetableVersionInput) (*repository.TimetableVersion, error)
}

func (s *TimetableService) ListVersions(ctx context.Context, actorID, schoolID, yearID int64) ([]repository.TimetableVersion, error) {
	if s == nil || s.repository == nil { return nil, repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetableVersionRepository)
	if !ok { return nil, repository.ErrTimetableAccessDenied }
	return repo.ListTimetableVersions(ctx, actorID, schoolID, yearID)
}

func (s *TimetableService) CreateVersion(ctx context.Context, actorID, schoolID int64, input repository.CreateTimetableVersionInput) (*repository.TimetableVersion, error) {
	if s == nil || s.repository == nil { return nil, repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetableVersionRepository)
	if !ok { return nil, repository.ErrTimetableAccessDenied }
	return repo.CreateTimetableVersion(ctx, actorID, schoolID, input)
}

type timetableVersionUpdateRepository interface {
	UpdateTimetableVersion(context.Context, int64, int64, int64, repository.CreateTimetableVersionInput) (*repository.TimetableVersion, error)
}

type timetableVersionDeleteRepository interface {
	DeleteTimetableVersion(context.Context, int64, int64, int64) error
}

func (s *TimetableService) UpdateVersion(ctx context.Context, actorID, schoolID, versionID int64, input repository.CreateTimetableVersionInput) (*repository.TimetableVersion, error) {
	if s == nil || s.repository == nil { return nil, repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetableVersionUpdateRepository)
	if !ok { return nil, repository.ErrTimetableAccessDenied }
	return repo.UpdateTimetableVersion(ctx, actorID, schoolID, versionID, input)
}

func (s *TimetableService) DeleteTimetableVersion(ctx context.Context, actorID, schoolID, versionID int64) error {
	if s == nil || s.repository == nil {
		return repository.ErrTimetableAccessDenied
	}
	repo, ok := s.repository.(timetableVersionDeleteRepository)
	if !ok {
		return repository.ErrTimetableAccessDenied
	}
	return repo.DeleteTimetableVersion(ctx, actorID, schoolID, versionID)
}



type timetableVersionConfigurationRepository interface {
 ListTimetableVersionEntries(context.Context,int64,int64,int64,int64)([]repository.TimetableEntry,error)
 SaveTimetableVersionEntry(context.Context,int64,int64,int64,int64,int64,int64,int64,int64,int,*string)(*repository.TimetableEntry,error)
 DeleteTimetableVersionEntry(context.Context,int64,int64,int64,int64,int64)error
 ListTimetableVersionPeriods(context.Context,int64,int64,int64,int64)([]repository.TimetablePeriod,error)
 SaveTimetableTimingSetPeriod(context.Context,int64,int64,int64,int64,int64,int64,int,string,string,string,bool)(*repository.TimetablePeriod,error)
 DeleteTimetableTimingSetPeriod(context.Context,int64,int64,int64,int64,int64,int64) error
 GetTimetableVersionReadiness(context.Context,int64,int64,int64,int64)(*repository.TimetableVersionReadiness,error)
	ListTimetableTimingSets(context.Context,int64,int64,int64,int64)([]repository.TimetableTimingSet,error)
	ListTimetableVersionWeekdays(context.Context,int64,int64,int64,int64)([]repository.TimetableVersionWeekday,error)
	CreateTimetableTimingSet(context.Context,int64,int64,int64,int64,string,int)(*repository.TimetableTimingSet,error)
	SetTimetableVersionWeekday(context.Context,int64,int64,int64,int64,int,string,*int64)(*repository.TimetableVersionWeekday,error)
	UpdateTimetableTimingSet(context.Context,int64,int64,int64,int64,int64,string,int)(*repository.TimetableTimingSet,error)
}


func (s *TimetableService) DeleteTimingSetPeriod(ctx context.Context, actorID, schoolID, yearID, versionID, timingSetID, periodID int64) error {
	if s == nil || s.repository == nil { return repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetableVersionConfigurationRepository)
	if !ok { return repository.ErrTimetableAccessDenied }
	return repo.DeleteTimetableTimingSetPeriod(ctx, actorID, schoolID, yearID, versionID, timingSetID, periodID)
}

func (s *TimetableService) GetVersionReadiness(ctx context.Context,actorID,schoolID,yearID,versionID int64)(*repository.TimetableVersionReadiness,error){
 if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
 repo,ok:=s.repository.(timetableVersionConfigurationRepository);if !ok{return nil,repository.ErrTimetableAccessDenied}
 return repo.GetTimetableVersionReadiness(ctx,actorID,schoolID,yearID,versionID)
}

func (s *TimetableService) ListVersionEntries(ctx context.Context,actorID,schoolID,yearID,versionID int64)([]repository.TimetableEntry,error){
 if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
 repo,ok:=s.repository.(timetableVersionConfigurationRepository);if !ok{return nil,repository.ErrTimetableAccessDenied}
 return repo.ListTimetableVersionEntries(ctx,actorID,schoolID,yearID,versionID)
}
func (s *TimetableService) SaveVersionEntry(ctx context.Context,actorID,schoolID,id,yearID,versionID,sectionID,assignmentID,periodID int64,day int,room *string)(*repository.TimetableEntry,error){
 if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
 repo,ok:=s.repository.(timetableVersionConfigurationRepository);if !ok{return nil,repository.ErrTimetableAccessDenied}
 return repo.SaveTimetableVersionEntry(ctx,actorID,schoolID,id,yearID,versionID,sectionID,assignmentID,periodID,day,room)
}
func (s *TimetableService) DeleteVersionEntry(ctx context.Context,actorID,schoolID,yearID,versionID,entryID int64)error{
 if s==nil||s.repository==nil{return repository.ErrTimetableAccessDenied}
 repo,ok:=s.repository.(timetableVersionConfigurationRepository);if !ok{return repository.ErrTimetableAccessDenied}
 return repo.DeleteTimetableVersionEntry(ctx,actorID,schoolID,yearID,versionID,entryID)
}

func (s *TimetableService) ListVersionPeriods(ctx context.Context,actorID,schoolID,yearID,versionID int64)([]repository.TimetablePeriod,error){
 if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
 repo,ok:=s.repository.(timetableVersionConfigurationRepository);if !ok{return nil,repository.ErrTimetableAccessDenied}
 return repo.ListTimetableVersionPeriods(ctx,actorID,schoolID,yearID,versionID)
}
func (s *TimetableService) SaveTimingSetPeriod(ctx context.Context,actorID,schoolID,id,yearID,versionID,timingSetID int64,number int,name,startsAt,endsAt string,isBreak bool)(*repository.TimetablePeriod,error){
 if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
 repo,ok:=s.repository.(timetableVersionConfigurationRepository);if !ok{return nil,repository.ErrTimetableAccessDenied}
 return repo.SaveTimetableTimingSetPeriod(ctx,actorID,schoolID,id,yearID,versionID,timingSetID,number,name,startsAt,endsAt,isBreak)
}

func (s *TimetableService) ListTimingSets(ctx context.Context,actorID,schoolID,yearID,versionID int64)([]repository.TimetableTimingSet,error){
	if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
	repo,ok:=s.repository.(timetableVersionConfigurationRepository);if !ok{return nil,repository.ErrTimetableAccessDenied}
	return repo.ListTimetableTimingSets(ctx,actorID,schoolID,yearID,versionID)
}
func (s *TimetableService) ListVersionWeekdays(ctx context.Context,actorID,schoolID,yearID,versionID int64)([]repository.TimetableVersionWeekday,error){
	if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
	repo,ok:=s.repository.(timetableVersionConfigurationRepository);if !ok{return nil,repository.ErrTimetableAccessDenied}
	return repo.ListTimetableVersionWeekdays(ctx,actorID,schoolID,yearID,versionID)
}
func (s *TimetableService) CreateTimingSet(ctx context.Context,actorID,schoolID,yearID,versionID int64,name string,sortOrder int)(*repository.TimetableTimingSet,error){
	if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
	repo,ok:=s.repository.(timetableVersionConfigurationRepository);if !ok{return nil,repository.ErrTimetableAccessDenied}
	return repo.CreateTimetableTimingSet(ctx,actorID,schoolID,yearID,versionID,name,sortOrder)
}
func (s *TimetableService) UpdateTimingSet(ctx context.Context,actorID,schoolID,yearID,versionID,timingSetID int64,name string,sortOrder int)(*repository.TimetableTimingSet,error){
	if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
	repo,ok:=s.repository.(timetableVersionConfigurationRepository);if !ok{return nil,repository.ErrTimetableAccessDenied}
	return repo.UpdateTimetableTimingSet(ctx,actorID,schoolID,yearID,versionID,timingSetID,name,sortOrder)
}
type timetableVersionWeekdayBatchRepository interface {
	SetTimetableVersionWeekdays(context.Context, int64, int64, int64, int64, []repository.TimetableVersionWeekdayUpdate) ([]repository.TimetableVersionWeekday, error)
}

func (s *TimetableService) SetVersionWeekdays(ctx context.Context, actorID, schoolID, yearID, versionID int64, updates []repository.TimetableVersionWeekdayUpdate) ([]repository.TimetableVersionWeekday, error) {
	if s == nil || s.repository == nil { return nil, repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetableVersionWeekdayBatchRepository)
	if !ok { return nil, repository.ErrTimetableAccessDenied }
	return repo.SetTimetableVersionWeekdays(ctx, actorID, schoolID, yearID, versionID, updates)
}

func (s *TimetableService) SetVersionWeekday(ctx context.Context,actorID,schoolID,yearID,versionID int64,isoWeekday int,dayState string,timingSetID *int64)(*repository.TimetableVersionWeekday,error){
	if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
	repo,ok:=s.repository.(timetableVersionConfigurationRepository);if !ok{return nil,repository.ErrTimetableAccessDenied}
	return repo.SetTimetableVersionWeekday(ctx,actorID,schoolID,yearID,versionID,isoWeekday,dayState,timingSetID)
}

type timetablePublicationScheduleRepository interface {
	ScheduleTimetableVersionPublication(context.Context, int64, int64, int64, string, string) (*repository.TimetablePublicationScheduleResult, error)
	ListTimetableVersionPublicationSchedules(context.Context, int64, int64, int64) ([]repository.TimetablePublicationSchedule, error)
	CancelTimetableVersionPublicationSchedule(context.Context, int64, int64, int64) error
	ListTimetablePublicationAlerts(context.Context, int64, int64) ([]repository.TimetablePublicationAlert, error)
	AcknowledgeTimetablePublicationAlert(context.Context, int64, int64, int64) error
}

func (s *TimetableService) ScheduleVersionPublication(ctx context.Context, actorID, schoolID, versionID int64, effectiveFrom, reason string) (*repository.TimetablePublicationScheduleResult, error) {
	if s == nil || s.repository == nil { return nil, repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetablePublicationScheduleRepository)
	if !ok { return nil, repository.ErrTimetableAccessDenied }
	return repo.ScheduleTimetableVersionPublication(ctx, actorID, schoolID, versionID, effectiveFrom, reason)
}

func (s *TimetableService) ListVersionPublicationSchedules(ctx context.Context, actorID, schoolID, versionID int64) ([]repository.TimetablePublicationSchedule, error) {
	if s == nil || s.repository == nil { return nil, repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetablePublicationScheduleRepository)
	if !ok { return nil, repository.ErrTimetableAccessDenied }
	return repo.ListTimetableVersionPublicationSchedules(ctx, actorID, schoolID, versionID)
}

func (s *TimetableService) CancelVersionPublicationSchedule(ctx context.Context, actorID, schoolID, scheduleID int64) error {
	if s == nil || s.repository == nil { return repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetablePublicationScheduleRepository)
	if !ok { return repository.ErrTimetableAccessDenied }
	return repo.CancelTimetableVersionPublicationSchedule(ctx, actorID, schoolID, scheduleID)
}

func (s *TimetableService) ListTimetablePublicationAlerts(ctx context.Context, actorID, schoolID int64) ([]repository.TimetablePublicationAlert, error) {
	if s == nil || s.repository == nil { return nil, repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetablePublicationScheduleRepository)
	if !ok { return nil, repository.ErrTimetableAccessDenied }
	return repo.ListTimetablePublicationAlerts(ctx, actorID, schoolID)
}

func (s *TimetableService) AcknowledgeTimetablePublicationAlert(ctx context.Context, actorID, schoolID, alertID int64) error {
	if s == nil || s.repository == nil { return repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetablePublicationScheduleRepository)
	if !ok { return repository.ErrTimetableAccessDenied }
	return repo.AcknowledgeTimetablePublicationAlert(ctx, actorID, schoolID, alertID)
}

type timetablePublicationWithdrawalRepository interface {
	WithdrawTimetablePublication(context.Context, int64, int64, int64, string) (int64, error)
}

func (s *TimetableService) MoveVersionToDraft(ctx context.Context, actorID, schoolID, versionID int64) (int64, error) {
	if s == nil || s.repository == nil { return 0, repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetablePublicationWithdrawalRepository)
	if !ok { return 0, repository.ErrTimetableAccessDenied }
	return repo.WithdrawTimetablePublication(ctx, actorID, schoolID, versionID, "Moved to Draft from SchoolDesk timetable management.")
}

type timetablePublicationRepository interface {
	LoadTimetablePublicationImpactForVersion(context.Context, int64, int64, int64, repository.TimetablePublicationImpactInput) (*repository.TimetablePublicationImpactSnapshot, error)
	PublishTimetableVersion(context.Context, int64, int64, int64, repository.PublishTimetableVersionInput) (*repository.TimetablePublication, error)
}

func (s *TimetableService) PublicationImpact(ctx context.Context, actorID, schoolID, versionID int64, input repository.TimetablePublicationImpactInput) (*repository.TimetablePublicationImpactSnapshot, error) {
	if s == nil || s.repository == nil { return nil, repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetablePublicationRepository)
	if !ok { return nil, repository.ErrTimetableAccessDenied }
	return repo.LoadTimetablePublicationImpactForVersion(ctx, actorID, schoolID, versionID, input)
}

func (s *TimetableService) PublishVersion(ctx context.Context, actorID, schoolID, versionID int64, input repository.PublishTimetableVersionInput) (*repository.TimetablePublication, error) {
	if s == nil || s.repository == nil { return nil, repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetablePublicationRepository)
	if !ok { return nil, repository.ErrTimetableAccessDenied }
	return repo.PublishTimetableVersion(ctx, actorID, schoolID, versionID, input)
}


type timetablePublishedEditWorkspaceRepository interface {
	OpenTimetablePublishedEditWorkspace(context.Context, int64, int64, int64, int64) (*repository.TimetablePublishedEditWorkspace, error)
}

func (s *TimetableService) OpenPublishedEditWorkspace(ctx context.Context, actorID, schoolID, yearID, sourceVersionID int64) (*repository.TimetablePublishedEditWorkspace, error) {
	if s == nil || s.repository == nil {
		return nil, repository.ErrTimetableAccessDenied
	}
	repo, ok := s.repository.(timetablePublishedEditWorkspaceRepository)
	if !ok {
		return nil, repository.ErrTimetableAccessDenied
	}
	return repo.OpenTimetablePublishedEditWorkspace(ctx, actorID, schoolID, yearID, sourceVersionID)
}


type timetablePublishedEditWorkspaceSnapshotRepository interface {
	ReadTimetablePublishedEditWorkspace(context.Context, int64, int64, string) (*repository.TimetablePublishedEditWorkspaceSnapshot, error)
}

func (s *TimetableService) ReadPublishedEditWorkspace(ctx context.Context, actorID, schoolID int64, workspaceID string) (*repository.TimetablePublishedEditWorkspaceSnapshot, error) {
	if s == nil || s.repository == nil {
		return nil, repository.ErrTimetableAccessDenied
	}
	repo, ok := s.repository.(timetablePublishedEditWorkspaceSnapshotRepository)
	if !ok {
		return nil, repository.ErrTimetableAccessDenied
	}
	return repo.ReadTimetablePublishedEditWorkspace(ctx, actorID, schoolID, workspaceID)
}


type timetablePublishedEditWorkspaceDiscardRepository interface {
	DiscardTimetablePublishedEditWorkspace(context.Context, int64, int64, string) (*repository.TimetablePublishedEditWorkspaceCloseResult, error)
}

func (s *TimetableService) DiscardPublishedEditWorkspace(ctx context.Context, actorID, schoolID int64, workspaceID string) (*repository.TimetablePublishedEditWorkspaceCloseResult, error) {
	if s == nil || s.repository == nil {
		return nil, repository.ErrTimetableAccessDenied
	}
	repo, ok := s.repository.(timetablePublishedEditWorkspaceDiscardRepository)
	if !ok {
		return nil, repository.ErrTimetableAccessDenied
	}
	return repo.DiscardTimetablePublishedEditWorkspace(ctx, actorID, schoolID, workspaceID)
}

type timetablePublishedEditWorkspaceMetadataRepository interface {
	MutateTimetablePublishedEditWorkspaceMetadata(context.Context, int64, int64, string, int64, repository.TimetablePublishedEditWorkspaceMetadata) (json.RawMessage, int64, error)
}

func (s *TimetableService) MutatePublishedEditWorkspaceMetadata(
	ctx context.Context, actorID, schoolID int64, workspaceID string, expectedRevision int64,
	input repository.TimetablePublishedEditWorkspaceMetadata,
) (json.RawMessage, int64, error) {
	if s == nil || s.repository == nil { return nil, 0, repository.ErrTimetableAccessDenied }
	repo, ok := s.repository.(timetablePublishedEditWorkspaceMetadataRepository)
	if !ok { return nil, 0, repository.ErrTimetableAccessDenied }
	return repo.MutateTimetablePublishedEditWorkspaceMetadata(ctx, actorID, schoolID, workspaceID, expectedRevision, input)
}

type timetablePublishedEditWorkspaceAllocationRepository interface {
	MutateTimetablePublishedEditWorkspaceAllocation(context.Context,int64,int64,string,int64,repository.TimetablePublishedEditWorkspaceAllocationInput) (json.RawMessage,int64,error)
}

func (s *TimetableService) MutatePublishedEditWorkspaceAllocation(
	ctx context.Context, actorID, schoolID int64, workspaceID string, expectedRevision int64,
	input repository.TimetablePublishedEditWorkspaceAllocationInput,
) (json.RawMessage,int64,error) {
	if s==nil || s.repository==nil { return nil,0,repository.ErrTimetableAccessDenied }
	repo,ok:=s.repository.(timetablePublishedEditWorkspaceAllocationRepository)
	if !ok { return nil,0,repository.ErrTimetableAccessDenied }
	return repo.MutateTimetablePublishedEditWorkspaceAllocation(ctx,actorID,schoolID,workspaceID,expectedRevision,input)
}

type timetablePublishedEditWorkspaceApplyRepository interface {
	LoadPublishedEditWorkspaceImpact(context.Context,int64,int64,string,int64,string)(*repository.TimetablePublishedEditWorkspaceImpact,error)
	ApplyPublishedEditWorkspace(context.Context,int64,int64,string,repository.TimetablePublishedEditWorkspaceApplyInput)(*repository.TimetablePublishedEditWorkspaceApplyResult,error)
}

func (s *TimetableService) PublishedEditWorkspaceImpact(ctx context.Context,actorID,schoolID int64,workspaceID string,revision int64,effectiveFrom string)(*repository.TimetablePublishedEditWorkspaceImpact,error){
	if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
	repo,ok:=s.repository.(timetablePublishedEditWorkspaceApplyRepository);if !ok{return nil,repository.ErrTimetableAccessDenied}
	return repo.LoadPublishedEditWorkspaceImpact(ctx,actorID,schoolID,workspaceID,revision,effectiveFrom)
}

func (s *TimetableService) ApplyPublishedEditWorkspace(ctx context.Context,actorID,schoolID int64,workspaceID string,input repository.TimetablePublishedEditWorkspaceApplyInput)(*repository.TimetablePublishedEditWorkspaceApplyResult,error){
	if s==nil||s.repository==nil{return nil,repository.ErrTimetableAccessDenied}
	repo,ok:=s.repository.(timetablePublishedEditWorkspaceApplyRepository);if !ok{return nil,repository.ErrTimetableAccessDenied}
	return repo.ApplyPublishedEditWorkspace(ctx,actorID,schoolID,workspaceID,input)
}
