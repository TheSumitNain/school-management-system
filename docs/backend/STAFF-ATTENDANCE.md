## 2026-11-29 — individual marking, resilient drafts and compact batch confirmation

- The daily register now offers a direct Mark action for an unmarked employee, independent of the shared batch submit. The batch action remains available for mixed per-employee statuses.
- The default P/A/L/HD controls include Reset, which clears unsaved visible-row status and remark drafts for the selected date without changing saved records.
- Batch Submit is visually compact; its confirmation describes the selected date, exact number of unmarked employees and per-status counts before the atomic write.
- Unsaved drafts are stored in localStorage scoped to the signed-in principal identity. Failed writes leave drafts intact; successful single, update or batch writes clear only the corresponding entries.
- Playwright regression now exercises direct individual marking as well as one-person filtered batch marking, and waits for server-filtered results before asserting the action.
- No database migration or persistent school-data change.

## 2026-11-27 — 1,001+ staff pagination and complete-export verification

- Daily Attendance browser coverage now traverses a 1,001-employee roster through all 21 UI pages (50 rows per page), verifies the final employee and confirms bulk marking remains scoped to the visible final page.
- Monthly Attendance CSV browser coverage exports 1,001 staff across all 11 API pages (100 rows per export page), verifies exact offsets, the final employee, the UTF-8 BOM and all 2,003 CSV lines (header plus one summary and one entry per employee).
- A real PostgreSQL integration test inserts 1,001 additional staff profiles and walks every Daily and Monthly page at the 100-row API limit. It asserts exact totals (1,004 including the fixture's three staff profiles), expected page lengths, and no missing or duplicate principal IDs.
- The 1,000-record bulk-mark limit remains an API request-size safety ceiling; it is not a roster-size or attendance-history limit. The School Admin UI continues to bulk-mark only the visible, unmarked page (50 rows by default) after count confirmation.
- Frontend CI [45947477220](https://github.com/TheSumitNain/school-management-system/actions/runs/45947477220) **PASS**: TypeScript, Vite production build, design-token check and **182 Playwright tests passed**.
- Backend CI [45947590210](https://github.com/TheSumitNain/school-management-system/actions/runs/45947590210) **PASS**: full migration chain, Go tests including PostgreSQL integration and `go vet ./...`.
- No production schema or persistent school data changed. Verification commits remain on `work`; `main` is untouched. Automated technical verification is complete for this scale batch; authenticated School Admin/manual acceptance remains required before declaring the Attendance page 100% complete.

---

## 2026-11-29 — mixed-status attendance batch

- The Daily register top P/A/L/HD selection sets a default status for unmarked staff on the current page. Each unmarked employee can override that default in their own row.
- Each unmarked row has an individual Mark action; the compact shared Submit action sends per-employee status and optional remark entries to the bulk endpoint. Previously marked records are excluded and continue to use the separately permission-gated Update action.
- Mixed batches validate 1–1,000 unique staff principals, use authenticated school context, lock active staff profiles in stable principal-ID order, and insert every attendance row plus its audit event in one transaction. Any invalid target, duplicate attendance date, or audit failure rolls back the entire batch.
- Legacy homogeneous bulk payloads remain supported. New UI requests use `entries: [{ staff_principal_id, status, remarks? }]`.
- Service/handler tests cover mixed payload validation; PostgreSQL tests cover mixed status persistence, per-record audit, remarks and audit-failure rollback. Playwright covers row overrides and exclusion of already-marked staff.

## 2026-11-26 — employment lifecycle serialization and bounded bulk-write performance

- Single and bulk attendance writes now take shared locks on all target active staff profiles, in ascending principal-ID order, until the attendance rows and audit events commit. Concurrent employment inactivation therefore either completes first (and the attendance write is rejected) or waits until an already-started attendance transaction commits; bulk lock ordering avoids deadlocks between overlapping target sets.
- Leave request creation applies the same shared profile-row lock, so a new request cannot be created after employment inactivation has won the race. Existing approved/pending leave history remains intact.
- Bulk attendance now inserts all target rows and their per-record audit events with one PostgreSQL data-modifying CTE instead of issuing one insert and one audit round trip per employee. The transaction remains all-or-nothing; any constraint or audit failure rolls back the complete batch.
- The 1,000-record maximum is an API safety ceiling, not the default batch size or a requirement to mark 1,000 people at once. The School Admin UI still limits bulk marking to the explicitly selected visible, unmarked employees and confirms the exact count before submission.
- New PostgreSQL integration coverage exercises single/bulk attendance and leave-request races against an uncommitted employment-inactivation transaction, plus a full 1,000-record attendance batch with exactly 1,000 audit events.
- Backend CI is required to pass the complete migration chain, Go/PostgreSQL integration suite and go vet before this batch is considered verified. No schema migration or persistent school-data change is introduced.

---

## 2026-11-26 — Staff directory and attendance read snapshots hardened

- Staff Directory page counts and page rows now run in one read-only repeatable-read transaction for pool-backed requests. The directory summary's authorization and aggregate query also share one snapshot. Caller-owned transactions retain their existing isolation.
- Staff Attendance Daily and Monthly totals and rows now use the same read-only repeatable-read pattern for pool-backed requests, preventing page totals from drifting away from returned rows while attendance is being marked or corrected.
- Monthly Attendance CSV export now requires valid pagination metadata on the first and every subsequent page, verifies page size/offset/total/row count and unique staff identities, and refuses to create a CSV if metadata is missing or any page is incomplete. Playwright covers 101 staff across two export pages and verifies missing metadata produces no download; frontend CI [45825300711](https://github.com/TheSumitNain/school-management-system/actions/runs/45825300711) **PASS** with 154 tests.
- Backend CI [45827227688](https://github.com/TheSumitNain/school-management-system/actions/runs/45827227688) **PASS** on `ec0825d386889bbc84bd4a243f0d58fe2ced6881`: full migrations, Go/PostgreSQL integration tests and `go vet`.
- Frontend CI [45825300711](https://github.com/TheSumitNain/school-management-system/actions/runs/45825300711) **PASS** on the preceding frontend checkpoint: TypeScript, Vite production build and 154 Playwright tests.
- No schema migration or persistent school-data change. Changes remain on `work`; `main` remains untouched.

---

## 2026-11-26 — Staff Attendance global filters and consistent pagination verified

- Daily Attendance now applies employee search (name, employee code, designation) and status filters on the server before pagination. Supported status filters are all, unmarked, present, absent, late and half-day; search is trimmed and bounded to 100 Unicode code points.
- Daily and Monthly count/page queries are read in one read-only repeatable-read transaction for pool-backed requests, so the total cannot disagree with returned rows because an attendance mark changed between separate queries. Caller-owned transactions retain their existing isolation.
- Daily and Monthly pagination remain bounded (default 50, maximum 100). Bulk marking is still limited to visible, unmarked employees on the current page and remains atomic.
- PostgreSQL integration and service/handler tests cover search/status filtering, filter validation and exact filtered totals. Playwright now verifies that searching for a staff member beyond the first 50-row page returns that employee, and that status filters update the filtered total before pagination.
- Backend CI [45825300901](https://github.com/TheSumitNain/school-management-system/actions/runs/45825300901) **PASS** on `c78032b27df34672e7e7cc0d258cc8ce90b78917`: full migrations, Go/PostgreSQL integration tests and `go vet`. Frontend CI [45825300711](https://github.com/TheSumitNain/school-management-system/actions/runs/45825300711) **PASS** on the same checkpoint: TypeScript, Vite production build and **154 Playwright tests passed**.
- No schema migration or persistent school-data change. Changes remain on `work`; `main` remains untouched.

---


## 2026-11-25 — bulk attendance HTTP, service validation and concurrency verification

- Backend CI [45598938508](https://github.com/TheSumitNain/school-management-system/actions/runs/45598938508) **PASS**: bulk HTTP handler tests verify authenticated principal/school context, payload forwarding, created-count response, invalid-date rejection before service invocation, and unauthenticated rejection.
- Backend CI [45599478011](https://github.com/TheSumitNain/school-management-system/actions/runs/45599478011) **PASS** on `41851e988b17bd90a32c9cf623913aa61556ae28`: ephemeral PostgreSQL migrations, full Go suite including integration tests, and `go vet`.
- New service tests verify invalid actor/school, status, remarks, empty/duplicate/non-positive IDs, the 1,000-record maximum, and acceptance at the maximum batch size.
- New PostgreSQL concurrency regression starts two simultaneous bulk requests for the same staff/date set: exactly one transaction succeeds, the competing transaction returns the attendance conflict, and the final state contains exactly one complete set of attendance records and audit events (no partial losing transaction).
- Regression coverage only; no production behavior, schema, persistent database, or school data changed.

# Staff Attendance — implementation contract

## 2026-11-30 — specific-staff leave marking and fixed catalogue

- Specific-staff manual attendance choices are Present (present), Absent (absent), Half Day (half_day) and Leave (leave). Bulk defaults/actions remain Present or Absent only.
- Selecting Leave opens a compact picker: Casual Leave, Sick/Medical Leave and Earned Leave first; See More reveals the remaining centrally maintained types. Full Day is selected by default; Half Day is optional.
- A leave attendance write stores status=leave, the fixed leave_type_code and leave_duration_type (full_day or half_day). The monthly grid displays L for every leave type/duration; the actual type and duration remain available in record details and CSV.
- The same read-only system catalogue is used by Daily Attendance and Leave Requests/Approval. Attendance readers can fetch it with staff.attendance.read; Leave Requests still require staff.leave.read. Its ten codes and canonical names are returned from the product-maintained list; legacy custom types are excluded from new selections, and legacy school edits/disabled flags cannot rename or hide a system type. School roles cannot create, rename, deactivate or delete leave types. The legacy staff.leave.manage_types grant is ignored at runtime and hidden from the school permission catalogue.
- New attendance writes no longer accept Late. Historical late rows remain readable/filterable/exportable as legacy records; they are not offered as a new marking choice.
- Attendance does not decide Paid/Unpaid treatment or calculate salary. Those rules belong to the separate future Payroll module. Approved leave requests remain separate from manual attendance marks; this batch does not silently create or overwrite attendance when a request is approved.
- No schema migration or persistent school-data change is introduced.

Status: Daily/monthly register, employee search/status filtering, atomic bulk marking, monthly CSV export, and permission-gated approved-leave/school-holiday calendar context are implemented. Automated backend and browser acceptance coverage exists; manual authenticated-school sign-off remains separate.

## Scope

Staff attendance is a separate school-admin workflow. It must not read from, write to, or alter the student `attendance_records` table or student attendance permissions.

- Daily register for active staff in the authenticated school.
- One attendance record per staff principal per school-local calendar date.
- New write statuses: `present`, `absent`, `half_day`, `leave`. Historical `late` records remain readable and filterable but cannot be newly marked.
- Optional remarks, maximum 500 characters.
- Monthly register/summary is derived from the daily records; never store or guess totals.
- Marking is allowed only for the current Asia/Kolkata school date. Historical changes require the dedicated past-correction permission.
- Same-day changes require the same-day update permission.
- Leave attendance stores a fixed leave-type code and full/half-day duration. It does not calculate paid/unpaid treatment, payroll deductions or salary. Approved Leave Request decisions remain informational to Attendance until a separately approved synchronization workflow is implemented.

## Data and tenant isolation

V58 adds `staff_attendance_records` with:
- `school_id` derived only from authenticated context.
- Composite same-school FK to `staff_profiles(principal_id, school_id)`.
- Composite same-school FKs for marker and updater principals.
- Unique `(school_id, staff_principal_id, attendance_date)`.
- Immutable staff identity and append-only audit events for mark/update operations.

The migration is additive. Its down migration refuses to discard any staff attendance record. No persistent/local database may be migrated without explicit user approval.

## Permissions

V58 adds four school-scoped, non-delegable permissions, granted only to each school's School Admin system role:
- `staff.attendance.read`
- `staff.attendance.mark`
- `staff.attendance.update_same_day`
- `staff.attendance.correct_past`

The future-school trigger grants these to the newly provisioned School Admin role after the existing system-role provisioning trigger. Teacher role permissions and the student attendance permission bundle remain unchanged.

Every API operation must re-evaluate effective permissions on the server, including DENY overrides, active principal/user/school state and school scope. Frontend visibility is not authorization.

## API contract

- `GET /school/staff-attendance?date=YYYY-MM-DD&limit=50&offset=0`: active staff roster and that day's attendance state. Optional `search` matches name, employee code or designation across the school roster; optional `status` accepts `all`, `unmarked`, `present`, `absent`, `late` or `half_day`. Daily limit is 1–100 (default 50), offset is 0–1,000,000, and totals reflect the active filters.
- `GET /school/staff-attendance/month?month=YYYY-MM&limit=50&offset=0`: month register with derived per-staff totals and daily entries; pagination is bounded to 1–100 (default 50).
- `POST /school/staff-attendance`: create one daily record. For `status='leave'`, `leave_type_code` and `leave_duration_type` are required; other statuses must not include leave fields. Duplicate staff/date returns conflict, never silently overwrites.
- `POST /school/staff-attendance/bulk`: atomically create records for 1–1000 unique staff principals. Legacy homogeneous payloads remain supported; mixed payloads use per-employee `entries` with `staff_principal_id`, `status` and optional `remarks`. Invalid targets, duplicate attendance dates or audit failures roll back the entire batch.
- `PATCH /school/staff-attendance/:recordID`: update status/remarks under same-day or historical permission. Leave updates require the fixed `leave_type_code` and `leave_duration_type`; changing away from Leave clears leave metadata.

Every list is school-scoped and bounded to one date or one calendar month. Mutations and their audit events are one transaction. Do not return records for another school or disclose whether a cross-school staff principal exists.

## UI contract

Staff Management → Attendance:
- Date picker defaults to the school-local current date.
- Roster supports school-wide employee name/code/designation search and status filtering before pagination; filtered totals and pages stay aligned. Shows clear Present/Absent/Late/Half-day/Not marked state.
- The top P/A/L/HD selection sets the default for visible, unmarked staff; each row can override it. One explicit Submit confirmation sends mixed per-employee statuses in an all-or-nothing transaction. Previously marked records are excluded.
- Marking and edits have field-level validation, pending/disabled states, success/error toasts and explicit correction confirmation.
- Month view shows derived counts and per-day status without mixing leave or holidays into attendance totals.
- Responsive desktop/tablet/mobile layouts; loading, empty, error/retry and no-permission states.
- No attendance data is fabricated. No change to Academic, Student Management or Settings pages.

## Verification

Required before declaring complete:
- Full migration chain on disposable PostgreSQL, including V58.
- PostgreSQL integration tests for same-school FK, uniqueness, permission grants, single and bulk audit atomicity, bulk all-or-nothing rollback, date rules, DENY override and cross-school isolation.
- Backend `go test -count=1 -p 1 ./...` and `go vet ./...`.
- Frontend typecheck/build and Playwright coverage for daily marking, duplicate conflict, same-day update, historical permission gate, month summary, field validation and responsive behavior.
- Never apply V58 to a user database without explicit approval.

## 7. Monthly calendar context (2026-11-22)

- Monthly attendance view now has a separate calendar-context section for approved leave requests and active school holidays.
- Context is loaded only when the signed-in principal has the corresponding `staff.leave.read` / `staff.holidays.read` permission.
- Calendar context is explicitly excluded from attendance totals. No leave request or holiday creates, removes or changes an attendance record.
- Leave requests are filtered by date-range overlap with the selected month; holiday rows are bounded to the same month.
- Backend PostgreSQL CI [44986574096](https://github.com/TheSumitNain/school-management-system/actions/runs/44986574096) **PASS** at code checkpoint `a01514119b0d395b106accd990f59b2f7a5e992f`, including the new date-range repository integration test and `go vet`. Frontend production build passed; final Playwright run is pending.



## 2026-11-25 follow-up — bulk transaction rollback coverage

- Added PostgreSQL integration regressions for successful multi-employee marking with one audit event per record, full rollback when an audit insert fails, duplicate-target rejection before writes, and full rollback when a later target is invalid after an earlier target has been inserted in the transaction.
- The initial test run exposed an overlong generated fixture username; shortened it to comply with the database's 3–32 character username constraint. No production code or schema change was needed.
- Backend CI [45598044386](https://github.com/TheSumitNain/school-management-system/actions/runs/45598044386) **PASS** on `3bad57eb5ced6d3686824ef0e2c1e3575c5438cc`: full migration chain, Go tests including PostgreSQL integration and `go vet`.
- Backend CI [45598469332](https://github.com/TheSumitNain/school-management-system/actions/runs/45598469332) **PASS** on `e84c46d7e56d3cdb64d39ebeac281c3f8ab0e464`: full migration chain, Go tests including the added invalid-target rollback case, and `go vet`.
- Existing Playwright acceptance covers individual marking, explicit bulk-count confirmation, atomic bulk request, monthly summary/export, permission-denied controls, and calendar context. Frontend CI [45593176068](https://github.com/TheSumitNain/school-management-system/actions/runs/45593176068) **PASS** on the unchanged frontend code checkpoint `b8e46ac4bbe936ac64517524f3af328e7ac6d5d4`.
- No production behavior change, schema migration or persistent school data change. Manual authenticated-school sign-off and the separately approved leave-entitlement policy remain outside this automated verification.


## Leave status integration (V75)

Daily staff attendance now offers four manual choices: Present (P), Absent (A), Half Day (HD), and Leave (L). Late is retained only as a legacy stored status and is rendered as LT; new attendance rows no longer offer Late.

When an administrator chooses L, the leave dialog presents the fixed system catalogue:
- CL — Casual Leave
- SL — Sick / Medical Leave
- EL — Earned Leave
- SCL — Special Casual Leave
- CO — Compensatory Off
- ML — Maternity Leave
- PL — Paternity Leave
- CCL — Child Care Leave
- DL — Duty Leave
- OL — Other Leave

The dialog initially shows CL, SL, and EL; See More expands the remaining catalogue. Full Day is selected by default; Half Day is optional. Attendance persists `status=leave`, `leave_type_code`, and `leave_duration_type` separately. Monthly Summary renders all leave types as L, but preserves code and duration in record data and CSV export. Payroll will apply the later paid/unpaid salary rules; Attendance does not classify leave as paid or unpaid.

Leave catalogue rows are system-managed and seeded for each school. School Admins may select the predefined types in Leave Requests but cannot create, rename, or deactivate catalogue entries. Existing custom type rows are deactivated rather than deleted so historical leave requests retain their references. The legacy `is_paid` database field remains for backward compatibility only and must not be treated as the future Payroll policy.

Bulk actions remain limited to Present and Absent and continue to target only staff without an existing attendance record.
