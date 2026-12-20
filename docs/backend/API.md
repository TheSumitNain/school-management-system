# Backend API Reference

**Current status:** Selected backend APIs are implemented. This is not a complete product API catalogue; check the route registrations and handler tests in `backend/` before relying on an endpoint.

## Authentication and identity

| Method | Path | Purpose |
|---|---|---|
| POST | `/auth/login` | Staff username/password login; administrator MFA flow is enforced. |
| POST | `/auth/refresh` | Refresh-token rotation and replay/family protection. |
| POST | `/auth/logout` | Revoke the supplied refresh-session family. |
| GET | `/auth/me` | Current principal identity; Staff and Platform Admin also receive sorted effective permission keys for UI navigation. |
| POST | `/auth/password/change` | Staff self-service password change. |
| POST | `/auth/platform-admin/password/change` | Platform Admin self-service password change. |
| POST | `/auth/mfa/*` | Administrator TOTP enrollment, verification and recovery workflows; consult source route registrations for exact subpaths. |

## Administrative and school routes

Implemented route groups include:
- Platform-level audit history: `GET /platform/audit-events?limit=50&offset=0` requires `platform.audit.read`, returns only `platform.*` audit actions, and omits raw metadata.
- Platform Admin account lifecycle and school onboarding.
- School staff account listing, creation, update, enable/disable and password reset.
- Staff account creation requires an employee profile in the same transaction: `full_name`, school-unique `employee_code`, `designation`, and exactly one required `mobile_number`, plus the login `username` and `initial_password`. `email` and `joining_date` are optional. The profile is stored separately from login credentials. `GET /school/staff` includes profile fields and `profile_complete`; legacy accounts without profile rows remain visible as incomplete.
- The Staff Directory uses `GET /school/staff?limit=50&offset=0&search=...&employment_status=active&account_status=enabled&profile_status=complete` (the dedicated `GET /school/staff/directory` route accepts the same query contract). The lightweight `GET /school/staff/summary` endpoint returns aggregate `total`, `active_employment`, `login_enabled`, `profile_incomplete`, `active_employment_disabled_login`, `must_change_password`, and `inactive_employment` counts for the authenticated school; it does not return employee rows. `limit` defaults to 50 and accepts 1–100; `offset` defaults to 0 and is capped at 1,000,000. `search` is case-insensitive across username, name, employee code, designation and mobile number (maximum 100 Unicode code points). Optional filters accept `employment_status=active|inactive`, `account_status=enabled|disabled`, and `profile_status=complete|incomplete`. The response contains `staff`, `total`, `limit` and `offset`; rows use stable case-insensitive employee-name/username ordering with user ID as the tie-breaker. Access remains limited to `users.read` and the authenticated school. The legacy unfiltered `GET /school/staff` response remains available to existing overview/report/ID-card consumers.
- `PATCH /school/staff/:principalID` profile updates require the complete editable employee profile fields and an explicit `employment_status` (`active` or `inactive`); omitting status is rejected rather than defaulting an inactive employee to Active. `email` and `joining_date` may be blank/omitted; a supplied joining date must be a valid calendar date no more than one year ahead using the system-wide `Asia/Kolkata` school date. Inactive employment disables the login and revokes sessions; returning employment to Active does not automatically re-enable the login. Explicit account enablement with a temporary password is required after the profile is complete and Active; the database rejects login activation for inactive or profile-incomplete employees.
- Staff account disable and employment inactivation are blocked with HTTP 409 (`staff_has_active_substitutions`) while the employee is the original or substitute teacher on any active substitution dated today or later in `Asia/Kolkata`. School Admins must cancel or reassign those substitutions first. This rule is enforced by the V70 database trigger for both repository operations and direct canonical-principal status changes; past-dated active substitutions do not block disable. The corresponding repository error is `ErrStaffProfileHasActiveSubstitutions`.
- Role, permission, delegation and user-override administration.
- Academic year/class/section/subject and teacher assignment foundations. Section create/update accepts optional `medium` (`hindi` or `english`); section names remain school-defined and independent of medium.
- Student admission/profile and enrollment/promotion/history foundations.
- Student profile sections: optional basic details, address and contact details, guardian relationships, and restricted medical/physical details.
- Assigned-section teacher enrollment roster.

### Student enrollment directory and history

- `GET /school/enrollment-directory` lists the School Admin Student Management enrollment directory. Optional query parameters: `academic_year_id` (positive ID; omitted means all years), `limit` (default 20, allowed 1–100), and `offset` (default 0, non-negative). The response contains `enrollments` plus `pagination: { limit, offset, total }`; rows are ordered by `enrolled_at DESC, id DESC`.
- Access requires `students.read_basic` and the authenticated principal's own school. School Admins receive the enrollment view; Teachers see only enrollments in their active class-incharge or subject-assigned sections. Subject-only Teachers receive the minimal roster projection (student name, roll number, class name and section name), not admission identifiers or student IDs.
- `GET /school/students/:studentID/enrollments` remains the complete per-student enrollment history. It is intentionally not paginated so the profile can show the full academic history. The separate `/school/enrollments` roster endpoint remains available to existing section-roster consumers; do not substitute it for the bounded directory endpoint in Student Management.

- Attendance listing, marking and correction.
- Timetable current-year lookup, period definitions and weekly section schedules.
- Guardian management: mobile number and email are optional but unique within the authenticated school. Duplicate values return HTTP 409 with a field-specific `field_errors.mobile_number` or `field_errors.email_address` message. The message instructs the School Admin to use another contact address or leave that field blank. Guardian names may repeat; blank mobile/email values are allowed. The same checks apply to create and shared-profile update requests. V51 database indexes remain authoritative for concurrent requests.

Class curriculum is section-scoped. Both curriculum read and save require `academic_year_id`, `class_id` and `section_id`; student enrollment curriculum lookup uses the student's exact assigned section and never falls back to another section or a legacy class-level curriculum. Existing pre-section legacy assignments remain readable as historical records. Each section has one current editable curriculum: `GET /school/class-curricula` returns the current active curriculum, and `POST /school/class-curricula` creates it once or updates that same curriculum record in place. Saving an edit does not create a new curriculum version or reassign students. Each subject sends `is_optional` to distinguish compulsory from standalone optional subjects; an optional subject may additionally send `optional_group` to participate in a named group with minimum/maximum student selections. Student enrollment subject-selection endpoints accept only active optional subjects: standalone optional choices are independent, while grouped choices must satisfy that group's bounds. Saving a student's updated choices revokes prior active choice rows and inserts the new current choices; the old rows remain in append-only selection history with `revoked_at` set. Before removing subjects, the frontend calls `POST /school/class-curricula/removal-impact` with the section scope and `subject_ids`; the response returns the exact affected-student count and student identities per subject (optional subjects count active students who selected them; compulsory subjects count active students in the section who are unassigned or assigned to this curriculum). The subsequent save sends `removal_confirmations` containing each subject ID, the reviewed count and the reviewed student IDs. The backend recalculates the exact student set under the curriculum transaction and rejects missing or stale confirmations. Confirmed removal revokes linked active optional-choice rows and soft-deactivates the curriculum subject in the same transaction; both historical records and their snapshots are retained. Removing an optional group converts its subjects to standalone optional choices, preserves their current student choices and deletes the now-empty group. The current curriculum and current-choice views omit revoked/deactivated rows; the normal security audit event records the admin action without storing removed subject details.

Student basic-profile endpoints are `GET/PUT /school/students/:studentID/basic-details`. They expose optional date/place of birth, gender, nationality, religion, social category, EWS status and school registration number. Reads require `students.read_sensitive`; writes require `students.update`. Audit metadata records only field-presence flags, not demographic values. Aadhaar is not collected by this profile.
Student health endpoints are `GET/PUT /school/students/:studentID/medical-details` and `GET/PUT /school/students/:studentID/physical-details`. Reads require `students.read_sensitive`; writes require `students.update`. The medical response includes the current profile plus prior versions; the physical response includes the latest measurement plus the dated measurement history. Physical writes append a new dated record; medical writes preserve the previous version before updating the current profile. Successful reads and writes create audit events; medical/physical values and notes are never copied into audit metadata. These endpoints are available only for the authenticated staff member's own school and do not grant Teacher roles access.

The school-wide workload report is `GET /school/timetable/workload-report?academic_year_id=...` and requires live `timetable.read`. It returns one row per staff profile and scheduled weekday with period count, distinct sections/subjects, and first/last period; staff with no scheduled lessons receive a zero-count row. School Admin scope is limited to the authenticated school; Teachers receive only their own row. The report is factual timetable load only and does not infer working days, availability, free periods or workload limits, and does not include leave or dated substitution coverage.\n\nTimetable routes use `academic_year_id` on list requests. Period writes accept `period_number`, `name`, `starts_at` and `ends_at` (`HH:MM`), plus `is_break`. Entry writes accept `academic_year_id`, `section_id`, `subject_id`, `teacher_principal_id`, `teacher_subject_assignment_id`, `period_id`, `day_of_week` (1 = Monday through 7 = Sunday) and optional `room`. Break periods are defined in the period catalogue and cannot receive class entries. Period definitions cannot overlap within the same school and academic year. Entry writes require an active teacher-subject assignment matching the same school, year, section, subject and teacher. Teacher reads are restricted to the teacher's own scheduled entries. The database enforces unique weekly slots for both section and teacher. If a concurrent write reaches the database conflict guard, `POST /school/timetable/entries` returns HTTP 409 with `code: timetable_teacher_conflict` and guidance to choose another teacher or period, or `code: timetable_section_conflict` and guidance to choose another period. Unknown timetable uniqueness conflicts retain the generic `timetable_slot_conflict` response; clients should refresh before retrying.\n\nVersion-owned periods can be removed only with `DELETE /school/timetable/versions/:versionID/timing-sets/:timingSetID/periods/:periodID?academic_year_id=...` under `timetable.manage`. The target version must still be a draft and the period must belong to that version's timing set. The API returns HTTP 409 (`timetable_period_in_use`) when any timetable allocation references the period or a database foreign-key dependency prevents removal; published versions remain immutable. Successful deletion is audited. The exact route paths, request/response DTOs, permission keys and status codes are defined by the current router and handlers under `backend/internal/`. Do not treat this summary as a substitute for source-level contract verification.


Staff substitution routes are `GET /school/staff-substitutions?from_date=YYYY-MM-DD&to_date=YYYY-MM-DD&staff_principal_id=optional`, `POST /school/staff-substitutions`, and `POST /school/staff-substitutions/:substitutionID/cancel`. Read requires live `staff.substitutions.read`; create/cancel require live `staff.substitutions.manage`. Create accepts `timetable_entry_id`, `original_teacher_principal_id`, `substitute_teacher_principal_id`, `cover_date`, optional `approved_leave_request_id`, and `reason`. A substitution is a dated cover record for one existing recurring timetable entry; the recurring teacher is never rewritten. PostgreSQL validates the date/weekday and original teacher, active original/substitute employment, enabled substitute login, matching active class/subject assignment, no recurring teacher clash, and an optional approved **full-day** leave request for the original teacher/date. Unique database indexes prevent duplicate cover for a class entry and double-booking a substitute in the same period/date; migration V61 first locks the referenced timetable-entry row and then acquires the same teacher/weekday/period advisory lock as recurring timetable writes, before the V60 conflict validation runs; this closes the concurrent create-vs-schedule-write race with consistent lock ordering. Migration V62 validates and row-locks the canonical `auth_principals` record (not only the compatibility `users.status`) and requires an active staff principal. Migration V63 allows completed/past covers to remain immutable history without blocking later recurring timetable edits or weekly-slot reuse; current/future active covers still block those changes. The database preserves immutable snapshots of class, section, subject, teacher names, period and room so historical coverage remains accurate if the recurring entry is edited after cancellation. Cancellation records actor/time and retains history; only active-to-cancelled is permitted, and records cannot be deleted. A timetable entry with substitution history cannot be hard-deleted; active future covers must be cancelled before timetable changes, staff inactivation, substitute login disable or revoking the matching substitute assignment. No leave request is automatically approved. Migrations V60–V63 are additive and must only be applied to ephemeral CI/test databases unless the user explicitly approves a persistent database migration.

## Authorization contract

- Protected requests authenticate the principal and validate the active refresh-session family.
- Effective permissions are loaded live from PostgreSQL.
- Route-level permission middleware is combined with repository/resource checks.
- School ownership, assignment scope and field-level restrictions must be enforced server-side.
- `GET /auth/me.permissions` is a UI hint only; it is not an authorization credential.

## Not yet delivered

The API does not yet represent the complete school product. Examinations, results, the frontend and Parent/Driver Phase 2 workflows remain pending. Parent OTP/SMS delivery is paused.

For implementation status and verification evidence, see [Project Status](../project/STATUS.md). For authorization requirements, see [Phase 1 RBAC](../product/PHASE1-RBAC.md).

The `GET /school/timetable/current-year` endpoint returns the active current academic year to any timetable reader. This allows Teachers, whose standard role does not include `academic_years.read`, to view their current timetable without granting broader academic-year listing access.

### Subject Teacher assignment effective dates (V87)

- `POST /school/teacher-assignments` now requires `effective_from` (`YYYY-MM-DD`) and accepts optional `effective_to` (`YYYY-MM-DD` or `null`). Both dates must fall within the selected Academic Year's saved boundaries; the end date must be on or after the start date.
- `GET /school/teacher-assignments` returns `effective_from` and nullable `effective_to` for each assignment.
- Overlapping active date ranges for the same teacher + section + subject return HTTP 409 with a `teacher_principal_id` field error. Different teachers may co-teach the same subject in the same section.
- The database migration also preserves a compatibility default for older internal callers; the public API requires Effective From explicitly.


### Subject Teacher effective-date enforcement (V88)

- Student roster authorization for Subject Teachers is date-scoped using the school's current Asia/Kolkata date and the assignment's inclusive effective range.
- Weekly timetable entries require an assignment effective today with no Effective To because weekly entries have no calendar occurrence date.
- Substitute-teacher coverage requires a matching Subject Teacher assignment effective on the requested `cover_date`.

### Subject Teacher assignment dependency preview

- `GET /school/teacher-assignments/:assignmentID/dependencies` requires `teacher_assignments.manage` and returns the selected active assignment plus all linked weekly timetable entries in one school-scoped read.
- The response includes day, period, section, subject and room details so the admin can review the complete impact without issuing one request per period.
- The preview is read-only and creates no audit event. It does not distinguish past from future lesson occurrences because weekly timetable entries do not store calendar dates.
- The preview endpoint does not itself end or modify an assignment or timetable entry. Final end/replacement mutation must revalidate dependencies and conflicts transactionally.


## Permanent Class In-charge assignment dates

`POST /school/class-incharge-assignments` requires:
- `academic_year_id` (positive integer)
- `section_id` (positive integer belonging to that Academic Year and school)
- `teacher_principal_id` (eligible active Teaching staff principal in the same school)
- `effective_from` (required `YYYY-MM-DD` date)
- `effective_to` (optional `YYYY-MM-DD` date or null)

Both effective dates are inclusive and must fall within the selected Academic Year's saved `starts_on` / `ends_on` range. Effective To cannot precede Effective From. The response assignment includes `effective_from` and nullable `effective_to`.

A section cannot have overlapping unrevoked permanent Class In-charge date ranges. A successor may begin the calendar day after the previous Effective To. An overlap returns HTTP 409 with a `section_id` field error. Revocation remains one-way and preserves the assignment row and audit history.

`GET /school/class-incharge-assignments` returns effective date fields for both current and historical records. Effective dates also govern the teacher's current student roster and attendance access using the school's Asia/Kolkata date. V89 migration must be applied before deploying this API/UI version.


### Ending permanent academic assignments

- POST /school/teacher-assignments/:assignmentID/end requires teacher_assignments.manage and accepts an inclusive effective_to date in YYYY-MM-DD format.
- POST /school/class-incharge-assignments/:assignmentID/end requires class_incharge_assignments.manage and accepts the same date format.
- Both operations update only an active assignment whose Effective To is still open-ended. The assignment identity and Effective From are immutable; the date cannot be cleared or changed after it is set.
- The date must be within the assignment's Academic Year and cannot precede Effective From. Existing database triggers enforce the range and overlap rules.
- The update and audit event are committed in one transaction. A repeated or stale request does not silently overwrite an existing end date.
- POST /school/teacher-assignments/:assignmentID/end also accepts an optional `resolutions` array. When weekly timetable dependencies exist, every live entry must appear exactly once with either `replacement_assignment_id` (a different, currently effective, open-ended Subject Teacher assignment for the same school/year/section/subject) or `remove: true`.
- Resolving linked entries requires both `teacher_assignments.manage` and `timetable.manage`; ending an assignment with no linked entries requires only `teacher_assignments.manage`.
- When linked weekly entries exist, Effective To must equal today's Asia/Kolkata date. The weekly template has no occurrence dates, so a past/future end cannot be applied safely to its current recurring schedule; date-aware future timetable scheduling remains a later phase.
- A replacement must be a different active Teaching teacher's assignment that is effective today and has no Effective To.
- The repository locks the assignment and live timetable rows, compares the submitted resolution set with the current dependency set, revalidates replacement teacher eligibility and assignment scope, and then updates/deletes each explicitly selected weekly entry. Every timetable mutation has an audit event. The assignment Effective To and its audit event are written in the same transaction.
- Any stale/partial resolution, permission failure, replacement validation failure or timetable slot conflict rolls back the complete operation. Weekly timetable entries have no occurrence dates, so this changes the recurring weekly template; it does not claim to identify historical lesson occurrences.
- Backend integration coverage exercises explicit replacement, explicit removal, incomplete-resolution rejection and transactional rollback. User-run local backend PostgreSQL integration tests and `go vet` passed; frontend/browser validation is tracked in the Academic Assignments specification and project status. PR #8 remains Draft pending the remaining authenticated manual acceptance.


### Permanent Class In-charge replacement

- `POST /school/class-incharge-assignments/:assignmentID/replace` accepts `teacher_principal_id` and `effective_from`.
- The endpoint requires `class_incharge_assignments.manage`. The successor must be a different active Teaching staff member with the system Teacher role in the same school.
- The successor start must be later than the previous assignment's Effective From and within the same Academic Year. The previous assignment is ended on the calendar day immediately before the successor starts.
- The previous end date, successor assignment and both audit events are written in one transaction. A validation, overlap or audit failure rolls back both records.
- Assignment history is retained; the operation does not revoke or delete the previous record.

Scheduled publication management is version-scoped: `POST /school/timetable/versions/:versionID/publication-schedules` accepts `effective_from` (school-local `YYYY-MM-DD`) and a required `reason`; the authenticated actor and academic year are resolved server-side. The backend rechecks publication impact while holding the school timezone lock and school schedule-write mutex, then persists only when the existing publication preview reports no conflicts or operational blockers. A blocked request returns HTTP 409 with `code: timetable_publication_conflict` and the structured impact snapshot. `GET /school/timetable/versions/:versionID/publication-schedules` returns the schedule history for that version. `POST /school/timetable/publication-schedules/:scheduleID/cancel` cancels only a still-`scheduled` job; it returns HTTP 409 with `code: timetable_publication_schedule_not_cancellable` once the worker has moved the job to `processing` or the job has completed. Cancellation is performed by an owner-controlled database function and writes an audit event atomically. The durable background worker and Versions-page schedule/cancellation controls use these endpoints; migrations V140–V142 must be applied before enabling the worker and cancellation action.


Pending auto-publication schedules are also checked against other active pending schedules. Two different draft versions cannot be scheduled for the same school, academic year, immutable publication scope (school default or exact section override), day scope and weekday mask on the same effective date. A collision returns HTTP 409 with `code: timetable_publication_schedule_conflict` and instructs the admin to choose another date or cancel the existing schedule. A database trigger enforces this rule atomically for all schedule inserts, in addition to the repository check under the school schedule-write mutex. Different weekday masks remain separate publication chains. Migration V143 must be applied with V140–V142 before relying on this guard.
