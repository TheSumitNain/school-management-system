# Staff Leave and Attendance — final synchronization contract

**Status:** Approved product contract; backend implementation in progress.  
**Target branch:** `work`  
**Scope:** Staff Leave Requests, Daily Staff Attendance, Monthly Summary and the future Payroll integration boundary.

This document records the final decisions from Restore Tab Design (4). It supersedes older implementation notes that describe approved leave as informational only. Existing attendance, leave, permissions, responsive behavior, bulk actions and historical correction rules remain in scope and must not be regressed.

## 1. Centrally maintained leave catalogue

The catalogue is system-owned and identical for every school. School Admins cannot add, rename, edit, deactivate or delete entries. New catalogue entries or retirements are introduced centrally and become available consistently across schools.

| Code | Canonical name |
|---|---|
| CL | Casual Leave |
| SL | Sick / Medical Leave |
| EL | Earned Leave |
| SCL | Special Casual Leave |
| CO | Compensatory Off |
| ML | Maternity Leave |
| PL | Paternity Leave |
| CCL | Child Care Leave |
| DL | Duty Leave |
| OL | Other Leave |

Each catalogue item has a permanent system identity. Business records must reference that identity, not a user-editable name or a free-form code. Retired entries remain resolvable for historical records but cannot be selected for new leave entries. The school-level legacy leave-type mutation permission/API must not permit catalogue changes.

Paid/unpaid classification is not decided in Attendance or in the leave-type picker. Payroll will own salary treatment in a future module. Do not infer paid/unpaid from the legacy `is_paid` column.

## 2. Leave duration

Duration is independent of leave type:

- `full_day`
- `half_day`

Half Day is not a leave type. A half-day leave is represented as Attendance status `leave` (UI code `L`) with `duration_type=half_day` and the selected first/second-half session. Full-day leave is also shown as `L`, with `duration_type=full_day`. Actual Half Day duty remains the distinct attendance status `half_day` (UI code `HD`).

A half-day leave request covers exactly one calendar date. Preserve the session and duration for future Payroll calculations.

## 3. One canonical leave record; Attendance is its daily projection

There must not be two independent leave databases.

- A staff leave application creates the canonical leave record in pending state.
- Approval changes that same record to approved and, in the same database transaction, creates the required date-wise Attendance `L` projection rows.
- Rejection creates no Attendance rows.
- A direct Leave mark from Daily Attendance creates a canonical, already-approved/manual leave record and its Attendance projection in one transaction.
- Attendance projection rows retain a permanent reference to the canonical leave record. A multi-day request may be referenced by one projection row per date.
- The request, catalogue identity, duration/session, staff identity, school identity and date relationship must be validated by database constraints/triggers as well as application code.
- A failed projection insert, conflict, or audit insert rolls back the approval/manual entry completely. No partial multi-day attendance is allowed.

A request's approval and the derived daily rows are one atomic operation. Do not create a second leave request when approving an existing application.

## 4. Conflict and correction safety

Before approval or direct manual leave entry, validate the entire date range while holding the appropriate per-school/per-staff transaction lock.

- Never silently overwrite existing `P`, `A`, `HD`, legacy `late`, or another leave entry.
- If any date conflicts, reject the entire approval/manual write and preserve the existing attendance. A pending application remains pending when approval fails.
- Repeated approval or duplicate requests must not create duplicate attendance rows.
- An Attendance row linked to an approved application is a projection, not an independently editable second source of truth. While the canonical request remains approved, its linked date projection is immutable from Attendance: individual P/A/HD edits, bulk marking and direct API writes must reject the date, including past dates. Historical-correction permission never overrides approved leave.
- Approved leave cancellation/revocation is performed only through the Leave workflow. Past approved dates are immutable. Today/future dates may be cancelled with mandatory reason and explicit confirmation. If the request spans past and current/future dates, preserve the past approved portion and cancel only today/future dates.
- Preserve the original request range and audit history. Store cancellation range separately; display the remaining approved range in the register with a Partially Cancelled state and disclose the cancelled range in details/history. Do not hard-delete or rewrite the original application.
- Cancellation and removal of only the eligible date-wise attendance projections must commit atomically with audit events. Do not auto-create P/A rows; cancelled dates become unmarked and available for normal attendance marking.
- Monthly Summary counts one effective status per date: approved leave projection = L; cancelled dates have no synthetic status and remain unmarked until explicitly marked.
- Manual leave entered from Attendance remains a canonical leave record; any permitted current/future cancellation must use the same Leave cancellation workflow and keep both representations consistent.
- Retired catalogue items continue to display on historical requests and attendance details.

## 5. Shared catalogue in both workspaces

Daily Attendance and Leave Requests/Approval consume the same read-only central catalogue and display the same canonical names/order. The Daily Attendance Leave picker keeps the existing compact presentation: CL, SL and EL first, with the remaining fixed types behind See More; Full Day remains the default and Half Day is optional. The Leave Request form uses the same catalogue and duration rules.

Monthly Summary always displays `L` for full- or half-day leave. Details/CSV preserve leave type, duration and session.

## 6. Existing Attendance decisions that remain unchanged

- Daily Register and Monthly Summary remain separate workspaces.
- Individual marking remains P/A/L/HD; historical correction and audit flows remain.
- Bulk actions are only **Mark All Present** and **Mark All Absent**. They apply only to currently unmarked staff; already-marked staff are skipped and never overwritten. Confirmation states target status and eligible count.
- Sunday/holiday dates remain selectable only after an explicit confirmation dialog acknowledging attendance on a Sunday/holiday.
- Search/filter happens before pagination; the roster must support 1,000+ staff without truncation. CSV export remains complete and paginated.
- Daily attendance is school-local (Asia/Kolkata), school-scoped and separate from student attendance.
- Preserve responsive behavior, theme tokens, existing leave/holiday context, drafts/retry behavior, same-day update permissions, historical correction permissions and audit rollback guarantees.

## 7. Migration and implementation guardrails

The implementation must be additive and preserve existing school data. Before writing the migration:

1. Inspect all existing leave requests and attendance rows, including legacy custom leave types.
2. Introduce the global system catalogue with stable IDs and map existing canonical codes without changing historical meaning.
3. Preserve legacy custom-type references for history; do not silently map a custom type to a different canonical type.
4. Add the canonical leave-record reference to attendance with school/staff integrity protection and a safe backfill strategy.
5. Do not make a destructive migration or change a persistent local database without explicit approval.
6. Keep rollback guarded: it must refuse to discard linked leave/attendance history.


### Implementation checkpoint — V76 schema foundation

The following additive files have now been committed on `work`:

- `backend/migrations/000076_add_global_staff_leave_catalogue_and_attendance_links.up.sql`
- Matching guarded down migration.
- `backend/internal/repository/staff_leave_global_catalogue_v76_integration_test.go`

V76 introduces the global ten-entry catalogue with immutable IDs, maps each school's existing canonical type rows to those IDs, keeps legacy/custom rows unmapped rather than rewriting their history, adds a canonical global type reference to leave requests, and adds a school/staff-scoped FK from attendance to its canonical leave request. A database trigger validates linked attendance against an approved request, its date range, type and duration. The new attendance link remains nullable temporarily so existing writers are not broken mid-rollout.

**Not yet implemented in this checkpoint:** approval-to-attendance projection, direct Attendance leave creation of an approved canonical record, mandatory non-null attendance links, correction synchronization, frontend refresh behavior, and complete end-to-end verification. The V76 targeted PostgreSQL integration test passed locally at base checkpoint `4fb018550f182cd84fbbbe97ca33460c92cfb4f1`; the later catalogue-wiring changes and updated assertions still require a fresh local run. Do not run migrations against the persistent application database until the usual backup/restore rehearsal is complete.

## 8. Required verification before calling the page complete

Backend/PostgreSQL integration:
- All ten canonical catalogue items and stable IDs are identical across two schools.
- School Admin API/permission attempts to create, rename, deactivate or delete a type are denied.
- Full-day and half-day requests preserve type, duration and session.
- Approval creates one linked `L` row per covered date; half-day creates one `L` row with half-day duration.
- Direct Attendance leave creates one canonical manual leave record and one linked attendance row.
- Rejection creates no attendance; approval conflict leaves request pending.
- Existing P/A/A/HD/late/leave rows are never overwritten; multi-day conflict rolls back all dates.
- Duplicate/concurrent approval and manual marking cannot create duplicates.
- Audit failure rolls back request status and all projection rows.
- Historical correction updates the canonical record/projection consistently and writes the expected audit event.
- Cross-school references are rejected; historical retired types remain readable.
- Payroll paid/unpaid fields are not used to calculate or imply salary treatment.

Frontend/Playwright:
- Both workspaces show the same catalogue names/order and Full/Half Day choices.
- Approval refreshes Daily Register and Monthly Summary without manual reload.
- Direct leave marking refreshes both workspaces and preserves details.
- Conflict dialogs/toasts explain the exact affected date(s) and do not imply success.
- Existing bulk, pagination, CSV, search/filter, holiday/Sunday confirmation, responsive and draft/retry regressions pass.

**Completion rule:** do not declare Staff Attendance/Leave 100% until the complete migration chain, Go tests, `go vet`, frontend typecheck/build, relevant Playwright suites and authenticated School Admin acceptance all pass on the same code checkpoint.


### Implementation checkpoint — global catalogue wired into backend

The next backend batch is now committed on `work`:

- `StaffLeaveRepository.ListTypes` reads canonical names, codes, stable IDs and active state from `system_staff_leave_types`, joined to the school's compatibility mapping. Legacy school-level name/active edits no longer change the displayed system catalogue.
- The legacy `is_paid` value is no longer exposed as a salary decision; the compatibility field is returned as false and is documented as non-authoritative. Payroll remains responsible for paid/unpaid treatment.
- `SaveType` in the repository now rejects school-level create/update/deactivation regardless of any stale permission grant. The handler already returns forbidden.
- New leave requests must resolve to an active global catalogue entry and persist its stable `system_leave_type_id`. Retired/unmapped legacy types remain historical only and cannot be used for new requests.
- Leave request history resolves canonical names from the global catalogue, falling back to the legacy school type name only for unmapped historical rows.
- Daily Attendance leave-code validation now checks the active global catalogue mapping, not a mutable school-local code row.
- Integration assertions cover permanent global identity on new requests, stable catalogue IDs, payroll boundary, and school-level mutation denial.

**Verification status:** code and tests are committed, but local Go tests/CI for this checkpoint have not yet been run. Approval-to-Attendance projection and direct manual canonical leave creation remain the next implementation batch.


### Implementation checkpoint — approval projects daily Attendance atomically

- `StaffLeaveRepository.Decide` now loads and locks the pending canonical request, validates its active global leave type, and holds the active staff-profile lock while checking the entire date range.
- Approval refuses the whole operation if any date already has an Attendance row. Existing P/A/HD/late/leave entries are never overwritten.
- On successful approval, the same transaction updates the original request to approved, inserts one linked `L` Attendance row per date, and writes request/projection audit events. Any insert or audit failure rolls back the status and every projected day.
- Rejection updates/audits the existing request only and creates no Attendance rows.
- The V76 PostgreSQL integration test now verifies that approval itself creates the linked Attendance projection; it no longer manually inserts the expected row.

**Verification status:** on commit `461ce0164b8ab7d182f3cf99f80201ed89eec0c4`, the targeted PostgreSQL integration tests passed, `go test ./...` passed, and `go vet ./...` passed locally. The integration test verifies approval-generated linked Attendance projection. Manual Attendance leave entry still needs a canonical approved request, and half-day manual entry must capture first/second-half session before that path can be safely wired.


### Implementation checkpoint — direct Daily Attendance leave now creates canonical records

The next backend implementation batch is committed on `work`:

- Direct Daily Attendance Leave marking now creates an already-approved canonical `staff_leave_requests` row and its linked `staff_attendance_records` projection inside one transaction.
- It resolves the school compatibility type and stable global catalogue ID, checks active catalogue status, serializes against leave-request creation with the per-school/staff advisory lock, and rejects overlap with pending or approved leave requests.
- The attendance row references the canonical request through `leave_request_id`; the database trigger validates the approved request, school/staff, date, type and duration.
- Both the canonical manual leave and attendance projection write audit events in the same transaction. An attendance insert or either audit failure rolls the whole operation back.
- Half-day manual Leave now requires `half_day_session=first_half|second_half`. Full-day requests clear the session. The session and canonical request ID are included in Daily Attendance records and Monthly Summary detail JSON.
- The service-level tests cover required/valid/invalid half-day session handling. The V76 PostgreSQL integration test now exercises a manual half-day Leave, checks the approved canonical request and linked Attendance metadata, and checks duplicate manual leave rejection.

**Not yet complete:** this is a backend implementation checkpoint, not a verified release. Historical `UpdateLeave` and conversion from linked Leave to P/A/HD still need canonical request/projection synchronization. Frontend payload and display wiring, audit-failure rollback integration, full local backend tests, frontend typecheck/build, Playwright and authenticated acceptance are also pending. Do not enforce non-null `leave_request_id` until every write/correction path has been migrated and legacy rows reconciled.




### Product decision update — approved leave immutability and partial cancellation (2026-12-04)

The following product rules supersede any earlier implementation checkpoint below that permits converting a linked approved Leave attendance row to P/A/HD or correcting a past approved leave date:

- A past approved leave date is immutable. Attendance cannot change it to Present, Absent or another status, even when the actor has `staff.attendance.correct_past`.
- Attendance P/A/HD writes must reject any date covered by an active approved leave request. This applies to individual marking, bulk marking and direct API calls.
- Approved leave may be cancelled/revoked only for today and future dates, through Leave management, with mandatory reason, explicit confirmation and append-only audit.
- For a request spanning past and today/future dates, preserve the original request and past approved dates; record the cancelled current/future range separately. Show the effective remaining approved range in the list and the original/cancelled ranges in details/history.
- Cancellation must atomically remove only the cancelled date projections. It must not create synthetic P/A rows. Cancelled dates become unmarked and eligible for subsequent attendance marking.
- Monthly Summary counts only the effective date-wise attendance projection; an approved leave date counts as L once, and cancelled dates count only if subsequently marked.
- This decision requires a coordinated schema/API/repository/service/UI/test change. Do not claim implementation complete until migration backup/restore rehearsal, PostgreSQL integration tests, Go tests/vet, frontend typecheck/build, Playwright and authenticated acceptance pass.

### Implementation checkpoint — canonical manual Leave and correction synchronization

The current `work` branch now contains the next backend and frontend implementation batch:

- Daily Attendance manual Leave creates an approved canonical `staff_leave_requests` record and its linked `L` attendance projection in one transaction. Both writes and both audit events roll back together on failure.
- Half-day Leave requires an explicit `first_half` or `second_half` session through the handler/service/repository path. The Attendance workspace sends the session and displays it in the daily/monthly detail and CSV output. Full-day Leave clears the session.
- Editing a one-day linked Leave updates the same canonical request and attendance projection atomically. Converting a one-day linked Leave to P/A/HD cancels the canonical request and detaches the attendance row in the same transaction, with audit events.
- A single-day Attendance correction is deliberately rejected for a multi-day approved request. The request and every daily projection remain unchanged; the user must correct/cancel the full request in Leave management. This avoids silently splitting an approved multi-day request.
- V79 widens the session column to fit `second_half`; V80 permits future-dated Attendance rows only when they are valid projections of an approved canonical Leave request. Ordinary attendance writes remain restricted to today/past.
- Integration coverage now includes manual half-day canonical creation, linked one-day corrections, conversion to non-leave attendance, duplicate conflict, audit-failure rollback, and protection against partial multi-day corrections.

**Verification status:** implementation and regression tests are present on `work` through commit `e9eb3097a94fcdeccda1f340f7418ccf5845e8d2`. The latest commit fixes PostgreSQL audit-failure test trigger setup. This checkpoint has not yet been freshly verified by the user on their local database after these commits. Run the targeted V76 PostgreSQL integration tests, full backend tests and vet, then frontend typecheck/build and the relevant Playwright suites. Do not mark the Attendance/Leave page complete until those results and authenticated acceptance are clean.

**Still intentionally pending:** enforcing a non-null `leave_request_id` for every newly written Leave attendance row (after checking all legacy writers and reconciling historical unlinked rows), a full multi-day request correction/cancellation UI, and the earlier four Daily Attendance Playwright failures (monthly detail count, responsive overflow assertion, and the two custom date-picker test interactions). Do not silently bypass those failures or weaken their assertions without inspecting the UI behavior.


### Implementation checkpoint — approved leave partial cancellation (V86)

The current `work` branch contains the first coordinated implementation of approved leave cancellation:

- V86 preserves the original `start_date` and `end_date`, stores the cancelled suffix, mandatory reason, actor and timestamp, and exposes a generated `effective_end_date`.
- A request crossing today remains canonically approved for its historical portion and is exposed to the UI as `partially_cancelled`. A request starting today or later becomes fully `cancelled`; a past-only request cannot be cancelled.
- The cancellation transaction takes the per-school/staff leave-timeline advisory lock, updates cancellation metadata, removes only linked Attendance projections from today onward, writes projection-removal and request audit events, and commits atomically.
- No synthetic Present/Absent rows are created. The released dates become eligible for ordinary attendance marking.
- Request list date filters, Attendance leave context, monthly CSV context, Attendance conflict checks and the substitute-on-approved-leave database guard use the effective approved range. Full cancellation history remains searchable against the original range.
- The UI now asks for a mandatory cancellation reason, confirms the current/future range, displays the effective remaining range and discloses the original/cancelled ranges plus actor, timestamp and reason in details.
- The V86 down migration refuses to run after any approved cancellation has been recorded, because dropping its metadata would reactivate cancelled dates or erase the audit history.

**Verification status:** code and integration/UI regression coverage have been added on `work`, but the user has not yet run V86 against the local PostgreSQL test database. Do not apply this migration to the persistent application database before the usual backup/restore rehearsal. Run the focused cancellation integration test, the full backend tests and vet, frontend typecheck/build, and the leave/attendance Playwright suites before considering this batch verified.
