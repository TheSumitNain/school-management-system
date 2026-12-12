package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"school-management-system/internal/middleware"
	"school-management-system/internal/repository"
	"school-management-system/internal/services"

	"github.com/gin-gonic/gin"
)

type SchoolOnboardingService interface {
	CreateSchoolWithAdmin(ctx context.Context, actorPrincipalID int64, input services.SchoolOnboardingInput) (*services.SchoolOnboardingResult, error)
	ListPlatformSchools(ctx context.Context, actorPrincipalID int64) ([]repository.PlatformSchoolRecord, error)
	UpdateSchoolTimezone(ctx context.Context, actorPrincipalID, schoolID int64, timezone, reason string, expectedPreviousTimezone *string, confirmed bool) (*repository.SchoolTimezoneUpdateResult, error)
}

type SchoolOnboardingHandler struct {
	service SchoolOnboardingService
}

func NewSchoolOnboardingHandler(service SchoolOnboardingService) *SchoolOnboardingHandler {
	return &SchoolOnboardingHandler{service: service}
}

type createSchoolRequest struct {
	Name                 string `json:"name"`
	Code                 string `json:"code"`
	AdminUsername        string `json:"school_admin_username"`
	AdminInitialPassword string `json:"school_admin_initial_password"`
	Timezone string `json:"timezone"`
}

func (h *SchoolOnboardingHandler) Create(c *gin.Context) {
	if h == nil || h.service == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "message": "School onboarding is unavailable"})
		return
	}
	actorValue, exists := c.Get(middleware.ContextPrincipalIDKey)
	actorPrincipalID, ok := actorValue.(int64)
	if !exists || !ok || actorPrincipalID <= 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Authentication required"})
		return
	}

	var request createSchoolRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid request body"})
		return
	}

	result, err := h.service.CreateSchoolWithAdmin(c.Request.Context(), actorPrincipalID, services.SchoolOnboardingInput{
		Name: request.Name,
		Code: request.Code,
		AdminUsername: request.AdminUsername,
		AdminInitialPassword: request.AdminInitialPassword,
		Timezone: request.Timezone,
	})
	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidSchoolTimezone):
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Enter a timezone recognized by both the application and database", "field_errors": gin.H{"timezone": "Enter a valid IANA timezone identifier, such as Asia/Kolkata."}})
		case errors.Is(err, services.ErrInvalidSchoolOnboarding):
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "School name, code, timezone or School Admin username is invalid"})
		case errors.Is(err, services.ErrInvalidPassword):
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "School Admin initial password must meet the password policy", "field_errors": gin.H{"school_admin_initial_password": "Enter a password that meets the password policy."}})
		case errors.Is(err, services.ErrCompromisedPassword):
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "School Admin initial password has appeared in known data breaches. Choose a different password.", "field_errors": gin.H{"school_admin_initial_password": "This password has appeared in a known data breach. Choose another password."}})
		case errors.Is(err, services.ErrPasswordBreachCheckUnavailable):
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "message": "Password safety verification is temporarily unavailable. Try again shortly."})
		case errors.Is(err, repository.ErrSchoolCodeTaken):
			c.JSON(http.StatusConflict, gin.H{"status": "error", "message": "School code is already in use", "field_errors": gin.H{"code": "This school code is already in use."}})
		case errors.Is(err, repository.ErrUsernameTaken):
			c.JSON(http.StatusConflict, gin.H{"status": "error", "message": "School Admin username is already in use", "field_errors": gin.H{"school_admin_username": "This username is already in use."}})
		default:
			// Keep internal database/service details out of the HTTP response, but log
			// the wrapped error so operators can diagnose failed onboarding attempts.
			log.Printf("School onboarding failed (actor_principal_id=%d): %v", actorPrincipalID, err)
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Unable to create school"})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status": "success",
		"school": gin.H{
			"id": result.SchoolID,
			"name": result.SchoolName,
			"code": result.SchoolCode,
			"timezone": result.Timezone,
			"status": result.SchoolStatus,
		},
		"school_admin": gin.H{
			"principal_id": result.AdminPrincipalID,
			"username": result.AdminUsername,
		},
	})
}


func (h *SchoolOnboardingHandler) List(c *gin.Context) {
	if h == nil || h.service == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"School listing is unavailable"})
		return
	}
	actorValue, exists := c.Get(middleware.ContextPrincipalIDKey)
	actorID, ok := actorValue.(int64)
	if !exists || !ok || actorID <= 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"status":"error","message":"Platform Admin authentication required"})
		return
	}
	schools, err := h.service.ListPlatformSchools(c.Request.Context(), actorID)
	if errors.Is(err, repository.ErrPlatformSchoolListDenied) {
		c.JSON(http.StatusForbidden, gin.H{"status":"error","message":"School listing is not authorized"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status":"error","message":"Unable to list schools"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status":"success","schools":schools})
}


// updateSchoolTimezoneRequest requires a human-entered reason and an explicit
// confirmation when the school already has a configured timezone.
type updateSchoolTimezoneRequest struct {
	Timezone string `json:"timezone"`
	Reason string `json:"reason"`
	ExpectedPreviousTimezone *string `json:"expected_previous_timezone"`
	Confirmed bool `json:"confirmed"`
}

func (h *SchoolOnboardingHandler) UpdateTimezone(c *gin.Context) {
	if h == nil || h.service == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status":"error","message":"School timezone update is unavailable"})
		return
	}
	actorValue, exists := c.Get(middleware.ContextPrincipalIDKey)
	actorID, ok := actorValue.(int64)
	if !exists || !ok || actorID <= 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"status":"error","message":"Authentication required"})
		return
	}
	schoolID, err := strconv.ParseInt(strings.TrimSpace(c.Param("schoolID")), 10, 64)
	if err != nil || schoolID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid school ID"})
		return
	}
	var request updateSchoolTimezoneRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Invalid request body"})
		return
	}
	result, err := h.service.UpdateSchoolTimezone(c.Request.Context(), actorID, schoolID, request.Timezone, request.Reason, request.ExpectedPreviousTimezone, request.Confirmed)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidSchoolTimezone):
			c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"Enter a timezone recognized by both the application and database","field_errors":gin.H{"timezone":"Enter a valid IANA timezone identifier."}})
		case errors.Is(err, services.ErrInvalidSchoolTimezoneReason):
			c.JSON(http.StatusBadRequest, gin.H{"status":"error","message":"A reason between 10 and 500 characters is required","field_errors":gin.H{"reason":"Enter a reason between 10 and 500 characters."}})
		case errors.Is(err, services.ErrSchoolTimezoneConfirmationRequired):
			c.JSON(http.StatusConflict, gin.H{"status":"error","message":"Confirm the impact before changing this school's existing timezone","confirmation_required":true})
		case errors.Is(err, services.ErrSchoolTimezoneStateChanged):
			c.JSON(http.StatusConflict, gin.H{"status":"error","message":"The school timezone changed after this update was reviewed. Reload the school list and review the change again.","state_changed":true})
		case errors.Is(err, services.ErrPlatformSchoolNotFound):
			c.JSON(http.StatusNotFound, gin.H{"status":"error","message":"School not found"})
		case errors.Is(err, services.ErrSchoolTimezoneUpdateDenied):
			c.JSON(http.StatusForbidden, gin.H{"status":"error","message":"School timezone update is not authorized"})
		default:
			log.Printf("School timezone update failed (actor_principal_id=%d school_id=%d): %v", actorID, schoolID, err)
			c.JSON(http.StatusInternalServerError, gin.H{"status":"error","message":"Unable to update school timezone"})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"status":"success","timezone_update":result})
}
