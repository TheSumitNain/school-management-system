# Staff Leave & Holiday Management — Product and Implementation Specification

**Status:** Product decisions approved; Phase 1 delivery/verification remains open.  
**Owner area:** Staff Management → Leave & Holidays  
**Target branch:** `work` only. `main` must remain untouched.  
**Last reviewed:** 2026-12-04  
**Related contracts:** [Backend Leave & Holidays](../backend/STAFF-LEAVE-HOLIDAYS.md), [Leave/Attendance Synchronization](../backend/STAFF-LEAVE-ATTENDANCE-SYNCHRONIZATION.md), [Staff Management Roadmap](STAFF-MANAGEMENT-ROADMAP.md).

This is the canonical product specification for the Staff Leave & Holidays page. Where older notes conflict with this specification, this specification supersedes them for product scope and the linked synchronization contract governs the technical leave/attendance source of truth. This document does not authorize a database migration or a persistent local database change.

## 1. Product principles

1. Leave Applications, Leave Calendar, School Holiday Calendar and Leave Reports belong to the separate **Staff Management → Leave & Holidays** workspace. Daily Attendance remains a separate operational workspace.
2. Staff leave records and school holiday records are different concepts and must never be merged into one table or workflow.
3. The school's configured **Academic Year (AY)** is the common time boundary for the Staff Leave Year and the School Holiday Calendar. Never silently substitute January–December.
4. Date ranges are first-class. A one-day holiday is represented by the same range model with identical start and end dates.
5. Attendance integration must be explicit, transactional and auditable. No silent overwrite, retroactive bulk rewrite or duplicate leave source of truth.
6. Every read/write is tenant-scoped and permission-checked by the backend. UI permission checks are not security boundaries.
7. No leave balance, accrual, carry-forward, payroll calculation or paid/unpaid salary decision is to be introduced in Phase 1.

## 2. Academic Year policy — locked

### 2.1 Single source of truth

- Staff Leave Year = the school's configured Academic Year.
- School Holiday Calendar = the same school's configured Academic Year.
- Read AY start date, end date and administrator-defined name/label from the existing Academic Structure/School Settings source. The administrator may choose any valid start date and end date; the AY may be shorter or longer than 12 months. Do not hard-code April–March, January–December, a particular month, or a fixed duration.
- Display the exact configured AY name/label and its exact date boundaries. Do not derive the name, start month, end month or duration from a presumed national convention.
- The calendar must cover the complete configured AY boundaries, even when they span calendar years or have a non-standard duration. Any holiday/vacation range crossing 31 December/1 January (or any month/year boundary) remains one continuous range if it falls within the selected AY.
- A holiday range must be wholly contained in its selected AY: `AY.start_date <= holiday.start_date <= holiday.end_date <= AY.end_date`. The AY's actual configured dates—not a calendar-year or country-specific convention—are authoritative.
- The user may view current and historical AY calendars. Do not silently move old holidays to the new AY when the school creates/activates a new AY. Do not assume consecutive AYs are exactly 12 months or that their dates follow a fixed template.
- A new AY starts with its own holiday records; copying a previous AY's calendar may be considered later, but must be an explicit copy/review action and never an automatic duplication.
- If no AY exists or the selected AY boundaries are invalid, fail clearly and direct the authorized admin to Academic Year setup. Do not fall back to calendar year.

### 2.2 Leave-year relationship

- Phase 1 Leave Applications and history are date-based; the selected AY filter is available for review/reporting.
- Phase 2 leave entitlement, balance ledger and carry-forward use the same AY boundaries.
- On AY transition, preserve every prior leave request and ledger entry. Never reset or rewrite history.
- Mid-year joining proration, entitlement eligibility and carry-forward rules remain future policy decisions. Do not invent them in Phase 1.

## 3. Phase 1 scope — School Admin workspace

### 3.1 Leave Applications

**Purpose:** create and manage staff leave applications with a controlled approval workflow.

Required capabilities:
- Create a request for an active same-school employee.
- Select from the fixed, centrally maintained leave catalogue only. School Admins cannot create, rename, deactivate or delete leave types.
- Inclusive start/end dates; Full Day is the default. Half Day is allowed for exactly one date and requires First Half or Second Half.
- Required reason; trim whitespace and reject empty content.
- List, search and filter by staff, leave type, status, date range and Academic Year.
- Statuses: Pending, Approved, Rejected, Cancelled.
- Approve/reject pending requests; rejection requires a non-empty decision remark. Approval remark is optional.
- Cancel pending requests.
- Approved leave cancellation/revocation is a separate authorized workflow: past approved dates are immutable and cannot be cancelled, revoked, shortened or converted through Attendance. Today and future dates may be cancelled with a mandatory reason and explicit confirmation. For a request spanning past and current/future dates, preserve the past approved portion and cancel only today/future dates.
- Preserve the original request range and append-only audit history. Store the cancelled date range separately from the original approved range; never hard-delete or rewrite the original application. The request register must show the effective remaining approved range (for example, 2–3 Dec) and clearly disclose the cancelled range (for example, 4–8 Dec) with a Partially Cancelled state. Details/history must retain the original range (2–8 Dec), cancellation range, reason, actor and timestamp.
- After cancellation commits, remove only the cancelled current/future date projections from Attendance in the same transaction. Do not auto-create Present/Absent records for those dates; they become eligible for normal attendance marking. Past approved leave projections remain untouched.
- Show decision maker, decision timestamp and decision remarks where permitted.
- Server pagination: default 50 rows; stable ordering and exact total. Search/filter must be applied before pagination.
- Default request register view is **All statuses**. Approved, Rejected and Cancelled requests remain visible in the register after a decision; status filters may narrow the list, but a mutation must not silently remove the request from the default view.
- Default ordering is newest submission first (`created_at DESC, id DESC`) so recently submitted requests appear first and pagination remains deterministic.
- Do not calculate or present real leave balances/quotas in Phase 1. The approved table may show a clearly labelled illustrative sample/placeholder balance only, with an explicit note that it is demo data and not an employee entitlement calculation.

**Submission channels — approved 2026-12-03:**
- Staff may submit a leave request from their own authenticated staff workspace. The server derives the applicant's staff principal ID from the authenticated actor; a client must not be able to submit for another employee through the self-service path.
- School Admin / Principal may submit a request on behalf of an active same-school employee through the Staff Management workspace.
- Both submission paths create a **Pending** request. Creating on behalf never silently approves the request; an authorized reviewer must make the separate decision.
- Audit history records both the authenticated submitter (actor) and the staff member for whom the leave is requested (subject). The applicant cannot approve or reject their own request.
- Self-service authorization must be own-scoped and separate from the broad on-behalf `staff.leave.manage_requests` permission. Do not grant staff the broad permission merely to enable self-service.

Validation and state rules:
- Start date cannot be after end date.
- Half Day must cover one date only and have a valid half-day session; Full Day must not retain a half-day session.
- Reject overlapping pending/approved requests for the same staff member. Concurrent submissions must be serialized so both cannot succeed.
- Staff must be active for the requested leave period; employment start/end boundaries must be respected.
- New leave requests are never backdated: both start and end dates must be on or after the current school-local date (Asia/Kolkata). Today and future dates are eligible, subject to employment boundaries.
- The inclusive employment window is enforced for both endpoints: neither date may be before `joining_date` or after `employment_end_date`. The last working date itself remains eligible. The Leave form disables dates outside the combined bounds, and the backend independently rejects any invalid or manually submitted date range.
- A leave type must be active for new requests. Retired types remain readable in historical requests but cannot be newly selected.
- Only Pending can transition to Approved/Rejected/Cancelled. Repeated or racing transitions must fail safely; never silently rewrite a decision.
- Every mutation and its audit event must commit or roll back together.

### 3.2 Leave Calendar

- Provide month view with previous/next navigation and an Academic Year selector/filter.
- Show staff name, canonical leave type, inclusive date span/duration and status.
- Pending, Approved, Rejected and Cancelled states must be visually distinguishable; cancelled/rejected items must not appear as active absence.
- Multi-day leave spans must render across month boundaries without duplicating the underlying request.
- Selecting an item opens the canonical request details, subject to read permission.
- Calendar is a view of leave requests, not a second editable leave store.

### 3.3 School Holiday Calendar

**Purpose:** manage whole-school closure dates and vacation periods for the selected Academic Year.

Required form:
- Academic Year (selected context; not a free-text year).
- Holiday / break name (required).
- Category (required; controlled broad list). The category is not the holiday name. Use Vacation / Break for any named vacation period; do not create separate Summer, Winter or Autumn category values.
- From Date (required).
- To Date (required; may equal From Date for a single-day event).
- Description / internal note (optional).
- Active state managed through Deactivate / Reactivate, not destructive deletion.

Recommended initial categories:
- National / Public Holiday
- State / Regional Holiday
- Religious / Festival Holiday
- Vacation / Break (the holiday name carries the specific label, e.g. Summer Vacation, Winter Vacation, Autumn Break or simply Vacation)
- School Closure / Special Holiday
- Other

Range behavior:
- Use two date pickers (From Date and To Date) with clear labels; do not use a single free-text field.
- Default To Date to From Date when creating a new one-day holiday, so one-day entries remain quick.
- Permit long consecutive periods such as 30–40 day summer vacations and 15+ day winter vacations. Do not impose a short arbitrary maximum such as 7 or 14 days.
- Do not impose a fixed 366-day (or other calendar-year-derived) maximum either. The selected AY's configured boundaries are the governing range limit; the date type/database's representable range is the only technical limit. A long holiday must still be wholly contained within the selected AY.
- Both endpoints are inclusive. Display the range clearly (for example, 18 May–30 June) and show the inclusive day count as helper information.
- Date range must remain fully inside the selected AY's configured start/end dates. A vacation may cross any month/year boundary when both endpoints remain within that AY.
- Reject malformed dates, missing endpoints, reversed ranges and dates outside the selected AY before attempting a write.
- On edit, preserve the holiday's AY and existing active/inactive state unless the user explicitly changes an allowed field or chooses Reactivate.
- The list/calendar must show the full range, not just the first date. Support month navigation while keeping the selected AY context.

Category and overlap policy:
- Do not create one record per vacation day. One named vacation range is one holiday record.
- Prevent duplicate active entries with the same normalized name and identical range for the same school/AY.
- Prevent accidental overlapping closure ranges of the same category by default; return a clear conflict that identifies the existing holiday. Do not silently merge records.
- A distinct public/religious observance may fall inside a vacation range. It may be stored as a separate named observance; the calendar should display both labels while the operational closure calculation treats the date as closed only once.
- If an overlap is allowed as a distinct observance, preserve both records and their categories. Do not count the overlapping date twice in any future working-day/closure summary.
- Deactivation removes the entry from the active calendar/closure context but preserves its history and audit trail. Reactivation re-runs all date/range/overlap validations.
- No automatic government holiday import or recurrence is assumed in Phase 1. Admins enter and verify the school's approved list.

Calendar presentation:
- Provide month grid and a readable list/table view for the selected AY.
- Show name, category, From–To dates, inclusive duration and active state.
- Make long vacations easy to identify without rendering dozens of separate daily entries.
- On small screens, preserve all information with wrapping or a list layout; do not hide dates or category.
- Export active and (for managers) inactive records as CSV, scoped to the selected AY.

Attendance interaction:
- Approved leave is authoritative for every date it covers. Attendance P/A/HD edits (individual, bulk and direct API) must be rejected for any date whose canonical leave request is still approved, including past dates. Historical attendance correction permission does not override an approved leave projection.
- To mark P/A on today/future dates covered by approved leave, an authorized manager must first cancel/revoke those eligible dates through the Leave workflow. The cancellation and removal of those date projections must be atomic and audited. Past approved leave dates cannot be changed through either workspace.
- Monthly Summary counts exactly one effective status per date: approved leave projection = L; cancelled dates have no synthetic status and remain unmarked until attendance is explicitly recorded. Never double-count a leave request and its attendance projection.

- Holiday records are school-wide calendar context, not staff leave applications.
- Do not create synthetic Present/Absent/Leave attendance rows for holidays and do not silently rewrite historical attendance.
- Daily Attendance must use the same AY/calendar source when determining holiday context and display a clear holiday indicator.
- If a holiday is added/edited over dates that already contain saved attendance, surface the affected-date/record count and require an explicit confirmation or reject the change according to the reviewed backend rule. Never overwrite attendance silently.
- Approved staff leave remains governed by the canonical leave-to-attendance projection contract in [STAFF-LEAVE-ATTENDANCE-SYNCHRONIZATION.md](../backend/STAFF-LEAVE-ATTENDANCE-SYNCHRONIZATION.md). Holiday handling must not detach, cancel or mutate approved leave projections.

### 3.4 Leave Reports

Phase 1 reports:
- Staff-wise leave request summary.
- Month-wise summary.
- Leave-type-wise summary.
- Status counts: Pending, Approved, Rejected, Cancelled.
- Filters: Academic Year, date range, staff, leave type and status.
- CSV export must include all filtered records, not only the visible 50-row page.
- Report totals must use the same date/status definitions as the request list and calendar.
- Do not label counts as paid/unpaid days or remaining balance. Payroll owns salary treatment in a future phase.

## 4. Permissions and tenant isolation

Use the existing dedicated permission keys; do not widen access to make navigation convenient.

| Permission | Scope |
|---|---|
| `staff.leave.read` | Read leave catalogue, applications, calendar and reports |
| `staff.leave.manage_requests` | Create/cancel requests allowed by state policy |
| `staff.leave.decide` | Approve/reject pending requests |
| `staff.holidays.read` | Read active school holiday calendar |
| `staff.holidays.manage` | Create/edit/deactivate/reactivate and view inactive holidays |

- The leave catalogue is system-owned. Legacy `staff.leave.manage_types` must not grant school users catalogue mutation capability.
- Holiday managers may read the calendar needed for management even if their role has manage without a separate read grant, following the established route policy.
- Every endpoint derives `school_id` from the authenticated actor. Reject cross-school staff, leave and holiday references.
- Apply permissions at route, service and repository boundaries; preserve explicit DENY precedence and non-delegable policy.
- The staff self-service path requires a dedicated own-scope permission and server-enforced actor-to-applicant matching. Its permission registration / migration must follow the established backup-and-restore rehearsal and receive explicit approval before any persistent database change.
- Keep read-only navigation visible/understandable where the existing UX standard requires it, but remove mutation controls when manage permission is absent.

## 5. Audit, concurrency and data safety

- Every create, edit, decision, cancellation, deactivation and reactivation writes append-only audit history in the same database transaction.
- Store actor and timestamps server-side. Never trust client-supplied school, actor, decision time or active state transitions.
- Audit failure must roll back the corresponding business mutation.
- Use date-only values interpreted in the school's Asia/Kolkata business timezone; avoid UTC timestamp conversion shifting a holiday to the prior/next date.
- Use stable ordering for pagination and snapshot-consistent count/page reads.
- Protect concurrent overlap checks and state transitions with appropriate transaction locks/constraints.
- Deactivation is reversible; historical rows and audit events remain.
- No hard delete for a holiday with operational/audit history.
- No migration or persistent database change without the established backup/restore rehearsal and explicit approval.

## 6. Phase roadmap

### Phase 1 — current page completion
- Leave Applications, approval/rejection/cancellation safety.
- Leave Calendar and Academic Year filters.
- Academic-Year-based School Holiday Calendar with single-day and long date-range entries.
- Holiday categories, validation, overlap rules, deactivate/reactivate, CSV export.
- Leave Reports and complete filtered CSV export.
- Approved leave/Attendance integration and holiday context without silent attendance mutation.
- 50-row page navigation, permissions, responsive layouts, audit rollback and backend/browser regression coverage.

### Phase 2 — employee self-service and leave policy
- Teacher/staff My Leave, own application history and request submission.
- School-configurable entitlement policy only after product/legal policy review.
- **Leave Balance** per employee, leave type and School Academic Year, backed by a transactional balance ledger.
- Show Total Allotted, Used (approved leave), Pending requests and Available balance as distinct values. Proposed calculation for planning: Available = Total Allotted − approved Used; Pending remains separately visible and is not deducted until approved. Confirm this rule with the final school policy before implementation.
- Define entitlement configuration and eligibility, mid-year joining/leaving proration, monthly/annual accrual (if applicable), half-day counting, weekends/holidays, cancellation/reversal, negative balance/advance leave, carry-forward caps/expiry and AY transition behaviour before coding.
- Preserve immutable ledger entries and historical AY snapshots; corrections must be auditable and must not retroactively recalculate prior years when policy or AY dates change.
- Notifications and approval delegation.
- Do not use the current UI's illustrative sample values as source data or as a substitute for the future ledger/API.

### Phase 3 — advanced operations
- Compensatory off and more advanced leave policy workflows.
- Payroll/LWP integration only after a separate payroll contract.
- Supporting document upload only after a secure storage service, private access and authenticated download authorization are selected.
- Department/designation-specific or staff-group holiday assignment, half-day closures, timetable/substitution integration and trend analytics, each behind a separate reviewed scope.

## 7. Explicit exclusions

- No leave balances, accrual, carry-forward, encashment or entitlement proration in Phase 1.
- Phase 1 request-table balance figures, where shown, are clearly labelled illustrative demo data only; they are not employee balances and must not drive approvals, deductions, reports or API behaviour.
- No payroll, salary deduction, paid/unpaid decision or fee/payment gateway.
- No paid SMS/OTP or notification provider dependency.
- No supporting document upload in current Staff Management completion; the user explicitly deferred it until a service is purchased / go-live.
- No automatic national/state holiday import, recurring rules or auto-copy from previous AY in Phase 1.
- No per-class/department holiday scope in the initial whole-school calendar.
- No destructive attendance rewrite when a holiday changes.

## 8. Acceptance checklist

### Academic Year
- [ ] Current and historical AY can be selected.
- [ ] Calendar and leave history display the selected AY label and exact boundaries.
- [ ] A range crossing any month/year boundary works when contained in the selected AY.
- [ ] Non-standard AY dates and durations configured by the School Admin are honoured exactly; no April–March or 12-month assumption exists.
- [ ] AY display name/label is taken from the configured record, not inferred from dates.
- [ ] No calendar-year fallback when AY is missing.
- [ ] New AY creation does not move or erase historical records.

### Holiday ranges
- [ ] One-day holiday saves with From Date = To Date.
- [ ] 30–40 day summer break saves as one range record.
- [ ] 15+ day winter break saves as one range record.
- [ ] Range is inclusive and displayed with both endpoints and day count.
- [ ] Reversed, malformed, missing and out-of-AY dates are rejected.
- [ ] Duplicate and conflicting same-category overlaps are handled clearly.
- [ ] A distinct public/religious observance inside a vacation can be shown without double-counting closure days.
- [ ] Edit, deactivate and reactivate preserve audit/history and rerun validation.
- [ ] Calendar and CSV show the complete range and selected AY.

### Leave and attendance
- [ ] Fixed global leave catalogue is read-only to school users.
- [ ] Full Day and one-day Half Day validation is correct.
- [ ] Overlap and concurrent duplicate requests are rejected safely.
- [ ] Approval writes canonical leave and Attendance projections atomically; rejection writes no projection.
- [ ] Existing attendance is never silently overwritten.
- [ ] Holiday changes do not create or rewrite attendance rows or mutate approved leave projections.
- [ ] 50-row pagination and complete filtered CSV export work.

### Security, quality and UX
- [ ] Cross-school access is denied.
- [ ] Each permission is tested independently, including read-only and manage-only users.
- [ ] Audit failure rolls back every mutation.
- [ ] Loading, empty, error, retry, no-change, duplicate-click and validation states are covered.
- [ ] Desktop, tablet, Android and iOS widths preserve all data and controls.
- [ ] Design-token check, TypeScript, production build, backend tests, PostgreSQL integration tests, go vet and relevant Playwright suites pass on the same checkpoint.
- [ ] Authenticated manual acceptance is recorded before declaring the page complete.

## 9. Research notes and source basis

The following public documentation informed the workflow patterns. These are feature-pattern references, not a claim that every vendor's implementation has been independently audited.

- **Regional policy examples (not system defaults):** Delhi DoE and Himachal Pradesh references illustrate that local school calendars may follow jurisdiction-specific academic-session and vacation patterns. Their April–March examples are not universal and must not be copied as application defaults. https://www.edudel.nic.in/upload/upload_2025_26/SchoolBranch_Mandatory220WorkingDaysinAcademicYear202627_dt_21012026_57.pdf ; https://ddhehamirpur.in/wp-content/uploads/2021/08/The-Himachal-Pradesh-Secondary-Education-Code.pdf
- **SchoolAura ERP — Manage Holidays:** selected academic-year holiday list, named holiday with start/end dates, edit and overlap guidance. https://erp.schoolaura.com/help-documents/academic-management/holiday
- **GridX academic sessions/calendar setup:** session creation captures an administrator-entered name, start date and end date; the example dates are not treated as a universal calendar. https://www.gridx.app/articles/school-academic-sessions-semesters-calendar-setup
- **ampEducator Academic Sessions:** session start/end dates are configured to match the institution's academic calendar, with session-specific Holidays and Calendar settings. https://docs.ampeducator.com/academic-sessions-tutorial
- **DHIS2 SEMIS education configuration:** an academic year is defined by explicit Start Date and End Date fields; terms and non-school days are configured within that year. https://docs.dhis2.org/temp/PR/custom-form-plugin/en/implement/education/semis/semis-configuartion.html
- **4SCH Holidays & School Calendar:** session-year settings define the start/end boundaries used to validate holiday dates. https://docs.4sch.com/guides/holidays/
- **e-Schooling — Holidays and Breaks:** single-day and multi-day breaks use start/end dates; optional partial-day closure and explicit copy-from-previous-year workflow. https://help.e-schooling.com/en/support/solutions/articles/202000098031-holidays-and-breaks
- **MySchool — Holiday Management:** date-range event creation and school-specific scope. https://support.msm.io/hc/en-us/articles/360003561034-Core-Holiday-Management
- **Stunov — Holiday List:** holiday list scoped to the active session year. https://docs.stunov.com/docs/holiday-list/

**Design conclusion:** keep the School Academic Year as the source of truth, use one inclusive date-range model for one-day and multi-day holidays, preserve school-specific calendars and historical records, and keep attendance/leave effects transactional and explicit.


## 10. Clarification — Academic Year is fully school-configurable (2026-12-01)

This clarification is binding and overrides any example, regional reference or wording elsewhere in this document that could imply a fixed Academic Year convention.

- An Academic Year is **not inherently April–March, January–December, 12 months, or any other fixed duration** in this product.
- The School Admin defines the Academic Year record in the existing Academic Year setup: name/label, start date and end date. The product must consume those saved values exactly.
- The School Admin may create an AY of any valid duration and with any valid start/end months. Do not calculate boundaries from the year label, current date, country, state, or a hard-coded calendar.
- Leave-year filters and the School Holiday Calendar both reference the same selected AY record and its actual date boundaries.
- Holiday ranges are inclusive and must satisfy the selected AY's configured bounds. The date-range selector supports one-day entries and long consecutive vacations (including 30–40 day summer and 15+ day winter breaks) as a single record.
- The UI must show the AY's saved name and exact From–To boundaries. It must not generate a label such as "2027–28" unless that is the configured name.
- AY edits after holidays/leave exist require a separately reviewed safety policy. Never silently shift, truncate, delete or reassign existing holidays, leave requests, attendance or historical reports. Until that policy is implemented, reject boundary changes that would strand linked records or require an explicit conflict-resolution workflow.
- The application should validate `start_date <= end_date` for an AY and enforce the existing project's rule for overlapping AY records; it must not invent a fixed maximum/minimum duration unless the Academic Year module already has an approved constraint.

Research interpretation: school ERP documentation commonly models an academic session as a named record with administrator-entered start/end dates and scopes holidays to that selected session. See GridX, ampEducator, DHIS2 SEMIS and 4SCH references above. These sources support configurable date boundaries and session-scoped calendars; they do not justify imposing one country's school-year convention on every tenant.

## 11. Implemented Holiday Calendar range contract (2026-12-01)

- Holiday records now use inclusive `start_date` and `end_date`; a one-day holiday has equal endpoints. Continuous summer/winter breaks are stored as one record, not one row per day.
- Every new or updated holiday is linked to the exact configured `academic_year_id` and both endpoints must fall within that record's saved boundaries. Listing is filtered by the selected AY identity, not only by calendar dates.
- Existing single-day records are backfilled as equal start/end dates. A legacy AY link is populated only when exactly one school Academic Year contains the old holiday date. Ambiguous or unmatched rows remain preserved but unlinked and require explicit reconciliation; the migration does not guess an AY.
- The existing `holiday_date` API/database field is retained as a compatibility value equal to `start_date`.
- This implementation does not yet add holiday categories, overlap/conflict policy beyond existing duplicate key protection, calendar visualization enhancements, CSV export, or full end-to-end/manual verification. Those remain part of Holiday Calendar completion.


## 12. Leave & Holiday confirmation UX (2026-12-04)

- The admin "New request on behalf of staff" action opens a dedicated modal; it is not embedded in the applications list.
- Form validation runs before the review step. The review confirmation identifies the selected employee, leave type, date range and full/half-day duration, and explicitly states that the new request remains Pending.
- The leave request API is called only after the reviewer confirms. Cancelling the confirmation leaves the form intact and makes no write request.
- Closing a populated leave request form requires explicit discard confirmation. Empty forms may close directly.
- Creating or editing a school holiday requires a separate confirmation that identifies the holiday name, inclusive date range, day count and selected Academic Year. The write occurs only after confirmation.
- Closing a populated holiday form requires explicit discard confirmation. Empty forms may close directly.
- Existing approve/reject decision modal, pending-request cancellation confirmation, and holiday deactivate/reactivate confirmations remain in place. Duplicate submissions remain guarded while writes are pending.
- Confirmation dialogs must not bypass permission checks, server validation, audit transactions, or the existing attendance conflict rules.


## 13. Leave Requests layout and employee selection UX (2026-12-04)

- The Leave Requests / Applications workspace uses the full available content width; it must not retain the two-column layout reserved for multi-panel views.
- The "New request on behalf of staff" form remains in its dedicated modal and uses a searchable employee combobox rather than a long unfiltered dropdown.
- Search matches employee name, employee code and designation; only active employees with an explicitly complete profile are selectable.
- The selected value displays the employee name and employee code. Empty search results have a clear message; keyboard navigation and selection are supported.
- The current staff list is filtered client-side. If staff lookup is later changed to server pagination/search, the picker must query by search term and preserve the same eligibility and school-scope rules.
- Shared Select popups used inside modals must layer above modal content and remain included in the modal keyboard focus flow.
- Preserve the existing responsive layout, centralized design tokens and shared form typography; this change must not alter global font sizing or other pages' grid layouts.


## 14. Leave Requests and Holiday Calendar UI corrections (2026-12-04)

- Leave Requests is a single-panel view and the Applications panel must span the full available workspace width at mobile, tablet and desktop sizes.
- The on-behalf request form exposes one primary submit action only: **Submit request**. After valid fields are entered, clicking it opens the existing confirmation dialog; the request is sent only after explicit confirmation. Do not show a second submit/review action inside the form.
- Holiday Active / Inactive / Total summary chips must have clear vertical spacing from the Academic Year selector and the holiday list.
- Shared Modal scroll locking must be safe for nested confirmation dialogs. Closing nested and parent dialogs, including after a successful holiday category edit, must always restore the page's original body overflow state so the page remains scrollable without a reload.

## 15. Staff Management Leave and Holidays navigation (2026-12-04)

- Leave and Holidays are separate top-level sections in the Staff Management navigation; do not nest a second Leave/Holiday tab bar inside either workspace.
- The Leave section opens directly on the applications list. The Holidays section opens directly on the Academic-Year-scoped holiday calendar.
- Navigation visibility is permission-specific: `staff.leave.read` controls Leave navigation; `staff.holidays.read` or `staff.holidays.manage` controls Holidays navigation. Holiday access must not expose Leave request data, and leave-only access must not expose holiday data.
- The Leave applications list is list-first. Keep Search and Status visible as the primary filters. Put Leave Type, Academic Year and From/To dates behind a collapsed-by-default Advanced Filters disclosure. Do not add a separate Staff dropdown: the existing search covers staff name and employee code as well as leave type and reason.
- Advanced filters continue to use the existing server-side query contract, date-bound validation, Academic Year boundaries, debounced search, stable 50-row pagination and page reset behavior. Clear filters restores the default Pending status and clears all optional filters.
- Keep the New request action and Refresh beside the Applications heading. Preserve all existing decision, cancellation, create-confirmation, holiday-confirmation, audit and permission behavior.
- Do not alter shared typography, global page grids or other Staff workspaces to achieve this layout.


## 16. Existing pending request preflight (2026-12-04)

- Before opening the new-request confirmation, retrieve the Pending request count and a date-overlap check for the selected employee within the authenticated school scope. The summary query returns at most two rows; individual details are returned to the dialog only when the total is exactly one.
- A Pending request whose inclusive date range overlaps the proposed request blocks submission before the confirmation step and displays a clear validation message. The create endpoint retains its transactional overlap check as the final authority, including concurrent submissions and Approved overlaps.
- If there is exactly one non-overlapping Pending request, the confirmation displays its leave type, date range and Pending status, plus a note that the new request may still be submitted.
- If there are two or more non-overlapping Pending requests, the confirmation displays only the total count and a concise warning; it must not render a variable-length request list.
- Rejected and Cancelled requests are not included in the pending summary. The user may submit another non-overlapping request after acknowledging the confirmation.
- If the preflight lookup fails, do not open the confirmation or submit the request; show a retryable error and preserve the form values.
- Confirmation values use restrained emphasis (font weight 600, no underline); the pending summary uses a compact, token-based warning surface.

## 17. Attendance Monthly Summary — detailed School Holiday Calendar context (2026-12-04)

- The School Holidays panel under Staff Attendance > Monthly Summary is a descriptive calendar, not a bare date/name list.
- Show the selected month label and total holiday count, plus separate counts for This month, Upcoming and Already passed. Upcoming means the holiday's inclusive end date is today or later in the school's local date; passed means its end date is before today.
- Each holiday displays its saved name, inclusive date or date range, configured category, weekday/weekend information, and optional administrator-entered description.
- Category is taken from the saved holiday record and must not be guessed from the name or date: National/Public, State/Regional, Religious/Festival, Vacation/Seasonal Break, School Closure/Special, or Other.
- Weekday information is calculated from the date-only value in UTC calendar arithmetic to avoid timezone shifts. A single-day record identifies its weekday and explicitly labels Saturday/Sunday as Weekend. A multi-day range displays total inclusive calendar days and the count of Saturdays and Sundays contained in the range.
- A weekend label describes which day of the week the date falls on; it does not replace or infer the holiday category. For example, a Sunday National/Public Holiday remains a National/Public Holiday and is also identified as Sunday · Weekend.
- Keep all dates in DD-MM-YYYY display format while retaining ISO date-only values in machine-readable dateTime attributes.
- This is a read-only presentation of existing active holiday records. It does not auto-import public holidays, infer religious observances, create weekend holidays, modify holiday records, or change attendance totals.
- Preserve permission isolation, selected Academic Year boundaries, responsive layout, loading/error/empty states and the rule that calendar context does not silently mutate attendance.

## 18. Approved Leave Cancellation and Partial Cancellation (2026-12-04)

- Approved leave can be cancelled only for today and future dates, through Leave Management, with a mandatory reason and explicit confirmation. A past-only approved request is immutable.
- If an approved request begins before today and continues through today/future, preserve the original application range and all past approved dates. Cancel only the suffix from today through the original end date.
- If an approved request starts today or later, cancel the complete request range. Pending requests retain their existing cancellation flow.
- Never overwrite the original start/end dates. Store the cancellation start/end, reason, cancelling administrator and timestamp separately. The effective approved end date is the day before cancellation starts.
- Show a partially cancelled request with its effective remaining approved range and a distinct Partially Cancelled status. Details/history must show the original range, cancelled range, reason, actor and timestamp. Fully cancelled requests retain their original range and cancellation history.
- Remove only linked Attendance L projections on cancelled dates in the same transaction as the cancellation and audit events. Never create synthetic Present or Absent rows. Released dates become unmarked and can be marked through the normal Attendance workflow.
- Attendance P/A/HD writes remain blocked on the still-approved historical portion. Monthly Summary counts the remaining L projection once; cancelled dates count only if a later attendance mark is saved.
- Substitute coverage may be scheduled on dates released by cancellation, but remains blocked on the effective approved portion.
- Cancellation must be school-local (Asia/Kolkata), concurrency-safe against other leave/attendance timeline writes, school-scoped, and fully audited. The database down migration must refuse rollback once cancellation history exists rather than silently reactivating dates.
