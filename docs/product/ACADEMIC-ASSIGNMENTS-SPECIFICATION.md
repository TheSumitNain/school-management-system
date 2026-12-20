# Academic Assignments — Product & Technical Specification

**Status:** Core permanent assignment lifecycle implemented; automated backend and focused Academic Assignment browser coverage passed on the feature branch as of 2026-12-06. Full frontend suite still has unrelated failures, and authenticated local manual acceptance remains pending. This document records approved behavior and verified implementation status; a feature is not considered manually accepted merely because automated tests pass.
**Scope:** School Admin → Staff Management → Academic Assignments. Permanent teacher responsibilities only. Timetable scheduling and temporary acting coverage remain separate phases.

## 1. Product model

Academic assignment records a teacher's responsibility. A timetable records the actual day/period schedule. They are related but independent:

- **Subject Teacher:** Teacher + Academic Year + Section + Subject.
- **Permanent Class In-charge:** Teacher + Academic Year + Section.
- Class is derived from the selected Section; it is displayed for clarity, not independently selected or persisted on the assignment.
- Class In-charge does not imply that the teacher teaches every subject in the section.
- A section has exactly one active permanent Class In-charge. There is no Primary/Additional designation.
- A teacher may hold multiple subject assignments and may be Class In-charge for a different section, subject to eligibility and future timetable constraints.

## 2. Eligibility and authorization

- Assignment target must be an active staff principal in the same school, classified as Teaching, with active employment and the required Teacher role.
- School Admin must have the matching manage permission. Read and manage permissions remain separate:
  - `teacher_assignments.read` / `teacher_assignments.manage`
  - `class_incharge_assignments.read` / `class_incharge_assignments.manage`
- Enforce authorization and school/resource scope in API and repository/database layers; frontend checks are not security boundaries.
- Qualification mismatch is a warning by default, not a hard block, unless a separately approved school policy requires it.
- Inactive year, section, subject or ineligible teacher cannot receive a new assignment.

## 3. Assignment fields and lifecycle

### Common fields

| Field | Rule |
|---|---|
| Academic Year | Required; selected from available non-closed years |
| Section | Required; must belong to selected Academic Year |
| Teacher | Required; eligible active Teaching employee |
| Effective From | Required date |
| Effective To | Optional date; when supplied, must be on/after Effective From |
| Created By / Created At | Server-generated audit metadata |
| Revoked At | Server-generated, one-way revocation timestamp; history is retained |

Effective dates describe when the responsibility applies. Both dates are inclusive. Creation and revocation timestamps describe when the record was written or administratively revoked; they are not substitutes for effective dates. Effective dates must be within the selected Academic Year's start/end dates. Effective To may be blank for an ongoing assignment. A supplied Effective To must be on/after Effective From. Effective date overlap is prohibited for the same teacher + section + subject relationship, and for any two permanent Class In-charge assignments in the same section. A later successor may start the calendar day after the prior assignment ends. Enforce this consistently in database, API and UI; database protection is authoritative.

### Subject Teacher

- Required relationship: Teacher + Academic Year + Section + Subject.
- Subject must be active and valid for the selected section/class curriculum where that curriculum is configured. Do not silently offer unrelated school subjects if the curriculum relation can be queried reliably.
- Periods per week/workload target is deferred until the workload policy is approved; do not invent or store a guessed workload.
- Two assignments for the same teacher + section + subject may not have overlapping effective date ranges, even if one is future-dated. Different teachers may be assigned to the same section/subject for intentional co-teaching. Preserve prior records when a responsibility ends or is revoked.

### Permanent Class In-charge

- Required relationship: Teacher + Academic Year + Section.
- At most one permanent Class In-charge may be effective for a section on any date; overlapping date ranges are rejected, including future-dated assignments.
- A successor assignment may begin the day after the prior Effective To date. Replacing an in-charge requires an explicit end/revoke of the existing record and a new record; do not overwrite history.
- No Primary/Additional selector.

## 4. Separate workflows

- **Permanent assignment:** owned by Academic Assignments.
- **Timetable:** separate module; timetable entries must use authorized teacher/section/subject relationships. Timetable dependency preview and enforcement are a later phase.
- **Temporary Acting Class In-charge / Coverage:** later, separate dated workflow. It does not replace or mutate the permanent assignment and must have explicitly scoped permissions.
- Payroll, payability and salary effects are out of scope.

## 5. Existing implementation — audit baseline

The reviewed `work` branch already contains:
- Subject Teacher and Class In-charge list/create/revoke API routes.
- Separate read/manage permissions.
- School-scoped repository authorization, audit writes in the same transaction, and immutable/one-way revocation history.
- Database same-school foreign keys and active uniqueness constraints.
- Active Teaching eligibility checks, including database-level guards introduced by the later staff-type enforcement migration.
- Frontend Academic Assignments page with year filter, create dialogs, active/revoked lists and confirmation before revocation.
- Timetable APIs already validate active teacher assignments; do not rebuild the timetable module.

The original assignment tables currently store `assigned_at` and `revoked_at`, but do **not** store `effective_from` or `effective_to`. No free-text notes/reason field is part of the approved product contract. The current Subject Teacher create contract also does not accept these fields. The current UI does not expose them. These are verified gaps, not completed functionality.

## 6. Implementation batches

### Batch 1 — Subject Teacher assignment lifecycle
- Add an additive V87 migration for effective dates only; preserve the V17/V18 append-only history rules and the V26 timetable relationship/guard.
- Backfill legacy `effective_from` from `assigned_at` converted to the school's IST calendar date and clamped to the saved Academic Year boundaries. Leave legacy `effective_to` NULL because no historical effective end date is recorded; preserve `assigned_at` and `revoked_at` unchanged.
- Enforce required inclusive dates within the selected Academic Year's exact saved boundaries. `effective_to` is optional and must be on/after `effective_from`.
- Replace exact-active duplicate-only protection with serialized date-overlap protection for the same teacher + section + subject; different teachers may co-teach. Keep revoked history and one-way revocation.
- Extend repository, service, handler, API types and the existing UI create/list flow with only the approved fields.
- Update every current consumer of Subject Teacher responsibility: teacher roster access must use today's IST date; substitution eligibility must use its actual `cover_date`. Do not broaden teacher access based only on `revoked_at IS NULL`.
- The weekly timetable has no dated occurrences yet. Until Batch 3 adds date-aware timetable integration, only an assignment effective today with no Effective To may be attached to a weekly timetable; future-dated or finite assignments must not be used for timetable entries. Keep the existing V26 revoke-with-timetable guard intact.
- Preserve tenant scope, active Teaching eligibility, audit atomicity and history invariants. Add PostgreSQL integration, handler/service, API and Playwright regression tests for date bounds, overlaps, co-teaching, access expiry, substitutions and timetable safety.

### Batch 2 — Permanent Class In-charge lifecycle
- Apply the same effective-date and notes/reason contract.
- Preserve one active permanent in-charge per section.
- Add replacement/end lifecycle and tests without deleting history.

### Batch 3 — Timetable integration
- Validate timetable teacher/section/subject combinations against assignments effective on the scheduled date.
- Preview affected timetable entries before assignment end/revoke/change.
- Preserve historical timetable records and require explicit resolution of future conflicts.

### Batch 4 — Acting Class In-charge / temporary coverage
- Separate temporary coverage records from permanent assignments.
- Support one-day or date-range coverage with explicit scope and audit.
- Do not alter permanent assignment history.

## 7. Simplicity and data-minimization rules

- Keep the workflow fast: minimum required fields, minimum clicks and no speculative data collection.
- Subject Teacher form: Academic Year, Section (class is derived/displayed), Subject, Teacher, Effective From; Effective To is optional and shown only when an end date is known.
- Permanent Class In-charge form: Academic Year, Section, Teacher, Effective From; Effective To is optional and shown only when an end date is known.
- Do not add Notes, Reason, periods-per-week, Primary/Additional, extra categories, or fields that have no approved validation, workflow, reporting, security or audit purpose.
- Store only data required for the assignment lifecycle and audit/security. Server-generated actor/timestamp metadata is retained; do not collect free-text revoke reasons.

## 8. Cross-module date behavior

- Subject Teacher effective dates govern only the minimal four-field roster/directory visibility for the assigned section and eligibility for dated substitute coverage on the actual `cover_date`. A Subject Teacher assignment does not grant full enrollment-history access or Class In-charge attendance authority.
- Full student enrollment history is available to School Admin and a currently effective Class In-charge for the student's section, subject to the existing school scope and permissions. A Subject Teacher alone must not gain this access.
- Class In-charge student roster, enrollment-history and attendance authorization requires the assignment to be effective on today's Asia/Kolkata date, in addition to same-school, active Teaching and permission checks.
- Weekly timetable entries do not store a calendar occurrence date. Until Batch 3 adds date-aware timetable integration, only an assignment effective today with no Effective To may be attached to a weekly timetable. Future-dated or finite-range assignments must not be attached.
- Preserve the existing V26 timetable dependency/revoke guard. Batch 3 must add a dependency preview before ending/revoking/changing an assignment and require explicit resolution of future conflicts; historical timetable records must not be silently deleted.
- Temporary Acting Class In-charge coverage remains a separate later workflow and must not mutate the permanent assignment.

## 9. Documentation and verification rules

Update this specification, the Staff Management roadmap, migration/database documentation, API contract documentation, UI/UX decision log and test evidence alongside each implementation batch. Mark a batch complete only after code review and the relevant automated tests pass. Do not claim persistent-database migration or manual browser acceptance unless separately verified.


### Phase 1 implementation progress — V87 migration authored (2026-12-05)

- Added `000087_add_teacher_subject_assignment_effective_dates.up.sql` and its down migration on `work`.
- V87 adds `effective_from` / nullable `effective_to`, backfills legacy Effective From from `assigned_at` in Asia/Kolkata and clamps it to the Academic Year's saved boundaries, while preserving `assigned_at` and `revoked_at`.
- V87 enforces date ranges within the Academic Year, uses an advisory-lock-protected overlap check for the same teacher + section + subject (different teachers may co-teach), and adds a lookup index. It contains no Notes/Reason fields.
- For rolling compatibility, the database trigger supplies a current-IST/clamped Effective From when an older client omits it. The new API/UI will still make Effective From explicit and required.
- Migration has been authored/committed only; it has NOT been run against any database. No backend/frontend code or automated tests have yet been changed/run for this migration.


### Phase 1 — Subject Teacher dates: repository, API and UI batch (2026-12-05)

- Added date fields to the Subject Teacher repository model and list/create queries; the public API requires `effective_from`, accepts optional `effective_to`, validates date syntax/order, and maps same-teacher overlap to HTTP 409 with a field error.
- Preserved the existing service/repository interfaces for legacy callers while adding the date-aware creation method. Legacy internal callers use the V87 DB trigger's IST/current-year-clamped default; the public endpoint does not permit omission.
- Updated the existing Staff Management assignment screen: required Effective From, optional Effective To, Academic Year min/max constraints, IST-based default clamped to the selected year, and effective period in the assignment list. No new page or unnecessary fields.
- Added PostgreSQL integration assertions for returned effective dates and rejection of overlapping ranges.
- These changes are committed on `work`, but have not been built or tested in a local runtime. The V87 migration has not been run against a database. Student roster authorization and substitution date checks remain a required follow-on before Phase 1 can be called complete.


### Phase 1 — assignment date enforcement across consumers (2026-12-05)

- Updated the teacher student-enrollment roster authorization to grant Subject Teacher roster visibility only when today's Asia/Kolkata date falls inside the assignment's effective range. Class In-charge authorization remains unchanged pending Phase 2 date support.
- Added V88 database guards: weekly timetable entries can only reference an assignment effective today with no Effective To (weekly timetable has no occurrence date); dated substitute coverage requires the substitute's matching Subject Teacher assignment to be effective on `cover_date`.
- V88 retains V26's timetable dependency/revoke guard and V60's substitution validation; the new guards are additive.
- V88 and the roster query change are authored/committed but have not been run against PostgreSQL. No build, Go test, vet, typecheck, build or Playwright run has been performed in this environment. Phase 1 remains unverified until local validation and any resulting fixes.

## 10. Implementation update — permanent Class In-charge effective dates (V89)

The earlier audit-baseline statements in Sections 5–8 describe the state before the date-lifecycle batches. The following is the current implementation status and supersedes those earlier baseline notes where they conflict.

- V89 adds required `effective_from` and optional `effective_to` to permanent Class In-charge assignments. Legacy Effective From is backfilled from `assigned_at` in Asia/Kolkata, clamped to the saved Academic Year boundaries; legacy Effective To remains NULL because no reliable historical end date exists.
- V89 replaces the one-row-per-section active unique index with a serialized inclusive date-overlap guard. A section may have sequential non-overlapping permanent in-charge records; it cannot have two unrevoked records whose effective ranges overlap. The old V18 append-only history guard remains enabled after the one-time migration backfill.
- The Class In-charge create API now requires Effective From and accepts optional Effective To. The repository returns both fields and maps overlap conflicts to HTTP 409. Existing internal callers retain the DB-trigger IST default during rolling compatibility.
- The Academic Assignments form now uses the same minimum fields as Subject Teacher: Academic Year, Section, Teacher, Effective From and optional Effective To. Dates are constrained to the selected Academic Year's saved boundaries. The list displays the effective period and Scheduled / Active / Expired / Revoked status; the active count includes only assignments effective today in IST.
- Student roster, enrollment-history and student-attendance authorization now require the Class In-charge assignment to be effective on today's Asia/Kolkata date, in addition to existing same-school, active Teacher and permission checks.
- Access is intentionally differentiated: a current Subject Teacher assignment grants only the minimal four-field roster/directory view for its assigned section; it does not grant full enrollment-history access. Full enrollment history is available to School Admin and a current Class In-charge for the student's section. This keeps the subject-only roster permission from expanding into admission and enrollment history.
- PostgreSQL integration coverage now checks returned date fields, adjacent non-overlapping successor ranges, inclusive overlap rejection and out-of-year rejection.

**Verification state:** V89 and the related backend/frontend changes are authored on `work`. They have not yet been applied to a local PostgreSQL database or validated with the local Go/TypeScript/Playwright commands. Do not mark Batch 2 complete until those checks pass. Timetable dependency preview and Acting Class In-charge remain later phases.

## 11. Assignment end / replacement workflow — approved implementation direction

The goal is to end or replace a responsibility with the fewest necessary admin actions, without losing history or silently changing the timetable.

### Shared behavior

- Prefer an explicit **End assignment** action over immediate destructive-looking revoke. The admin supplies the effective end date; the record remains in history and its inclusive Effective To is set. Revoked At remains a separate administrative audit timestamp for exceptional immediate revocation, not a substitute for the effective end date.
- Do not ask for a free-text reason, notes, or a second confirmation when the first confirmation already summarizes the exact change. Show one concise impact review and one final confirmation only when the operation changes linked records.
- A dependency preview must be read-only and scoped to the selected assignment. Do not fetch unrelated timetable data or make repeated per-period API calls; return all affected weekly entries in one request.
- If there are no dependencies, ending the assignment requires only the end date and one save/confirmation. Do not show a redundant preview screen.
- Preserve all assignment and audit history. Never silently delete timetable entries.

### Subject Teacher assignment

- Before ending/replacing an assignment that is linked to weekly timetable entries, show the affected entries together (day, period, section, subject, current teacher).
- Offer one bulk replacement teacher when a single eligible teacher can take all affected entries. The candidate must have an effective Subject Teacher assignment for the same academic year, section and subject, and the timetable must remain conflict-free. Validate the complete proposed change atomically on the server; do not rely on a frontend-only preview.
- If a single replacement is not valid for every affected entry, show only the entries that need a different resolution. Admin may select eligible replacements per unresolved entry or explicitly remove selected weekly entries. Removal is always explicit and audited.
- Do not mutate timetable entries during preview. On confirmation, resolve all selected timetable changes and set the old assignment's Effective To in one database transaction. If any conflict or concurrent change occurs, roll back the entire operation and return a useful conflict response; never partially apply it.
- Until timetable occurrences have calendar dates, describe these dependencies as weekly timetable entries. Do not claim to distinguish historical from future lessons.

### Permanent Class In-charge

- Changing the Class In-charge does not require timetable edits. The admin chooses the new eligible teacher and effective start date in the replacement flow.
- End the existing in-charge on the preceding day and create the successor assignment from the selected start date, preserving both records. Validate the section's inclusive date ranges atomically and prevent any gap/overlap only where the admin's chosen effective dates imply one; do not silently alter dates.
- Use one combined replacement confirmation rather than a separate revoke confirmation followed by a second create confirmation.
- If the admin only wants to end the role without a successor, collect the Effective To date and save once.

### API and data safety

- Preview endpoints must be read-only, school-scoped, permission-gated and return compact dependency data in one response. They must not create audit events for a read-only preview.
- The final mutation endpoint must re-check assignment ownership, permissions, current assignment state, date bounds, timetable dependencies, replacement eligibility and timetable conflicts inside the same transaction that applies the change.
- Use idempotent conflict behavior for repeated submissions; a stale preview must not authorize a changed timetable state.
- The UI should load the preview only after the admin chooses End/Replace, not during initial page load. Do not add background polling or extra list fetches.

**Status:** Product direction approved for implementation. This section defines the intended workflow; it does not claim the end/replacement APIs or UI are implemented. Automated tests and migration review are required before marking the lifecycle complete.

### Implementation progress (dependency preview batch)

- Implemented `GET /school/teacher-assignments/:assignmentID/dependencies`, a permission-gated, school-scoped, single-query preview of all linked weekly timetable entries. The preview is read-only and returns an empty array when no entries are linked.
- Added the typed frontend API client and wired the current Subject Teacher revoke confirmation to fetch this preview only after the admin selects Revoke. If linked weekly entries exist, the UI lists a compact summary and blocks the existing revoke request rather than letting the admin encounter a database-trigger failure or lose timetable context.
- Added repository integration coverage for the empty preview and foreign-school access denial, plus Playwright coverage for the dependency guard.
- **Not yet implemented:** explicit End Assignment date, bulk replacement/removal of linked timetable entries, atomic mutation, and one-step Class In-charge replacement. The current revoke endpoint remains for assignments without timetable dependencies only. Do not treat the lifecycle workflow as complete until these items and CI/browser validation pass.


### Implementation progress — V90 Effective To history guard (2026-12-06)

- Added V90 up/down migrations to support a one-time, one-way transition from an open-ended assignment to a finite inclusive Effective To date.
- The V18 history guard continues to reject deletes, identity edits, changes to Effective From, edits after revocation, and attempts to clear/change an already-set Effective To. Immediate administrative revocation remains a separate one-way transition.
- Subject Teacher date validation now runs for Effective To updates as well as inserts, rechecking Academic Year bounds and same-teacher/section/subject overlap at the database boundary.
- The down migration restores the prior revocation-only guard and insert-only Subject Teacher date trigger without erasing Effective To data.
- **Not yet implemented or verified:** application-level End Assignment mutation, timetable resolution/replacement, Class In-charge successor transaction, migration execution, and automated tests. V90 is authored on the feature branch only; do not apply it to the production-like database.


### Phase 3 preparation — safe assignment end-date database guard (V90, 2026-12-06)

- Added V90 migration files for a narrowly scoped, one-time `effective_to` update on an otherwise unchanged active assignment. Assignment identity and Effective From remain immutable; Effective To cannot be cleared; revoked rows remain immutable; revocation remains a separate one-way transition.
- Extended Subject Teacher effective-date validation to UPDATE as well as INSERT, so Academic Year boundaries and same-teacher/section/subject overlap rules remain database-enforced when an end date is recorded.
- Class In-charge end-date updates continue through the existing V89 date/overlap trigger.
- A Subject Teacher assignment with any linked weekly timetable entry cannot receive an Effective To date or be revoked. Weekly timetable rows have no occurrence date, so ending such an assignment safely requires the separate explicit timetable-resolution workflow first. No timetable entry is deleted or reassigned by this migration.
- Migration is authored on `feature/academic-assignment-lifecycle` only. It has NOT been run against PostgreSQL. Repository/API/UI end-date workflow, transactional replacement, and integration tests are still outstanding; this batch is not complete until those are implemented and validated.


### Implementation progress — End Assignment vertical slice (2026-12-06)

- Reused the existing V90 migration 000090_allow_assignment_effective_end (there must be only one migration per version). It allows one-time Effective To updates while preserving immutable identity, one-way revocation and Academic Year/overlap validation.
- Extended that same V90 migration with a database guard: Subject Teacher assignments linked to weekly timetable entries cannot be ended or revoked until those dependencies are explicitly resolved. The down migration removes this guard while retaining already-recorded Effective To values.
- Added transactional repository operations for ending Subject Teacher and permanent Class In-charge assignments. Each operation rechecks manage permission, updates only an active open-ended row, writes an audit event, and commits the date change and audit together.
- Added POST /school/teacher-assignments/:assignmentID/end and POST /school/class-incharge-assignments/:assignmentID/end, both accepting an effective_to YYYY-MM-DD date.
- Added UI End Assignment actions with a date bounded by Effective From and the selected Academic Year's end. Subject Teacher end opens the dependency preview on demand and blocks submission when weekly entries remain linked. Existing immediate Revoke remains a separate exceptional action.
- Added Playwright coverage for the Subject Teacher and Class In-charge end-date UI flows.
- NOT complete / not yet verified: migration execution, backend integration tests for end-date transactions and trigger behavior, bulk/individual timetable dependency resolution, atomic Class In-charge successor replacement, and full CI/browser validation. Do not merge or run migrations against the persistent school_management database yet.


### Implementation progress — atomic Subject Teacher timetable resolution (2026-12-06)

- Extended the existing Subject Teacher End Assignment endpoint to accept one explicit resolution per linked weekly timetable entry: replace with another valid assignment for the same Academic Year, section and subject, or explicitly remove that selected weekly entry.
- The repository requires both assignment-management and timetable-management permissions only when linked timetable rows need changes. It locks the selected assignment and live dependency rows, compares the submitted resolution IDs with the complete current dependency set, and revalidates each replacement teacher and assignment inside the transaction.
- Replacement assignments must belong to the same school/year/section/subject, be assigned to a different currently active Teaching teacher, be effective on today's Asia/Kolkata date, and have no Effective To. This follows the existing rule that weekly recurring timetable rows cannot reference future-dated or finite assignments because they have no occurrence dates.
- If linked weekly entries exist, the old assignment's Effective To must also be today's Asia/Kolkata date. Because the recurring timetable has no occurrence dates, applying a past/future end date while replacing its current weekly template would misrepresent when the replacement applies. Future-dated timetable changes require a later date-aware schedule model.
- Timetable replacements and explicit removals each write audit events. Assignment Effective To and its audit event are committed in the same transaction. A stale/partial resolution or timetable slot conflict rolls back the whole operation.
- The assignment-end modal now presents each linked weekly entry with a replacement/remove choice. If exactly one eligible replacement assignment exists, it is preselected for each entry to avoid repetitive admin steps. Users without timetable.manage cannot resolve linked rows.
- Added PostgreSQL integration coverage for a mixed replacement/removal transaction and rejection of incomplete dependency resolution. Added Playwright coverage for choosing a replacement and explicitly removing a weekly entry.
- **Validation pending:** the new implementation has not yet passed CI after these commits; local Go tests/vet, frontend typecheck/build and Playwright have not been run. Keep PR #8 Draft and do not apply migrations to the persistent `school_management` database.


### Implementation progress — atomic permanent Class In-charge replacement (2026-12-06)

- Added a dedicated Replace action for an active permanent Class In-charge assignment.
- The admin selects the successor Teacher and Effective From date. The previous assignment ends the day before the successor starts, with no overlapping responsibility interval.
- Backend revalidates the current assignment, same-school successor eligibility, date range and academic-year boundary inside one transaction. It updates the previous row, creates the successor row and writes both audit events atomically.
- A database overlap conflict or audit failure rolls back both changes. Previous assignment history is retained.
- Added PostgreSQL integration coverage for successful replacement and rollback on successor-audit failure, plus Playwright coverage for the one-request replacement flow.
- Validation of this batch is pending; keep PR #8 Draft.

## 12. Consolidated implementation and verification checkpoint — 2026-12-06

The implementation batches described above have now been delivered on `feature/academic-assignment-lifecycle`:

- Subject Teacher and permanent Class In-charge Effective From / optional Effective To lifecycle, including legacy date backfill, Academic Year bounds, inclusive overlap protection and retained history (V87–V89).
- Effective-date authorization for Subject Teacher roster visibility, Class In-charge roster/enrollment-history/attendance access, dated substitution coverage, and weekly timetable eligibility (V88/V89).
- Read-only, permission-gated Subject Teacher timetable dependency preview loaded only when the admin starts the end workflow.
- Transactional End Assignment operations for both assignment types, with same-transaction audit events and immutable history.
- Atomic Subject Teacher timetable resolution: explicit replacement or explicit removal for every linked weekly entry; complete live dependency revalidation; required timetable permission; conflict/audit rollback; and today's-IST restriction for weekly-template changes.
- Atomic one-step permanent Class In-charge replacement, retaining the prior row and writing both audit events in one transaction.
- Database guard prevents ending/revoking a Subject Teacher assignment while linked weekly timetable entries remain unresolved.

### Verified automated results

Latest CI for commit `6e4b9a0549737d7e6469c48fd8379fe9740c387d`:

- Backend CI run [47619722367](https://github.com/TheSumitNain/school-management-system/actions/runs/47619722367): **PASS** — migrations applied to the ephemeral CI database, full Go/PostgreSQL integration suite passed, and `go vet` passed.
- Frontend CI run [47619722299](https://github.com/TheSumitNain/school-management-system/actions/runs/47619722299): TypeScript/Vite production build **PASS**; full Playwright suite **197 passed, 11 failed, 1 flaky**.
- All relevant Academic Assignment browser scenarios in that full Playwright run passed, including legacy create/revoke workflow, read-only permission/history views, staff-profile assignment history, Subject Teacher validation/revoke history, failed-refresh stale-row clearing, Class In-charge validation/revoke history, end-date flows, and permanent Class In-charge replacement.
- The 11 full-suite failures are in other Staff/Leave/Attendance/Settings/report/responsive scenarios; they are not evidence of a failure in the Academic Assignment scenarios. Keep them visible as broader-suite failures and do not silently label the full frontend suite green.
- The legacy Academic Assignment workflow that previously lacked a dependency-preview route mock now passes.

### Remaining acceptance gates

- Local Windows validation by the user: full backend Go/PostgreSQL tests + vet; frontend design-token/typecheck/build; focused `e2e/teacher-assignments.spec.ts`.
- Authenticated manual browser acceptance for School Admin with manage permissions and read-only/no-manage access, including date boundaries, overlap rejection, Subject Teacher roster scope, Class In-charge access scope, dependency replacement/removal, and successor history. The linked-weekly-entry End Assignment preview was manually inspected and cancelled on 2026-12-20.
- Confirm the local migration is applied only to `school_management_test` during validation; do not apply to the persistent `school_management` database as part of this checkpoint.
- Acting/temporary Class In-charge coverage remains a separate deferred workflow (Phase 4). Date-aware timetable occurrences remain a future capability; weekly timetable rows have no occurrence dates.

**Release state:** Core Academic Assignments implementation is available on the feature branch for manual testing. PR #8 remains Draft until local validation and authenticated manual acceptance are complete. Do not claim the tab is 100% complete before those gates pass.


### Scheduled and historical Class In-charge actions

- A future-dated assignment is shown as **Scheduled** until its Effective From date (Asia/Kolkata).
- A Scheduled assignment may be replaced with a later successor or have its Effective To shortened, provided the successor/end date does not precede Effective From and remains within the Academic Year.
- Immediate revocation of a Scheduled assignment is presented as **Cancel scheduled assignment**, with confirmation text explaining that it will never become effective. The record and audit history remain retained.
- A currently effective assignment exposes Replace, End assignment and exceptional Revoke actions.
- An expired/ended or already revoked historical assignment is read-only; it must not expose lifecycle mutation actions.
- The End Assignment date picker must enforce Effective From as its minimum and the Academic Year end as its maximum. The server remains authoritative for these boundaries.

## 13. Latest implementation and acceptance update — 2026-12-06

This section supersedes earlier "pending implementation" and verification statements where they conflict with the later implementation commits and validation evidence. Earlier entries remain as chronological history.

### Latest branch state

- Feature branch: `feature/academic-assignment-lifecycle`.
- Latest reviewed commit: `564c254c9519b1913bdc1f863241d8ff87d1c8d2`.
- PR #8 remains Draft and unmerged.
- V90 remains unchanged after it was applied to an existing database; V91 is an additive fix for the assignment history guard. Do not rewrite already-applied migrations.

### Local automated validation on the latest reviewed commit

The user ran the following on Windows after pulling commit `564c254c`:

- Full backend `go test -count=1 ./...` with PostgreSQL integration tests: PASS.
- `go vet ./...`: PASS.
- Frontend `npm run typecheck`, including the design-token check: PASS.
- Frontend `npm run build`: PASS.
- Focused `npx playwright test e2e/teacher-assignments.spec.ts`: **6 passed**.

The automated browser tests cover Subject Teacher create/error/revoke history, stale-row clearing after failed refresh, Class In-charge create/error/revoke history, both end-date flows, atomic permanent Class In-charge replacement/history, and scheduled Class In-charge cancellation wording/actions.

### Local database and authenticated manual acceptance

- The user applied migrations successfully to the local application database `school_management`; the migration command reported: `Database migrations completed successfully`. Automated Go integration tests were run against `school_management_test`.
- Subject Teacher creation, end-date persistence, refresh persistence and empty dependency preview were manually checked.
- Class In-charge creation, atomic replacement and retained history were manually checked. The old assignment remains Active through its inclusive Effective To date; the successor is Scheduled from the following date.
- Scheduled Class In-charge End Assignment date bounds were checked: minimum is its Effective From date and maximum is the Academic Year end.
- Overlapping Class In-charge and Subject Teacher assignments were rejected with field-level errors.
- Non-Teaching staff were excluded from both Teacher selectors.
- Effective From and Effective To boundaries were checked against Academic Year 2026–27.
- Revoke dialogs were opened for inspection but not confirmed.

### Clarification: End Assignment action visibility

The UI intentionally renders End Assignment only for assignments whose Effective To is blank. The current manually inspected Subject Teacher record has Effective From and Effective To both equal to `2026-12-06`; it already has a finite end date on its start date, so it cannot be shortened to a valid earlier date. Its Revoke action remains a separate exceptional administrative action. This is not a missing action for that particular record.

### Still pending before release

- **MANUAL PASS (2026-12-20):** Inspected Priya Kapoor's Class 12 · Science · Chemistry End Assignment preview. It showed one legacy weekly timetable entry (Day 1 · Period 1 · Science), the legacy-entry end-date restriction, retained-substitution-history explanation, and the required replacement teacher control preselected to `test.ananya27`. The user cancelled without ending the assignment or changing timetable/substitution data. Automated tests already cover explicit timetable removal/replacement and atomic rollback.
- Qualification mismatch advisory is implemented using exact normalized specialization-to-subject matching only. It is a non-blocking review prompt; missing specialization data produces no warning, and no synonym/equivalence inference is made.
- Read-only/no-manage and the remaining authenticated access-scope checks must be included in the final acceptance review; automated permission and roster-scope tests exist.
- Acting/temporary Class In-charge and date-aware timetable occurrences remain deferred.

**Release state:** Keep PR #8 Draft and unmerged. The linked-weekly-timetable End Assignment preview was manually inspected and cancelled on 2026-12-20. Remaining release acceptance is the final authenticated read-only/no-manage access-scope checks; qualification advisory implementation and local validation are complete.

### Qualification mismatch advisory — implementation update

- Added a small, school-scoped `GET /school/teacher-assignments/qualification-review` endpoint, protected by `teacher_assignments.manage`. It validates that the selected principal is still an active Teaching Teacher in the same school.
- The endpoint reads specialization values only for the selected teacher and compares them with the selected subject name after trimming, case-insensitive comparison and collapsing whitespace. It does not load qualifications for every teacher, reuse the broader `users.read` qualification endpoint, or expose institution/score/verification details.
- When specialization data exists but none exactly matches the selected subject, the Subject Teacher form displays: “No exact specialization match was found … Please review the qualification records.” This is a review prompt, not a judgement that the teacher is unqualified.
- Missing specialization data produces no warning. A failed advisory lookup does not block assignment creation. The warning itself never blocks assignment creation.
- Synonyms, abbreviations, subject equivalence, degree-level eligibility and regulatory requirements are deliberately not inferred from free text. A future structured mapping would need explicit product rules.
- Added Playwright coverage for a mismatch warning, its disappearance for an exact match, and the fact that assignment creation remains available.
- **Validation:** user-run full backend PostgreSQL integration tests, `go vet`, frontend typecheck/design-token check, production build and focused Academic Assignments Playwright all passed on the feature branch. The user manually confirmed both mismatch warning and missing-specialization no-warning behavior. Endpoint permission/school scoping also has automated coverage.


## 14. Latest follow-up — empty dependency preview and local verification (2026-12-06)

- Fixed the End Assignment dialog so a successful Subject Teacher dependency preview with zero linked weekly timetable entries displays: “No linked weekly timetable entries. Assignment history will be retained.” Previously the empty response was fetched but rendered no visible content.
- Added a focused Playwright assertion for the empty-preview state. The user pulled the change and reported **6/6 tests passed** in `e2e/teacher-assignments.spec.ts`.
- The user manually confirmed the empty-preview message is visible in the Rahul Sharma / Class 12 · Science / Chemistry End Assignment dialog and cancelled without ending the assignment.
- Still pending: manually inspect a Subject Teacher assignment with one or more linked weekly timetable entries and verify the preview plus explicit resolution controls; do not mutate the real timetable during inspection.
- The qualification mismatch advisory is implemented and manually checked: a recorded Mathematics specialization displayed the advisory for Chemistry, while missing specialization data did not display a warning and did not block assignment creation.
- PR #8 remains Draft and unmerged. Acting/temporary Class In-charge and date-aware timetable occurrences remain deferred.


## 15. Latest local verification — 2026-12-06

- After the read-only lifecycle-visibility regression test was made deterministic in commit `a88bfe7bcffab6f91fa328d999aa2895653bf66c`, the user pulled the latest feature branch and reran the complete focused `e2e/teacher-assignments.spec.ts` suite: **8 passed (30.0s)**.
- The user also ran the full backend `go test ./...` with `RUN_POSTGRES_INTEGRATION_TESTS=1` against `school_management_test`, followed by `go vet ./...`: both passed. The output included the repository and service integration packages.
- Earlier local frontend checks for the dependency empty-state change passed `npm run typecheck`, `npm run build`, and the focused assignment E2E suite; the latest focused suite includes the read-only permission regression.
- GitHub Actions for commit `a88bfe7` were still in progress at the time this note was prepared. The preceding full Frontend CI run had **200 passed, 11 failed, 1 flaky** across the wider application; its Academic Assignment read-only test failure was a duplicate navigation locator and has been fixed in `a88bfe7`. Other failures were in unrelated Staff, Leave, Attendance, Reports and responsive scenarios. Do not describe the full frontend suite as green.
- **Remaining manual acceptance:** inspect a Subject Teacher assignment with one or more linked weekly timetable entries and verify the dependency preview and explicit resolution controls, then cancel without mutating real timetable data. Existing automated tests cover dependency replacement/removal, transaction rollback and permission denial. Do not seed dummy timetable entries in the persistent `school_management` database.
- PR #8 remains Draft and unmerged. Acting/temporary Class In-charge and date-aware timetable occurrences remain deferred. Do not declare the feature 100% complete until the linked-entry manual review and final CI status are recorded.


## 16. Final regression testing strategy (2026-12-07)

- The user has decided to defer the final broad regression run until the remaining application pages/work are ready, so the affected pages can be tested together in one coordinated final testing cycle.
- Until that combined cycle, run only focused tests required by a specific code change, regression, or unresolved safety gap on the Academic Assignments page.
- Do not rerun tests that have already passed unless a relevant production-code change or a newly discovered issue justifies rerunning them.
- The final combined cycle should include the remaining pages in scope at that time, plus the relevant Academic Assignments regression coverage; record the exact commands, pass/fail counts, and any unrelated pre-existing failures.
- Keep PR #8 Draft and unmerged until the user explicitly approves the next step. Do not treat deferring broad regression testing as permission to skip targeted validation for new changes.


## Timetable Versions page interaction (2026-12-20)

- **UI:** The Versions tab now presents all timetable versions as compact expandable list cards. Each card shows version name/revision, scope, weekday coverage, priority and status.
- **INTERACTION:** Selecting a version expands its configuration inline beneath the version list. Only one version can be expanded at a time; selecting another switches the open workspace, and selecting the expanded version again collapses its configuration.
- **CONFIGURATION:** Weekday calendar, periods, timetable allocations and publication readiness/preview remain associated with the selected version. Existing configuration forms and safeguards are retained; collapsing or switching versions does not mutate version data.
- **CREATE:** The existing Create version modal remains in the page heading. Successful creation continues to select and expand the newly created version.
- **TEST COVERAGE:** Timetable-version manager E2E now checks the empty list, post-create expanded state, collapse and re-expand behavior.
- **VALIDATION:** GitHub source and E2E changes committed. CI and browser confirmation pending. No real timetable version was created or published as part of this code change.
- **SCOPE / SAFETY:** Frontend UI, focused E2E and product documentation only. No backend/API/DB/migration/role/ACL changes. PR #8 remains Draft; timetable remains unpublished.
