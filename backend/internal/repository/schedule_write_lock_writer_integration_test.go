package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"school-management-system/internal/models"
)

// TestScheduleMutexRepositoryWriterPrefixesPostgresIntegration holds the
// outer school mutex, starts representative real repository writers, and
// observes each transaction waiting on that mutex before it can reach its
// domain/root-row lock or write. Invalid-target probes remain read-only;
// valid profile/account/manual-leave probes mutate only this disposable fixture.
func TestScheduleMutexRepositoryWriterPrefixesPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	repo := newTimetablePublicationIntegrationRepository(t, fixture.ctx, fixture.pool)

	futureCoverDate := time.Now().AddDate(0, 0, 14).Format("2006-01-02")

	var startDate,endDate string
	if err:=fixture.pool.QueryRow(fixture.ctx,`
		SELECT to_char(starts_on,'YYYY-MM-DD'),to_char(ends_on,'YYYY-MM-DD')
		FROM public.academic_years WHERE id=$1 AND school_id=$2
	`,fixture.academicYearID,fixture.schoolID).Scan(&startDate,&endDate);err!=nil {
		t.Fatalf("load schedule writer timetable validity dates: %v",err)
	}
	version, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		AcademicYearID: fixture.academicYearID, ScopeType: "school_default", DayScopeType: "all_week",
		WeekdayMask: 127, Priority: 0, Name: fmt.Sprintf("Mutex matrix version %d", time.Now().UnixNano()),
		StartDate:&startDate,EndDate:&endDate,
	})
	if err != nil { t.Fatalf("create version seed for writer matrix: %v", err) }
	timingSet, err := repo.CreateTimetableTimingSet(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		fixture.academicYearID, version.ID, fmt.Sprintf("Mutex matrix timing %d", time.Now().UnixNano()), 1)
	if err != nil { t.Fatalf("create timing-set seed for writer matrix: %v", err) }
    var teacherRoleID int64
    if err := fixture.pool.QueryRow(fixture.ctx, `
        SELECT id FROM roles
         WHERE school_id=$1 AND principal_type='staff' AND scope_type='school'
           AND role_key='teacher' AND is_system=TRUE
    `, fixture.schoolID).Scan(&teacherRoleID); err != nil {
        t.Fatalf("load school Teacher role for mutex probes: %v", err)
    }
    roleRepo := NewRoleRepository(fixture.pool)
    attendanceRepo := NewStaffAttendanceRepository(fixture.pool)
    joiningDate := time.Now().AddDate(0, 0, -30)
    var manualLeaveRecordID int64
	cases := []struct {
		name    string
		wantSuccess bool
		run     func(context.Context) error
	}{
		{
			name: "timetable period save",
			run: func(ctx context.Context) error {
				_, err := repo.SaveTimetablePeriod(ctx, fixture.adminPrincipalID, fixture.schoolID,
					0, 0, 1, "Mutex probe", "09:00", "09:40", false)
				return err
			},
		},
		{
			name: "timetable entry save",
			run: func(ctx context.Context) error {
				_, err := repo.SaveTimetableEntry(ctx, fixture.adminPrincipalID, fixture.schoolID,
					0, 0, 0, 0, 0, 0, 0, 1, nil)
				return err
			},
		},
		{
			name: "timetable entry delete",
			run: func(ctx context.Context) error {
				return repo.DeleteTimetableEntry(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, 999999999)
			},
		},
		{
			name: "timetable period reorder",
			run: func(ctx context.Context) error {
				_, err := repo.ReorderTimetablePeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 999999999, 999999999, "up")
				return err
			},
		},
        {
            name: "academic year save",
            run: func(ctx context.Context) error {
                _, err := repo.SaveAcademicYear(ctx, fixture.adminPrincipalID, fixture.schoolID,
                    999999999, "Mutex probe academic year", time.Date(2090, 4, 1, 0, 0, 0, 0, time.UTC),
                    time.Date(2091, 3, 31, 0, 0, 0, 0, time.UTC), "planned", false)
                return err
            },
        },
        {
            name: "class save",
            run: func(ctx context.Context) error {
                _, err := repo.SaveClass(ctx, fixture.adminPrincipalID, fixture.schoolID, 999999999,
                    "Mutex Probe Class", 999, true)
                return err
            },
        },
        {
            name: "class deactivation confirmation save",
            run: func(ctx context.Context) error {
                _, err := repo.SaveClassWithDeactivationConfirmation(ctx, fixture.adminPrincipalID,
                    fixture.schoolID, 999999999, "Mutex Probe Class", 999, "expected-impact-fingerprint")
                return err
            },
        },
        {
            name: "section save",
            run: func(ctx context.Context) error {
                _, err := repo.SaveSectionWithMedium(ctx, fixture.adminPrincipalID, fixture.schoolID,
                    999999999, fixture.academicYearID, 999999999, "Mutex Probe Section", nil, 999, true)
                return err
            },
        },
        {
            name: "section deactivation confirmation save",
            run: func(ctx context.Context) error {
                _, err := repo.SaveSectionWithDeactivationConfirmation(ctx, fixture.adminPrincipalID,
                    fixture.schoolID, 999999999, fixture.academicYearID, 999999999,
                    "Mutex Probe Section", nil, 999, "expected-impact-fingerprint")
                return err
            },
        },
        {
            name: "subject save",
            run: func(ctx context.Context) error {
                _, err := repo.SaveSubject(ctx, fixture.adminPrincipalID, fixture.schoolID,
                    999999999, "Mutex Probe Subject", nil, true)
                return err
            },
        },
        {
            name: "subject deactivation confirmation save",
            run: func(ctx context.Context) error {
                _, err := repo.SaveSubjectWithDeactivationConfirmation(ctx, fixture.adminPrincipalID,
                    fixture.schoolID, 999999999, "Mutex Probe Subject", nil, "expected-impact-fingerprint")
                return err
            },
        },
		{
			name: "teacher subject assignment create",
			run: func(ctx context.Context) error {
				_, err := repo.CreateTeacherSubjectAssignmentWithDates(ctx, fixture.adminPrincipalID, fixture.schoolID,
					999999999, 1, 1, fixture.staffPrincipalID, time.Time{}, nil)
				return err
			},
		},
		{
			name: "teacher subject assignment revoke",
			run: func(ctx context.Context) error {
				return repo.RevokeTeacherSubjectAssignment(ctx, fixture.adminPrincipalID, fixture.schoolID, 999999999)
			},
		},
		{
			name: "teacher subject assignment end",
			run: func(ctx context.Context) error {
				return repo.EndTeacherSubjectAssignment(ctx, fixture.adminPrincipalID, fixture.schoolID,
					999999999, time.Now().AddDate(0, 0, 7))
			},
		},
		{
			name: "class in-charge assignment create",
			run: func(ctx context.Context) error {
				_, err := repo.CreateClassInchargeAssignmentWithDates(ctx, fixture.adminPrincipalID, fixture.schoolID,
					fixture.academicYearID, 999999999, 999999999, time.Time{}, nil)
				return err
			},
		},
		{
			name: "class in-charge assignment revoke",
			run: func(ctx context.Context) error {
				return repo.RevokeClassInchargeAssignment(ctx, fixture.adminPrincipalID, fixture.schoolID, 999999999)
			},
		},
		{
			name: "class in-charge assignment replace",
			run: func(ctx context.Context) error {
				_, err := repo.ReplaceClassInchargeAssignment(ctx, fixture.adminPrincipalID, fixture.schoolID,
					999999999, 999999999, time.Now().AddDate(0, 0, 7))
				return err
			},
		},
		{
			name: "class in-charge assignment end",
			run: func(ctx context.Context) error {
				return repo.EndClassInchargeAssignment(ctx, fixture.adminPrincipalID, fixture.schoolID,
					999999999, time.Now().AddDate(0, 0, 7))
			},
		},
		{
			name: "staff substitution uncovered decision",
			run: func(ctx context.Context) error {
				_, err := repo.MarkStaffSubstitutionUncovered(ctx, fixture.adminPrincipalID, fixture.schoolID,
					999999999, futureCoverDate, "Schedule mutex writer-prefix probe")
				return err
			},
		},
		{
			name: "staff substitution create",
			run: func(ctx context.Context) error {
				_, err := repo.CreateStaffSubstitution(ctx, fixture.adminPrincipalID, fixture.schoolID,
					999999999, fixture.adminPrincipalID, fixture.staffPrincipalID,
					futureCoverDate, nil, "Schedule mutex writer-prefix probe")
				return err
			},
		},
		{
			name: "staff substitution cancel",
			run: func(ctx context.Context) error {
				return repo.CancelStaffSubstitution(ctx, fixture.adminPrincipalID, fixture.schoolID, 999999999)
			},
		},
		{
			name: "staff leave request create",
			run: func(ctx context.Context) error {
				_, err := fixture.repo.CreateRequest(ctx, fixture.adminPrincipalID, fixture.schoolID, StaffLeaveRequest{
					StaffPrincipalID: fixture.staffPrincipalID, LeaveTypeID: 999999999,
					StartDate: futureCoverDate, EndDate: futureCoverDate,
					DurationType: "full_day", Reason: "Schedule mutex writer-prefix probe",
				})
				return err
			},
		},
        {
            name: "manual staff leave mark",
            wantSuccess: true,
            run: func(ctx context.Context) error {
                today, err := staffAttendanceToday(ctx, time.Now().UTC())
                if err != nil { return err }
                day, err := time.Parse("2006-01-02", today)
                if err != nil { return err }
                record, err := attendanceRepo.MarkLeave(ctx, fixture.adminPrincipalID, fixture.schoolID,
                    fixture.staffPrincipalID, day, "CL", "full_day", nil, nil)
                if err != nil { return err }
                if record == nil || record.ID == nil {
                    return fmt.Errorf("manual staff leave mark returned no attendance ID")
                }
                manualLeaveRecordID = *record.ID
                return nil
            },
        },
        {
            name: "manual staff leave update",
            wantSuccess: true,
            run: func(ctx context.Context) error {
                if manualLeaveRecordID <= 0 {
                    return fmt.Errorf("manual staff leave mark did not create an attendance record")
                }
                _, err := attendanceRepo.UpdateLeave(ctx, fixture.adminPrincipalID, fixture.schoolID,
                    manualLeaveRecordID, "CL", "full_day", nil, nil)
                return err
            },
        },
		{
			name: "staff leave decision",
			run: func(ctx context.Context) error {
				return fixture.repo.Decide(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, true, nil)
			},
		},
		{
			name: "staff leave cancellation",
			run: func(ctx context.Context) error {
				return fixture.repo.Cancel(ctx, fixture.adminPrincipalID, fixture.schoolID, 999999999)
			},
		},
		{
			name: "teacher assignment end with resolutions",
			run: func(ctx context.Context) error {
				_, err := repo.EndTeacherSubjectAssignmentWithResolutions(ctx, fixture.adminPrincipalID,
					fixture.schoolID, 999999999, time.Now().AddDate(0, 0, 7), nil)
				return err
			},
		},
		{
			name: "staff profile update",
			wantSuccess: true,
			run: func(ctx context.Context) error {
				_, err := NewUserRepository(fixture.pool).UpdateStaffProfile(ctx, fixture.adminPrincipalID,
					fixture.schoolID, fixture.staffPrincipalID, models.StaffProfile{
						StaffType: "non_teaching", EmployeeCode: "MUTEX-PROFILE-TEST",
						FullName: "Mutex Writer Profile", Designation: "Office Staff",
						MobileNumber: "9876543299", EmploymentStatus: "active",
					})
				return err
			},
		},
        {
            name: "staff account onboarding",
            wantSuccess: true,
            run: func(ctx context.Context) error {
                _, err := NewUserRepository(fixture.pool).CreateStaffAccountWithProfile(
                    ctx, fixture.adminPrincipalID, fixture.schoolID,
                    fmt.Sprintf("mutex-onboarding-%d", fixture.schoolID),
                    "mutex-onboarding-password-hash",
                    models.StaffProfile{
                        StaffType: "non_teaching",
                        EmployeeCode: fmt.Sprintf("MUTEX-ONBOARD-%d", fixture.schoolID),
                        FullName: "Mutex Onboarding Probe",
                        Designation: "Office Staff",
                        MobileNumber: "9876543298",
                        JoiningDate: &joiningDate,
                    },
                )
                return err
            },
        },
        {
            name: "teacher role assignment",
            run: func(ctx context.Context) error {
                return roleRepo.AssignStaffRole(ctx, fixture.adminPrincipalID, fixture.schoolID,
                    999999999, teacherRoleID)
            },
        },
        {
            name: "teacher role revocation",
            run: func(ctx context.Context) error {
                return roleRepo.RevokeStaffRole(ctx, fixture.adminPrincipalID, fixture.schoolID,
                    999999999, teacherRoleID)
            },
        },
		{
			name: "staff account disable",
			wantSuccess: true,
			run: func(ctx context.Context) error {
				return NewUserRepository(fixture.pool).DisableStaffAccount(ctx, fixture.adminPrincipalID,
					fixture.schoolID, fixture.staffPrincipalID)
			},
		},
		{
			name: "staff account re-enable",
			wantSuccess: true,
			run: func(ctx context.Context) error {
				return NewUserRepository(fixture.pool).EnableStaffAccount(ctx, fixture.adminPrincipalID,
					fixture.schoolID, fixture.staffPrincipalID, "mutex-writer-reenable-password-hash")
			},
		},
		{
			name: "timetable publication writer",
			run: func(ctx context.Context) error {
				_, err := repo.PublishTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID,
					999999999, PublishTimetableVersionInput{
						EffectiveFrom: time.Now().Format("2006-01-02"),
						Reason: "Schedule mutex writer-prefix probe",
					})
				return err
			},
		},
		{
			name: "timetable version draft create",
			wantSuccess: true,
			run: func(ctx context.Context) error {
				_, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
					AcademicYearID: fixture.academicYearID, ScopeType: "school_default", DayScopeType: "all_week",
					WeekdayMask: 127, Priority: 0, Name: fmt.Sprintf("Mutex writer version %d", time.Now().UnixNano()),
					StartDate:&startDate,EndDate:&endDate,
				})
				return err
			},
		},
		{
			name: "timetable timing set create",
			wantSuccess: true,
			run: func(ctx context.Context) error {
				_, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID,
					version.ID, fmt.Sprintf("Mutex writer timing %d", time.Now().UnixNano()), 2)
				return err
			},
		},
		{
			name: "timetable timing set update",
			wantSuccess: true,
			run: func(ctx context.Context) error {
				_, err := repo.UpdateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID,
					version.ID, timingSet.ID, "Mutex writer timing renamed", 1)
				return err
			},
		},
		{
			name: "timetable version weekday update",
			wantSuccess: true,
			run: func(ctx context.Context) error {
				_, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID,
					version.ID, 1, "working", &timingSet.ID)
				return err
			},
		},
		{
			name: "timetable version timing-set period create",
			wantSuccess: true,
			run: func(ctx context.Context) error {
				_, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0,
					fixture.academicYearID, version.ID, timingSet.ID, 1, "Mutex writer period", "09:00", "09:40", false)
				return err
			},
		},
		{
			name: "timetable version timing-set period update",
			run: func(ctx context.Context) error {
				_, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 999999999,
					fixture.academicYearID, version.ID, timingSet.ID, 1, "Mutex writer period update", "09:00", "09:40", false)
				return err
			},
		},
		{
			name: "timetable version entry create",
			run: func(ctx context.Context) error {
				_, err := repo.SaveTimetableVersionEntry(ctx, fixture.adminPrincipalID, fixture.schoolID, 0,
					fixture.academicYearID, version.ID, 999999999, 999999999, 999999999, 1, nil)
				return err
			},
		},
		{
			name: "timetable version entry delete",
			run: func(ctx context.Context) error {
				return repo.DeleteTimetableVersionEntry(ctx, fixture.adminPrincipalID, fixture.schoolID,
					fixture.academicYearID, version.ID, 999999999)
			},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(fixture.ctx, 15*time.Second)
			defer cancel()

			barrier, err := fixture.pool.Begin(ctx)
			if err != nil {
				t.Fatalf("begin schedule mutex barrier: %v", err)
			}
			defer func() { _ = barrier.Rollback(context.Background()) }()
			if err := lockSchoolScheduleWrite(ctx, barrier, fixture.schoolID); err != nil {
				t.Fatalf("hold school schedule mutex: %v", err)
			}

			result := make(chan error, 1)
			go func() { result <- testCase.run(ctx) }()

			deadline := time.Now().Add(5 * time.Second)
			for {
				waiting, err := countSchoolScheduleWriteMutexWaiters(ctx, fixture.pool, fixture.schoolID)
				if err != nil {
					t.Fatalf("inspect repository writer mutex wait: %v", err)
				}
				if waiting == 1 {
					break
				}
				select {
				case operationErr := <-result:
					t.Fatalf("writer completed before acquiring the held school mutex: %v", operationErr)
				default:
				}
				if time.Now().After(deadline) {
					t.Fatalf("repository writer did not wait on the school mutex; waiters=%d", waiting)
				}
				time.Sleep(10 * time.Millisecond)
			}

			if err := barrier.Commit(ctx); err != nil {
				t.Fatalf("release school schedule mutex: %v", err)
			}

			select {
			case operationErr := <-result:
				if testCase.wantSuccess && operationErr != nil {
					t.Fatalf("valid writer probe failed after mutex release: %v", operationErr)
				}
				if !testCase.wantSuccess && operationErr == nil {
					t.Fatal("invalid/missing-target probe unexpectedly succeeded")
				}
			case <-ctx.Done():
				t.Fatalf("repository writer did not resume after mutex release: %v", ctx.Err())
			}
		})
	}
}
