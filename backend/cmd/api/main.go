package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"syscall"
	"time"

	"school-management-system/internal/config"
	"school-management-system/internal/database"

	"school-management-system/internal/handlers"
	"school-management-system/internal/middleware"
	"school-management-system/internal/repository"
	"school-management-system/internal/services"

	"github.com/gin-gonic/gin"
)

type databasePinger interface {
	Ping(ctx context.Context) error
}

// validateTimetablePublisherStartupConfig keeps optional publisher credentials
// fail-closed at the API boundary without opening or activating a publisher pool.
func validateTimetablePublisherStartupConfig(cfg config.Config) error {
	if err := cfg.ValidateTimetablePublisherDatabase(); err != nil {
		return fmt.Errorf("invalid timetable publisher database configuration: %w", err)
	}
	if err := cfg.ValidateTimetablePublicationKeys(); err != nil {
		return fmt.Errorf("invalid timetable publication key configuration: %w", err)
	}
	return nil
}

// serveHTTPUntilShutdown owns the HTTP listener lifecycle. Database pools remain
// owned by run and are closed only after this function has drained or closed the server.
func serveHTTPUntilShutdown(server *http.Server, listener net.Listener, stop <-chan os.Signal, shutdownTimeout time.Duration) error {
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.Serve(listener)
	}()

	select {
	case err := <-serverErr:
		if err == nil || errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		// Serve can fail while accepted connections are still running handlers.
		// Drain those handlers before run closes the database pools.
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		shutdownErr := server.Shutdown(shutdownCtx)
		cancel()
		var closeErr error
		if shutdownErr != nil {
			closeErr = server.Close()
		}
		if shutdownErr != nil || closeErr != nil {
			return fmt.Errorf("HTTP server failed: %w (shutdown: %v, force close: %v)", err, shutdownErr, closeErr)
		}
		return fmt.Errorf("HTTP server failed: %w", err)
	case <-stop:
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	shutdownErr := server.Shutdown(shutdownCtx)
	cancel()

	var closeErr error
	if shutdownErr != nil {
		closeErr = server.Close()
	}

	// Always drain Serve before returning so run can safely close its database
	// pools without leaving the HTTP goroutine alive.
	serveErr := <-serverErr
	if errors.Is(serveErr, http.ErrServerClosed) {
		serveErr = nil
	}
	if errors.Is(closeErr, net.ErrClosed) {
		closeErr = nil
	}
	if shutdownErr != nil || closeErr != nil || (serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed)) {
		return fmt.Errorf("HTTP shutdown failed (shutdown: %v, force close: %v, serve: %v)", shutdownErr, closeErr, serveErr)
	}
	return nil
}

func setupRouter(
	db databasePinger,
	authHandler *handlers.AuthHandler,
	tokenService middleware.AccessTokenValidator,
	principalLoader middleware.PrincipalLoader,
	permissionLoader middleware.PermissionLoader,
	schoolOnboardingHandlers ...*handlers.SchoolOnboardingHandler,
) (*gin.Engine, error) {
	var schoolOnboardingHandler *handlers.SchoolOnboardingHandler
	if len(schoolOnboardingHandlers) > 0 {
		schoolOnboardingHandler = schoolOnboardingHandlers[0]
	}
	return setupRouterWithHandlers(db, authHandler, tokenService, principalLoader, permissionLoader, schoolOnboardingHandler, nil)
}

func setupRouterWithHandlers(
	db databasePinger,
	authHandler *handlers.AuthHandler,
	tokenService middleware.AccessTokenValidator,
	principalLoader middleware.PrincipalLoader,
	permissionLoader middleware.PermissionLoader,
	schoolOnboardingHandler *handlers.SchoolOnboardingHandler,
	roleHandler *handlers.RoleHandler,
	optionalHandlers ...any,
) (*gin.Engine, error) {
	var staffHandler *handlers.StaffHandler
	var staffRecordsHandler *handlers.StaffRecordsHandler
	var staffAttendanceHandler *handlers.StaffAttendanceHandler
	var staffLeaveHandler *handlers.StaffLeaveHandler
	var academicHandler *handlers.AcademicHandler
	var guardianHandler *handlers.GuardianHandler
	var attendanceHandler *handlers.AttendanceHandler
	var timetableHandler *handlers.TimetableHandler
	var staffSubstitutionHandler *handlers.StaffSubstitutionHandler
	var parentAuthHandler *handlers.ParentAuthHandler
	var platformAdminLifecycleHandler *handlers.PlatformAdminLifecycleHandler
	var platformAuditHandler *handlers.PlatformAuditHandler
	var sessionActivityTracker middleware.AdminSessionActivityTracker
	for _, optional := range optionalHandlers {
		switch handler := optional.(type) {
		case *handlers.StaffHandler:
			staffHandler = handler
		case *handlers.StaffRecordsHandler:
			staffRecordsHandler = handler
		case *handlers.StaffAttendanceHandler:
			staffAttendanceHandler = handler
		case *handlers.StaffLeaveHandler:
			staffLeaveHandler = handler
		case *handlers.AcademicHandler:
			academicHandler = handler
		case *handlers.GuardianHandler:
			guardianHandler = handler
		case *handlers.AttendanceHandler:
			attendanceHandler = handler
		case *handlers.TimetableHandler:
			timetableHandler = handler
		case *handlers.StaffSubstitutionHandler:
			staffSubstitutionHandler = handler
		case *handlers.ParentAuthHandler:
			parentAuthHandler = handler
		case *handlers.PlatformAdminLifecycleHandler:
			platformAdminLifecycleHandler = handler
		case *handlers.PlatformAuditHandler:
			platformAuditHandler = handler
		case middleware.AdminSessionActivityTracker:
			sessionActivityTracker = handler
		}
	}
	router := gin.Default()
	authMiddleware := func() gin.HandlerFunc {
		return middleware.AuthMiddleware(tokenService, principalLoader, permissionLoader, sessionActivityTracker)
	}

	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, fmt.Errorf("configure trusted proxies: %w", err)
	}

	if platformAdminLifecycleHandler != nil {
		platformAdminAuth := authMiddleware()
		router.GET("/platform/admins", platformAdminAuth, middleware.RequirePermission("platform.admins.manage"), platformAdminLifecycleHandler.List)
		router.POST("/platform/admins", platformAdminAuth, middleware.RequirePermission("platform.admins.manage"), platformAdminLifecycleHandler.Create)
		router.POST("/platform/admins/:principalID/deactivate", platformAdminAuth, middleware.RequirePermission("platform.admins.manage"), platformAdminLifecycleHandler.Deactivate)
	}

	if platformAuditHandler != nil {
		router.GET("/platform/audit-events", authMiddleware(), middleware.RequirePermission("platform.audit.read"), platformAuditHandler.List)
	}

	if schoolOnboardingHandler != nil {
		router.GET("/platform/schools", authMiddleware(), middleware.RequirePermission("platform.schools.read"), schoolOnboardingHandler.List)
		router.PATCH("/platform/schools/:schoolID/metadata/timezone", authMiddleware(), middleware.RequirePermission("platform.schools.update"), schoolOnboardingHandler.UpdateTimezone)
		router.POST("/platform/schools",
			authMiddleware(),
			middleware.RequirePermission("platform.schools.create"),
			middleware.RequirePermission("platform.school_admins.create"),
			schoolOnboardingHandler.Create,
		)
	}

	if staffHandler != nil {
		router.GET("/school/staff",
			authMiddleware(),
			middleware.RequirePermission("users.read"),
			staffHandler.List,
		)
		router.GET("/school/staff/:principalID",
			authMiddleware(),
			middleware.RequirePermission("users.read"),
			staffHandler.GetProfile,
		)
		router.GET("/school/staff/directory",
			authMiddleware(),
			middleware.RequirePermission("users.read"),
			staffHandler.ListDirectoryPage,
		)
		router.GET("/school/staff/summary",
			authMiddleware(),
			middleware.RequirePermission("users.read"),
			staffHandler.GetDirectorySummary,
		)
		router.POST("/school/staff",
			authMiddleware(),
			middleware.RequirePermission("users.create"),
			staffHandler.Create,
		)
		router.DELETE("/school/staff/:principalID",
			authMiddleware(),
			middleware.RequirePermission("users.disable"),
			staffHandler.Disable,
		)
		router.PATCH("/school/staff/:principalID",
			authMiddleware(),
			middleware.RequirePermission("users.update"),
			staffHandler.Update,
		)
		router.POST("/school/staff/:principalID/enable",
			authMiddleware(),
			middleware.RequirePermission("users.update"),
			staffHandler.Enable,
		)
	}

	if staffRecordsHandler != nil {
		staffRead := authMiddleware()
		staffWrite := authMiddleware()
		router.GET("/school/staff/qualifications-report", staffRead, middleware.RequirePermission("users.read"), staffRecordsHandler.ListQualificationsReport)
		router.GET("/school/staff/experience-report", staffRead, middleware.RequirePermission("users.read"), staffRecordsHandler.ListExperienceReport)
		router.GET("/school/staff/:principalID/qualifications", staffRead, middleware.RequirePermission("users.read"), staffRecordsHandler.ListQualifications)
		router.POST("/school/staff/:principalID/qualifications", staffWrite, middleware.RequirePermission("users.update"), staffRecordsHandler.CreateQualification)
		router.PATCH("/school/staff/:principalID/qualifications/:recordID", staffWrite, middleware.RequirePermission("users.update"), staffRecordsHandler.UpdateQualification)
		router.POST("/school/staff/:principalID/qualifications/:recordID/verification", authMiddleware(), middleware.RequirePermission("staff.credentials.verify"), staffRecordsHandler.VerifyQualification)
		router.GET("/school/staff/:principalID/certifications", staffRead, middleware.RequirePermission("users.read"), staffRecordsHandler.ListCertifications)
		router.POST("/school/staff/:principalID/certifications", staffWrite, middleware.RequirePermission("users.update"), staffRecordsHandler.CreateCertification)
		router.PATCH("/school/staff/:principalID/certifications/:recordID", staffWrite, middleware.RequirePermission("users.update"), staffRecordsHandler.UpdateCertification)
		router.POST("/school/staff/:principalID/certifications/:recordID/verification", authMiddleware(), middleware.RequirePermission("staff.credentials.verify"), staffRecordsHandler.VerifyCertification)
		router.GET("/school/staff/:principalID/experience", staffRead, middleware.RequirePermission("users.read"), staffRecordsHandler.ListExperience)
		router.POST("/school/staff/:principalID/experience", staffWrite, middleware.RequirePermission("users.update"), staffRecordsHandler.CreateExperience)
		router.PATCH("/school/staff/:principalID/experience/:recordID", staffWrite, middleware.RequirePermission("users.update"), staffRecordsHandler.UpdateExperience)
		router.GET("/school/staff/:principalID/audit-events", authMiddleware(), middleware.RequirePermission("school.audit.read"), staffRecordsHandler.ListAuditEvents)
	}

	if roleHandler != nil {
		platformAuth := authMiddleware()
		router.GET("/platform/schools/:schoolID/permission-delegations",
			platformAuth,
			middleware.RequirePermission("platform.permissions.delegate"),
			roleHandler.ListPlatformSchoolPermissionDelegations,
		)
		router.GET("/platform/permissions/delegable", platformAuth, middleware.RequirePermission("platform.permissions.delegate"), roleHandler.ListPermissions)
		router.POST("/platform/schools/:schoolID/permission-delegations",
			platformAuth,
			middleware.RequirePermission("platform.permissions.delegate"),
			roleHandler.GrantSchoolPermissionDelegation,
		)
		router.POST("/platform/permission-delegations/:delegationID/revoke",
			platformAuth,
			middleware.RequirePermission("platform.permissions.delegate"),
			roleHandler.RevokeSchoolPermissionDelegation,
		)

		roleAuth := authMiddleware()
		router.GET("/school/roles",
			roleAuth,
			middleware.RequirePermission("roles.read"),
			roleHandler.ListRoles,
		)
		router.POST("/school/roles",
			roleAuth,
			middleware.RequirePermission("roles.create_custom"),
			roleHandler.CreateRole,
		)
		router.GET("/school/permissions",
			roleAuth,
			middleware.RequireAnyPermission("permissions.read", "permissions.override"),
			roleHandler.ListPermissions,
		)
		router.GET("/school/permission-delegations",
			roleAuth,
			middleware.RequireAnyPermission("permissions.assign", "permissions.override"),
			roleHandler.ListSchoolPermissionDelegations,
		)
		router.GET("/school/roles/:roleID/permissions",
			roleAuth,
			middleware.RequirePermission("roles.read"),
			roleHandler.ListCustomRolePermissions,
		)
		router.POST("/school/roles/:roleID/permissions",
			roleAuth,
			middleware.RequirePermission("permissions.assign"),
			middleware.RequirePermission("roles.update_custom"),
			roleHandler.GrantCustomRolePermission,
		)
		router.DELETE("/school/roles/:roleID/permissions/:permissionKey",
			roleAuth,
			middleware.RequirePermission("permissions.assign"),
			middleware.RequirePermission("roles.update_custom"),
			roleHandler.RevokeCustomRolePermission,
		)
		router.GET("/school/staff/:principalID/permission-overrides",
			roleAuth,
			middleware.RequirePermission("permissions.override"),
			roleHandler.ListStaffPermissionOverrides,
		)
		router.POST("/school/staff/:principalID/permission-overrides",
			roleAuth,
			middleware.RequirePermission("permissions.override"),
			roleHandler.SetStaffPermissionOverride,
		)
		router.DELETE("/school/staff/:principalID/permission-overrides/:permissionKey",
			roleAuth,
			middleware.RequirePermission("permissions.override"),
			roleHandler.DeleteStaffPermissionOverride,
		)
		router.GET("/school/staff/:principalID/roles",
			roleAuth,
			middleware.RequirePermission("roles.read"),
			roleHandler.ListStaffRoleAssignments,
		)
		router.POST("/school/staff/:principalID/roles/:roleID",
			roleAuth,
			middleware.RequirePermission("roles.assign"),
			roleHandler.AssignStaffRole,
		)
		router.DELETE("/school/staff/:principalID/roles/:roleID",
			roleAuth,
			middleware.RequirePermission("roles.assign"),
			roleHandler.RevokeStaffRole,
		)
	}

	if academicHandler != nil {
		academic := academicHandler
		academicAuth := authMiddleware()
		router.GET("/school/academic-years", academicAuth, middleware.RequirePermission("academic_years.read"), academic.ListAcademicYears)
		router.POST("/school/academic-years", academicAuth, middleware.RequirePermission("academic_years.manage"), academic.SaveAcademicYear)
		router.PATCH("/school/academic-years/:yearID", academicAuth, middleware.RequirePermission("academic_years.manage"), academic.SaveAcademicYear)
		router.GET("/school/classes", academicAuth, middleware.RequirePermission("classes.read"), academic.ListClasses)
		router.POST("/school/classes", academicAuth, middleware.RequirePermission("classes.manage"), academic.SaveClass)
		router.PATCH("/school/classes/:classID", academicAuth, middleware.RequirePermission("classes.manage"), academic.SaveClass)
		router.GET("/school/classes/:classID/deactivation-impact", academicAuth, middleware.RequirePermission("classes.manage"), academic.PreviewClassDeactivation)
		router.GET("/school/sections", academicAuth, middleware.RequirePermission("classes.read"), academic.ListSections)
		router.POST("/school/sections", academicAuth, middleware.RequirePermission("classes.manage"), academic.SaveSection)
		router.PATCH("/school/sections/:sectionID", academicAuth, middleware.RequirePermission("classes.manage"), academic.SaveSection)
		router.GET("/school/sections/:sectionID/deactivation-impact", academicAuth, middleware.RequirePermission("classes.manage"), academic.PreviewSectionDeactivation)
		router.GET("/school/subjects", academicAuth, middleware.RequirePermission("subjects.read"), academic.ListSubjects)
		router.POST("/school/subjects", academicAuth, middleware.RequirePermission("subjects.manage"), academic.SaveSubject)
		router.PATCH("/school/subjects/:subjectID", academicAuth, middleware.RequirePermission("subjects.manage"), academic.SaveSubject)
		router.GET("/school/subjects/:subjectID/deactivation-impact", academicAuth, middleware.RequirePermission("subjects.manage"), academic.PreviewSubjectDeactivation)
		router.GET("/school/eligible-teachers",
			academicAuth,
			middleware.RequireAnyPermission("teacher_assignments.read", "class_incharge_assignments.read"),
			academic.ListEligibleTeachers,
		)
		router.GET("/school/teacher-assignments", academicAuth, middleware.RequirePermission("teacher_assignments.read"), academic.ListTeacherSubjectAssignments)
		router.GET("/school/teacher-assignments/qualification-review", academicAuth, middleware.RequirePermission("teacher_assignments.manage"), academic.ReviewTeacherSubjectQualification)
		router.POST("/school/teacher-assignments", academicAuth, middleware.RequirePermission("teacher_assignments.manage"), academic.CreateTeacherSubjectAssignment)
		router.POST("/school/teacher-assignments/:assignmentID/end", academicAuth, middleware.RequirePermission("teacher_assignments.manage"), academic.EndTeacherSubjectAssignment)
		router.DELETE("/school/teacher-assignments/:assignmentID", academicAuth, middleware.RequirePermission("teacher_assignments.manage"), academic.RevokeTeacherSubjectAssignment)
		router.GET("/school/teacher-assignments/:assignmentID/dependencies", academicAuth, middleware.RequirePermission("teacher_assignments.manage"), academic.PreviewTeacherSubjectAssignmentDependencies)
		router.GET("/school/class-incharge-assignments", academicAuth, middleware.RequirePermission("class_incharge_assignments.read"), academic.ListClassInchargeAssignments)
		router.POST("/school/class-incharge-assignments", academicAuth, middleware.RequirePermission("class_incharge_assignments.manage"), academic.CreateClassInchargeAssignment)
		router.POST("/school/class-incharge-assignments/:assignmentID/end", academicAuth, middleware.RequirePermission("class_incharge_assignments.manage"), academic.EndClassInchargeAssignment)
		router.POST("/school/class-incharge-assignments/:assignmentID/replace", academicAuth, middleware.RequirePermission("class_incharge_assignments.manage"), academic.ReplaceClassInchargeAssignment)
		router.DELETE("/school/class-incharge-assignments/:assignmentID", academicAuth, middleware.RequirePermission("class_incharge_assignments.manage"), academic.RevokeClassInchargeAssignment)
		router.GET("/school/students", academicAuth, middleware.RequirePermission("students.read_sensitive"), academic.ListStudents)
		router.POST("/school/students", academicAuth, middleware.RequirePermission("students.create"), academic.CreateStudentAdmission)
		router.GET("/school/students/:studentID", academicAuth, middleware.RequirePermission("students.read_sensitive"), academic.GetStudent)
		router.PATCH("/school/students/:studentID", academicAuth, middleware.RequirePermission("students.update"), academic.UpdateStudent)
		router.POST("/school/students/:studentID/archive", academicAuth, middleware.RequirePermission("students.archive"), academic.ArchiveStudent)
		router.GET("/school/students/:studentID/addresses", academicAuth, middleware.RequirePermission("students.read_sensitive"), academic.ListStudentAddresses)
		router.PUT("/school/students/:studentID/addresses/:addressType", academicAuth, middleware.RequirePermission("students.update"), middleware.RequirePermission("students.read_sensitive"), academic.SaveStudentAddress)
		router.GET("/school/students/:studentID/basic-details", academicAuth, middleware.RequirePermission("students.read_sensitive"), academic.GetStudentBasicDetails)
		router.PUT("/school/students/:studentID/basic-details", academicAuth, middleware.RequirePermission("students.update"), middleware.RequirePermission("students.read_sensitive"), academic.SaveStudentBasicDetails)
		router.GET("/school/students/:studentID/contact-details", academicAuth, middleware.RequirePermission("students.read_sensitive"), academic.GetStudentContactDetails)
		router.PUT("/school/students/:studentID/contact-details", academicAuth, middleware.RequirePermission("students.update"), middleware.RequirePermission("students.read_sensitive"), academic.SaveStudentContactDetails)
		router.GET("/school/students/:studentID/medical-details", academicAuth, middleware.RequirePermission("students.read_sensitive"), academic.GetStudentMedicalDetails)
		router.PUT("/school/students/:studentID/medical-details", academicAuth, middleware.RequirePermission("students.update"), middleware.RequirePermission("students.read_sensitive"), academic.SaveStudentMedicalDetails)
		router.GET("/school/students/:studentID/physical-details", academicAuth, middleware.RequirePermission("students.read_sensitive"), academic.GetStudentPhysicalDetails)
		router.PUT("/school/students/:studentID/physical-details", academicAuth, middleware.RequirePermission("students.update"), middleware.RequirePermission("students.read_sensitive"), academic.SaveStudentPhysicalDetails)
		router.GET("/school/locations", academicAuth, middleware.RequirePermission("students.read_sensitive"), academic.ListStudentLocations)
		router.POST("/school/locations", academicAuth, middleware.RequirePermission("students.update"), academic.CreateStudentLocation)
		router.POST("/school/locations/:locationID/deactivate", academicAuth, middleware.RequirePermission("students.update"), academic.DeactivateStudentLocation)
		router.GET("/school/enrollments", academicAuth, middleware.RequirePermission("students.read_basic"), academic.ListStudentEnrollments)
		router.GET("/school/enrollment-directory", academicAuth, middleware.RequirePermission("students.read_basic"), academic.ListStudentEnrollmentDirectory)
		router.GET("/school/class-curricula", academicAuth, middleware.RequirePermission("subjects.read"), academic.ListClassCurricula)
		router.POST("/school/class-curricula/removal-impact", academicAuth, middleware.RequirePermission("subjects.manage"), academic.PreviewClassCurriculumRemoval)
		router.POST("/school/class-curricula", academicAuth, middleware.RequirePermission("subjects.manage"), academic.SaveClassCurriculum)
		router.GET("/school/enrollments/:enrollmentID/curriculum", academicAuth, middleware.RequirePermission("subjects.read"), middleware.RequirePermission("students.read_basic"), academic.GetStudentEnrollmentCurriculum)
		router.PUT("/school/enrollments/:enrollmentID/subjects", academicAuth, middleware.RequirePermission("students.update"), middleware.RequirePermission("subjects.read"), middleware.RequirePermission("students.read_basic"), academic.SaveStudentEnrollmentSubjects)
		router.POST("/school/enrollments", academicAuth, middleware.RequirePermission("students.create"), academic.CreateStudentEnrollment)
		router.GET("/school/students/:studentID/enrollments", academicAuth, middleware.RequirePermission("students.read_basic"), academic.ListStudentEnrollmentHistory)
		router.POST("/school/enrollments/:enrollmentID/promote", academicAuth, middleware.RequirePermission("students.update"), academic.PromoteStudentEnrollment)
	}

	if staffLeaveHandler != nil {
		leaveAuth := authMiddleware()
		router.GET("/school/staff-leave/types", leaveAuth, middleware.RequireAnyPermission("staff.leave.read", "staff.attendance.read"), staffLeaveHandler.ListTypes)
		router.POST("/school/staff-leave/types", leaveAuth, middleware.RequirePermission("staff.leave.manage_types"), staffLeaveHandler.SaveType)
		router.PATCH("/school/staff-leave/types/:typeID", leaveAuth, middleware.RequirePermission("staff.leave.manage_types"), staffLeaveHandler.SaveType)
		router.GET("/school/staff-leave/requests", leaveAuth, middleware.RequirePermission("staff.leave.read"), staffLeaveHandler.ListRequests)
		router.POST("/school/staff-leave/requests", leaveAuth, middleware.RequirePermission("staff.leave.manage_requests"), staffLeaveHandler.CreateRequest)
		router.POST("/school/staff-leave/requests/:requestID/approve", leaveAuth, middleware.RequirePermission("staff.leave.decide"), staffLeaveHandler.Approve)
		router.POST("/school/staff-leave/requests/:requestID/reject", leaveAuth, middleware.RequirePermission("staff.leave.decide"), staffLeaveHandler.Reject)
		router.POST("/school/staff-leave/requests/:requestID/cancel", leaveAuth, middleware.RequirePermission("staff.leave.manage_requests"), staffLeaveHandler.Cancel)
		router.GET("/school/holidays/academic-years", leaveAuth, middleware.RequireAnyPermission("staff.leave.read", "staff.holidays.read", "staff.holidays.manage"), staffLeaveHandler.ListHolidayAcademicYears)
		router.GET("/school/holidays", leaveAuth, middleware.RequireAnyPermission("staff.holidays.read", "staff.holidays.manage"), staffLeaveHandler.ListHolidays)
		router.POST("/school/holidays", leaveAuth, middleware.RequirePermission("staff.holidays.manage"), staffLeaveHandler.SaveHoliday)
		router.PATCH("/school/holidays/:holidayID", leaveAuth, middleware.RequirePermission("staff.holidays.manage"), staffLeaveHandler.SaveHoliday)
	}

	if staffAttendanceHandler != nil {
		staffAttendanceAuth := authMiddleware()
		router.GET("/school/staff-attendance", staffAttendanceAuth, middleware.RequirePermission("staff.attendance.read"), staffAttendanceHandler.ListDaily)
		router.GET("/school/staff-attendance/month", staffAttendanceAuth, middleware.RequirePermission("staff.attendance.read"), staffAttendanceHandler.ListMonthly)
		router.POST("/school/staff-attendance/bulk", staffAttendanceAuth, middleware.RequireAnyPermission("staff.attendance.mark", "staff.attendance.correct_past"), staffAttendanceHandler.MarkBulk)
		router.POST("/school/staff-attendance", staffAttendanceAuth, middleware.RequireAnyPermission("staff.attendance.mark", "staff.attendance.correct_past"), staffAttendanceHandler.Mark)
		router.PATCH("/school/staff-attendance/:recordID", staffAttendanceAuth, middleware.RequireAnyPermission("staff.attendance.update_same_day", "staff.attendance.correct_past"), staffAttendanceHandler.Update)
	}
	if attendanceHandler != nil {
		attendanceAuth := authMiddleware()
		router.GET("/school/attendance", attendanceAuth, middleware.RequirePermission("attendance.read"), attendanceHandler.List)
		router.POST("/school/attendance", attendanceAuth, middleware.RequireAnyPermission("attendance.mark", "attendance.correct_past"), attendanceHandler.Mark)
		router.PATCH("/school/attendance/:attendanceID", attendanceAuth, middleware.RequireAnyPermission("attendance.update_same_day", "attendance.correct_past"), attendanceHandler.Update)
		router.PATCH("/school/attendance/:attendanceID/correct", attendanceAuth, middleware.RequireAnyPermission("attendance.update_same_day", "attendance.correct_past"), attendanceHandler.Update)
	}

	if timetableHandler != nil {
		timetableAuth := authMiddleware()
		router.GET("/school/timetable/current-year", timetableAuth, middleware.RequirePermission("timetable.read"), timetableHandler.CurrentYear)
		router.GET("/school/timetable/versions", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.ListVersions)
		router.POST("/school/timetable/versions", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.CreateVersion)
		router.DELETE("/school/timetable/edit-workspaces/:workspaceID", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.DiscardPublishedEditWorkspace)
		router.POST("/school/timetable/edit-workspaces/:workspaceID/periods/mutate", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.MutatePublishedEditWorkspacePeriod)
		router.POST("/school/timetable/edit-workspaces/:workspaceID/configuration/mutate", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.MutatePublishedEditWorkspaceConfiguration)
		router.PATCH("/school/timetable/edit-workspaces/:workspaceID/metadata", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.MutatePublishedEditWorkspaceMetadata)
		router.POST("/school/timetable/edit-workspaces/:workspaceID/allocations/mutate", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.MutatePublishedEditWorkspaceAllocation)
		router.POST("/school/timetable/edit-workspaces/:workspaceID/preview-apply", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.PreviewPublishedEditWorkspaceApply)
		router.POST("/school/timetable/edit-workspaces/:workspaceID/apply", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.ApplyPublishedEditWorkspace)
		router.GET("/school/timetable/edit-workspaces/:workspaceID", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.ReadPublishedEditWorkspace)
		router.POST("/school/timetable/versions/:versionID/edit-workspace", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.OpenPublishedEditWorkspace)
		router.DELETE("/school/timetable/versions/:versionID", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.DeleteVersion)
		router.PATCH("/school/timetable/versions/:versionID", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.UpdateVersion)
		router.POST("/school/timetable/versions/:versionID/move-to-draft", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.MoveVersionToDraft)
		router.POST("/school/timetable/versions/:versionID/publication-preview", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.PublicationImpact)
		router.POST("/school/timetable/versions/:versionID/publish", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.PublishVersion)
		router.POST("/school/timetable/versions/:versionID/publication-schedules", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.ScheduleVersionPublication)
		router.POST("/school/timetable/publication-schedules/:scheduleID/cancel", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.CancelVersionPublicationSchedule)
		router.GET("/school/timetable/versions/:versionID/publication-schedules", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.ListVersionPublicationSchedules)
		router.GET("/school/timetable/publication-alerts", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.ListPublicationAlerts)
		router.POST("/school/timetable/publication-alerts/:alertID/acknowledge", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.AcknowledgePublicationAlert)
		router.GET("/school/timetable/timing-sets", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.ListTimingSets)
		router.POST("/school/timetable/versions/:versionID/timing-sets", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.CreateTimingSet)
		router.PATCH("/school/timetable/versions/:versionID/timing-sets/:timingSetID", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.UpdateTimingSet)
		router.GET("/school/timetable/version-weekdays", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.ListVersionWeekdays)
		router.GET("/school/timetable/version-readiness", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.GetVersionReadiness)
		router.GET("/school/timetable/version-periods", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.ListVersionPeriods)
		router.GET("/school/timetable/version-entries", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.ListVersionEntries)
		router.POST("/school/timetable/versions/:versionID/entries", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.SaveVersionEntry)
		router.PATCH("/school/timetable/versions/:versionID/entries/:entryID", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.SaveVersionEntry)
		router.DELETE("/school/timetable/versions/:versionID/entries/:entryID", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.DeleteVersionEntry)
		router.POST("/school/timetable/versions/:versionID/timing-sets/:timingSetID/periods", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.SaveTimingSetPeriod)
		router.PATCH("/school/timetable/versions/:versionID/timing-sets/:timingSetID/periods/:periodID", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.SaveTimingSetPeriod)
		router.DELETE("/school/timetable/versions/:versionID/timing-sets/:timingSetID/periods/:periodID", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.DeleteTimingSetPeriod)
		router.POST("/school/timetable/versions/:versionID/timing-sets/:timingSetID/periods/:periodID/reorder", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.ReorderTimingSetPeriod)
		router.PATCH("/school/timetable/versions/:versionID/weekdays/:weekday", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.SetVersionWeekday)
		router.PUT("/school/timetable/versions/:versionID/weekdays", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.SetVersionWeekdays)
		router.GET("/school/timetable/workload-report", timetableAuth, middleware.RequirePermission("timetable.read"), timetableHandler.RequireCurrentAcademicYear(), timetableHandler.WorkloadReport)
		router.GET("/school/timetable/periods", timetableAuth, middleware.RequirePermission("timetable.read"), timetableHandler.RequireCurrentAcademicYear(), timetableHandler.ListPeriods)
		router.POST("/school/timetable/periods", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.SavePeriod)
		router.PATCH("/school/timetable/periods/:periodID", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.SavePeriod)
		router.POST("/school/timetable/periods/:periodID/reorder", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.ReorderPeriod)
		router.GET("/school/timetable/my-substitution-covers", timetableAuth, middleware.RequirePermission("timetable.read"), timetableHandler.RequireCurrentAcademicYear(), timetableHandler.MySubstitutionCovers)
		router.GET("/school/timetable/substitution-lesson-options", timetableAuth, middleware.RequirePermission("timetable.read"), timetableHandler.RequireCurrentAcademicYear(), timetableHandler.SubstitutionLessonOptions)
		router.GET("/school/timetable/operational-workload-report", timetableAuth, middleware.RequirePermission("timetable.read"), timetableHandler.RequireCurrentAcademicYear(), timetableHandler.OperationalWorkloadReport)
		router.GET("/school/timetable/operational-week", timetableAuth, middleware.RequirePermission("timetable.read"), timetableHandler.RequireCurrentAcademicYear(), timetableHandler.OperationalWeek)
		router.GET("/school/timetable/resolved-entries", timetableAuth, middleware.RequirePermission("timetable.read"), timetableHandler.RequireCurrentAcademicYear(), timetableHandler.ResolvedEntriesForDate)
		router.GET("/school/timetable/entries", timetableAuth, middleware.RequirePermission("timetable.read"), timetableHandler.RequireCurrentAcademicYear(), timetableHandler.ListEntries)
		router.POST("/school/timetable/entries", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.SaveEntry)
		router.PATCH("/school/timetable/entries/:entryID", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.SaveEntry)
		router.DELETE("/school/timetable/entries/:entryID", timetableAuth, middleware.RequirePermission("timetable.manage"), timetableHandler.DeleteEntry)
	}

	if staffSubstitutionHandler != nil {
		substitutionAuth := authMiddleware()
		router.GET("/school/staff-substitutions", substitutionAuth, middleware.RequirePermission("staff.substitutions.read"), staffSubstitutionHandler.List)
		router.GET("/school/staff-substitutions/uncovered", substitutionAuth, middleware.RequirePermission("staff.substitutions.read"), staffSubstitutionHandler.ListUncovered)
		router.POST("/school/staff-substitutions/uncovered", substitutionAuth, middleware.RequirePermission("staff.substitutions.manage"), staffSubstitutionHandler.MarkUncovered)
		router.GET("/school/staff-substitutions/eligible-candidates", substitutionAuth, middleware.RequirePermission("staff.substitutions.manage"), staffSubstitutionHandler.EligibleCandidates)
		router.POST("/school/staff-substitutions", substitutionAuth, middleware.RequirePermission("staff.substitutions.manage"), staffSubstitutionHandler.Create)
		router.POST("/school/staff-substitutions/:substitutionID/cancel", substitutionAuth, middleware.RequirePermission("staff.substitutions.manage"), staffSubstitutionHandler.Cancel)
		router.POST("/school/staff-substitutions/:substitutionID/replace", substitutionAuth, middleware.RequirePermission("staff.substitutions.manage"), staffSubstitutionHandler.Replace)
	}

	if guardianHandler != nil {
		guardianAuth := authMiddleware()
		router.GET("/school/guardians", guardianAuth, middleware.RequirePermission("guardians.read"), guardianHandler.ListGuardians)
		router.POST("/school/guardians", guardianAuth, middleware.RequirePermission("guardians.manage"), guardianHandler.SaveGuardian)
		router.GET("/school/guardians/:guardianID", guardianAuth, middleware.RequirePermission("guardians.read"), guardianHandler.GetGuardian)
		router.PATCH("/school/guardians/:guardianID", guardianAuth, middleware.RequirePermission("guardians.manage"), guardianHandler.SaveGuardian)
		router.GET("/school/students/:studentID/guardians", guardianAuth, middleware.RequirePermission("guardians.read"), guardianHandler.ListStudentGuardians)
		router.GET("/school/students/:studentID/related-students", guardianAuth, middleware.RequirePermission("guardians.read"), middleware.RequirePermission("students.read_basic"), guardianHandler.ListStudentRelatedStudents)
		router.POST("/school/students/:studentID/guardians", guardianAuth, middleware.RequirePermission("guardians.manage"), guardianHandler.LinkStudentGuardian)
		router.PATCH("/school/student-guardian-links/:linkID", guardianAuth, middleware.RequirePermission("guardians.manage"), guardianHandler.UpdateStudentGuardianLink)
		router.POST("/school/student-guardian-links/:linkID/revoke", guardianAuth, middleware.RequirePermission("guardians.manage"), guardianHandler.RevokeStudentGuardianLink)
	}

	if authHandler != nil {
		router.POST("/auth/login", authHandler.Login)
		router.POST("/auth/platform-admin/login", authHandler.PlatformAdminLogin)
		router.POST("/auth/mfa/enroll/verify", authHandler.CompleteMFAEnrollment)
		router.POST("/auth/mfa/verify", authHandler.VerifyMFA)
		router.POST("/auth/mfa/recovery-codes/regenerate/start",
			authMiddleware(),
			authHandler.BeginMFARecoveryCodeRegeneration)
		router.POST("/auth/mfa/recovery-codes/regenerate", authMiddleware(), authHandler.RegenerateMFARecoveryCodes)
		router.POST("/auth/refresh", authHandler.Refresh)
		router.POST("/auth/logout", authHandler.Logout)
		router.POST("/auth/password/change",
			authMiddleware(),
			authHandler.ChangeStaffPassword)
		router.POST("/auth/platform-admin/password/change",
			authMiddleware(),
			authHandler.ChangePlatformAdminPassword)
		router.POST("/school/staff/:principalID/password/reset",
			authMiddleware(),
			middleware.RequirePermission("users.password_reset"),
			authHandler.ResetStaffPassword)
	}

	if parentAuthHandler != nil {
		router.POST("/auth/parent/otp/request", parentAuthHandler.RequestOTP)
		router.POST("/auth/parent/otp/verify", parentAuthHandler.VerifyOTP)
	}

	router.GET("/auth/me", authMiddleware(), func(c *gin.Context) {
		principalID, _ := c.Get(middleware.ContextPrincipalIDKey)
		principalType, _ := c.Get(middleware.ContextPrincipalTypeKey)
		schoolID, _ := c.Get(middleware.ContextSchoolIDKey)
		schoolTimezone, _ := c.Get(middleware.ContextSchoolTimezoneKey)
		schoolTimezoneConfigured, _ := c.Get(middleware.ContextSchoolTimezoneConfiguredKey)
		username, _ := c.Get(middleware.ContextUsernameKey)
		mustChangePassword, _ := c.Get(middleware.ContextMustChangePasswordKey)

		response := gin.H{
			"status":         "success",
			"principal_id":   principalID,
			"principal_type": principalType,
		}
		// Return only the caller's current effective permissions. These values
		// help the frontend render role-aware navigation; every protected API
		// request still enforces authorization independently on the server.
		if principalType == "staff" || principalType == "platform_admin" {
			permissionValues := make([]string, 0)
			if value, exists := c.Get(middleware.ContextPermissionsKey); exists {
				if granted, ok := value.(map[string]struct{}); ok {
					for permission := range granted {
						permissionValues = append(permissionValues, permission)
					}
				}
			}
			sort.Strings(permissionValues)
			response["permissions"] = permissionValues
		}
		// Parent and Platform Admin identities are not school-scoped staff
		// accounts. Do not serialize empty/zero staff-only fields for them.
		if principalType == "staff" {
			response["school_id"] = schoolID
			response["school_timezone"] = schoolTimezone
			response["school_timezone_configured"] = schoolTimezoneConfigured
			response["username"] = username
			response["must_change_password"] = mustChangePassword
		}
		c.JSON(http.StatusOK, response)
	})

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "School Management System API is running",
		})
	})

	router.GET("/ready", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":  "error",
				"message": "Database is not ready",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "API and database are ready",
		})
	})

	return router, nil
}

func main() {
	if err := run(); err != nil {
		log.Printf("Application failed: %v", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()

	if err := cfg.ValidateDatabase(); err != nil {
		return fmt.Errorf("invalid database configuration: %w", err)
	}

	// Validate optional publisher credentials without opening a publisher pool.
	if err := validateTimetablePublisherStartupConfig(cfg); err != nil {
		return err
	}

	if err := cfg.ValidateJWT(); err != nil {
		return fmt.Errorf("invalid JWT configuration: %w", err)
	}
	if err := cfg.ValidateTOTPEncryption(); err != nil {
		return fmt.Errorf("invalid TOTP encryption configuration: %w", err)
	}

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	db, err := database.Connect(ctx, cfg)
	cancel()

	if err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}
	defer db.Close()

	// The dedicated publisher pool is opt-in and never falls back to runtime
	// credentials. It is opened only when its complete identity and keyring
	// have been explicitly provisioned by deployment.
	publisherCtx, publisherCancel := context.WithTimeout(context.Background(), 5*time.Second)
	publisherDB, publisherErr := database.ConnectTimetablePublisher(publisherCtx, cfg)
	publisherCancel()
	if publisherErr != nil {
		return fmt.Errorf("timetable publisher database connection failed: %w", publisherErr)
	}
	if publisherDB != nil {
		defer publisherDB.Close()
	}

	log.Println("PostgreSQL connected successfully")

	userRepo := repository.NewUserRepository(db)
	schoolRepo := repository.NewSchoolRepository(db)

	loginSecurityRepo := repository.NewStaffLoginSecurityRepository(db)
	authService := services.NewAuthService(userRepo, schoolRepo, loginSecurityRepo)
	platformAdminRepo := repository.NewPlatformAdminRepository(db)
	platformAdminAuthService, err := services.NewPlatformAdminAuthService(platformAdminRepo, loginSecurityRepo)
	if err != nil {
		return fmt.Errorf("initialize Platform Admin authentication: %w", err)
	}
	refreshSessionRepo := repository.NewPrincipalRefreshSessionRepository(db)
	principalAuthorizationRepo := repository.NewPrincipalAuthorizationRepository(db)
	mfaChallengeRepo := repository.NewMFAChallengeRepository(db)
	mfaRepo := repository.NewMFARepository(db)
	previousTOTPKeys := make(map[int][]byte, len(cfg.TOTPEncryptionPreviousKeys))
	for _, previousKey := range cfg.TOTPEncryptionPreviousKeys {
		previousTOTPKeys[previousKey.Version] = previousKey.Key
	}
	mfaService, err := services.NewMFAServiceWithKeyRing(
		mfaRepo,
		mfaChallengeRepo,
		cfg.TOTPEncryptionKey,
		cfg.TOTPEncryptionKeyVersion,
		previousTOTPKeys,
		cfg.JWTIssuer,
	)
	if err != nil {
		return fmt.Errorf("initialize MFA service: %w", err)
	}

	sessionService, err := services.NewSessionService(refreshSessionRepo)
	if err != nil {
		return fmt.Errorf("initialize refresh session service: %w", err)
	}

	tokenService, err := services.NewTokenService(
		cfg.JWTSecret,
		cfg.JWTIssuer,
		cfg.JWTAccessExpiryMinutes,
	)
	if err != nil {
		return fmt.Errorf("initialize token service: %w", err)
	}

	authHandler := handlers.NewAuthHandler(
		authService,
		tokenService,
		sessionService,
		loginSecurityRepo,
	)
	authHandler.SetRefreshCookiePolicy(cfg.AppEnv == "production")
	authHandler.SetMFAService(mfaService, principalAuthorizationRepo)
	authHandler.SetPlatformAdminAuthService(platformAdminAuthService)
	staffPasswordService, err := services.NewStaffPasswordService(userRepo)
	if err != nil {
		return fmt.Errorf("initialize staff password service: %w", err)
	}
	authHandler.SetStaffPasswordService(staffPasswordService)
	platformAdminPasswordService, err := services.NewPlatformAdminPasswordService(platformAdminRepo)
	if err != nil {
		return fmt.Errorf("initialize Platform Admin password service: %w", err)
	}
	authHandler.SetPlatformAdminPasswordService(platformAdminPasswordService)

	schoolOnboardingRepo := repository.NewSchoolOnboardingRepository(db)
	schoolOnboardingService := services.NewSchoolOnboardingService(schoolOnboardingRepo)
	schoolOnboardingHandler := handlers.NewSchoolOnboardingHandler(schoolOnboardingService)

	platformAdminLifecycleRepo := repository.NewPlatformAdminLifecycleRepository(db)
	platformAdminLifecycleService := services.NewPlatformAdminLifecycleService(platformAdminLifecycleRepo)
	platformAdminLifecycleHandler := handlers.NewPlatformAdminLifecycleHandler(platformAdminLifecycleService)
	platformAuditRepo := repository.NewPlatformAuditRepository(db)
	platformAuditService := services.NewPlatformAuditService(platformAuditRepo)
	platformAuditHandler := handlers.NewPlatformAuditHandler(platformAuditService)

	roleRepo := repository.NewRoleRepository(db)
	roleService := services.NewRoleService(roleRepo)
	roleHandler := handlers.NewRoleHandler(roleService)
	academicRepo := repository.NewAcademicRepositoryWithPublicationSecurity(
		db, publisherDB, cfg.TimetablePublicationSigningKeyID, cfg.TimetablePublicationSigningKey,
	)
	academicService := services.NewAcademicService(academicRepo)
	academicHandler := handlers.NewAcademicHandler(academicService)
	guardianService := services.NewGuardianService(academicRepo)
	guardianHandler := handlers.NewGuardianHandler(guardianService)
	attendanceService := services.NewAttendanceService(academicRepo)
	attendanceHandler := handlers.NewAttendanceHandler(attendanceService)
	staffAttendanceRepo := repository.NewStaffAttendanceRepository(db)
	staffAttendanceService := services.NewStaffAttendanceService(staffAttendanceRepo)
	staffAttendanceHandler := handlers.NewStaffAttendanceHandler(staffAttendanceService)
	staffLeaveRepo := repository.NewStaffLeaveRepository(db)
	staffLeaveService := services.NewStaffLeaveService(staffLeaveRepo)
	staffLeaveHandler := handlers.NewStaffLeaveHandler(staffLeaveService)
	timetableService := services.NewTimetableService(academicRepo)
	timetableHandler := handlers.NewTimetableHandler(timetableService)
	staffSubstitutionService := services.NewStaffSubstitutionService(academicRepo)
	staffSubstitutionHandler := handlers.NewStaffSubstitutionHandler(staffSubstitutionService)

	staffAccountRepo := repository.NewUserRepository(db)
	staffAccountService := services.NewStaffAccountService(staffAccountRepo)
	staffHandler := handlers.NewStaffHandler(staffAccountService)
	staffRecordsService := services.NewStaffRecordsService(staffAccountRepo)
	staffRecordsHandler := handlers.NewStaffRecordsHandler(staffRecordsService)

	router, err := setupRouterWithHandlers(db, authHandler, tokenService, principalAuthorizationRepo, principalAuthorizationRepo, schoolOnboardingHandler, roleHandler, staffHandler, academicHandler, guardianHandler, attendanceHandler, timetableHandler, platformAdminLifecycleHandler, platformAuditHandler, principalAuthorizationRepo, staffRecordsHandler, staffAttendanceHandler, staffLeaveHandler, staffSubstitutionHandler)

	if err != nil {
		return fmt.Errorf("setup router: %w", err)
	}

	server := &http.Server{
		Addr:              net.JoinHostPort("", cfg.AppPort),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", server.Addr, err)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	var publicationWorkerCancel context.CancelFunc
	var publicationWorkerDone chan struct{}
	if publisherDB != nil {
		workerCheckCtx, workerCheckCancel := context.WithTimeout(context.Background(), 2*time.Second)
		var workerFunctionsReady bool
		workerCheckErr := db.QueryRow(workerCheckCtx, `
			SELECT
				pg_catalog.to_regclass('public.timetable_publication_schedules') IS NOT NULL
				AND pg_catalog.to_regclass('public.timetable_publications') IS NOT NULL
				AND pg_catalog.to_regprocedure('public.claim_due_timetable_publication_schedules(integer)') IS NOT NULL
				AND pg_catalog.to_regprocedure('public.renew_timetable_publication_schedule_lease(bigint,uuid)') IS NOT NULL
				AND pg_catalog.to_regprocedure('public.retry_timetable_publication_schedule(bigint,uuid,text)') IS NOT NULL
				AND pg_catalog.to_regprocedure('public.complete_timetable_publication_schedule(bigint,uuid,bigint)') IS NOT NULL
				AND pg_catalog.to_regprocedure('public.fail_timetable_publication_schedule(bigint,uuid,text)') IS NOT NULL
		`).Scan(&workerFunctionsReady)
		workerCheckCancel()
		if workerCheckErr != nil {
			log.Printf("Scheduled timetable publication worker is disabled: database worker functions are not ready: %v", workerCheckErr)
		} else if !workerFunctionsReady {
			log.Printf("Scheduled timetable publication worker is disabled: apply the scheduled-publication worker migrations first")
		} else {
			workerCtx, workerCancel := context.WithCancel(context.Background())
			publicationWorkerCancel = workerCancel
			publicationWorkerDone = make(chan struct{})
			go func() {
				defer close(publicationWorkerDone)
				academicRepo.RunTimetablePublicationWorker(workerCtx, func(workerErr error) {
					log.Printf("Scheduled timetable publication worker: %v", workerErr)
				})
			}()
			log.Println("Scheduled timetable publication worker started")
		}
	}

	log.Printf("Starting API in %s mode on port %s", cfg.AppEnv, cfg.AppPort)

	serveErr := serveHTTPUntilShutdown(server, listener, stop, 10*time.Second)
	if publicationWorkerCancel != nil {
		publicationWorkerCancel()
		<-publicationWorkerDone
	}
	if serveErr != nil {
		return serveErr
	}

	log.Println("API server stopped")
	return nil
}
