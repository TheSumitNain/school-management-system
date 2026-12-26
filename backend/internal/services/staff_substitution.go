package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"school-management-system/internal/repository"
)

var ErrInvalidStaffSubstitution = errors.New("invalid staff substitution input")

type staffSubstitutionRepository interface {
	ListStaffSubstitutions(context.Context,int64,int64,string,string,int64)([]repository.StaffSubstitution,error)
	CreateStaffSubstitution(context.Context,int64,int64,int64,int64,int64,string,*int64,string)(*repository.StaffSubstitution,error)
	CancelStaffSubstitution(context.Context,int64,int64,int64)error
}

type staffSubstitutionCandidateRepository interface {
	ListStaffSubstitutionCandidates(context.Context,int64,int64,int64,int64,string)([]repository.StaffSubstitutionCandidate,error)
}
type staffSubstitutionUncoveredRepository interface {
	MarkStaffSubstitutionUncovered(context.Context,int64,int64,int64,string,string)(*repository.StaffSubstitutionUncoveredPeriod,error)
	ListStaffSubstitutionUncoveredPage(context.Context,int64,int64,string,string,int,int)(repository.StaffSubstitutionUncoveredPage,error)
}

type staffSubstitutionReplacementRepository interface {
	ReplaceStaffSubstitution(context.Context,int64,int64,int64,int64,string)(*repository.StaffSubstitution,error)
}

type StaffSubstitutionService struct { repo staffSubstitutionRepository }

func NewStaffSubstitutionService(repo staffSubstitutionRepository)*StaffSubstitutionService {
	return &StaffSubstitutionService{repo:repo}
}

func(s *StaffSubstitutionService) List(ctx context.Context,actor,school int64,from,to string,staffID int64)([]repository.StaffSubstitution,error) {
	if s==nil||s.repo==nil||actor<=0||school<=0||staffID<0{return nil,ErrInvalidStaffSubstitution}
	start,err:=parseStaffManagementDate(from);if err!=nil{return nil,ErrInvalidStaffSubstitution}
	end,err:=parseStaffManagementDate(to);if err!=nil||end.Before(start)||end.Sub(start)>366*24*time.Hour{return nil,ErrInvalidStaffSubstitution}
	return s.repo.ListStaffSubstitutions(ctx,actor,school,from,to,staffID)
}

func(s *StaffSubstitutionService) Create(ctx context.Context,actor,school,entryID,originalID,substituteID int64,date string,leaveID *int64,reason string)(*repository.StaffSubstitution,error) {
	if s==nil||s.repo==nil||actor<=0||school<=0||entryID<=0||originalID<=0||substituteID<=0||originalID==substituteID{return nil,ErrInvalidStaffSubstitution}
	if _,err:=parseStaffManagementDate(date);err!=nil{return nil,ErrInvalidStaffSubstitution}
	reason=strings.TrimSpace(reason);if reason==""||len([]rune(reason))>1000{return nil,ErrInvalidStaffSubstitution}
	if leaveID!=nil&&*leaveID<=0{return nil,ErrInvalidStaffSubstitution}
	return s.repo.CreateStaffSubstitution(ctx,actor,school,entryID,originalID,substituteID,date,leaveID,reason)
}

func(s *StaffSubstitutionService) Cancel(ctx context.Context,actor,school,id int64)error {
	if s==nil||s.repo==nil||actor<=0||school<=0||id<=0{return ErrInvalidStaffSubstitution}
	return s.repo.CancelStaffSubstitution(ctx,actor,school,id)
}

func(s *StaffSubstitutionService) EligibleCandidates(ctx context.Context,actor,school,entryID,excludeSubstitutionID int64,coverDate string)([]repository.StaffSubstitutionCandidate,error) {
	if s==nil||s.repo==nil||actor<=0||school<=0||entryID<=0||excludeSubstitutionID<0{return nil,ErrInvalidStaffSubstitution}
	if _,err:=parseStaffManagementDate(coverDate);err!=nil{return nil,ErrInvalidStaffSubstitution}
	repo,ok:=s.repo.(staffSubstitutionCandidateRepository)
	if !ok{return nil,ErrInvalidStaffSubstitution}
	return repo.ListStaffSubstitutionCandidates(ctx,actor,school,entryID,excludeSubstitutionID,coverDate)
}

func(s *StaffSubstitutionService) Replace(ctx context.Context,actor,school,substitutionID,newSubstituteID int64,reason string)(*repository.StaffSubstitution,error) {
	if s==nil||s.repo==nil||actor<=0||school<=0||substitutionID<=0||newSubstituteID<=0{return nil,ErrInvalidStaffSubstitution}
	reason=strings.TrimSpace(reason)
	if reason==""||len([]rune(reason))>1000{return nil,ErrInvalidStaffSubstitution}
	repo,ok:=s.repo.(staffSubstitutionReplacementRepository)
	if !ok{return nil,ErrInvalidStaffSubstitution}
	return repo.ReplaceStaffSubstitution(ctx,actor,school,substitutionID,newSubstituteID,reason)
}

func (s *StaffSubstitutionService) MarkUncovered(ctx context.Context, actor, school, entryID int64, coverDate, reason string) (*repository.StaffSubstitutionUncoveredPeriod, error) {
	if s == nil || s.repo == nil || actor <= 0 || school <= 0 || entryID <= 0 {
		return nil, ErrInvalidStaffSubstitution
	}
	if _, err := parseStaffManagementDate(coverDate); err != nil {
		return nil, ErrInvalidStaffSubstitution
	}
	reason = strings.TrimSpace(reason)
	if reason == "" || len([]rune(reason)) > 1000 {
		return nil, ErrInvalidStaffSubstitution
	}
	repo, ok := s.repo.(staffSubstitutionUncoveredRepository)
	if !ok {
		return nil, ErrInvalidStaffSubstitution
	}
	return repo.MarkStaffSubstitutionUncovered(ctx, actor, school, entryID, coverDate, reason)
}

func (s *StaffSubstitutionService) ListUncoveredPage(ctx context.Context, actor, school int64, from, to string, page, pageSize int) (repository.StaffSubstitutionUncoveredPage, error) {
	empty := repository.StaffSubstitutionUncoveredPage{Items: []repository.StaffSubstitutionUncoveredPeriod{}}
	if s == nil || s.repo == nil || actor <= 0 || school <= 0 || page < 1 || pageSize < 1 || pageSize > 100 {
		return empty, ErrInvalidStaffSubstitution
	}
	start, err := parseStaffManagementDate(from)
	if err != nil {
		return empty, ErrInvalidStaffSubstitution
	}
	end, err := parseStaffManagementDate(to)
	if err != nil || end.Before(start) || end.Sub(start) > 366*24*time.Hour {
		return empty, ErrInvalidStaffSubstitution
	}
	repo, ok := s.repo.(staffSubstitutionUncoveredRepository)
	if !ok {
		return empty, ErrInvalidStaffSubstitution
	}
	return repo.ListStaffSubstitutionUncoveredPage(ctx, actor, school, from, to, page, pageSize)
}
