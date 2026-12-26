package services

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"school-management-system/internal/repository"
	"school-management-system/internal/schooltime"
)

var ErrInvalidSchoolOnboarding = errors.New("invalid school onboarding data")
var ErrInvalidSchoolTimezone = errors.New("invalid school timezone")
var ErrInvalidSchoolTimezoneReason = errors.New("school timezone change requires a bounded reason")
var ErrSchoolTimezoneConfirmationRequired = repository.ErrPlatformSchoolTimezoneConfirmationRequired
var ErrSchoolTimezoneUpdateDenied = repository.ErrPlatformSchoolTimezoneUpdateDenied
var ErrPlatformSchoolNotFound = repository.ErrPlatformSchoolNotFound
var ErrSchoolTimezoneStateChanged = repository.ErrPlatformSchoolTimezoneStateChanged

var (
	schoolCodePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{1,49}$`)
	staffUsernamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,31}$`)
)

type SchoolOnboardingInput struct {
	Name                 string
	Code                 string
	AdminUsername        string
	AdminInitialPassword string
	Timezone string
}

type SchoolOnboardingResult struct {
	SchoolID         int64  `json:"id"`
	SchoolName       string `json:"name"`
	SchoolCode       string `json:"code"`
	Timezone         string `json:"timezone"`
	SchoolStatus     string `json:"status"`
	AdminPrincipalID int64  `json:"principal_id"`
	AdminUsername    string `json:"username"`
}

type schoolOnboardingRepository interface {
	ValidateSchoolTimezone(ctx context.Context, timezone string) error
	CreateSchoolWithAdmin(ctx context.Context, actorPrincipalID int64, name, code, timezone, adminUsername, passwordHash string) (*repository.SchoolOnboardingResult, error)
	ListPlatformSchools(ctx context.Context, actorPrincipalID int64) ([]repository.PlatformSchoolRecord, error)
	UpdateSchoolTimezone(ctx context.Context, actorPrincipalID, schoolID int64, timezone, reason string, expectedPreviousTimezone *string, confirmed bool) (*repository.SchoolTimezoneUpdateResult, error)
}

type SchoolOnboardingService struct {
	repository    schoolOnboardingRepository
	breachChecker PasswordBreachChecker
}

func NewSchoolOnboardingService(repository schoolOnboardingRepository, checkers ...PasswordBreachChecker) *SchoolOnboardingService {
	checker := defaultPasswordBreachChecker
	if len(checkers) > 0 {
		checker = checkers[0]
	}
	return &SchoolOnboardingService{repository: repository, breachChecker: checker}
}

// CreateSchoolWithAdmin atomically creates an active school, provisions its
// V13 system roles, creates the first staff principal and assigns School Admin.
func (s *SchoolOnboardingService) CreateSchoolWithAdmin(ctx context.Context, actorPrincipalID int64, input SchoolOnboardingInput) (*SchoolOnboardingResult, error) {
	if s == nil || s.repository == nil || actorPrincipalID <= 0 {
		return nil, ErrInvalidSchoolOnboarding
	}

	name := strings.TrimSpace(input.Name)
	code := strings.ToUpper(strings.TrimSpace(input.Code))
	username := strings.ToLower(strings.TrimSpace(input.AdminUsername))
	if schooltime.ValidateIdentifier(input.Timezone) != nil {
		return nil, ErrInvalidSchoolTimezone
	}
	if len([]rune(name)) < 2 || len([]rune(name)) > 150 ||
		!schoolCodePattern.MatchString(code) ||
		!staffUsernamePattern.MatchString(username) {
		return nil, ErrInvalidSchoolOnboarding
	}

	if err := s.repository.ValidateSchoolTimezone(ctx, input.Timezone); err != nil {
		if errors.Is(err, repository.ErrInvalidSchoolTimezone) { return nil, ErrInvalidSchoolTimezone }
		return nil, fmt.Errorf("validate school timezone: %w", err)
	}

	passwordHash, err := hashPasswordWithChecker(ctx, input.AdminInitialPassword, s.breachChecker)
	if err != nil {
		return nil, err
	}

	created, err := s.repository.CreateSchoolWithAdmin(ctx, actorPrincipalID, name, code, input.Timezone, username, passwordHash)
	if err != nil {
		return nil, err
	}
	return &SchoolOnboardingResult{
		SchoolID: created.SchoolID,
		SchoolName: created.SchoolName,
		SchoolCode: created.SchoolCode,
		Timezone: created.Timezone,
		SchoolStatus: created.SchoolStatus,
		AdminPrincipalID: created.AdminPrincipalID,
		AdminUsername: created.AdminUsername,
	}, nil
}


// ListPlatformSchools returns platform-wide school records after repository authorization.
func (s *SchoolOnboardingService) ListPlatformSchools(ctx context.Context, actorPrincipalID int64) ([]repository.PlatformSchoolRecord, error) {
	if s == nil || s.repository == nil || actorPrincipalID <= 0 {
		return nil, repository.ErrPlatformSchoolListDenied
	}
	return s.repository.ListPlatformSchools(ctx, actorPrincipalID)
}


// UpdateSchoolTimezone validates the exact IANA identifier in both timezone
// databases before the repository opens its transaction. A reason is required
// for every actual change; confirmation is enforced against the locked old
// value inside the transaction to avoid stale-read races.
func (s *SchoolOnboardingService) UpdateSchoolTimezone(ctx context.Context, actorPrincipalID, schoolID int64, timezone, reason string, expectedPreviousTimezone *string, confirmed bool) (*repository.SchoolTimezoneUpdateResult, error) {
	if s == nil || s.repository == nil || actorPrincipalID <= 0 || schoolID <= 0 {
		return nil, ErrSchoolTimezoneUpdateDenied
	}
	if schooltime.ValidateIdentifier(timezone) != nil {
		return nil, ErrInvalidSchoolTimezone
	}
	reason = strings.TrimSpace(reason)
	if len([]rune(reason)) < 10 || len([]rune(reason)) > 500 {
		return nil, ErrInvalidSchoolTimezoneReason
	}
	if err := s.repository.ValidateSchoolTimezone(ctx, timezone); err != nil {
		if errors.Is(err, repository.ErrInvalidSchoolTimezone) { return nil, ErrInvalidSchoolTimezone }
		return nil, fmt.Errorf("validate school timezone: %w", err)
	}
	return s.repository.UpdateSchoolTimezone(ctx, actorPrincipalID, schoolID, timezone, reason, expectedPreviousTimezone, confirmed)
}
