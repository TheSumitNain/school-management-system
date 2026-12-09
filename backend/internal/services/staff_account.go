package services

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode"

	"school-management-system/internal/models"
	"school-management-system/internal/schooltime"
)

var ErrInvalidStaffAccount = errors.New("invalid staff account details")

type staffAccountRepository interface {
	CreateStaffAccount(ctx context.Context, actorPrincipalID, schoolID int64, username, passwordHash string) (*models.User, error)
	ListStaffAccounts(ctx context.Context, actorPrincipalID, schoolID int64) ([]models.User, error)
	ListStaffDirectoryPage(ctx context.Context, actorPrincipalID, schoolID int64, filter models.StaffDirectoryFilter) (*models.StaffDirectoryPage, error)
	GetStaffDirectorySummary(ctx context.Context, actorPrincipalID, schoolID int64) (*models.StaffDirectorySummary, error)
	DisableStaffAccount(ctx context.Context, actorPrincipalID, schoolID, targetPrincipalID int64) error
	UpdateStaffAccount(ctx context.Context, actorPrincipalID, schoolID, targetPrincipalID int64, username string) (*models.User, error)
	EnableStaffAccount(ctx context.Context, actorPrincipalID, schoolID, targetPrincipalID int64, newPasswordHash string) error
}

type staffProfileReader interface {
	GetStaffAccount(ctx context.Context, actorPrincipalID, schoolID, targetPrincipalID int64) (*models.User, error)
}

type staffProfileCreator interface {
	CreateStaffAccountWithProfile(ctx context.Context, actorPrincipalID, schoolID int64, username, passwordHash string, profile models.StaffProfile) (*models.User, error)
}
type staffProfileUpdater interface {
    UpdateStaffProfile(ctx context.Context, actorPrincipalID, schoolID, targetPrincipalID int64, profile models.StaffProfile) (*models.User, error)
}

type StaffAccountService struct {
	repository staffAccountRepository
	breachChecker PasswordBreachChecker
}

func NewStaffAccountService(repository staffAccountRepository, checkers ...PasswordBreachChecker) *StaffAccountService {
	checker := defaultPasswordBreachChecker
	if len(checkers) > 0 { checker = checkers[0] }
	return &StaffAccountService{repository: repository, breachChecker: checker}
}

func (s *StaffAccountService) Create(
	ctx context.Context,
	actorPrincipalID, schoolID int64,
	username, initialPassword string,
) (*models.User, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if s == nil || s.repository == nil || actorPrincipalID <= 0 || schoolID <= 0 || !validStaffUsername(username) {
		return nil, ErrInvalidStaffAccount
	}
	passwordHash, err := hashPasswordWithChecker(ctx, initialPassword, s.breachChecker)
	if err != nil {
		return nil, err
	}
	return s.repository.CreateStaffAccount(ctx, actorPrincipalID, schoolID, username, passwordHash)
}

var staffEmployeeCodePattern = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$")
var staffMobilePattern = regexp.MustCompile("^\\+?[0-9]{10,15}$")

// validStaffJoiningDate validates the date-only joining value against the authenticated
// school's local calendar. It never selects or infers a timezone itself.
func validStaffJoiningDate(joiningDate *time.Time, now time.Time, calendar schooltime.Calendar) bool {
	if joiningDate == nil {
		return true
	}
	if joiningDate.Year() < 1 || joiningDate.Year() > 9999 {
		return false
	}
	localToday, err := calendar.DateAt(now.UTC())
	if err != nil {
		return false
	}
	today, err := time.Parse("2006-01-02", localToday)
	if err != nil {
		return false
	}
	targetYear := today.Year() + 1
	if targetYear > 9999 {
		return false
	}
	lastDay := time.Date(targetYear, today.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	day := today.Day()
	if day > lastDay {
		day = lastDay
	}
	latestAllowed := time.Date(targetYear, today.Month(), day, 0, 0, 0, 0, time.UTC)
	dateOnly := time.Date(joiningDate.Year(), joiningDate.Month(), joiningDate.Day(), 0, 0, 0, 0, time.UTC)
	return !dateOnly.After(latestAllowed)
}

// validStaffProfileEmail enforces the application email format and is stricter than the database storage constraint.
// Count Unicode characters, matching PostgreSQL length(), rather than bytes.
func validStaffProfileEmail(email string) bool {
	if email == "" {
		return true
	}
	characters := []rune(email)
	if len(characters) < 5 || len(characters) > 254 || strings.Count(email, "@") != 1 {
		return false
	}
	for _, character := range characters {
		if unicode.IsSpace(character) {
			return false
		}
	}
	at := strings.IndexRune(email, '@')
	localPart, domain := email[:at], email[at+1:]
	if localPart == "" || domain == "" || strings.HasPrefix(localPart, ".") || strings.HasSuffix(localPart, ".") || strings.Contains(localPart, "..") {
		return false
	}
	for _, character := range localPart {
		if !(unicode.IsLetter(character) || unicode.IsNumber(character) || strings.ContainsRune("!#$%&'*+-/=?^_`{|}~.", character)) {
			return false
		}
	}
	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if label == "" || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
		for _, character := range label {
			if !(unicode.IsLetter(character) || unicode.IsNumber(character) || character == '-') {
				return false
			}
		}
	}
	return true
}

// CreateWithProfile creates a login account and employee profile in one repository transaction.
func (s *StaffAccountService) CreateWithProfile(ctx context.Context, actorPrincipalID, schoolID int64, username, initialPassword string, profile models.StaffProfile) (*models.User, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	profile.StaffType = strings.TrimSpace(profile.StaffType)
	profile.EmployeeCode = strings.TrimSpace(profile.EmployeeCode)
	profile.FullName = strings.TrimSpace(profile.FullName)
	profile.Designation = strings.TrimSpace(profile.Designation)
	profile.MobileNumber = strings.TrimSpace(profile.MobileNumber)
	profile.Email = strings.TrimSpace(profile.Email)
	profile.EmploymentStatus = "active"
	if s == nil || s.repository == nil || actorPrincipalID <= 0 || schoolID <= 0 || !validStaffUsername(username) ||
		!validStaffType(profile.StaffType) || !staffEmployeeCodePattern.MatchString(profile.EmployeeCode) || profile.FullName == "" || len([]rune(profile.FullName)) > 160 ||
		profile.Designation == "" || len([]rune(profile.Designation)) > 100 || !staffMobilePattern.MatchString(profile.MobileNumber) ||
		!validStaffProfileEmail(profile.Email) {
		return nil, ErrInvalidStaffAccount
	}
	calendar, calendarErr := schooltime.CalendarFromContext(ctx)
	if calendarErr != nil { return nil, calendarErr }
	if !validStaffJoiningDate(profile.JoiningDate, time.Now(), calendar) { return nil, ErrInvalidStaffAccount }
	creator, ok := s.repository.(staffProfileCreator)
	if !ok { return nil, ErrInvalidStaffAccount }
	passwordHash, err := hashPasswordWithChecker(ctx, initialPassword, s.breachChecker)
	if err != nil { return nil, err }
	return creator.CreateStaffAccountWithProfile(ctx, actorPrincipalID, schoolID, username, passwordHash, profile)
}
func validStaffType(value string) bool { return value == "teaching" || value == "non_teaching" }

func validStaffUsername(username string) bool {
	if len(username) < 3 || len(username) > 32 {
		return false
	}
	for i, r := range username {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') ||
			(i > 0 && (r == '.' || r == '_' || r == '-')) {
			continue
		}
		return false
	}
	return true
}

func (s *StaffAccountService) List(ctx context.Context, actorPrincipalID, schoolID int64) ([]models.User, error) {
	if s == nil || s.repository == nil || actorPrincipalID <= 0 || schoolID <= 0 {
		return nil, ErrInvalidStaffAccount
	}
	return s.repository.ListStaffAccounts(ctx, actorPrincipalID, schoolID)
}

// GetProfile loads one complete same-school staff profile for the authorized directory actor.
func (s *StaffAccountService) GetProfile(ctx context.Context, actorPrincipalID, schoolID, targetPrincipalID int64) (*models.User, error) {
	if s == nil || s.repository == nil || actorPrincipalID <= 0 || schoolID <= 0 || targetPrincipalID <= 0 {
		return nil, ErrInvalidStaffAccount
	}
	reader, ok := s.repository.(staffProfileReader)
	if !ok {
		return nil, ErrInvalidStaffAccount
	}
	return reader.GetStaffAccount(ctx, actorPrincipalID, schoolID, targetPrincipalID)
}

func (s *StaffAccountService) GetDirectorySummary(ctx context.Context, actorPrincipalID, schoolID int64) (*models.StaffDirectorySummary, error) {
	if s == nil || s.repository == nil || actorPrincipalID <= 0 || schoolID <= 0 {
		return nil, ErrInvalidStaffAccount
	}
	return s.repository.GetStaffDirectorySummary(ctx, actorPrincipalID, schoolID)
}

func (s *StaffAccountService) ListDirectoryPage(ctx context.Context, actorPrincipalID, schoolID int64, filter models.StaffDirectoryFilter) (*models.StaffDirectoryPage, error) {
	if s == nil || s.repository == nil || actorPrincipalID <= 0 || schoolID <= 0 {
		return nil, ErrInvalidStaffAccount
	}
	filter.Search = strings.TrimSpace(filter.Search)
	if len([]rune(filter.Search)) > 100 {
		return nil, ErrInvalidStaffAccount
	}
	if filter.StaffType != "" && filter.StaffType != "teaching" && filter.StaffType != "non_teaching" && filter.StaffType != "unclassified" {
		return nil, ErrInvalidStaffAccount
	}
	if filter.EmploymentStatus != "" && filter.EmploymentStatus != "active" && filter.EmploymentStatus != "inactive" {
		return nil, ErrInvalidStaffAccount
	}
	if filter.AccountStatus != "" && filter.AccountStatus != "enabled" && filter.AccountStatus != "disabled" {
		return nil, ErrInvalidStaffAccount
	}
	if filter.ProfileStatus != "" && filter.ProfileStatus != "complete" && filter.ProfileStatus != "incomplete" {
		return nil, ErrInvalidStaffAccount
	}
	if filter.Limit == 0 {
		filter.Limit = 50
	}
	if filter.Limit < 1 || filter.Limit > 100 || filter.Offset < 0 || filter.Offset > 1_000_000 {
		return nil, ErrInvalidStaffAccount
	}
	return s.repository.ListStaffDirectoryPage(ctx, actorPrincipalID, schoolID, filter)
}

func (s *StaffAccountService) Disable(ctx context.Context, actorPrincipalID, schoolID, targetPrincipalID int64) error {
	if s == nil || s.repository == nil || actorPrincipalID <= 0 || schoolID <= 0 ||
		targetPrincipalID <= 0 || actorPrincipalID == targetPrincipalID {
		return ErrInvalidStaffAccount
	}
	return s.repository.DisableStaffAccount(ctx, actorPrincipalID, schoolID, targetPrincipalID)
}



// UpdateProfile validates and persists an employee profile without re-enabling
// a disabled login. An inactive profile remains blocked by the database guard.
func (s *StaffAccountService) UpdateProfile(ctx context.Context, actorPrincipalID, schoolID, targetPrincipalID int64, profile models.StaffProfile) (*models.User, error) {
    profile.StaffType = strings.TrimSpace(profile.StaffType)
    profile.EmployeeCode = strings.TrimSpace(profile.EmployeeCode)
    profile.FullName = strings.TrimSpace(profile.FullName)
    profile.Designation = strings.TrimSpace(profile.Designation)
    profile.MobileNumber = strings.TrimSpace(profile.MobileNumber)
    profile.Email = strings.TrimSpace(profile.Email)
    if s == nil || s.repository == nil || actorPrincipalID <= 0 || schoolID <= 0 || targetPrincipalID <= 0 ||
       !validStaffType(profile.StaffType) || !staffEmployeeCodePattern.MatchString(profile.EmployeeCode) || profile.FullName == "" || len([]rune(profile.FullName)) > 160 ||
       profile.Designation == "" || len([]rune(profile.Designation)) > 100 || !staffMobilePattern.MatchString(profile.MobileNumber) ||
       !validStaffProfileEmail(profile.Email) ||
       (profile.EmploymentStatus != "active" && profile.EmploymentStatus != "inactive") {
        return nil, ErrInvalidStaffAccount
    }
    calendar, calendarErr := schooltime.CalendarFromContext(ctx)
    if calendarErr != nil { return nil, calendarErr }
    if !validStaffJoiningDate(profile.JoiningDate, time.Now(), calendar) { return nil, ErrInvalidStaffAccount }
    updater, ok := s.repository.(staffProfileUpdater)
    if !ok { return nil, ErrInvalidStaffAccount }
    return updater.UpdateStaffProfile(ctx, actorPrincipalID, schoolID, targetPrincipalID, profile)
}

// Update changes the username of an active same-school staff account.
func (s *StaffAccountService) Update(
	ctx context.Context,
	actorPrincipalID, schoolID, targetPrincipalID int64,
	username string,
) (*models.User, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if s == nil || s.repository == nil || actorPrincipalID <= 0 || schoolID <= 0 ||
		targetPrincipalID <= 0 || !validStaffUsername(username) {
		return nil, ErrInvalidStaffAccount
	}
	return s.repository.UpdateStaffAccount(ctx, actorPrincipalID, schoolID, targetPrincipalID, username)
}

// Enable resets the disabled account's credential to a temporary password.
// The account must change it after the next successful login.
func (s *StaffAccountService) Enable(
	ctx context.Context,
	actorPrincipalID, schoolID, targetPrincipalID int64,
	temporaryPassword string,
) error {
	if s == nil || s.repository == nil || actorPrincipalID <= 0 || schoolID <= 0 ||
		targetPrincipalID <= 0 || actorPrincipalID == targetPrincipalID {
		return ErrInvalidStaffAccount
	}
	passwordHash, err := hashPasswordWithChecker(ctx, temporaryPassword, s.breachChecker)
	if err != nil {
		return err
	}
	return s.repository.EnableStaffAccount(ctx, actorPrincipalID, schoolID, targetPrincipalID, passwordHash)
}
