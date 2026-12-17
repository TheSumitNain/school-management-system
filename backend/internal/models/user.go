package models

import "time"

type StaffProfile struct {
    StaffType string
    EmployeeCode string
    FullName string
    Designation string
    MobileNumber string
    Email string
    JoiningDate *time.Time
    EmploymentEndDate *time.Time
    EmploymentEndReason string
    EmploymentStatus string
}

type User struct {
    StaffType string `json:"staff_type"`
    EmployeeCode string `json:"employee_code"`
    FullName string `json:"full_name"`
    Designation string `json:"designation"`
    MobileNumber string `json:"mobile_number"`
    Email string `json:"email"`
    JoiningDate *time.Time `json:"joining_date"`
    EmploymentEndDate *time.Time `json:"employment_end_date"`
    EmploymentEndReason string `json:"employment_end_reason"`
    EmploymentStatus string `json:"employment_status"`
    ProfileComplete bool `json:"profile_complete"`
    ProtectedSchoolAdmin bool `json:"protected_school_admin"`
	ID           int64     `json:"id"`
	PrincipalID  int64     `json:"-"`
	SchoolID     int64     `json:"school_id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	Status       string    `json:"status"`
	MustChangePassword bool `json:"must_change_password"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}


type StaffDirectoryFilter struct {
	Search string
	StaffType string
	EmploymentStatus string
	AccountStatus string
	ProfileStatus string
	Limit int
	Offset int
}

type StaffDirectoryPage struct {
	Staff []User
	Total int64
	Limit int
	Offset int
}

type StaffDirectorySummary struct {
	Total int64 `json:"total"`
	ActiveEmployment int64 `json:"active_employment"`
	LoginEnabled int64 `json:"login_enabled"`
	ProfileIncomplete int64 `json:"profile_incomplete"`
	ActiveEmploymentDisabledLogin int64 `json:"active_employment_disabled_login"`
	MustChangePassword int64 `json:"must_change_password"`
	InactiveEmployment int64 `json:"inactive_employment"`
}
