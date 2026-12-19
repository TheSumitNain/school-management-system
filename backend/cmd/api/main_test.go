package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"school-management-system/internal/config"
	"school-management-system/internal/handlers"
	"school-management-system/internal/models"
	"school-management-system/internal/middleware"
	"school-management-system/internal/repository"
	"school-management-system/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

type fakeDatabase struct {
	err error
}

type fakePrincipalLoader struct {
	principal *models.AuthPrincipal
	err       error
}

func (f fakePrincipalLoader) LoadPrincipalForAuthentication(_ context.Context, _ int64) (*models.AuthPrincipal, error) {
	return f.principal, f.err
}

type fakePermissionLoader struct {
	permissions []string
	err         error
}

func (f fakePermissionLoader) LoadEffectivePermissions(_ context.Context, _ *models.AuthPrincipal) ([]string, error) {
	return f.permissions, f.err
}

type fakeAdminSessionActivityTracker struct {
	adminPrincipalID int64
	familyID string
}

func (f fakeAdminSessionActivityTracker) CheckAndTouchAdminSession(_ context.Context, principalID int64, familyID string) (bool, bool, error) {
	isAdmin := principalID == f.adminPrincipalID
	return isAdmin, !isAdmin || familyID == f.familyID, nil
}

type fakePlatformAdminLifecycleService struct {}

func (fakePlatformAdminLifecycleService) List(context.Context, int64) ([]repository.PlatformAdminAccount, error) {
	return nil, nil
}
func (fakePlatformAdminLifecycleService) Create(context.Context, int64, string, string) (*repository.PlatformAdminAccount, error) {
	return nil, nil
}
func (fakePlatformAdminLifecycleService) Deactivate(context.Context, int64, int64) error {
	return nil
}

type fakeTokenValidator struct {
	claims *services.TokenClaims
	err    error
}

func (f fakeTokenValidator) ValidateAccessToken(
	tokenString string,
) (*services.TokenClaims, error) {
	if tokenString != "valid-test-token" {
		return nil, errors.New("invalid token")
	}
	if f.claims != nil && f.claims.SessionID == "" {
		f.claims.SessionID = "00000000-0000-4000-8000-000000000031"
	}
	return f.claims, f.err
}

func setupTestRouterWithHandlers(
	db databasePinger,
	authHandler *handlers.AuthHandler,
	tokenService middleware.AccessTokenValidator,
	principalLoader middleware.PrincipalLoader,
	permissionLoader middleware.PermissionLoader,
	schoolOnboardingHandler *handlers.SchoolOnboardingHandler,
	roleHandler *handlers.RoleHandler,
	optionalHandlers ...any,
) (*gin.Engine, error) {
	hasTracker := false
	for _, optional := range optionalHandlers {
		if _, ok := optional.(middleware.AdminSessionActivityTracker); ok {
			hasTracker = true
			break
		}
	}
	if !hasTracker {
		optionalHandlers = append(optionalHandlers, fakeAdminSessionActivityTracker{
			adminPrincipalID: -1,
			familyID: "00000000-0000-4000-8000-000000000031",
		})
	}
	return setupRouterWithHandlers(db, authHandler, tokenService, principalLoader, permissionLoader,
		schoolOnboardingHandler, roleHandler, optionalHandlers...)
}

func setupTestRouter(
	db databasePinger,
	authHandler *handlers.AuthHandler,
	tokenService middleware.AccessTokenValidator,
	principalLoader middleware.PrincipalLoader,
	permissionLoader middleware.PermissionLoader,
	schoolOnboardingHandlers ...*handlers.SchoolOnboardingHandler,
) (*gin.Engine, error) {
	var schoolHandler *handlers.SchoolOnboardingHandler
	if len(schoolOnboardingHandlers) > 0 {
		schoolHandler = schoolOnboardingHandlers[0]
	}
	return setupTestRouterWithHandlers(db, authHandler, tokenService, principalLoader,
		permissionLoader, schoolHandler, nil)
}

func (f fakeDatabase) Ping(ctx context.Context) error {
	return f.err
}

func TestHealthEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router, err := setupTestRouter(fakeDatabase{}, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("failed to setup router: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if rec.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf(
			"expected JSON content type, got %q",
			rec.Header().Get("Content-Type"),
		)
	}

	expectedBody := `{"message":"School Management System API is running","status":"success"}`
	if rec.Body.String() != expectedBody {
		t.Fatalf(
			"expected body %s, got %s",
			expectedBody,
			rec.Body.String(),
		)
	}
}

func TestReadyEndpointWhenDatabaseIsAvailable(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router, err := setupTestRouter(fakeDatabase{}, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("failed to setup router: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	expectedBody := `{"message":"API and database are ready","status":"success"}`
	if rec.Body.String() != expectedBody {
		t.Fatalf(
			"expected body %s, got %s",
			expectedBody,
			rec.Body.String(),
		)
	}
}

func TestReadyEndpointWhenDatabaseFails(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router, err := setupTestRouter(fakeDatabase{
		err: errors.New("database unavailable"),
	}, nil, nil, nil, nil)

	if err != nil {
		t.Fatalf("failed to setup router: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusServiceUnavailable,
			rec.Code,
		)
	}

	expectedBody := `{"message":"Database is not ready","status":"error"}`
	if rec.Body.String() != expectedBody {
		t.Fatalf(
			"expected body %s, got %s",
			expectedBody,
			rec.Body.String(),
		)
	}
}

func TestAuthMeWithValidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validator := fakeTokenValidator{
		claims: &services.TokenClaims{
			RegisteredClaims: jwt.RegisteredClaims{
				Subject: "10",
			},
			PrincipalType: "staff",
			TokenVersion:  1,
		},
	}

	router, err := setupTestRouter(fakeDatabase{}, nil, validator, fakePrincipalLoader{principal: &models.AuthPrincipal{ID: 10, Type: "staff", Status: "active", TokenVersion: 1, SchoolID: 2, SchoolTimezone: stringPointer("Asia/Kolkata"), Username: "tester"}}, fakePermissionLoader{permissions: []string{"users.read", "attendance.read"}})
	if err != nil {
		t.Fatalf("failed to setup router: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req.Header.Set("Authorization", "Bearer valid-test-token")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d; body: %s",
			http.StatusOK, rec.Code, rec.Body.String())
	}

	expectedBody := `{"must_change_password":false,"permissions":["attendance.read","users.read"],"principal_id":10,"principal_type":"staff","school_id":2,"school_timezone":"Asia/Kolkata","school_timezone_configured":true,"status":"success","username":"tester"}`
	if rec.Body.String() != expectedBody {
		t.Fatalf("expected body %s, got %s", expectedBody, rec.Body.String())
	}
}

func stringPointer(value string) *string { return &value }

func TestAuthMeWithoutToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router, err := setupTestRouter(fakeDatabase{}, nil, fakeTokenValidator{}, fakePrincipalLoader{}, fakePermissionLoader{})
	if err != nil {
		t.Fatalf("failed to setup router: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestAuthMeWithInvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router, err := setupTestRouter(fakeDatabase{}, nil, fakeTokenValidator{}, fakePrincipalLoader{}, fakePermissionLoader{})
	if err != nil {
		t.Fatalf("failed to setup router: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req.Header.Set("Authorization", "Bearer invalid-test-token")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestAuthMeForPlatformAdminReturnsSortedLivePermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const principalID = int64(99)
	const sessionID = "00000000-0000-4000-8000-000000000099"
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: strconv.FormatInt(principalID, 10)},
		PrincipalType: "platform_admin",
		TokenVersion: 1,
		SessionID: sessionID,
	}}
	router, err := setupTestRouterWithHandlers(
		fakeDatabase{}, nil, validator,
		fakePrincipalLoader{principal: &models.AuthPrincipal{ID: principalID, Type: "platform_admin", Status: "active", TokenVersion: 1}},
		fakePermissionLoader{permissions: []string{"platform.schools.create", "platform.admins.manage"}},
		nil, nil,
		fakeAdminSessionActivityTracker{adminPrincipalID: principalID, familyID: sessionID},
	)
	if err != nil {
		t.Fatalf("setup Platform Admin identity router: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req.Header.Set("Authorization", "Bearer valid-test-token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	expected := `{"permissions":["platform.admins.manage","platform.schools.create"],"principal_id":99,"principal_type":"platform_admin","status":"success"}`
	if rec.Body.String() != expected {
		t.Fatalf("expected Platform Admin identity response %s, got %s", expected, rec.Body.String())
	}
}

func TestAuthMeForParentOmitsStaffOnlyFields(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validator := fakeTokenValidator{
		claims: &services.TokenClaims{
			RegisteredClaims: jwt.RegisteredClaims{Subject: "42"},
			PrincipalType: "parent",
			TokenVersion: 1,
		},
	}
	router, err := setupTestRouter(
		fakeDatabase{},
		nil,
		validator,
		fakePrincipalLoader{principal: &models.AuthPrincipal{
			ID: 42, Type: "parent", Status: "active", TokenVersion: 1, MobileVerified: true,
		}},
		fakePermissionLoader{},
	)
	if err != nil {
		t.Fatalf("failed to setup router: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req.Header.Set("Authorization", "Bearer valid-test-token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d; body: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	expectedBody := `{"principal_id":42,"principal_type":"parent","status":"success"}`
	if rec.Body.String() != expectedBody {
		t.Fatalf("expected Parent identity response %s, got %s", expectedBody, rec.Body.String())
	}
}

func TestSchoolStaffListingRouteEnforcesLiveUsersReadPermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "31"},
		PrincipalType: "staff",
		TokenVersion: 1,
	}}
	principal := &models.AuthPrincipal{ID: 31, Type: "staff", Status: "active", TokenVersion: 1, SchoolID: 8, Username: "school.admin"}
	staffHandler := handlers.NewStaffHandler(nil)

	deniedRouter, err := setupTestRouterWithHandlers(
		fakeDatabase{}, nil, validator,
		fakePrincipalLoader{principal: principal},
		fakePermissionLoader{permissions: []string{}},
		nil, nil, staffHandler,
	)
	if err != nil {
		t.Fatalf("setup denied staff router: %v", err)
	}
	deniedReq := httptest.NewRequest(http.MethodGet, "/school/staff", nil)
	deniedReq.Header.Set("Authorization", "Bearer valid-test-token")
	deniedRec := httptest.NewRecorder()
	deniedRouter.ServeHTTP(deniedRec, deniedReq)
	if deniedRec.Code != http.StatusForbidden {
		t.Fatalf("missing users.read permission: status=%d body=%s", deniedRec.Code, deniedRec.Body.String())
	}

	allowedRouter, err := setupTestRouterWithHandlers(
		fakeDatabase{}, nil, validator,
		fakePrincipalLoader{principal: principal},
		fakePermissionLoader{permissions: []string{"users.read"}},
		nil, nil, staffHandler,
	)
	if err != nil {
		t.Fatalf("setup allowed staff router: %v", err)
	}
	allowedReq := httptest.NewRequest(http.MethodGet, "/school/staff", nil)
	allowedReq.Header.Set("Authorization", "Bearer valid-test-token")
	allowedRec := httptest.NewRecorder()
	allowedRouter.ServeHTTP(allowedRec, allowedReq)
	if allowedRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("authorized request should reach handler (nil service), got status=%d body=%s", allowedRec.Code, allowedRec.Body.String())
	}

	for _, test := range []struct {
		name string
		permissions []string
		want int
	}{
		{name: "summary denied without users.read", permissions: []string{}, want: http.StatusForbidden},
		{name: "summary reaches handler with users.read", permissions: []string{"users.read"}, want: http.StatusServiceUnavailable},
	} {
		router, err := setupTestRouterWithHandlers(
			fakeDatabase{}, nil, validator,
			fakePrincipalLoader{principal: principal},
			fakePermissionLoader{permissions: test.permissions},
			nil, nil, staffHandler,
		)
		if err != nil {
			t.Fatalf("setup %s router: %v", test.name, err)
		}
		req := httptest.NewRequest(http.MethodGet, "/school/staff/summary", nil)
		req.Header.Set("Authorization", "Bearer valid-test-token")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != test.want {
			t.Fatalf("%s: status=%d want=%d body=%s", test.name, rec.Code, test.want, rec.Body.String())
		}
	}
}


func TestStaffUpdateAndEnableRoutesEnforceLiveUsersUpdatePermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "31"},
		PrincipalType: "staff",
		TokenVersion: 1,
	}}
	principal := &models.AuthPrincipal{ID: 31, Type: "staff", Status: "active", TokenVersion: 1, SchoolID: 8, Username: "school.admin"}
	staffHandler := handlers.NewStaffHandler(nil)

	for _, test := range []struct {
		method string
		path string
		body string
	}{
		{method: http.MethodPatch, path: "/school/staff/42", body: `{"username":"new.teacher"}`},
		{method: http.MethodPost, path: "/school/staff/42/enable", body: `{"temporary_password":"A-Strong-Temporary-Pass-123"}`},
	} {
		deniedRouter, err := setupTestRouterWithHandlers(
			fakeDatabase{}, nil, validator,
			fakePrincipalLoader{principal: principal},
			fakePermissionLoader{permissions: []string{}},
			nil, nil, staffHandler,
		)
		if err != nil {
			t.Fatalf("setup denied %s route: %v", test.method, err)
		}
		deniedReq := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
		deniedReq.Header.Set("Authorization", "Bearer valid-test-token")
		deniedReq.Header.Set("Content-Type", "application/json")
		deniedRec := httptest.NewRecorder()
		deniedRouter.ServeHTTP(deniedRec, deniedReq)
		if deniedRec.Code != http.StatusForbidden {
			t.Fatalf("%s %s without users.update: status=%d body=%s",
				test.method, test.path, deniedRec.Code, deniedRec.Body.String())
		}

		allowedRouter, err := setupTestRouterWithHandlers(
			fakeDatabase{}, nil, validator,
			fakePrincipalLoader{principal: principal},
			fakePermissionLoader{permissions: []string{"users.update"}},
			nil, nil, staffHandler,
		)
		if err != nil {
			t.Fatalf("setup allowed %s route: %v", test.method, err)
		}
		allowedReq := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
		allowedReq.Header.Set("Authorization", "Bearer valid-test-token")
		allowedReq.Header.Set("Content-Type", "application/json")
		allowedRec := httptest.NewRecorder()
		allowedRouter.ServeHTTP(allowedRec, allowedReq)
		if allowedRec.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s %s with users.update should reach unavailable handler, got status=%d body=%s",
				test.method, test.path, allowedRec.Code, allowedRec.Body.String())
		}
	}
}

func TestStaffPasswordResetRouteRequiresDedicatedLivePermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "31"},
		PrincipalType: "staff",
		TokenVersion: 1,
	}}
	principal := &models.AuthPrincipal{
		ID: 31, Type: "staff", Status: "active", TokenVersion: 1,
		SchoolID: 8, Username: "school.admin",
	}

	request := func(permissions []string) *httptest.ResponseRecorder {
		authHandler := handlers.NewAuthHandler(nil, nil, nil)
		router, err := setupTestRouterWithHandlers(
			fakeDatabase{}, authHandler, validator,
			fakePrincipalLoader{principal: principal},
			fakePermissionLoader{permissions: permissions},
			nil, nil,
		)
		if err != nil {
			t.Fatalf("setup password-reset router: %v", err)
		}
		req := httptest.NewRequest(
			http.MethodPost,
			"/school/staff/42/password/reset",
			strings.NewReader(`{"new_password":"A-Strong-Temporary-Pass-123"}`),
		)
		req.Header.Set("Authorization", "Bearer valid-test-token")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	if denied := request(nil); denied.Code != http.StatusForbidden {
		t.Fatalf("password reset without permission: status=%d body=%s; want 403",
			denied.Code, denied.Body.String())
	}
	if wrongPermission := request([]string{"users.update"}); wrongPermission.Code != http.StatusForbidden {
		t.Fatalf("password reset with users.update only: status=%d body=%s; want 403",
			wrongPermission.Code, wrongPermission.Body.String())
	}
	if allowed := request([]string{"users.password_reset"}); allowed.Code != http.StatusServiceUnavailable {
		t.Fatalf("password reset with dedicated permission should reach unavailable handler: status=%d body=%s; want 503",
			allowed.Code, allowed.Body.String())
	}
}

func TestRoleAdministrationRoutesEnforceLivePermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name        string
		method      string
		path        string
		principalType string
		permissions []string
	}{
		{name: "platform audit history", method: http.MethodGet, path: "/platform/audit-events", principalType: "platform_admin", permissions: []string{"platform.audit.read"}},
		{name: "platform delegation grant", method: http.MethodPost, path: "/platform/schools/8/permission-delegations", principalType: "platform_admin", permissions: []string{"platform.permissions.delegate"}},
		{name: "platform delegation revoke", method: http.MethodPost, path: "/platform/permission-delegations/6/revoke", principalType: "platform_admin", permissions: []string{"platform.permissions.delegate"}},
		{name: "school role list", method: http.MethodGet, path: "/school/roles", principalType: "staff", permissions: []string{"roles.read"}},
		{name: "custom role create", method: http.MethodPost, path: "/school/roles", principalType: "staff", permissions: []string{"roles.create_custom"}},
		{name: "permission catalogue", method: http.MethodGet, path: "/school/permissions", principalType: "staff", permissions: []string{"permissions.read"}},
		{name: "school delegation list", method: http.MethodGet, path: "/school/permission-delegations", principalType: "staff", permissions: []string{"permissions.assign"}},
		{name: "custom role permission grant", method: http.MethodPost, path: "/school/roles/14/permissions", principalType: "staff", permissions: []string{"permissions.assign", "roles.update_custom"}},
		{name: "custom role permission revoke", method: http.MethodDelete, path: "/school/roles/14/permissions/students.read_basic", principalType: "staff", permissions: []string{"permissions.assign", "roles.update_custom"}},
		{name: "staff override list", method: http.MethodGet, path: "/school/staff/42/permission-overrides", principalType: "staff", permissions: []string{"permissions.override"}},
		{name: "staff override set", method: http.MethodPost, path: "/school/staff/42/permission-overrides", principalType: "staff", permissions: []string{"permissions.override"}},
		{name: "staff override delete", method: http.MethodDelete, path: "/school/staff/42/permission-overrides/homework.create", principalType: "staff", permissions: []string{"permissions.override"}},
		{name: "staff role assignment list", method: http.MethodGet, path: "/school/staff/42/roles", principalType: "staff", permissions: []string{"roles.read"}},
		{name: "staff role assignment grant", method: http.MethodPost, path: "/school/staff/42/roles/14", principalType: "staff", permissions: []string{"roles.assign"}},
		{name: "staff role assignment revoke", method: http.MethodDelete, path: "/school/staff/42/roles/14", principalType: "staff", permissions: []string{"roles.assign"}},
	}

	buildRouter := func(principalType string, permissions []string) *gin.Engine {
		principal := &models.AuthPrincipal{
			ID: 31, Type: principalType, Status: "active", TokenVersion: 1,
			SchoolID: 8, Username: "school.admin",
		}
		if principalType == "platform_admin" {
			principal.ID = 32
			principal.SchoolID = 0
			principal.Username = ""
		}
		validator := fakeTokenValidator{claims: &services.TokenClaims{
			RegisteredClaims: jwt.RegisteredClaims{Subject: strconv.FormatInt(principal.ID, 10)},
			PrincipalType: principalType,
			TokenVersion: 1,
			SessionID: "00000000-0000-4000-8000-000000000031",
		}}
		router, err := setupTestRouterWithHandlers(
			fakeDatabase{}, nil, validator,
			fakePrincipalLoader{principal: principal},
			fakePermissionLoader{permissions: permissions},
			nil, handlers.NewRoleHandler(nil), handlers.NewPlatformAuditHandler(nil), fakeAdminSessionActivityTracker{adminPrincipalID: 32, familyID: "00000000-0000-4000-8000-000000000031"},
		)
		if err != nil {
			t.Fatalf("setup %s router: %v", principalType, err)
		}
		return router
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := func(permissions []string) *httptest.ResponseRecorder {
				req := httptest.NewRequest(test.method, test.path, nil)
				req.Header.Set("Authorization", "Bearer valid-test-token")
				rec := httptest.NewRecorder()
				buildRouter(test.principalType, permissions).ServeHTTP(rec, req)
				return rec
			}

			denied := request(nil)
			if denied.Code != http.StatusForbidden {
				t.Fatalf("without required permissions: status=%d body=%s; want 403",
					denied.Code, denied.Body.String())
			}

			// Every permission in a multi-permission route is independently
			// required. Exercise each missing-permission case rather than
			// checking only the first permission in the slice.
			for missingIndex := range test.permissions {
				partialPermissions := make([]string, 0, len(test.permissions)-1)
				partialPermissions = append(partialPermissions, test.permissions[:missingIndex]...)
				partialPermissions = append(partialPermissions, test.permissions[missingIndex+1:]...)
				partial := request(partialPermissions)
				if partial.Code != http.StatusForbidden {
					t.Fatalf("without required permission %q (remaining %v): status=%d body=%s; want 403",
						test.permissions[missingIndex], partialPermissions, partial.Code, partial.Body.String())
				}
			}

			allowed := request(test.permissions)
			if allowed.Code != http.StatusServiceUnavailable {
				t.Fatalf("with all required permissions request should pass route authorization and reach nil handler service: status=%d body=%s; want 503",
					allowed.Code, allowed.Body.String())
			}
		})
	}
}



func TestAcademicRoutesEnforceResourcePermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "31"},
		PrincipalType: "staff",
		TokenVersion: 1,
	}}
	principal := &models.AuthPrincipal{ID: 31, Type: "staff", Status: "active", TokenVersion: 1, SchoolID: 8, Username: "school.admin"}
	handler := handlers.NewAcademicHandler(nil)
	tests := []struct {
		method string
		path string
		permission string
		body string
	}{
		{http.MethodGet, "/school/academic-years", "academic_years.read", ""},
		{http.MethodPost, "/school/academic-years", "academic_years.manage", `{"name":"2026-27","starts_on":"2026-04-01","ends_on":"2027-03-31","status":"active","is_current":true}`},
		{http.MethodGet, "/school/classes", "classes.read", ""},
		{http.MethodPost, "/school/classes", "classes.manage", `{"name":"LKG","display_order":1}`},
		{http.MethodGet, "/school/sections", "classes.read", ""},
		{http.MethodPost, "/school/sections", "classes.manage", `{"academic_year_id":1,"class_id":1,"name":"A"}`},
		{http.MethodGet, "/school/subjects", "subjects.read", ""},
		{http.MethodPost, "/school/subjects", "subjects.manage", `{"name":"Mathematics","subject_code":"MATH"}`},
		{http.MethodGet, "/school/teacher-assignments", "teacher_assignments.read", ""},
		{http.MethodPost, "/school/teacher-assignments", "teacher_assignments.manage", `{"academic_year_id":1,"section_id":1,"subject_id":1,"teacher_principal_id":1}`},
		{http.MethodDelete, "/school/teacher-assignments/1", "teacher_assignments.manage", ""},
		{http.MethodGet, "/school/class-incharge-assignments", "class_incharge_assignments.read", ""},
		{http.MethodPost, "/school/class-incharge-assignments", "class_incharge_assignments.manage", `{"academic_year_id":1,"section_id":1,"teacher_principal_id":1,"effective_from":"2028-04-01"}`},
		{http.MethodDelete, "/school/class-incharge-assignments/1", "class_incharge_assignments.manage", ""},
		{http.MethodGet, "/school/enrollments", "students.read_basic", ""},
		{http.MethodGet, "/school/enrollment-directory", "students.read_basic", ""},
		{http.MethodPost, "/school/enrollments", "students.create", `{"student_id":1,"academic_year_id":1,"section_id":1,"enrolled_at":"2028-04-01"}`},
		{http.MethodGet, "/school/students/1/enrollments", "students.read_basic", ""},
		{http.MethodPost, "/school/enrollments/1/promote", "students.update", `{"academic_year_id":2,"section_id":2,"enrolled_at":"2029-04-01"}`},
		{http.MethodPatch, "/school/academic-years/1", "academic_years.manage", ""},
		{http.MethodPatch, "/school/classes/1", "classes.manage", ""},
		{http.MethodPatch, "/school/sections/1", "classes.manage", ""},
		{http.MethodPatch, "/school/subjects/1", "subjects.manage", ""},
		{http.MethodGet, "/school/students", "students.read_sensitive", ""},
		{http.MethodPost, "/school/students", "students.create", `{"admission_number":"ADM-1","full_name":"Test Student"}`},
		{http.MethodGet, "/school/students/1", "students.read_sensitive", ""},
		{http.MethodPatch, "/school/students/1", "students.update", `{"full_name":"Updated Student"}`},
		{http.MethodPost, "/school/students/1/archive", "students.archive", `{"reason":"left school"}`},
	}
	for _, test := range tests {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			deniedRouter, err := setupTestRouterWithHandlers(
				fakeDatabase{}, nil, validator, fakePrincipalLoader{principal: principal},
				fakePermissionLoader{}, nil, nil, nil, handler,
			)
			if err != nil { t.Fatalf("setup denied router: %v", err) }
			req := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			req.Header.Set("Authorization", "Bearer valid-test-token")
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			deniedRouter.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden { t.Fatalf("missing %s: status=%d body=%s", test.permission, rec.Code, rec.Body.String()) }

			allowedRouter, err := setupTestRouterWithHandlers(
				fakeDatabase{}, nil, validator, fakePrincipalLoader{principal: principal},
				fakePermissionLoader{permissions: []string{test.permission}}, nil, nil, nil, handler,
			)
			if err != nil { t.Fatalf("setup allowed router: %v", err) }
			req = httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			req.Header.Set("Authorization", "Bearer valid-test-token")
			req.Header.Set("Content-Type", "application/json")
			rec = httptest.NewRecorder()
			allowedRouter.ServeHTTP(rec, req)
			if rec.Code != http.StatusServiceUnavailable { t.Fatalf("authorized request should reach handler, got status=%d body=%s", rec.Code, rec.Body.String()) }
		})
	}
}


func TestGuardianRoutesEnforceDedicatedLivePermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "31"},
		PrincipalType: "staff",
		TokenVersion: 1,
	}}
	principal := &models.AuthPrincipal{
		ID: 31, Type: "staff", Status: "active", TokenVersion: 1,
		SchoolID: 8, Username: "school.staff",
	}
	tests := []struct {
		method, path, permission, body string
	}{
		{http.MethodGet, "/school/guardians", "guardians.read", ""},
		{http.MethodPost, "/school/guardians", "guardians.manage", `{"full_name":"Guardian"}`},
		{http.MethodGet, "/school/guardians/9", "guardians.read", ""},
		{http.MethodPatch, "/school/guardians/9", "guardians.manage", `{"full_name":"Guardian","status":"active"}`},
		{http.MethodGet, "/school/students/12/guardians", "guardians.read", ""},
		{http.MethodPost, "/school/students/12/guardians", "guardians.manage", `{"guardian_id":9,"relationship_type":"mother"}`},
		{http.MethodPost, "/school/student-guardian-links/14/revoke", "guardians.manage", `{"reason":"relationship ended"}`},
	}
	for _, test := range tests {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			buildRouter := func(permissions []string) *gin.Engine {
				router, err := setupTestRouterWithHandlers(
					fakeDatabase{}, nil, validator,
					fakePrincipalLoader{principal: principal},
					fakePermissionLoader{permissions: permissions},
					nil, nil, nil, nil, handlers.NewGuardianHandler(nil),
				)
				if err != nil {
					t.Fatalf("setup guardian router: %v", err)
				}
				return router
			}
			request := func(permissions []string) *httptest.ResponseRecorder {
				req := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
				req.Header.Set("Authorization", "Bearer valid-test-token")
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				buildRouter(permissions).ServeHTTP(rec, req)
				return rec
			}
			denied := request(nil)
			if denied.Code != http.StatusForbidden {
				t.Fatalf("without %s: status=%d body=%s", test.permission, denied.Code, denied.Body.String())
			}
			allowed := request([]string{test.permission})
			if allowed.Code != http.StatusServiceUnavailable {
				t.Fatalf("with %s request should reach unavailable handler: status=%d body=%s",
					test.permission, allowed.Code, allowed.Body.String())
			}
		})
	}
}


func TestAttendanceRoutesEnforceReadAndMarkPermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "31"},
		PrincipalType: "staff", TokenVersion: 1,
	}}
	principal := &models.AuthPrincipal{ID:31,Type:"staff",Status:"active",TokenVersion:1,SchoolID:8,Username:"school.staff"}
	tests := []struct{method,path,permission,body string}{
		{http.MethodGet,"/school/attendance","attendance.read",""},
		{http.MethodPost,"/school/attendance","attendance.mark",`{"enrollment_id":2,"attendance_date":"2026-11-04","status":"present"}`},
	}
	for _,test:=range tests {
		t.Run(test.method+" "+test.path,func(t *testing.T){
			request:=func(perms []string)*httptest.ResponseRecorder{
				router,err:=setupTestRouterWithHandlers(fakeDatabase{},nil,validator,
					fakePrincipalLoader{principal:principal},fakePermissionLoader{permissions:perms},
					nil,nil,nil,nil,nil,handlers.NewAttendanceHandler(nil))
				if err!=nil{t.Fatalf("setup router: %v",err)}
				req:=httptest.NewRequest(test.method,test.path,strings.NewReader(test.body))
				req.Header.Set("Authorization","Bearer valid-test-token")
				req.Header.Set("Content-Type","application/json")
				rec:=httptest.NewRecorder();router.ServeHTTP(rec,req);return rec
			}
			if got:=request(nil);got.Code!=http.StatusForbidden{t.Fatalf("without %s: status=%d body=%s",test.permission,got.Code,got.Body.String())}
			if got:=request([]string{test.permission});got.Code!=http.StatusServiceUnavailable{t.Fatalf("with %s should reach handler: status=%d body=%s",test.permission,got.Code,got.Body.String())}
		})
	}
}


func TestAttendanceCorrectionRouteEnforcesDedicatedPermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator:=fakeTokenValidator{claims:&services.TokenClaims{RegisteredClaims:jwt.RegisteredClaims{Subject:"31"},PrincipalType:"staff",TokenVersion:1}}
	principal:=&models.AuthPrincipal{ID:31,Type:"staff",Status:"active",TokenVersion:1,SchoolID:8,Username:"school.staff"}
	routerFor:=func(perms []string)*gin.Engine{
		router,err:=setupTestRouterWithHandlers(fakeDatabase{},nil,validator,fakePrincipalLoader{principal:principal},
			fakePermissionLoader{permissions:perms},nil,nil,nil,nil,nil,handlers.NewAttendanceHandler(nil))
		if err!=nil{t.Fatalf("setup router: %v",err)}
		return router
	}
	request:=func(perms []string)*httptest.ResponseRecorder{
		req:=httptest.NewRequest(http.MethodPatch,"/school/attendance/7/correct",strings.NewReader(`{"status":"absent"}`))
		req.Header.Set("Authorization","Bearer valid-test-token");req.Header.Set("Content-Type","application/json")
		rec:=httptest.NewRecorder();routerFor(perms).ServeHTTP(rec,req);return rec
	}
	if got:=request(nil);got.Code!=http.StatusForbidden{t.Fatalf("without attendance.correct_past: %d %s",got.Code,got.Body.String())}
	if got:=request([]string{"attendance.correct_past"});got.Code!=http.StatusServiceUnavailable{t.Fatalf("with attendance.correct_past should reach handler: %d %s",got.Code,got.Body.String())}
}


func TestAttendanceSameDayUpdateRouteRequiresDedicatedPermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "31"},
		PrincipalType: "staff",
		TokenVersion: 1,
	}}
	principal := &models.AuthPrincipal{
		ID: 31, Type: "staff", Status: "active", TokenVersion: 1,
		SchoolID: 8, Username: "school.staff",
	}
	request := func(permissions []string) *httptest.ResponseRecorder {
		router, err := setupTestRouterWithHandlers(
			fakeDatabase{}, nil, validator,
			fakePrincipalLoader{principal: principal},
			fakePermissionLoader{permissions: permissions},
			nil, nil, nil, nil, nil, handlers.NewAttendanceHandler(nil),
		)
		if err != nil {
			t.Fatalf("setup attendance router: %v", err)
		}
		req := httptest.NewRequest(
			http.MethodPatch,
			"/school/attendance/7",
			strings.NewReader(`{"status":"absent"}`),
		)
		req.Header.Set("Authorization", "Bearer valid-test-token")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	if denied := request(nil); denied.Code != http.StatusForbidden {
		t.Fatalf("same-day update without attendance.update_same_day: status=%d body=%s; want 403",
			denied.Code, denied.Body.String())
	}
	if wrongPermission := request([]string{"attendance.mark"}); wrongPermission.Code != http.StatusForbidden {
		t.Fatalf("same-day update with attendance.mark only: status=%d body=%s; want 403",
			wrongPermission.Code, wrongPermission.Body.String())
	}
	if allowed := request([]string{"attendance.update_same_day"}); allowed.Code != http.StatusServiceUnavailable {
		t.Fatalf("same-day update with dedicated permission should reach unavailable handler: status=%d body=%s; want 503",
			allowed.Code, allowed.Body.String())
	}
}

func TestMFARecoveryCodeRegenerationRequiresAuthenticatedSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authHandler := handlers.NewAuthHandler(nil, nil, nil)
	router, err := setupTestRouter(
		fakeDatabase{},
		authHandler,
		fakeTokenValidator{},
		fakePrincipalLoader{},
		fakePermissionLoader{},
	)
	if err != nil {
		t.Fatalf("setup router: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/auth/mfa/recovery-codes/regenerate",
		strings.NewReader(`{"challenge_token":"opaque-challenge","code":"123456"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("recovery-code regeneration without access token must be rejected, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestPlatformSchoolCreationRouteRequiresBothDedicatedPermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const (
		principalID = int64(32)
		sessionID = "00000000-0000-4000-8000-000000000031"
	)
	principal := &models.AuthPrincipal{
		ID: principalID, Type: "platform_admin", Status: "active", TokenVersion: 1,
	}
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: strconv.FormatInt(principalID, 10)},
		PrincipalType: "platform_admin",
		TokenVersion: 1,
		SessionID: sessionID,
	}}
	request := func(permissions []string) *httptest.ResponseRecorder {
		router, err := setupTestRouterWithHandlers(
			fakeDatabase{}, nil, validator,
			fakePrincipalLoader{principal: principal},
			fakePermissionLoader{permissions: permissions},
			handlers.NewSchoolOnboardingHandler(nil), nil,
			fakeAdminSessionActivityTracker{adminPrincipalID: principalID, familyID: sessionID},
		)
		if err != nil {
			t.Fatalf("setup platform school onboarding router: %v", err)
		}
		req := httptest.NewRequest(
			http.MethodPost,
			"/platform/schools",
			strings.NewReader(`{"name":"Test School","code":"TEST","school_admin_username":"test.admin","school_admin_initial_password":"A-Strong-Temporary-Pass-123"}`),
		)
		req.Header.Set("Authorization", "Bearer valid-test-token")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	if denied := request(nil); denied.Code != http.StatusForbidden {
		t.Fatalf("without platform school permissions: status=%d body=%s; want 403",
			denied.Code, denied.Body.String())
	}
	if partial := request([]string{"platform.schools.create"}); partial.Code != http.StatusForbidden {
		t.Fatalf("with platform.schools.create only: status=%d body=%s; want 403",
			partial.Code, partial.Body.String())
	}
	if partial := request([]string{"platform.school_admins.create"}); partial.Code != http.StatusForbidden {
		t.Fatalf("with platform.school_admins.create only: status=%d body=%s; want 403",
			partial.Code, partial.Body.String())
	}
	if allowed := request([]string{"platform.schools.create", "platform.school_admins.create"}); allowed.Code != http.StatusServiceUnavailable {
		t.Fatalf("with both dedicated permissions request should reach unavailable onboarding handler: status=%d body=%s; want 503",
			allowed.Code, allowed.Body.String())
	}
}

func TestPlatformAdminLifecycleRoutesRequireDedicatedPermission(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const (
		principalID = int64(44)
		sessionID = "00000000-0000-4000-8000-000000000044"
	)
	principal := &models.AuthPrincipal{
		ID: principalID, Type: "platform_admin", Status: "active", TokenVersion: 1,
	}
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: strconv.FormatInt(principalID, 10)},
		PrincipalType: "platform_admin", TokenVersion: 1, SessionID: sessionID,
	}}

	routes := []struct {
		name, method, path, body string
		wantStatus int
	}{
		{name: "list", method: http.MethodGet, path: "/platform/admins", wantStatus: http.StatusOK},
		{name: "create", method: http.MethodPost, path: "/platform/admins", body: `{"email":"new.admin@example.test","password":"Strong-Temporary-Password-123"}`, wantStatus: http.StatusCreated},
		{name: "deactivate", method: http.MethodPost, path: "/platform/admins/55/deactivate", wantStatus: http.StatusOK},
	}

	for _, route := range routes {
		t.Run(route.name, func(t *testing.T) {
			request := func(permissions []string) *httptest.ResponseRecorder {
				router, err := setupTestRouterWithHandlers(
					fakeDatabase{}, nil, validator,
					fakePrincipalLoader{principal: principal},
					fakePermissionLoader{permissions: permissions},
					nil, nil,
					handlers.NewPlatformAdminLifecycleHandler(fakePlatformAdminLifecycleService{}),
					fakeAdminSessionActivityTracker{adminPrincipalID: principalID, familyID: sessionID},
				)
				if err != nil {
					t.Fatalf("setup Platform Admin lifecycle router: %v", err)
				}
				req := httptest.NewRequest(route.method, route.path, strings.NewReader(route.body))
				req.Header.Set("Authorization", "Bearer valid-test-token")
				if route.body != "" {
					req.Header.Set("Content-Type", "application/json")
				}
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				return rec
			}

			if denied := request(nil); denied.Code != http.StatusForbidden {
				t.Fatalf("without platform.admins.manage: status=%d body=%s; want 403",
					denied.Code, denied.Body.String())
			}
			if allowed := request([]string{"platform.admins.manage"}); allowed.Code != route.wantStatus {
				t.Fatalf("with platform.admins.manage: status=%d body=%s; want %d",
					allowed.Code, allowed.Body.String(), route.wantStatus)
			}
		})
	}
}

func TestStaffCreateAndDisableRoutesEnforceDedicatedLivePermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "31"},
		PrincipalType: "staff",
		TokenVersion: 1,
	}}
	principal := &models.AuthPrincipal{
		ID: 31, Type: "staff", Status: "active", TokenVersion: 1,
		SchoolID: 8, Username: "school.admin",
	}
	staffHandler := handlers.NewStaffHandler(nil)

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		permission string
	}{
		{
			name: "staff creation",
			method: http.MethodPost,
			path: "/school/staff",
			body: `{"username":"new.teacher","initial_password":"A-Strong-Initial-Pass-123"}`,
			permission: "users.create",
		},
		{
			name: "staff disable",
			method: http.MethodDelete,
			path: "/school/staff/42",
			permission: "users.disable",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := func(permissions []string) *httptest.ResponseRecorder {
				router, err := setupTestRouterWithHandlers(
					fakeDatabase{}, nil, validator,
					fakePrincipalLoader{principal: principal},
					fakePermissionLoader{permissions: permissions},
					nil, nil, staffHandler,
				)
				if err != nil {
					t.Fatalf("setup %s router: %v", test.name, err)
				}
				req := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
				req.Header.Set("Authorization", "Bearer valid-test-token")
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				return rec
			}

			if denied := request(nil); denied.Code != http.StatusForbidden {
				t.Fatalf("%s without %s: status=%d body=%s; want 403",
					test.name, test.permission, denied.Code, denied.Body.String())
			}
			if wrong := request([]string{"users.update"}); wrong.Code != http.StatusForbidden {
				t.Fatalf("%s with users.update only: status=%d body=%s; want 403",
					test.name, wrong.Code, wrong.Body.String())
			}
			if allowed := request([]string{test.permission}); allowed.Code != http.StatusServiceUnavailable {
				t.Fatalf("%s with %s should reach the handler: status=%d body=%s; want 503",
					test.name, test.permission, allowed.Code, allowed.Body.String())
			}
		})
	}
}


func TestEligibleTeacherRouteAcceptsEitherAssignmentReadPermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "31"},
		PrincipalType: "staff",
		TokenVersion: 1,
	}}
	principal := &models.AuthPrincipal{
		ID: 31, Type: "staff", Status: "active", TokenVersion: 1,
		SchoolID: 8, Username: "school.admin",
	}

	request := func(permissions []string) *httptest.ResponseRecorder {
		router, err := setupTestRouterWithHandlers(
			fakeDatabase{}, nil, validator,
			fakePrincipalLoader{principal: principal},
			fakePermissionLoader{permissions: permissions},
			nil, nil, nil, handlers.NewAcademicHandler(nil),
		)
		if err != nil {
			t.Fatalf("setup eligible-teacher router: %v", err)
		}
		req := httptest.NewRequest(http.MethodGet, "/school/eligible-teachers", nil)
		req.Header.Set("Authorization", "Bearer valid-test-token")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	if denied := request(nil); denied.Code != http.StatusForbidden {
		t.Fatalf("without either assignment read permission: status=%d body=%s; want 403",
			denied.Code, denied.Body.String())
	}

	for _, permission := range []string{
		"teacher_assignments.read",
		"class_incharge_assignments.read",
	} {
		t.Run(permission, func(t *testing.T) {
			allowed := request([]string{permission})
			if allowed.Code != http.StatusServiceUnavailable {
				t.Fatalf("with %s request should pass route authorization and reach unavailable handler: status=%d body=%s; want 503",
					permission, allowed.Code, allowed.Body.String())
			}
		})
	}
}

func TestStaffAttendanceRoutesEnforceDedicatedPermissions(t *testing.T) {
    gin.SetMode(gin.TestMode)
    validator := fakeTokenValidator{claims: &services.TokenClaims{
        RegisteredClaims: jwt.RegisteredClaims{Subject: "31"},
        PrincipalType: "staff",
        TokenVersion: 1,
    }}
    principal := &models.AuthPrincipal{ID:31, Type:"staff", Status:"active", TokenVersion:1, SchoolID:8, Username:"school.admin"}
    handler := handlers.NewStaffAttendanceHandler(nil)

    cases := []struct {
        name string
        method string
        path string
        body string
        permissions []string
        alternatePermissions []string
        want int
    }{
        {name:"daily read",method:http.MethodGet,path:"/school/staff-attendance",permissions:[]string{"staff.attendance.read"},want:http.StatusServiceUnavailable},
        {name:"monthly read",method:http.MethodGet,path:"/school/staff-attendance/month",permissions:[]string{"staff.attendance.read"},want:http.StatusServiceUnavailable},
        {name:"mark",method:http.MethodPost,path:"/school/staff-attendance",body:`{"staff_principal_id":52,"attendance_date":"2026-11-22","status":"present"}`,permissions:[]string{"staff.attendance.mark"},alternatePermissions:[]string{"staff.attendance.correct_past"},want:http.StatusServiceUnavailable},
        {name:"same-day update",method:http.MethodPatch,path:"/school/staff-attendance/7",body:`{"status":"late"}`,permissions:[]string{"staff.attendance.update_same_day"},alternatePermissions:[]string{"staff.attendance.correct_past"},want:http.StatusServiceUnavailable},
        {name:"bulk mark",method:http.MethodPost,path:"/school/staff-attendance/bulk",body:`{"staff_principal_ids":[52,53],"attendance_date":"2026-11-22","status":"present"}`,permissions:[]string{"staff.attendance.mark"},alternatePermissions:[]string{"staff.attendance.correct_past"},want:http.StatusServiceUnavailable},
        {name:"historical mark",method:http.MethodPost,path:"/school/staff-attendance",body:`{"staff_principal_id":52,"attendance_date":"2026-11-20","status":"absent"}`,permissions:[]string{"staff.attendance.correct_past"},want:http.StatusServiceUnavailable},
        {name:"historical update",method:http.MethodPatch,path:"/school/staff-attendance/7",body:`{"status":"absent"}`,permissions:[]string{"staff.attendance.correct_past"},want:http.StatusServiceUnavailable},
    }
    for _, tc := range cases {
        t.Run(tc.name,func(t *testing.T){
            request:=func(permissions []string)*httptest.ResponseRecorder{
                router,err:=setupTestRouterWithHandlers(fakeDatabase{},nil,validator,
                    fakePrincipalLoader{principal:principal},fakePermissionLoader{permissions:permissions},
                    nil,nil,nil,handler)
                if err!=nil{t.Fatalf("setup router: %v",err)}
                req:=httptest.NewRequest(tc.method,tc.path,strings.NewReader(tc.body))
                req.Header.Set("Authorization","Bearer valid-test-token")
                req.Header.Set("Content-Type","application/json")
                rec:=httptest.NewRecorder();router.ServeHTTP(rec,req);return rec
            }
            if denied:=request(nil);denied.Code!=http.StatusForbidden{t.Fatalf("without permission status=%d body=%s want=403",denied.Code,denied.Body.String())}
            if allowed:=request(tc.permissions);allowed.Code!=tc.want{t.Fatalf("with permission status=%d body=%s want=%d",allowed.Code,allowed.Body.String(),tc.want)}
            if len(tc.alternatePermissions)>0 {
                if allowed:=request(tc.alternatePermissions);allowed.Code!=tc.want{t.Fatalf("with alternate permission status=%d body=%s want=%d",allowed.Code,allowed.Body.String(),tc.want)}
            }
        })
    }
}


func TestStaffQualificationsReportRouteEnforcesLiveUsersReadPermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject:"31"},
		PrincipalType:"staff",
		TokenVersion:1,
	}}
	principal := &models.AuthPrincipal{ID:31,Type:"staff",Status:"active",TokenVersion:1,SchoolID:8,Username:"school.admin"}
	reportHandler := handlers.NewStaffRecordsHandler(nil)

	request := func(permissions []string) *httptest.ResponseRecorder {
		router, err := setupTestRouterWithHandlers(
			fakeDatabase{}, nil, validator,
			fakePrincipalLoader{principal:principal},
			fakePermissionLoader{permissions:permissions},
			nil, nil, reportHandler,
		)
		if err != nil { t.Fatalf("setup qualifications report router: %v",err) }
		req := httptest.NewRequest(http.MethodGet,"/school/staff/qualifications-report",nil)
		req.Header.Set("Authorization","Bearer valid-test-token")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec,req)
		return rec
	}
	denied := request([]string{})
	if denied.Code != http.StatusForbidden {
		t.Fatalf("report without users.read: status=%d body=%s",denied.Code,denied.Body.String())
	}
	allowed := request([]string{"users.read"})
	if allowed.Code != http.StatusServiceUnavailable {
		t.Fatalf("report with users.read should reach unavailable handler, status=%d body=%s",allowed.Code,allowed.Body.String())
	}
    experienceReq:=httptest.NewRequest(http.MethodGet,"/school/staff/experience-report",nil)
    experienceReq.Header.Set("Authorization","Bearer valid-test-token")
    experienceRec:=httptest.NewRecorder()
    router,err:=setupTestRouterWithHandlers(fakeDatabase{},nil,validator,fakePrincipalLoader{principal:principal},fakePermissionLoader{permissions:[]string{"users.read"}},nil,nil,reportHandler)
    if err!=nil {t.Fatalf("setup experience report router: %v",err)}
    router.ServeHTTP(experienceRec,experienceReq)
    if experienceRec.Code!=http.StatusServiceUnavailable {t.Fatalf("experience report with users.read should reach unavailable handler, status=%d body=%s",experienceRec.Code,experienceRec.Body.String())}
    deniedRouter,err:=setupTestRouterWithHandlers(fakeDatabase{},nil,validator,fakePrincipalLoader{principal:principal},fakePermissionLoader{permissions:[]string{}},nil,nil,reportHandler)
    if err!=nil {t.Fatalf("setup denied experience report router: %v",err)}
    deniedRec:=httptest.NewRecorder();deniedRouter.ServeHTTP(deniedRec,experienceReq)
    if deniedRec.Code!=http.StatusForbidden {t.Fatalf("experience report without users.read status=%d body=%s want=403",deniedRec.Code,deniedRec.Body.String())}

}


func TestStaffLeaveAndSubstitutionRoutesEnforceDedicatedLivePermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "31"},
		PrincipalType: "staff",
		TokenVersion: 1,
	}}
	principal := &models.AuthPrincipal{
		ID: 31, Type: "staff", Status: "active", TokenVersion: 1,
		SchoolID: 8, Username: "school.admin",
	}
	leaveHandler := handlers.NewStaffLeaveHandler(nil)
	substitutionHandler := handlers.NewStaffSubstitutionHandler(nil)

	cases := []struct {
		name        string
		method      string
		path        string
		body        string
		permission  string
		otherPermission string
	}{
		{"leave types read", http.MethodGet, "/school/staff-leave/types", "", "staff.leave.read", ""},
		{"leave types read from attendance", http.MethodGet, "/school/staff-leave/types", "", "staff.attendance.read", ""},
		{"leave type create", http.MethodPost, "/school/staff-leave/types", `{"name":"Annual"}`, "staff.leave.manage_types", ""},
		{"leave type update", http.MethodPatch, "/school/staff-leave/types/1", `{"name":"Annual"}`, "staff.leave.manage_types", ""},
		{"leave requests read", http.MethodGet, "/school/staff-leave/requests", "", "staff.leave.read", ""},
		{"leave request create", http.MethodPost, "/school/staff-leave/requests", `{"leave_type_id":1}`, "staff.leave.manage_requests", ""},
		{"leave approve", http.MethodPost, "/school/staff-leave/requests/1/approve", `{}`, "staff.leave.decide", ""},
		{"leave reject", http.MethodPost, "/school/staff-leave/requests/1/reject", `{"comment":"Not approved"}`, "staff.leave.decide", ""},
		{"leave cancel", http.MethodPost, "/school/staff-leave/requests/1/cancel", "", "staff.leave.manage_requests", ""},
		{"holidays read", http.MethodGet, "/school/holidays", "", "staff.holidays.read", ""},
		{"holiday create", http.MethodPost, "/school/holidays", `{"name":"Holiday"}`, "staff.holidays.manage", ""},
		{"holiday update", http.MethodPatch, "/school/holidays/1", `{"name":"Holiday"}`, "staff.holidays.manage", ""},
		{"substitutions read", http.MethodGet, "/school/staff-substitutions", "", "staff.substitutions.read", "staff.substitutions.manage"},
		{"uncovered periods read", http.MethodGet, "/school/staff-substitutions/uncovered", "", "staff.substitutions.read", "staff.substitutions.manage"},
		{"uncovered period mark", http.MethodPost, "/school/staff-substitutions/uncovered", `{"timetable_entry_id":1,"cover_date":"2026-12-11","reason":"No cover"}`, "staff.substitutions.manage", "staff.substitutions.read"},
		{"eligible candidates", http.MethodGet, "/school/staff-substitutions/eligible-candidates?timetable_entry_id=1&cover_date=2026-12-11", "", "staff.substitutions.manage", "staff.substitutions.read"},
		{"substitution create", http.MethodPost, "/school/staff-substitutions", `{"timetable_entry_id":1,"original_teacher_principal_id":41,"substitute_teacher_principal_id":42,"cover_date":"2026-12-11","reason":"Cover"}`, "staff.substitutions.manage", "staff.substitutions.read"},
		{"substitution cancel", http.MethodPost, "/school/staff-substitutions/1/cancel", "", "staff.substitutions.manage", "staff.substitutions.read"},
		{"substitution replace", http.MethodPost, "/school/staff-substitutions/1/replace", `{"substitute_teacher_principal_id":42,"reason":"Replacement"}`, "staff.substitutions.manage", "staff.substitutions.read"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := func(permissions []string) *httptest.ResponseRecorder {
				router, err := setupTestRouterWithHandlers(
					fakeDatabase{}, nil, validator,
					fakePrincipalLoader{principal: principal},
					fakePermissionLoader{permissions: permissions},
					nil, nil, leaveHandler, substitutionHandler,
				)
				if err != nil {
					t.Fatalf("setup router: %v", err)
				}
				req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
				req.Header.Set("Authorization", "Bearer valid-test-token")
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				return rec
			}

			if denied := request(nil); denied.Code != http.StatusForbidden {
				t.Fatalf("without %s status=%d body=%s want=403", tc.permission, denied.Code, denied.Body.String())
			}
			if tc.otherPermission != "" {
				if denied := request([]string{tc.otherPermission}); denied.Code != http.StatusForbidden {
					t.Fatalf("with only opposite permission %s status=%d body=%s want=403", tc.otherPermission, denied.Code, denied.Body.String())
				}
			}
			if allowed := request([]string{tc.permission}); allowed.Code != http.StatusServiceUnavailable {
				t.Fatalf("with %s route should reach unavailable handler, status=%d body=%s want=503", tc.permission, allowed.Code, allowed.Body.String())
			}
		})
	}
}


func TestStaffSubstitutionRoutesRejectMissingAndInvalidAuthentication(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"substitutions read", http.MethodGet, "/school/staff-substitutions", ""},
		{"uncovered periods read", http.MethodGet, "/school/staff-substitutions/uncovered", ""},
		{"uncovered period mark", http.MethodPost, "/school/staff-substitutions/uncovered", `{"timetable_entry_id":1,"cover_date":"2026-12-11","reason":"No cover"}`},
		{"eligible candidates", http.MethodGet, "/school/staff-substitutions/eligible-candidates?timetable_entry_id=1&cover_date=2026-12-11", ""},
		{"substitution create", http.MethodPost, "/school/staff-substitutions", `{"timetable_entry_id":1,"original_teacher_principal_id":41,"substitute_teacher_principal_id":42,"cover_date":"2026-12-11","reason":"Cover"}`},
		{"substitution cancel", http.MethodPost, "/school/staff-substitutions/1/cancel", ""},
		{"substitution replace", http.MethodPost, "/school/staff-substitutions/1/replace", `{"substitute_teacher_principal_id":42,"reason":"Replacement"}`},
	}

	router, err := setupTestRouterWithHandlers(
		fakeDatabase{}, nil, fakeTokenValidator{},
		fakePrincipalLoader{}, fakePermissionLoader{},
		nil, nil,
		handlers.NewStaffLeaveHandler(nil),
		handlers.NewStaffSubstitutionHandler(nil),
	)
	if err != nil {
		t.Fatalf("setup unauthenticated substitution router: %v", err)
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, auth := range []struct {
				name  string
				value string
			}{
				{name: "missing token", value: ""},
				{name: "invalid token", value: "Bearer invalid-test-token"},
			} {
				t.Run(auth.name, func(t *testing.T) {
					req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
					if auth.value != "" {
						req.Header.Set("Authorization", auth.value)
					}
					req.Header.Set("Content-Type", "application/json")
					rec := httptest.NewRecorder()
					router.ServeHTTP(rec, req)
					if rec.Code != http.StatusUnauthorized {
						t.Fatalf("%s %s with %s: status=%d body=%s; want=401",
							tc.method, tc.path, auth.name, rec.Code, rec.Body.String())
					}
				})
			}
		})
	}
}


func TestStaffRecordsRoutesEnforceDedicatedLivePermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "31"},
		PrincipalType: "staff",
		TokenVersion: 1,
	}}
	principal := &models.AuthPrincipal{
		ID: 31, Type: "staff", Status: "active", TokenVersion: 1,
		SchoolID: 8, Username: "school.admin",
	}
	recordsHandler := handlers.NewStaffRecordsHandler(nil)
	cases := []struct {
		name       string
		method     string
		path       string
		body       string
		permission string
	}{
		{"qualifications read", http.MethodGet, "/school/staff/101/qualifications", "", "users.read"},
		{"qualification create", http.MethodPost, "/school/staff/101/qualifications", `{"qualification":"B.Ed"}`, "users.update"},
		{"qualification update", http.MethodPatch, "/school/staff/101/qualifications/1", `{"qualification":"M.Ed"}`, "users.update"},
		{"certifications read", http.MethodGet, "/school/staff/101/certifications", "", "users.read"},
		{"certification create", http.MethodPost, "/school/staff/101/certifications", `{"name":"First Aid"}`, "users.update"},
		{"certification update", http.MethodPatch, "/school/staff/101/certifications/1", `{"name":"Advanced First Aid"}`, "users.update"},
		{"experience read", http.MethodGet, "/school/staff/101/experience", "", "users.read"},
		{"experience create", http.MethodPost, "/school/staff/101/experience", `{"organization":"Previous School"}`, "users.update"},
		{"experience update", http.MethodPatch, "/school/staff/101/experience/1", `{"organization":"Earlier School"}`, "users.update"},
		{"qualifications report", http.MethodGet, "/school/staff/qualifications-report", "", "users.read"},
		{"experience report", http.MethodGet, "/school/staff/experience-report", "", "users.read"},
		{"audit history", http.MethodGet, "/school/staff/101/audit-events", "", "school.audit.read"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := func(permissions []string) *httptest.ResponseRecorder {
				router, err := setupTestRouterWithHandlers(
					fakeDatabase{}, nil, validator,
					fakePrincipalLoader{principal: principal},
					fakePermissionLoader{permissions: permissions},
					nil, nil, recordsHandler,
				)
				if err != nil {
					t.Fatalf("setup router: %v", err)
				}
				req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
				req.Header.Set("Authorization", "Bearer valid-test-token")
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				return rec
			}

			if denied := request(nil); denied.Code != http.StatusForbidden {
				t.Fatalf("without %s status=%d body=%s want=403", tc.permission, denied.Code, denied.Body.String())
			}
			if allowed := request([]string{tc.permission}); allowed.Code != http.StatusServiceUnavailable {
				t.Fatalf("with %s route should reach unavailable handler, status=%d body=%s want=503", tc.permission, allowed.Code, allowed.Body.String())
			}
		})
	}
}


func TestStaffTimetableAndWorkloadRoutesEnforceLivePermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "31"},
		PrincipalType: "staff",
		TokenVersion: 1,
	}}
	principal := &models.AuthPrincipal{
		ID: 31, Type: "staff", Status: "active", TokenVersion: 1,
		SchoolID: 8, Username: "school.admin",
	}
	timetableHandler := handlers.NewTimetableHandler(nil)
	cases := []struct {
		name       string
		method     string
		path       string
		body       string
		permission string
	}{
		{"current academic year", http.MethodGet, "/school/timetable/current-year", "", "timetable.read"},
		{"workload report", http.MethodGet, "/school/timetable/workload-report?academic_year_id=1", "", "timetable.read"},
		{"periods read", http.MethodGet, "/school/timetable/periods?academic_year_id=1", "", "timetable.read"},
		{"period create", http.MethodPost, "/school/timetable/periods", `{"academic_year_id":1,"period_number":1,"name":"Period 1","starts_at":"09:00","ends_at":"09:40"}`, "timetable.manage"},
		{"period update", http.MethodPatch, "/school/timetable/periods/1", `{"academic_year_id":1,"period_number":1,"name":"Period 1","starts_at":"09:00","ends_at":"09:40"}`, "timetable.manage"},
		{"entries read", http.MethodGet, "/school/timetable/entries?academic_year_id=1", "", "timetable.read"},
		{"publication preview", http.MethodPost, "/school/timetable/versions/502/publication-preview", `{"effective_from":"2026-12-21"}`, "timetable.manage"},
		{"publish version", http.MethodPost, "/school/timetable/versions/502/publish", `{"effective_from":"2026-12-21","reason":"Approved timetable"}`, "timetable.manage"},
		{"entry create", http.MethodPost, "/school/timetable/entries", `{"academic_year_id":1,"section_id":1,"subject_id":1,"teacher_principal_id":41,"period_id":1,"weekday":1}`, "timetable.manage"},
		{"entry delete", http.MethodDelete, "/school/timetable/entries/1", "", "timetable.manage"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := func(permissions []string) *httptest.ResponseRecorder {
				router, err := setupTestRouterWithHandlers(
					fakeDatabase{}, nil, validator,
					fakePrincipalLoader{principal: principal},
					fakePermissionLoader{permissions: permissions},
					nil, nil, timetableHandler,
				)
				if err != nil {
					t.Fatalf("setup router: %v", err)
				}
				req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
				req.Header.Set("Authorization", "Bearer valid-test-token")
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				return rec
			}

			if denied := request(nil); denied.Code != http.StatusForbidden {
				t.Fatalf("without %s status=%d body=%s want=403", tc.permission, denied.Code, denied.Body.String())
			}
			if allowed := request([]string{tc.permission}); allowed.Code != http.StatusServiceUnavailable {
				t.Fatalf("with %s route should reach unavailable handler, status=%d body=%s want=503", tc.permission, allowed.Code, allowed.Body.String())
			}
		})
	}
}


func TestHolidayManagerCanReachCalendarReadRouteWithoutSeparateReadGrant(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "31"},
		PrincipalType: "staff",
		TokenVersion: 1,
	}}
	principal := &models.AuthPrincipal{
		ID: 31, Type: "staff", Status: "active", TokenVersion: 1,
		SchoolID: 8, Username: "holiday.manager",
	}
	router, err := setupTestRouterWithHandlers(
		fakeDatabase{}, nil, validator,
		fakePrincipalLoader{principal: principal},
		fakePermissionLoader{permissions: []string{"staff.holidays.manage"}},
		nil, nil, handlers.NewStaffLeaveHandler(nil),
	)
	if err != nil {
		t.Fatalf("setup router: %v", err)
	}
	request := httptest.NewRequest(http.MethodGet, "/school/holidays?from=2026-01-01&to=2026-12-31&include_inactive=true", nil)
	request.Header.Set("Authorization", "Bearer valid-test-token")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("holiday manager should pass route authorization and reach handler: status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}


func TestDashboardAcademicReadRoutesEnforceTheirLivePermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validator := fakeTokenValidator{claims: &services.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "31"},
		PrincipalType: "staff",
		TokenVersion: 1,
	}}
	principal := &models.AuthPrincipal{
		ID: 31, Type: "staff", Status: "active", TokenVersion: 1,
		SchoolID: 8, Username: "dashboard.reader",
	}
	academicHandler := handlers.NewAcademicHandler(nil)
	cases := []struct {
		name       string
		path       string
		permission string
	}{
		{name: "academic years", path: "/school/academic-years", permission: "academic_years.read"},
		{name: "classes", path: "/school/classes", permission: "classes.read"},
		{name: "student enrollments", path: "/school/enrollments?academic_year_id=12", permission: "students.read_basic"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, permissions := range [][]string{nil, []string{"unrelated.permission"}} {
				router, err := setupTestRouterWithHandlers(
					fakeDatabase{}, nil, validator,
					fakePrincipalLoader{principal: principal},
					fakePermissionLoader{permissions: permissions},
					nil, nil, academicHandler,
				)
				if err != nil {
					t.Fatalf("setup router: %v", err)
				}
				request := httptest.NewRequest(http.MethodGet, tc.path, nil)
				request.Header.Set("Authorization", "Bearer valid-test-token")
				recorder := httptest.NewRecorder()
				router.ServeHTTP(recorder, request)
				if recorder.Code != http.StatusForbidden {
					t.Fatalf("without %s status=%d body=%s want=403", tc.permission, recorder.Code, recorder.Body.String())
				}
			}

			router, err := setupTestRouterWithHandlers(
				fakeDatabase{}, nil, validator,
				fakePrincipalLoader{principal: principal},
				fakePermissionLoader{permissions: []string{tc.permission}},
				nil, nil, academicHandler,
			)
			if err != nil {
				t.Fatalf("setup authorized router: %v", err)
			}
			request := httptest.NewRequest(http.MethodGet, tc.path, nil)
			request.Header.Set("Authorization", "Bearer valid-test-token")
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusServiceUnavailable {
				t.Fatalf("with %s request should pass route authorization and reach unavailable handler, status=%d body=%s want=503", tc.permission, recorder.Code, recorder.Body.String())
			}
		})
	}
}


func TestValidateTimetablePublisherStartupConfig(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.Config
		wantErr bool
	}{
		{name: "publisher disabled", cfg: config.Config{}},
		{name: "dedicated publisher identity and signing key", cfg: config.Config{
				TimetablePublisherDBUser: "school_timetable_publisher",
			TimetablePublisherDBPassword: "publisher-test-secret",
			TimetablePublisherDBMaxConns: 3,
			TimetablePublicationSigningKeyID: "test-publisher-2026",
			TimetablePublicationSigningKey: []byte("0123456789abcdef0123456789abcdef"),
		}},
		{name: "publisher identity without signing key fails closed", cfg: config.Config{
			TimetablePublisherDBUser: "school_timetable_publisher",
			TimetablePublisherDBPassword: "publisher-test-secret",
		}, wantErr: true},
		{name: "partial credentials fail closed", cfg: config.Config{
			TimetablePublisherDBUser: "school_timetable_publisher",
		}, wantErr: true},
		{name: "runtime identity rejected", cfg: config.Config{
			TimetablePublisherDBUser: "school_runtime",
			TimetablePublisherDBPassword: "runtime-test-secret",
		}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTimetablePublisherStartupConfig(tt.cfg)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateTimetablePublisherStartupConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}


func TestServeHTTPUntilShutdownWaitsForActiveRequestBeforeReturning(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		w.WriteHeader(http.StatusNoContent)
	})}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	stop := make(chan os.Signal, 1)
	result := make(chan error, 1)
	go func() {
		result <- serveHTTPUntilShutdown(server, listener, stop, 2*time.Second)
	}()

	response := make(chan error, 1)
	go func() {
		resp, requestErr := http.Get("http://" + listener.Addr().String())
		if requestErr != nil {
			response <- requestErr
			return
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNoContent {
			response <- fmt.Errorf("unexpected status: %d", resp.StatusCode)
			return
		}
		response <- nil
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("request did not reach handler")
	}
	stop <- os.Interrupt
	select {
	case err := <-result:
		t.Fatalf("server returned before active request drained: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	if err := <-response; err != nil {
		t.Fatalf("request: %v", err)
	}
	if err := <-result; err != nil {
		t.Fatalf("graceful shutdown: %v", err)
	}
}

func TestServeHTTPUntilShutdownReturnsUnexpectedServeError(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		w.WriteHeader(http.StatusNoContent)
	})}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	address := listener.Addr().String()
	stop := make(chan os.Signal)
	result := make(chan error, 1)
	go func() {
		result <- serveHTTPUntilShutdown(server, listener, stop, 2*time.Second)
	}()

	response := make(chan error, 1)
	go func() {
		resp, requestErr := http.Get("http://" + address)
		if requestErr != nil {
			response <- requestErr
			return
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNoContent {
			response <- fmt.Errorf("unexpected status: %d", resp.StatusCode)
			return
		}
		response <- nil
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("request did not reach handler")
	}

	// An unexpected listener failure must not let run close its pools while
	// an already accepted request is still using them.
	if err := listener.Close(); err != nil {
		t.Fatalf("close listener: %v", err)
	}
	select {
	case err := <-result:
		t.Fatalf("server returned before active request drained: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	if err := <-response; err != nil {
		t.Fatalf("request: %v", err)
	}
	if err := <-result; err == nil || !strings.Contains(err.Error(), "HTTP server failed") {
		t.Fatalf("expected wrapped Serve error after request drained, got %v", err)
	}
}
