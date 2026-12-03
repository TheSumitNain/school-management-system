## 2026-12-03 — Leave request search and filter contract

- `GET /school/staff-leave/requests` accepts a trimmed `search` term (maximum 100 Unicode characters) and a positive `leave_type_id`; both are applied in SQL before pagination and before the exact total is counted.
- Search is a case-insensitive literal substring across staff name, employee code, leave type name and request reason. User-supplied `%` and `_` characters are treated literally rather than as SQL wildcards.
- Academic Year filtering is represented by the selected school's configured `starts_on` / `ends_on` as an inclusive overlapping date-range filter. The Academic Year options endpoint allows `staff.leave.read` so leave readers can use the filter without holiday-management permission.
- Count and page rows remain on the same read-only repeatable-read snapshot. Default page size remains 50; maximum remains 100. No migration or persistent database change.

---

## 2026-11-26 — Staff Leave paginated read consistency hardened

- Staff Leave request page authorization, aggregate count and paginated rows now run in one read-only repeatable-read transaction for pool-backed requests. This keeps the response total and page rows on one database snapshot while requests are being created, decided or cancelled; caller-owned transactions retain their existing isolation.
- Staff Substitution history pages use the same snapshot pattern. Authorization still occurs before date-filter validation, preserving the existing access-control ordering.
- Both repositories and the shared handler parser cap the computed page offset at 1,000,000; page size remains 1–100.
- Pool-backed PostgreSQL integration exercises the leave page with a real pending request and the substitution page query. Backend CI [45827227688](https://github.com/TheSumitNain/school-management-system/actions/runs/45827227688) **PASS** on `ec0825d386889bbc84bd4a243f0d58fe2ced6881`: full migrations, Go/PostgreSQL integration tests and `go vet`.
- No schema migration, leave entitlement/balance policy or persistent school data change.

---

## 2026-11-26 — paginated staff reads bounded and snapshot-consistent

- Staff Directory, Attendance Daily/Monthly, Qualifications/Experience reports, Leave Requests and Substitutions now keep authorization and their count/page reads in a single read-only repeatable-read transaction for pool-backed requests. Existing caller-owned transactions retain their isolation level.
- Leave and Substitution page repositories authorize the active actor/school before validating date filters, then read count and rows from the same snapshot. This preserves fail-closed authorization ordering.
- Attendance limit is bounded to 1–100 (default 50) and offset to 0–1,000,000 at the handler/service/repository boundaries; Daily search and status filters are applied server-side before pagination.
- Backend CI [45827227688](https://github.com/TheSumitNain/school-management-system/actions/runs/45827227688) **PASS** on `ec0825d386889bbc84bd4a243f0d58fe2ced6881`: all migrations, Go/PostgreSQL integration tests and `go vet`. Frontend CI [45825300711](https://github.com/TheSumitNain/school-management-system/actions/runs/45825300711) **PASS** on the preceding frontend checkpoint with 154 Playwright tests.
- No schema migration or persistent school-data change. Changes remain on `work`; `main` remains untouched.

---


## 2026-11-25 — leave decision/cancellation race verification

- Added a PostgreSQL integration regression that races School Admin approval against cancellation of the same pending leave request.
- Backend CI [45600058755](https://github.com/TheSumitNain/school-management-system/actions/runs/45600058755) **PASS** on `decc195c592003394d0b01e72f9498c9162b3c0e`: ephemeral PostgreSQL migrations, complete Go unit/integration suite, and `go vet`.
- The race test verifies exactly one transition succeeds, the losing transition returns not-found, final status matches the winner, and exactly one matching append-only audit event commits.
- Existing policy boundary remains unchanged: leave types with `requires_approval=false` still create pending requests until automatic approval is explicitly approved and implemented. No balances, accrual, carry-forward or payroll effects are introduced.
- Regression test only; no production behavior, schema, persistent database or school data changed.

# Staff Leave & Holiday Management — Backend Contract

**Status:** Initial backend and frontend workflows implemented; phase exit gate remains open.  
**Reviewed source checkpoint:** `ddc99f0dd764b8ef9823b9c56866d74eaf968982` on `work`.  
**Product source:** [Staff Management Roadmap](../product/STAFF-MANAGEMENT-ROADMAP.md).

This contract is additive. It does not authorize applying a migration to a persistent database. It deliberately does not define statutory or school-specific leave entitlement rules.

## 1. Scope and explicit non-goals

Phase 4 currently provides school-scoped leave-type configuration, School Admin-managed staff leave applications (including on-behalf submission), approval/rejection, and a school holiday calendar. Employee self-service was approved as an additional submission channel on 2026-12-03 but is not implemented yet; it requires a separate own-scope permission and server-enforced applicant scoping. Do not reuse the broad on-behalf permission for self-service. Other non-goals remain paid messaging, document uploads, leave balances, accrual, carry-forward, encashment, payroll deductions, statutory compliance calculations or automatic attendance marking.

A leave application is an independent record. Approval does not create, overwrite or delete a row in `staff_attendance_records`. Attendance may display approved leave as contextual information after an explicit read integration; it must not convert it into a manual attendance mark. Holidays are calendar entries, not attendance records.

## 2. Data model

All tables carry `school_id`; every staff/leave-type relationship uses a composite same-school foreign key. School ownership is derived from the authenticated actor, never from request JSON.

### 2.1 `staff_leave_types`

- `id`, `school_id`, `name`, `is_paid`, `requires_approval`, `is_active`, `created_by`, `created_at`, `updated_at`.
- Unique normalized name per school.
- Paid/unpaid and approval-required are explicit administrator-entered configuration.
- No quota, accrual, carry-forward or balance columns in this phase. Do not display a balance.

### 2.2 `staff_leave_requests`

- `id`, `school_id`, `staff_principal_id`, `leave_type_id`.
- Inclusive `start_date` and `end_date` (date-only, interpreted in Asia/Kolkata).
- `duration_type`: `full_day` or `half_day`; `half_day_session` is required only for a one-day half-day request and is otherwise null.
- Required trimmed `reason`; `status`: `pending`, `approved`, `rejected`, or `cancelled`.
- `decision_comment`, `decided_by`, `decided_at`, `created_by`, timestamps.
- Composite same-school foreign keys to the staff principal and leave type.
- CHECK constraints for date order, status and half-day shape; indexes for staff/date and school/status/date queries.
- Rejection requires a non-empty decision comment. Approval comment is optional. Decision actor/time are server-derived.
- No supporting-document field until private storage and authenticated download authorization exist.

### 2.3 `school_holidays`

- `id`, `school_id`, `academic_year_id`, legacy-compatible `holiday_date` (equal to `start_date`), inclusive `start_date` / `end_date`, `name`, controlled `category`, optional `description`, `is_active`, audit actor fields and timestamps.
- Date-only in Asia/Kolkata. The selected school's configured Academic Year is authoritative; a holiday range must be fully contained within that exact AY.
- Categories are broad: `national_public`, `state_regional`, `religious_festival`, `vacation_break`, `school_closure_special`, `other`. Specific names such as Summer Vacation, Winter Vacation, Autumn Break or simply Vacation belong in `name`, not in separate category keys.
- V84 adds the category column and CHECK constraint. Existing rows receive `other`; rollback refuses once a non-`other` category is stored.
- Multiple named observances may share dates where the overlap policy permits them. No automatic national/state holiday import or assumed recurring holiday rules.

## 3. Invariants and transactional behavior

1. Every read and write is school-scoped and uses live effective permissions; target staff must belong to the authenticated school.
2. Leave type must be active when a request is created. Staff must have active employment status. Login status is not a proxy for employment status.
3. Start date must be on/before end date. Half-day requests cover exactly one date and require a valid configured session; full-day requests have no half-day session.
4. Reject overlapping non-cancelled requests for the same staff member when either request is pending or approved. Perform the overlap check under a transaction/appropriate row or advisory lock so concurrent submissions cannot both succeed.
5. Approval/rejection is allowed only from pending state. Reject requires a comment. Decision actor is the authenticated School Admin. A second decision returns conflict; no silent rewrite.
6. If a leave type is configured with `requires_approval=false`, creation may become approved only if that behavior is explicitly implemented and audited in the same transaction. Otherwise keep all new requests pending until the workflow is finalized; do not silently bypass review.
7. Every create, decision, cancellation, leave-type change and holiday change writes an append-only audit event in the same transaction. Audit metadata contains IDs/status changes only, never free-text reason/comment unless the audit policy explicitly allows it.
8. Do not automatically modify staff attendance. Approved leave can be queried as a derived overlay; manual attendance conflicts must be surfaced for explicit resolution, not silently overwritten.
9. Holiday dates are calendar context only. They do not create attendance rows or auto-mark employees absent/present.
10. Do not calculate balances or payroll effects in this phase.

## 4. Permission keys

Introduce dedicated, non-delegable School Admin permissions; no teacher or parent grants:

| Permission | Purpose |
|---|---|
| `staff.leave.read` | Read leave types, requests and leave calendar |
| `staff.leave.manage_types` | Create/update/deactivate leave types |
| `staff.leave.manage_requests` | Create/cancel staff requests |
| `staff.leave.decide` | Approve/reject pending requests |
| `staff.holidays.read` | Read school holiday calendar |
| `staff.holidays.manage` | Create/update/deactivate holidays |

All checks must be enforced by route middleware and repeated in repository/service boundaries consistent with staff attendance. Do not reuse `users.update` as leave-decision authority. Existing and future schools must receive grants through the protected system-role provisioning pattern used by V58; preserve delegation ceilings and DENY precedence.

## 5. HTTP API contract

All endpoints are under the authenticated School Admin API:

| Method | Path | Permission | Purpose |
|---|---|---|---|
| GET | `/school/staff-leave/types` | `staff.leave.read` | List leave types |
| POST | `/school/staff-leave/types` | `staff.leave.manage_types` | Create leave type |
| PATCH | `/school/staff-leave/types/:typeID` | `staff.leave.manage_types` | Update/deactivate type |
| GET | `/school/staff-leave/requests` | `staff.leave.read` | List/filter requests |
| POST | `/school/staff-leave/requests` | `staff.leave.manage_requests` | Create request |
| POST | `/school/staff-leave/requests/:requestID/approve` | `staff.leave.decide` | Approve pending request |
| POST | `/school/staff-leave/requests/:requestID/reject` | `staff.leave.decide` | Reject pending request with comment |
| POST | `/school/staff-leave/requests/:requestID/cancel` | `staff.leave.manage_requests` | Cancel a pending request |
| GET | `/school/holidays?from=YYYY-MM-DD&to=YYYY-MM-DD` | `staff.holidays.read` | List active calendar entries; `include_inactive=true` additionally requires `staff.holidays.manage` and returns inactive entries for management/reactivation |
| POST | `/school/holidays` | `staff.holidays.manage` | Create holiday |
| PATCH | `/school/holidays/:holidayID` | `staff.holidays.manage` | Update/deactivate holiday |

List endpoints should support bounded date/status/staff filters and stable ordering. Reject invalid date formats and excessive ranges. Do not accept `school_id`, `created_by`, `decided_by` or `decided_at` from clients.

## 6. Attendance integration boundary

Current staff attendance statuses are `present`, `absent`, `late` and `half_day`. There is no `on_leave` status or holiday model in the reviewed source. Initial integration should expose approved leave/holiday context alongside the daily roster without changing the attendance status enum or creating attendance records. If a manual attendance mark exists on an approved leave/holiday date, surface a conflict indicator for an authorized human to resolve. Any future `on_leave` status requires a separately reviewed migration, permission and correction/audit contract.

## 7. Required verification before implementation is considered complete

- Migration up/down on disposable PostgreSQL; down migration must refuse destructive rollback if leave/holiday history exists, consistent with attendance history protection.
- Full Go unit/integration tests and `go vet`.
- Same-school positive and cross-school negative tests for every resource type.
- Live permission, DENY override, non-delegable permission and future-school provisioning tests.
- Date boundaries, half-day shape, inactive staff/type, overlap, concurrent overlap, decision state conflict, rejection comment, cancellation, holiday duplicate and transaction rollback tests.
- Audit event written in the same transaction for every mutation; failed operations leave no partial data/audit.
- Frontend browser acceptance for field-level errors, no-op prevention, duplicate-click protection, confirm/reject/cancel flows, loading/empty/error/retry states and responsive layouts.
- CI must pass at the exact code checkpoint before updating Project Status to verified.

**Database safety:** No migration is included or applied by this design document. Persistent local databases remain untouched.

## 8. Implementation checkpoint (2026-11-22)

Migration V59 and the first end-to-end Leave & Holiday workflow are implemented on branch `work`.

### Backend

- V59 creates `staff_leave_types`, `staff_leave_requests` and `school_holidays`, with school-scoped foreign keys, date/duration/status checks and indexes.
- Six dedicated non-delegable permissions are added and provisioned to existing and future School Admin system roles. The runtime School Admin permission allowlist is updated.
- Leave type create/list/update; request create/list/approve/reject/cancel; holiday create/list/update APIs are wired.
- Request creation validates active same-school staff and leave type, date range, duration and reason. An advisory transaction lock serializes overlap checks per school/staff; pending or approved overlapping requests conflict.
- Decisions require a pending request, use the authenticated actor and server timestamp, require a comment on rejection, and prevent the applicant from approving their own request.
- Leave and holiday writes record audit events in the same transaction.
- Requests with `requires_approval=false` still remain pending in this initial workflow; the flag does not bypass review. This avoids silently inventing an auto-approval policy.
- Holiday updates can deactivate an entry. Active holiday listing is date-range bounded by the service.

### Frontend

- Staff Management shows Leave & Holidays only when the current user has an appropriate leave/holiday permission. Users without those permissions retain a disabled restricted navigation item.
- Workspace includes request listing/filtering, leave type creation, holiday listing and create/edit/deactivate/reactivate controls, approval/rejection with a required rejection comment, and cancellation confirmation. Holiday managers can view inactive entries through the manager-only `include_inactive=true` filter; editing an inactive entry preserves its inactive state until explicit reactivation confirmation.
- Request form includes staff, leave type, inclusive dates, full/half-day selection and reason. No leave balance is displayed.
- Browser acceptance covers loading the leave application, approving it through the confirmation modal, and reading configured leave types and the holiday calendar.

### Verification and remaining work

- Backend CI [44982323577](https://github.com/TheSumitNain/school-management-system/actions/runs/44982323577) passed the complete migration chain on disposable PostgreSQL, full Go tests including PostgreSQL integration, and `go vet`.
- Frontend CI [44982323582](https://github.com/TheSumitNain/school-management-system/actions/runs/44982323582) passed the TypeScript/Vite production build and all 50 Playwright browser acceptance tests.
- The CI-tested implementation checkpoint is `816ee99511d4a7ed0e393dda9a04dc758f954202`. A subsequent repository update did not change the tested file content.
- The current integration test verifies V59 schema, non-delegable permission catalogue and School Admin grants. Dedicated automated PostgreSQL behavior tests for overlapping/concurrent submissions, decision authorization, transaction rollback and audit events remain to be added.
- Approved leave and holidays are not yet shown as contextual overlays in the staff attendance register. They do not create, modify or delete attendance records.
- Leave balances, accrual, carry-forward, statutory entitlements, payroll effects, supporting-document uploads and automated holiday feeds remain out of scope.
- V59 has only been applied in disposable CI PostgreSQL. No migration was applied to a persistent local database.

## 8. Verified implementation update (2026-11-22)

- Latest backend checkpoint: `8c163b5b35a644cf08a13e280c0c44f238a80037`.
- Backend CI [44984389499](https://github.com/TheSumitNain/school-management-system/actions/runs/44984389499) **PASS** at this exact SHA. The complete migration chain including V59 ran only on disposable PostgreSQL; Go tests (including new service-level validation tests) and `go vet` passed.
- Service validation rejects invalid/reversed leave dates, invalid full/half-day combinations, missing/oversized reasons, invalid holiday dates/names/descriptions and invalid date ranges before repository operations.
- Repository overlap serialization uses a hash-derived transaction advisory lock from the complete school/staff identifiers. Repository cancellation and holiday-range reads also reject invalid repository inputs.
- Frontend CI [44982936799](https://github.com/TheSumitNain/school-management-system/actions/runs/44982936799) **PASS** on UI checkpoint `36ab57484de809c30849c030187f0190dab43a60`. The daily staff attendance register displays approved leave and active holiday context when the viewer has the respective read permissions; this is informational only and does not mutate attendance rows.
- Remaining verification: dedicated PostgreSQL behavior tests for concurrent overlap, decision authorization, transaction rollback and audit events. V59 remains unapplied to persistent/local databases.

## 9. Leave type management and final verification (2026-11-22)

- Leave type UI supports edit and active/inactive status. Deactivation requires confirmation; existing requests/history are preserved; inactive types are not offered for new requests and can be reactivated through the edit form.
- Added Playwright coverage for leave type edit/deactivation. Frontend CI [44984794710](https://github.com/TheSumitNain/school-management-system/actions/runs/44984794710) **PASS** at `f1b71d4e2999f868f62910ee878f78eee1460a8b`, with TypeScript/Vite build and all 51 browser tests.
- Backend CI [44984794698](https://github.com/TheSumitNain/school-management-system/actions/runs/44984794698) **PASS** at the same checkpoint, including complete migration chain on disposable PostgreSQL, Go tests and `go vet`.
- Remaining: dedicated PostgreSQL behavior tests for concurrent overlap, decision authorization, transaction rollback and audit events. School policy/balance calculations remain unconfigured and out of scope until approved. V59 remains unapplied to persistent/local databases.

## 10. PostgreSQL workflow verification (2026-11-22)

- Added integration tests for concurrent overlapping leave requests, unauthorized decisions, self-approval prevention, transactional approval/rejection audit, rollback on audit failure, required rejection comments and cross-school cancellation denial.
- The overlap test exposed a pgx/PostgreSQL parameter typing issue in the advisory lock. Fixed by explicitly casting both lock identifiers to BIGINT before converting them to text for `hashtextextended`.
- Backend CI [44985769667](https://github.com/TheSumitNain/school-management-system/actions/runs/44985769667) **PASS** at code checkpoint `e028baffd2485afeee792f98b068f89e2ce1ae07`: complete migration chain on disposable PostgreSQL, full Go test suite including the new V59 workflow integration tests, and `go vet ./...`.
- The forced audit insert exception in the rollback test is intentional and confirms the decision remains pending when its audit write fails.
- Persistent/local DBs remain untouched; V59 has only been applied to disposable CI PostgreSQL. Leave balances, accrual, carry-forward, encashment and attendance/payroll effects remain unconfigured until school policy is approved.

## 11. Leave reporting date-range filter (2026-11-22)

- Leave request listing supports an inclusive `from_date` / `to_date` range and returns requests whose date ranges overlap the selected period.
- A single `on_date` filter cannot be combined with a date range. Service validation rejects partial, reversed, malformed or over-366-day ranges before repository access.
- The monthly Staff Attendance report uses this bounded filter to show approved leave context separately from attendance totals. Active school holidays are shown separately as well.
- PostgreSQL integration verifies a request spanning dates inside the selected month is included and a request outside the month is excluded.
- Backend CI [44986574096](https://github.com/TheSumitNain/school-management-system/actions/runs/44986574096) **PASS** at code checkpoint `a01514119b0d395b106accd990f59b2f7a5e992f`. Frontend production build passed; final Playwright browser run is pending.


## 12. Holiday write-path PostgreSQL verification (2026-11-22)

- Added PostgreSQL integration coverage for case/whitespace-normalized duplicate holiday names on the same school/date and conflicting updates. Failed writes are verified not to alter the existing holiday or emit extra audit events.
- Added cross-school holiday write denial coverage and a forced audit-insert failure test proving holiday creation and its audit event roll back together.
- Backend CI [44990622671](https://github.com/TheSumitNain/school-management-system/actions/runs/44990622671) **PASS** at code checkpoint 92a307cb62abbab902d8f5441deb55219e4ea374: full migration chain on disposable PostgreSQL, Go tests including PostgreSQL integration tests, and go vet.
- V59 remains limited to disposable CI PostgreSQL. No persistent/local database was migrated. School leave entitlement and balance policy remains intentionally undefined pending approval.

## 13. Leave workspace form-error isolation (2026-11-22)

- Separated request, leave-type and holiday form-level server errors into independent state. A failed save in one pane no longer leaks its error into another pane when switching between Leave & Holidays views; each form retains its own error while its values remain available for correction.
- Added Playwright acceptance coverage that forces a leave-type conflict, switches to the holiday calendar and back, and verifies the error remains confined to the leave-type form.
- Frontend CI [44991137384](https://github.com/TheSumitNain/school-management-system/actions/runs/44991137384) **PASS** at code checkpoint `2e6c73678798189a689d8b3223cb797872e6de22`: TypeScript/design-token checks, Vite production build and full Playwright browser acceptance suite (**57 passed**).
- Backend CI [44991137364](https://github.com/TheSumitNain/school-management-system/actions/runs/44991137364) **PASS** at the same checkpoint: full migration chain on disposable PostgreSQL, Go tests including PostgreSQL integration and `go vet ./...`.
- No persistent/local database was migrated. Leave quota, accrual, carry-forward and balance rules remain unconfigured pending explicit school policy approval.


## 14. Read-permission UI boundary verification (2026-11-22)

- Added browser acceptance for a write-only/decision-capable leave permission set without `staff.leave.read`. The Leave & Holidays workspace is not exposed, and the disabled restricted navigation item communicates the missing read permission.
- Exact code checkpoint `5b1162b4a53207f73f5f422a12f5cb84ddc244b6` passed both workflows: Backend CI [44991408484](https://github.com/TheSumitNain/school-management-system/actions/runs/44991408484) (ephemeral PostgreSQL migration chain, Go/PostgreSQL tests and `go vet`) and Frontend CI [44991408480](https://github.com/TheSumitNain/school-management-system/actions/runs/44991408480) (TypeScript/Vite build and full Playwright browser acceptance suite).
- This verifies the navigation boundary; server-side route/repository authorization remains authoritative. No persistent/local DB migration was applied. Leave entitlement/balance rules remain intentionally undefined pending school approval.

 
## 15. Accessible field validation and browser acceptance (2026-11-22)

- The shared date picker popover prevents the surrounding label's default activation after calendar interaction, so selecting a day closes the picker instead of reopening it. Playwright verifies the calendar closes after selection.
- Leave request field errors are associated with their controls using aria-describedby and aria-invalid; the staff selector is tested through its actual button trigger. Leave-type name, holiday name and holiday date errors also have control associations and alert semantics.
- Browser acceptance covers invalid leave request fields, accessible reason validation, holiday date/name errors, and immediate error clearing after correcting the date and name.
- Leave date and duration changes revalidate cross-field constraints immediately; E2E verifies date ordering, half-day single-date requirements and correction behavior.
- Rejection-comment validation is attached to the comment textarea with `aria-invalid` and `aria-describedby`; the field error clears on correction and remains separate from server decision errors.
- Shared DatePicker restores focus to the active day after month/year selection; keyboard acceptance covers arrow navigation and month/year selection.
- Holiday rows wrap long names and action buttons on narrow screens; responsive acceptance covers 320–1440px viewports. Holiday edit state stays synchronized when a currently edited holiday is deactivated/reactivated from the calendar row, with save-after-transition coverage.
- Exact verified checkpoint `b956238d0315d1fe53eaa5e5efcd47e5fc57a86d`: Frontend CI [44997624558](https://github.com/TheSumitNain/school-management-system/actions/runs/44997624558) **PASS** (design-token checks, TypeScript/Vite build and full Playwright suite); Backend CI [44997624631](https://github.com/TheSumitNain/school-management-system/actions/runs/44997624631) **PASS** (ephemeral PostgreSQL migration chain, Go/PostgreSQL tests and go vet).
- No persistent/local database migration was applied. Phase 4 remains open pending the remaining end-to-end workflow review and school-approved leave policy decisions. No automatic attendance mutation or leave-balance policy is introduced.


## 16. Cancellation audit atomicity (2026-11-22)

- Added PostgreSQL integration coverage that forces the `staff.leave.cancelled` audit insert to fail and verifies the leave request remains `pending`, proving the cancellation update and audit event roll back together.
- The same test then removes the forced failure, verifies a successful cancellation changes status to `cancelled` and writes exactly one audit event, and confirms a repeated cancellation is rejected without duplicate audit.
- Added service-level regression assertions that invalid report date ranges and unsupported status filters are rejected before any repository/database call.
- Backend CI [44998516116](https://github.com/TheSumitNain/school-management-system/actions/runs/44998516116) **PASS** at code checkpoint `23aadac0bacd148954e32cc8c3592afc47b764a7`: complete ephemeral-PostgreSQL migration chain, Go/PostgreSQL integration tests and `go vet ./...`.
- No persistent/local database migration was applied. This is test coverage only; the existing transactional implementation and Phase 4 scope are unchanged.

## 17. Successful half-day leave submission acceptance (2026-11-22)

- Added a browser acceptance test that submits a valid half-day Casual Leave request for a staff member, selects the second-half session, and verifies the POST payload and resulting pending application card.
- The test uses the actual custom listbox interaction for selecting the half-day session and scopes the pending-status assertion to the newly submitted application, avoiding ambiguity when multiple pending requests are displayed.
- Frontend CI [45000676706](https://github.com/TheSumitNain/school-management-system/actions/runs/45000676706) **PASS** at exact checkpoint `9aeba0546f2497be09f1284320662ad4b59fd35e`: TypeScript/design-token checks, Vite production build and complete Playwright browser acceptance suite.
- Backend CI [45000676702](https://github.com/TheSumitNain/school-management-system/actions/runs/45000676702) **PASS** at the same checkpoint: complete migration chain on disposable PostgreSQL, Go/PostgreSQL integration tests and `go vet ./...`.
- This is browser acceptance/test coverage only. No persistent/local database migration was applied; no leave-balance or attendance side effects were introduced.

## 18. Leave filters and staff workspace visual consistency (2026-11-22)

- Added browser acceptance coverage proving the Leave & Holidays status filter sends the selected status and the staff filter sends the selected staff principal scope.
- Aligned the Staff Management page heading and section navigation with the existing Student Management dashboard pattern: shared heading hierarchy, compact underline tabs, active-state treatment, keyboard-visible focus and horizontally scrollable mobile navigation. Existing Staff-specific forms, tables and workflows were left intact.
- Frontend CI [45001034865](https://github.com/TheSumitNain/school-management-system/actions/runs/45001034865) **PASS** for the filter test checkpoint `71d08ce57241710cae1fb22bd5bb868e048bf973`.
- Backend CI [45001034866](https://github.com/TheSumitNain/school-management-system/actions/runs/45001034866) **PASS** at the same checkpoint.
- Final visual-alignment checkpoint `7643906373fded3a3fe3d7e6f09465a1c9cead24`: Frontend CI [45001556205](https://github.com/TheSumitNain/school-management-system/actions/runs/45001556205) **PASS**, including TypeScript/design-token checks, Vite production build and complete Playwright browser acceptance suite; Backend CI [45001556190](https://github.com/TheSumitNain/school-management-system/actions/runs/45001556190) **PASS**.
- No schema or persistent database changes were made. Leave-balance/accrual/carry-forward policy remains out of scope pending explicit school approval.
## 19. Read-only holiday calendar permission acceptance (2026-11-22)

- Added a Playwright acceptance test for a staff account granted `staff.holidays.read` without `staff.holidays.manage`.
- Verified the holiday calendar remains visible, the request does not ask for inactive records, and Edit, Deactivate, Reactivate and Save controls are absent.
- Exact checkpoint `eaaea2f2f0f4a3665221a3fe0d1807f404eac6a7`: Frontend CI [45001889888](https://github.com/TheSumitNain/school-management-system/actions/runs/45001889888) **PASS**, including the complete Playwright browser suite; Backend CI [45001889885](https://github.com/TheSumitNain/school-management-system/actions/runs/45001889885) **PASS**, including PostgreSQL integration and `go vet`.
- This is permission-focused browser coverage only; no application behavior, API schema, database migration or persistent data was changed.

## 20. Leave holiday-calendar validation and handler error mapping (2026-11-25)

- Added service-level holiday-calendar date-range validation regressions: a 366-day range is accepted; ranges over 366 days, reversed or malformed dates, year zero and missing dates are rejected before repository access. Valid school-scoped filters are forwarded unchanged.
- Added handler regressions for stable HTTP mappings: permission denial → 403, missing leave record → 404, overlap conflict → 409, validation → 400, and unexpected internal errors → 500 without leaking database details.
- Backend CI [45601046350](https://github.com/TheSumitNain/school-management-system/actions/runs/45601046350) **PASS** on `53a31c317a72af379b10d71fe6beb7672f842bf5`: full migration chain on ephemeral PostgreSQL, complete Go/PostgreSQL integration suite and `go vet`.
- These are validation and regression-test changes; no schema migration or persistent school data change. School leave entitlement policy remains approval-gated.


## 21. Leave decision payload and holiday-manager route alignment (2026-11-25)

- Fixed decision-handler parsing for chunked/unknown-length HTTP bodies. Approve/reject comments are no longer silently dropped when `Content-Length` is `-1`; a handler regression verifies the comment reaches the service.
- Fixed the school-holiday GET route to accept either `staff.holidays.read` or `staff.holidays.manage`. This matches the frontend, which requests the holiday calendar including inactive records for a holiday manager without requiring a separate read grant. Repository authorization still enforces read permission for active-only listing and manage permission for inactive records.
- Added route-level regression coverage for a manage-only principal reaching the holiday calendar handler.
- Backend CI [45602173749](https://github.com/TheSumitNain/school-management-system/actions/runs/45602173749) **PASS** on `42ca6cf7709a742dd53029c284cae5c25d671a7c`: complete ephemeral PostgreSQL migration chain, full Go/PostgreSQL integration suite and `go vet`.
- No schema migration or persistent school data change.


---

## 2026-12-01 — authoritative product specification: Academic-Year holiday calendar and date ranges

**Canonical product contract:** [Staff Leave & Holiday Management Specification](../product/STAFF-LEAVE-HOLIDAYS-SPECIFICATION.md).

This section supersedes the older single-date holiday model in §2.3 and any older wording that treats the holiday calendar as a calendar-year list. The product decision is now locked:

- Staff Leave Year and School Holiday Calendar both follow the school's configured Academic Year.
- Never use January–December as the default holiday year. Read AY boundaries from the existing school Academic Structure/Settings source; do not hard-code April–March.
- A holiday is one named record with inclusive `start_date` and `end_date`. A one-day holiday uses equal endpoints.
- Long consecutive summer/winter vacations are one range record; no per-day record generation.
- The full range must be inside the selected AY. Crosses over 31 December/1 January are valid if the range remains inside that AY.
- Holiday categories, range validation, duplicate/overlap policy, deactivate/reactivate, AY filters, CSV and attendance safety are defined in the canonical product specification.
- Do not silently rewrite attendance or approved leave projections when a holiday is created, edited or deactivated.

**Backend contract follow-up required before implementation:** inspect the existing `school_holidays` schema/API and all callers before changing date columns or endpoint payloads. A schema change may need an additive migration with safe backfill from `holiday_date` to equal start/end dates. Do not mutate a persistent local DB or run a migration without the established backup/restore rehearsal and explicit approval. Update repository/service/handler/frontend/API/query/tests together; preserve school isolation, permission gates and transactional audit rollback.

**Leave/Attendance source-of-truth correction:** the older initial-scope paragraph that described leave as an independent informational record is superseded by [STAFF-LEAVE-ATTENDANCE-SYNCHRONIZATION.md](STAFF-LEAVE-ATTENDANCE-SYNCHRONIZATION.md). The current approved synchronization contract defines one canonical leave request plus linked Attendance projection rows for approved leave. Holiday entries remain separate calendar context and must not create or rewrite attendance rows.

**No implementation or CI claim is made by this documentation entry.** The holiday range and Academic Year behavior are product requirements awaiting implementation and verification.

## 2026-12-01 — Correction: Academic Year boundaries are tenant-configurable

The canonical product specification's §10 is binding. Academic Year must be treated as a school-owned record whose saved name, `start_date` and `end_date` are authoritative. Do not hard-code April–March, January–December, 12 months, a particular month, or derive boundaries from a display label. A school may configure any valid date span supported by its existing Academic Year module.

Staff Leave Year filters and School Holiday Calendar records must reference the selected Academic Year identity and validate against its exact stored boundaries. Holiday ranges are inclusive; a single-day holiday uses equal endpoints, and long vacation periods remain one range record. Crossing any calendar month/year boundary is allowed only when the full range remains inside that selected AY. Do not fall back to calendar year if no valid AY exists.

Before implementation, inspect the Academic Year model/API to confirm how its identity and boundaries are represented. Holiday schema/API must persist an AY foreign-key/reference where supported, not merely infer AY from the holiday's calendar year. Preserve historical links. If an AY's dates are edited after dependent records exist, reject unsafe changes or use an explicit conflict-resolution workflow; never silently reassign/truncate records. No migration is authorized by this documentation correction.

### Holiday range validation follow-up — no fixed 366-day cap

The canonical product requirement is that a holiday range is constrained by the selected Academic Year's actual configured start/end dates, not by a calendar-year duration. The legacy service regression recorded in §20 accepts 366 days but rejects longer ranges; this existing 366-day cap must be re-audited and removed/updated during the holiday-range implementation. Do not treat that old test as the final product rule. Retain malformed/reversed/missing/out-of-AY date rejection and database-safe date validation. Add regressions for 30–40 day summer, 15+ day winter, and a valid range longer than 366 days when the selected AY itself permits it.

### Implementation batch 1 — remove calendar-derived holiday query cap (2026-12-01)

- Removed the arbitrary 366-day maximum from the existing holiday-list date-range validation in both service and repository layers. The previous cap was derived from a calendar-year assumption and would reject valid long Academic Year spans.
- Updated the service regression so a valid holiday-list query spanning more than 366 days is accepted; malformed, missing and reversed date validation remains.
- This is an interim compatibility correction only. The endpoint still uses legacy `from`/`to` filters and the holiday record is still single-date at this checkpoint. Academic-Year ID scoping, range records, category and selected-AY containment are not implemented yet.
- Tests/CI have not been run for this commit. Do not apply a migration or claim the Holiday Calendar page complete.


## Implementation batch — Academic Year date boundaries

- Holiday Calendar loads Academic Year options through `GET /school/holidays/academic-years`, authorized by the holiday read/manage permissions rather than requiring `academic_years.read`.
- The selected Academic Year is the source of the exact allowed date boundaries. The date picker disables dates before `starts_on` and after `ends_on`; changing the Academic Year clears the in-progress holiday form.
- Holiday save requests include `academic_year_id`. The backend checks that the Academic Year belongs to the same school and rejects a holiday date outside its configured inclusive start/end dates.
- Holiday list queries use the selected Academic Year's exact date boundaries. The calendar query no longer has a 366-day maximum; configured Academic Year lengths are not assumed to be 12 months.
- Regression coverage updated for service date-range validation and repository integration coverage rejects a holiday outside the selected Academic Year.
- This batch does not yet persist the Academic Year foreign key on each holiday record and does not implement multi-day holiday ranges or categories. Those remain separate Holiday Calendar work.
- Automated CI and local PostgreSQL integration tests have not yet been run for this batch.

## Implementation batch — persisted Academic Year identity and inclusive holiday ranges

- Added migration V83 with nullable `school_holidays.academic_year_id`, `start_date`, and `end_date`. Existing single-date rows are converted to equal start/end dates. Academic Year is backfilled only where exactly one configured year for that school contains the legacy holiday date; ambiguous/unmatched legacy rows remain preserved with a null AY link for explicit future reconciliation.
- New/updated holiday saves require a school-owned Academic Year, validate both inclusive endpoints against its saved boundaries, and persist the AY identity and complete date range in the same transaction as the audit event.
- The legacy `holiday_date` field remains synchronized to `start_date` for API/backward compatibility and existing uniqueness behavior.
- Holiday list reads now require the selected Academic Year ID and query only rows linked to that exact AY whose date ranges overlap the requested calendar window. This prevents holidays from leaking between overlapping Academic Year records.
- Frontend supports separate Start Date and End Date pickers, with selected-AY min/max bounds, end-not-before-start validation, editing and deactivation/reactivation preserving both endpoints. One-day entries remain valid when both dates are equal.
- Added PostgreSQL integration coverage for a 37-day summer vacation, date-window overlap visibility, no visibility after the end date, and rejection when a range crosses the selected AY end.
- V83 has been added to migration files only. It has **not** been applied to any local database. Local tests and CI remain pending; do not claim this page complete yet.

### Range batch safety notes

- The V83 Academic Year relationship is a composite foreign key on `(academic_year_id, school_id)`, preventing cross-school AY references at the database layer as well as in repository validation.
- The V83 down migration refuses to drop the new columns while any AY-linked or multi-day holiday rows exist. This avoids silently discarding range boundaries or AY identity during rollback; export/reconcile and an explicit recovery plan are required first.
- Integration coverage also exercises a 17-day winter vacation spanning December/January inside a separately configured November–October Academic Year, and verifies that the record is visible only when querying its own AY identity.


## Implementation batch — controlled School Holiday categories (V84)

- Added V84 `school_holidays.category` with a constrained set of eight stable category keys. Existing holiday rows are backfilled to `other` without changing names, dates, Academic Year links, active state or descriptions.
- The Holiday Calendar form now presents a required category selector: National / Public Holiday, State / Regional Holiday, Religious / Festival Holiday, Summer Vacation, Winter Vacation, Autumn / Mid-term Break, School Closure / Special Holiday and Other.
- The selected category is returned by the holiday API, shown beside each calendar entry, and preserved during edit, deactivation and reactivation. The backend validates category values and includes category in the transactional audit metadata.
- The V84 down migration refuses rollback if any record has a non-`other` category, preventing silent loss of category choices.
- Added PostgreSQL integration coverage for category persistence and rejection of an unknown category. Local V84 migration, backend tests, frontend typecheck/build and manual category acceptance remain pending until verified by the user.
