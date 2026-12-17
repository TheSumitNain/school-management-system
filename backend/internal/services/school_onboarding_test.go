package services

import (
	"context"
	"errors"
	"testing"

	"school-management-system/internal/repository"
)

type fakeSchoolOnboardingRepository struct {
	result *repository.SchoolOnboardingResult
	err error
	called bool
	name, code, username, passwordHash string
	actorID int64
	schools []repository.PlatformSchoolRecord
	listErr error
	timezoneValidationErr error
	updateCalled bool
	updateSchoolID int64
	updateTimezone, updateReason string
	updateExpectedPreviousTimezone *string
	updateConfirmed bool
	updateResult *repository.SchoolTimezoneUpdateResult
	updateErr error
}

func (f *fakeSchoolOnboardingRepository) ValidateSchoolTimezone(_ context.Context, timezone string) error { if f.timezoneValidationErr != nil { return f.timezoneValidationErr }; if timezone != "Asia/Kolkata" { return repository.ErrInvalidSchoolTimezone }; return nil }

func (f *fakeSchoolOnboardingRepository) ListPlatformSchools(_ context.Context, actorID int64) ([]repository.PlatformSchoolRecord, error) { f.actorID = actorID; return f.schools, f.listErr }

func (f *fakeSchoolOnboardingRepository) UpdateSchoolTimezone(_ context.Context, actorID, schoolID int64, timezone, reason string, expectedPreviousTimezone *string, confirmed bool) (*repository.SchoolTimezoneUpdateResult, error) {
	f.updateCalled = true
	f.actorID = actorID
	f.updateSchoolID = schoolID
	f.updateTimezone = timezone
	f.updateReason = reason
	f.updateExpectedPreviousTimezone = expectedPreviousTimezone
	f.updateConfirmed = confirmed
	return f.updateResult, f.updateErr
}

func (f *fakeSchoolOnboardingRepository) CreateSchoolWithAdmin(_ context.Context, actorID int64, name, code, timezone, username, passwordHash string) (*repository.SchoolOnboardingResult, error) {
	f.called = true
	f.actorID = actorID
	f.name, f.code, f.username, f.passwordHash = name, code, username, passwordHash
	return f.result, f.err
}

func TestSchoolOnboardingServiceNormalizesAndHashesCredentials(t *testing.T) {
	repo := &fakeSchoolOnboardingRepository{result: &repository.SchoolOnboardingResult{
		SchoolID: 3, SchoolName: "Example School", SchoolCode: "EX-3",
		SchoolStatus: "active", Timezone: "Asia/Kolkata", AdminPrincipalID: 8, AdminUsername: "admin.user",
	}}
	service := NewSchoolOnboardingService(repo, alwaysClearPasswordChecker{})
	result, err := service.CreateSchoolWithAdmin(context.Background(), 9, SchoolOnboardingInput{
		Name: " Example School ", Code: " ex-3 ", AdminUsername: " Admin.User ",
		AdminInitialPassword: "StrongUnique!Pass123", Timezone: "Asia/Kolkata",
	})
	if err != nil {
		t.Fatalf("CreateSchoolWithAdmin returned error: %v", err)
	}
	if !repo.called || repo.actorID != 9 || repo.name != "Example School" ||
		repo.code != "EX-3" || repo.username != "admin.user" {
		t.Fatalf("unexpected normalized repository input: %+v", repo)
	}
	if repo.passwordHash == "" || repo.passwordHash == "StrongUnique!Pass123" {
		t.Fatal("initial password was not securely hashed")
	}
	if result == nil || result.SchoolID != 3 || result.AdminPrincipalID != 8 {
		t.Fatalf("unexpected onboarding result: %+v", result)
	}
	if CheckPassword("StrongUnique!Pass123", repo.passwordHash) == false {
		t.Fatal("stored hash does not verify the supplied password")
	}
}

func TestSchoolOnboardingServiceRejectsInvalidInputBeforeRepository(t *testing.T) {
	repo := &fakeSchoolOnboardingRepository{}
	service := NewSchoolOnboardingService(repo)
	_, err := service.CreateSchoolWithAdmin(context.Background(), 9, SchoolOnboardingInput{
		Name: "School", Code: "bad code", AdminUsername: "admin.user",
		AdminInitialPassword: "StrongUnique!Pass123", Timezone: "Asia/Kolkata",
	})
	if !errors.Is(err, ErrInvalidSchoolOnboarding) || repo.called {
		t.Fatalf("expected validation failure without repository call, err=%v called=%v", err, repo.called)
	}
}


func TestSchoolOnboardingServiceRejectsTooShortSchoolNameBeforeRepository(t *testing.T) {
	repo := &fakeSchoolOnboardingRepository{}
	service := NewSchoolOnboardingService(repo, alwaysClearPasswordChecker{})
	_, err := service.CreateSchoolWithAdmin(context.Background(), 9, SchoolOnboardingInput{
		Name: "a", Code: "SCH-4", AdminUsername: "admin.user",
		AdminInitialPassword: "StrongUnique!Pass123", Timezone: "Asia/Kolkata",
	})
	if !errors.Is(err, ErrInvalidSchoolOnboarding) || repo.called {
		t.Fatalf("one-character school name must be rejected before repository call, err=%v called=%v", err, repo.called)
	}
}

func TestSchoolOnboardingServiceRejectsWeakPasswordBeforeRepository(t *testing.T) {
	repo := &fakeSchoolOnboardingRepository{}
	service := NewSchoolOnboardingService(repo)
	_, err := service.CreateSchoolWithAdmin(context.Background(), 9, SchoolOnboardingInput{
		Name: "School", Code: "SCH-1", AdminUsername: "admin.user",
		AdminInitialPassword: "password123", Timezone: "Asia/Kolkata",
	})
	if !errors.Is(err, ErrInvalidPassword) || repo.called {
		t.Fatalf("expected password-policy failure without repository call, err=%v called=%v", err, repo.called)
	}
}


func TestSchoolOnboardingRejectsCompromisedAdminPassword(t *testing.T) {
	repo := &fakeSchoolOnboardingRepository{}
	service := NewSchoolOnboardingService(repo, fixedPasswordChecker{compromised: true})
	_, err := service.CreateSchoolWithAdmin(context.Background(), 9, SchoolOnboardingInput{
		Name: "School", Code: "SCH-2", AdminUsername: "admin.user",
		AdminInitialPassword: "StrongUnique!Pass123", Timezone: "Asia/Kolkata",
	})
	if !errors.Is(err, ErrCompromisedPassword) || repo.called {
		t.Fatalf("compromised School Admin password must be rejected before repository call, err=%v called=%v", err, repo.called)
	}
}

func TestSchoolOnboardingFailsClosedWhenBreachCheckUnavailable(t *testing.T) {
	repo := &fakeSchoolOnboardingRepository{}
	service := NewSchoolOnboardingService(repo, fixedPasswordChecker{err: errors.New("offline")})
	_, err := service.CreateSchoolWithAdmin(context.Background(), 9, SchoolOnboardingInput{
		Name: "School", Code: "SCH-3", AdminUsername: "admin.user",
		AdminInitialPassword: "StrongUnique!Pass123", Timezone: "Asia/Kolkata",
	})
	if !errors.Is(err, ErrPasswordBreachCheckUnavailable) || repo.called {
		t.Fatalf("School Admin onboarding must fail closed before repository call, err=%v called=%v", err, repo.called)
	}
}


func TestSchoolOnboardingServiceListsPlatformSchoolsForActor(t *testing.T) {
	repo := &fakeSchoolOnboardingRepository{schools: []repository.PlatformSchoolRecord{{ID: 4, Name: "North School", Code: "NORTH", Status: "active"}}}
	service := NewSchoolOnboardingService(repo, alwaysClearPasswordChecker{})
	schools, err := service.ListPlatformSchools(context.Background(), 19)
	if err != nil { t.Fatalf("ListPlatformSchools returned error: %v", err) }
	if repo.actorID != 19 || len(schools) != 1 || schools[0].ID != 4 { t.Fatalf("unexpected school listing: actor=%d schools=%+v", repo.actorID, schools) }
}


func TestSchoolOnboardingRejectsGoInvalidTimezoneBeforeRepositoryValidation(t *testing.T) {
	repo := &fakeSchoolOnboardingRepository{}
	service := NewSchoolOnboardingService(repo, alwaysClearPasswordChecker{})
	_, err := service.CreateSchoolWithAdmin(context.Background(), 9, SchoolOnboardingInput{
		Name: "School", Code: "SCH-5", AdminUsername: "admin.user",
		AdminInitialPassword: "StrongUnique!Pass123", Timezone: "IST",
	})
	if !errors.Is(err, ErrInvalidSchoolTimezone) || repo.called {
		t.Fatalf("invalid timezone must be rejected before repository write, err=%v called=%v", err, repo.called)
	}
}

func TestSchoolOnboardingRejectsTimezoneNotRecognizedByPostgres(t *testing.T) {
	repo := &fakeSchoolOnboardingRepository{timezoneValidationErr: repository.ErrInvalidSchoolTimezone}
	service := NewSchoolOnboardingService(repo, alwaysClearPasswordChecker{})
	_, err := service.CreateSchoolWithAdmin(context.Background(), 9, SchoolOnboardingInput{
		Name: "School", Code: "SCH-6", AdminUsername: "admin.user",
		AdminInitialPassword: "StrongUnique!Pass123", Timezone: "Asia/Kolkata",
	})
	if !errors.Is(err, ErrInvalidSchoolTimezone) || repo.called {
		t.Fatalf("PostgreSQL timezone mismatch must reject onboarding, err=%v called=%v", err, repo.called)
	}
}

func TestSchoolOnboardingPropagatesTimezoneDatabaseFailure(t *testing.T) {
	repo := &fakeSchoolOnboardingRepository{timezoneValidationErr: errors.New("database unavailable")}
	service := NewSchoolOnboardingService(repo, alwaysClearPasswordChecker{})
	_, err := service.CreateSchoolWithAdmin(context.Background(), 9, SchoolOnboardingInput{
		Name: "School", Code: "SCH-7", AdminUsername: "admin.user",
		AdminInitialPassword: "StrongUnique!Pass123", Timezone: "Asia/Kolkata",
	})
	if err == nil || errors.Is(err, ErrInvalidSchoolTimezone) || repo.called {
		t.Fatalf("database outage must remain an operational error, err=%v called=%v", err, repo.called)
	}
}


func TestSchoolOnboardingRequiresTimezoneBeforeRepositoryValidation(t *testing.T) {
	repo := &fakeSchoolOnboardingRepository{}
	service := NewSchoolOnboardingService(repo, alwaysClearPasswordChecker{})
	_, err := service.CreateSchoolWithAdmin(context.Background(), 9, SchoolOnboardingInput{
		Name: "School", Code: "SCH-8", AdminUsername: "admin.user",
		AdminInitialPassword: "StrongUnique!Pass123",
	})
	if !errors.Is(err, ErrInvalidSchoolTimezone) || repo.called {
		t.Fatalf("missing timezone must be rejected before repository access, err=%v called=%v", err, repo.called)
	}
}


func TestSchoolTimezoneUpdateValidatesAndForwardsAuditedChange(t *testing.T) {
	repo := &fakeSchoolOnboardingRepository{updateResult: &repository.SchoolTimezoneUpdateResult{SchoolID: 41, Timezone: "Asia/Kolkata", Changed: true}}
	service := NewSchoolOnboardingService(repo, alwaysClearPasswordChecker{})
	expectedPreviousTimezone := "Asia/Dubai"
	result, err := service.UpdateSchoolTimezone(context.Background(), 9, 41, "Asia/Kolkata", "School relocation approved by management", &expectedPreviousTimezone, true)
	if err != nil { t.Fatalf("UpdateSchoolTimezone returned error: %v", err) }
	if result == nil || !result.Changed || !repo.updateCalled || repo.actorID != 9 || repo.updateSchoolID != 41 ||
		repo.updateTimezone != "Asia/Kolkata" || repo.updateReason != "School relocation approved by management" || repo.updateExpectedPreviousTimezone == nil || *repo.updateExpectedPreviousTimezone != expectedPreviousTimezone || !repo.updateConfirmed {
		t.Fatalf("unexpected timezone update forwarding: result=%+v repo=%+v", result, repo)
	}
}

func TestSchoolTimezoneUpdateRejectsInvalidTimezoneAndReasonBeforeTransaction(t *testing.T) {
	tests := []struct{name, timezone, reason string; want error}{
		{name:"invalid identifier", timezone:"IST", reason:"valid reason for timezone update", want:ErrInvalidSchoolTimezone},
		{name:"short reason", timezone:"Asia/Kolkata", reason:"short", want:ErrInvalidSchoolTimezoneReason},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &fakeSchoolOnboardingRepository{}
			service := NewSchoolOnboardingService(repo, alwaysClearPasswordChecker{})
			_, err := service.UpdateSchoolTimezone(context.Background(), 9, 41, test.timezone, test.reason, nil, true)
			if !errors.Is(err, test.want) || repo.updateCalled {
				t.Fatalf("expected %v before transaction, err=%v called=%v", test.want, err, repo.updateCalled)
			}
		})
	}
}

func TestSchoolTimezoneUpdateRejectsPostgresTimezoneMismatch(t *testing.T) {
	repo := &fakeSchoolOnboardingRepository{timezoneValidationErr: repository.ErrInvalidSchoolTimezone}
	service := NewSchoolOnboardingService(repo, alwaysClearPasswordChecker{})
	_, err := service.UpdateSchoolTimezone(context.Background(), 9, 41, "Asia/Kolkata", "Approved school timezone correction", nil, true)
	if !errors.Is(err, ErrInvalidSchoolTimezone) || repo.updateCalled {
		t.Fatalf("expected PostgreSQL timezone mismatch to reject update, err=%v called=%v", err, repo.updateCalled)
	}
}
