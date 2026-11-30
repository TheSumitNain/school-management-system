package repository

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestGlobalStaffLeaveCatalogueAndCanonicalAttendanceLinkPostgresIntegration(t *testing.T) {
	f := newStaffLeaveIntegrationFixture(t)

	var catalogueCount int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM system_staff_leave_types`).Scan(&catalogueCount); err != nil {
		t.Fatalf("count global staff leave catalogue: %v", err)
	}
	if catalogueCount != 10 {
		t.Fatalf("global catalogue count=%d want=10", catalogueCount)
	}

	var schoolTypeCount, mappedTypeCount int
	if err := f.pool.QueryRow(f.ctx, `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE system_leave_type_id IS NOT NULL)
		FROM staff_leave_types WHERE school_id=$1
	`, f.schoolID).Scan(&schoolTypeCount, &mappedTypeCount); err != nil {
		t.Fatalf("count school leave types and global mappings: %v", err)
	}
	if schoolTypeCount < 10 || mappedTypeCount != 10 {
		t.Fatalf("school catalogue rows=%d mapped=%d; want at least 10 rows and exactly 10 canonical mappings", schoolTypeCount, mappedTypeCount)
	}

	var clID int64
	if err := f.pool.QueryRow(f.ctx, `SELECT id FROM system_staff_leave_types WHERE code='CL'`).Scan(&clID); err != nil {
		t.Fatalf("load permanent CL catalogue ID: %v", err)
	}
	var mappedCL int64
	if err := f.pool.QueryRow(f.ctx, `
		SELECT system_leave_type_id FROM staff_leave_types
		WHERE school_id=$1 AND system_code='CL'
	`, f.schoolID).Scan(&mappedCL); err != nil {
		t.Fatalf("load school CL mapping: %v", err)
	}
	if mappedCL != clID {
		t.Fatalf("school CL global ID=%d want stable catalogue ID=%d", mappedCL, clID)
	}

	if _, err := f.pool.Exec(f.ctx, `UPDATE system_staff_leave_types SET name='School Custom Rename' WHERE code='CL'`); err == nil {
		t.Fatal("direct mutation of system-owned leave catalogue unexpectedly succeeded")
	}

	var canonicalTypeID int64
	if err := f.pool.QueryRow(f.ctx, `
		SELECT id FROM staff_leave_types WHERE school_id=$1 AND system_code='CL'
	`, f.schoolID).Scan(&canonicalTypeID); err != nil {
		t.Fatalf("load school CL compatibility ID: %v", err)
	}
	day := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	request, err := f.repo.CreateRequest(f.ctx, f.adminPrincipalID, f.schoolID, StaffLeaveRequest{
		StaffPrincipalID: f.staffPrincipalID,
		LeaveTypeID: canonicalTypeID,
		StartDate: day,
		EndDate: day,
		DurationType: "full_day",
		Reason: "Canonical attendance link integration",
	})
	if err != nil {
		t.Fatalf("create canonical CL leave request: %v", err)
	}
	if err := f.repo.Decide(f.ctx, f.adminPrincipalID, f.schoolID, request.ID, true, nil); err != nil {
		t.Fatalf("approve canonical CL leave request: %v", err)
	}

	_, err = f.pool.Exec(f.ctx, `
		INSERT INTO staff_attendance_records
			(school_id,staff_principal_id,attendance_date,status,leave_type_code,
			 leave_duration_type,leave_request_id,marked_by_principal_id,updated_by_principal_id)
		VALUES ($1,$2,$3::date,'leave','CL','full_day',$4,$5,$5)
	`, f.schoolID, f.staffPrincipalID, day, request.ID, f.adminPrincipalID)
	if err != nil {
		t.Fatalf("insert matching attendance projection linked to approved leave: %v", err)
	}

	_, err = f.pool.Exec(f.ctx, `
		INSERT INTO staff_attendance_records
			(school_id,staff_principal_id,attendance_date,status,leave_type_code,
			 leave_duration_type,leave_request_id,marked_by_principal_id,updated_by_principal_id)
		VALUES ($1,$2,$3::date,'leave','SL','full_day',$4,$5,$5)
	`, f.schoolID, f.staffPrincipalID, time.Now().AddDate(0, 0, -2).Format("2006-01-02"), request.ID, f.adminPrincipalID)
	if err == nil {
		t.Fatal("attendance projection with mismatched leave type unexpectedly succeeded")
	}

	var linkedCount int
	if err := f.pool.QueryRow(f.ctx, `
		SELECT COUNT(*) FROM staff_attendance_records WHERE leave_request_id=$1
	`, request.ID).Scan(&linkedCount); err != nil {
		t.Fatalf("count canonical attendance links: %v", err)
	}
	if linkedCount != 1 {
		t.Fatalf("canonical leave attendance links=%d want=1", linkedCount)
	}

	// A linked attendance projection cannot outlive or be detached from its canonical request.
	if _, err := f.pool.Exec(f.ctx, `DELETE FROM staff_leave_requests WHERE id=$1 AND school_id=$2`, request.ID, f.schoolID); err == nil {
		t.Fatal("deleting a leave request referenced by attendance unexpectedly succeeded")
	} else {
		var pgErr *pgx.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
			t.Fatalf("delete referenced canonical leave request error=%v; want FK violation", err)
		}
	}
}
