package repository

import (
 "context"
 "errors"
 "testing"
 "time"

 "school-management-system/internal/models"
)

func TestStaffLeaveHolidayV59SchemaAndPermissionsPostgresIntegration(t *testing.T) {
 _,pool,userID:=newPostgresIntegrationRepository(t)
 ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
 var ready bool
 err:=pool.QueryRow(ctx,`
 SELECT to_regclass('public.staff_leave_types') IS NOT NULL
 AND to_regclass('public.staff_leave_requests') IS NOT NULL
 AND to_regclass('public.school_holidays') IS NOT NULL
 AND EXISTS(SELECT 1 FROM pg_trigger WHERE tgname='trg_zz_grant_staff_leave_holiday_permissions' AND NOT tgisinternal)
 AND (SELECT COUNT(*)=6 FROM public.permissions WHERE permission_key=ANY(ARRAY[
 'staff.leave.read','staff.leave.manage_types','staff.leave.manage_requests','staff.leave.decide',
 'staff.holidays.read','staff.holidays.manage']::text[]) AND scope_type='school' AND is_delegable=FALSE AND is_active=TRUE)
 AND EXISTS(
  SELECT 1 FROM public.users u JOIN public.roles r ON r.school_id=u.school_id AND r.role_key='school_admin'
  JOIN public.role_permissions rp ON rp.role_id=r.id JOIN public.permissions p ON p.id=rp.permission_id
  WHERE u.id=$1 AND p.permission_key='staff.leave.read' AND r.is_system=TRUE
 )
 AND EXISTS(SELECT 1 FROM pg_constraint WHERE conname='fk_staff_leave_request_staff_school')
 AND EXISTS(SELECT 1 FROM pg_constraint WHERE conname='fk_staff_leave_request_type_school')
 `,userID).Scan(&ready)
 if err!=nil{t.Fatalf("inspect V59 staff leave/holiday schema: %v",err)}
 if !ready{t.Fatal("V59 leave/holiday tables, constraints, six non-delegable permissions, or School Admin grants are missing")}
 var granted int
 if err:=pool.QueryRow(ctx,`SELECT COUNT(*)::integer FROM public.users u JOIN public.roles r ON r.school_id=u.school_id AND r.role_key='school_admin' AND r.is_system=TRUE JOIN public.role_permissions rp ON rp.role_id=r.id JOIN public.permissions p ON p.id=rp.permission_id WHERE u.id=$1 AND p.permission_key IN ('staff.leave.read','staff.leave.manage_requests','staff.leave.decide','staff.holidays.read','staff.holidays.manage')`,userID).Scan(&granted);err!=nil{t.Fatalf("count V59 permission grants: %v",err)}
 if granted!=5{t.Fatalf("V59/V77 grants=%d want=5 readable/manageable leave and holiday grants (leave-type mutation excluded)",granted)}
 var legacyMutationGrants int
 if err:=pool.QueryRow(ctx,`SELECT COUNT(*)::integer FROM public.users u JOIN public.roles r ON r.school_id=u.school_id AND r.role_key='school_admin' AND r.is_system=TRUE JOIN public.role_permissions rp ON rp.role_id=r.id JOIN public.permissions p ON p.id=rp.permission_id WHERE u.id=$1 AND p.permission_key='staff.leave.manage_types'`,userID).Scan(&legacyMutationGrants);err!=nil{t.Fatalf("count obsolete leave-type mutation grants: %v",err)}
 if legacyMutationGrants!=0{t.Fatalf("School Admin still has %d obsolete leave-type mutation grants",legacyMutationGrants)}
}


func TestStaffLeaveCatalogueIsSystemManagedAndSharedPostgresIntegration(t *testing.T) {
    _, pool, userID := newPostgresIntegrationRepository(t)
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()

    var principalID, schoolID int64
    if err := pool.QueryRow(ctx, `SELECT principal_id, school_id FROM users WHERE id=$1`, userID).Scan(&principalID, &schoolID); err != nil {
        t.Fatalf("load School Admin principal: %v", err)
    }
    var adminRoleID int64
    if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND role_key='school_admin' AND scope_type='school' AND principal_type='staff' AND is_system=TRUE`, schoolID).Scan(&adminRoleID); err != nil {
        t.Fatalf("load School Admin system role: %v", err)
    }
    platformAdminID := ensurePlatformAdminLifecycleActor(t, pool)
    if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)`, principalID, adminRoleID, platformAdminID); err != nil {
        t.Fatalf("assign School Admin role to test principal: %v", err)
    }
    principal := &models.AuthPrincipal{ID: principalID, Type: "staff", SchoolID: schoolID}

    effective, err := loadEffectivePermissions(ctx, pool, principal)
    if err != nil {
        t.Fatalf("load effective permissions: %v", err)
    }
    hasAttendanceRead := false
    for _, permission := range effective {
        if permission == "staff.attendance.read" {
            hasAttendanceRead = true
        }
        if permission == "staff.leave.manage_types" {
            t.Fatal("school principal must not receive the legacy leave-type mutation permission")
        }
    }
    if !hasAttendanceRead {
        t.Fatal("School Admin should retain staff.attendance.read")
    }

    schoolPermissions, err := NewRoleRepository(pool).ListSchoolPermissions(ctx)
    if err != nil {
        t.Fatalf("list school permissions: %v", err)
    }
    for _, permission := range schoolPermissions {
        if permission.Key == "staff.leave.manage_types" {
            t.Fatal("school permission catalogue must not expose leave-type mutation")
        }
    }

    leaveRepo := NewStaffLeaveRepository(pool)
    types, err := leaveRepo.ListTypes(ctx, principalID, schoolID)
    if err != nil {
        t.Fatalf("list system leave catalogue: %v", err)
    }
    expectedCodes := []string{"CL", "SL", "EL", "SCL", "CO", "ML", "PL", "CCL", "DL", "OL"}
    if len(types) != len(expectedCodes) {
        t.Fatalf("system leave catalogue length=%d want=%d", len(types), len(expectedCodes))
    }
    for i, code := range expectedCodes {
        if types[i].Code != code || !types[i].IsActive || types[i].SystemLeaveTypeID <= 0 {
            t.Fatalf("catalogue item %d=%+v want code=%s active=true with permanent global identity", i, types[i], code)
        }
        if types[i].IsPaid {
            t.Fatalf("catalogue item %s must not infer salary treatment from the legacy is_paid column", code)
        }
    }

    // Old school-level edits must not change the system catalogue presented to users.
    if _, err := pool.Exec(ctx, `UPDATE staff_leave_types SET name='Legacy Renamed Leave',is_active=FALSE,updated_by_principal_id=$2,updated_at=NOW() WHERE school_id=$1 AND system_code='CL'`, schoolID, principalID); err != nil {
        t.Fatalf("simulate legacy leave-type edit: %v", err)
    }
    types, err = leaveRepo.ListTypes(ctx, principalID, schoolID)
    if err != nil {
        t.Fatalf("reload canonical system leave catalogue: %v", err)
    }
    if len(types) != len(expectedCodes) || types[0].Code != "CL" || types[0].Name != "Casual Leave" || !types[0].IsActive {
        t.Fatalf("legacy rename/deactivation changed the system catalogue: first=%+v total=%d", types[0], len(types))
    }

    if _, err := leaveRepo.SaveType(ctx, principalID, schoolID, 0, StaffLeaveType{Name: "Custom School Leave", IsActive: true}); !errors.Is(err, ErrStaffLeaveAccessDenied) {
        t.Fatalf("school leave-type mutation error=%v want ErrStaffLeaveAccessDenied", err)
    }

    tx, err := pool.Begin(ctx)
    if err != nil {
        t.Fatalf("begin leave catalogue validation transaction: %v", err)
    }
    defer func() { _ = tx.Rollback(ctx) }()
    if err := ensureStaffLeaveTypeForSchool(ctx, tx, schoolID, "CL"); err != nil {
        t.Fatalf("fixed CL code should be valid for the school: %v", err)
    }
    if err := ensureStaffLeaveTypeForSchool(ctx, tx, schoolID, "CUSTOM"); !errors.Is(err, ErrInvalidStaffAttendance) {
        t.Fatalf("custom leave code error=%v want ErrInvalidStaffAttendance", err)
    }
}
