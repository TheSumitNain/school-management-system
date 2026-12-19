# Timetable UX Roadmap

**Updated:** 2026-12-19  
**Product direction:** Make timetable setup and daily understanding simple for school administrators, teachers and staff.  
**Source of truth:** `docs/product/TIMETABLE-SPECIFICATION.md`

## Product principles

1. Start with school language and tasks, not database concepts.
2. Keep the common path short: configure school hours, choose a class, fill periods, review, publish.
3. Reveal advanced options only when needed (seasonal versions, section overrides, rooms/labs, double periods).
4. Show the result while editing; avoid forcing users to mentally combine forms and tables.
5. Explain conflicts in plain language and offer a clear next action.
6. Never silently overwrite published schedules, historical timetables or attendance.
7. Reuse shared controls and design tokens; compact, readable data on desktop/tablet/mobile.
8. Fetch only the data needed for the selected year, version, section, teacher or room. Debounce server-backed search.

## Roadmap overview

| Phase | Outcome | Main deliverables | Exit criteria |
|---|---|---|---|
| 0. UX foundation | Existing page becomes easier to scan and navigate | Clear view filters, mobile day navigation, meaningful empty states, simpler labels and action hierarchy | Admin can identify year, section and day context without horizontal-scroll confusion |
| 1. Timetable setup | Configure the school day once | Guided setup for working days, timing sets, periods and breaks; same-pattern vs different-day choice | School can represent Mon–Sat full days and a shorter Saturday without duplicate setup |
| 2. Timetable builder | Fill a class timetable quickly | Class-first editor, period-by-period grid editing, searchable teacher/subject assignment, copy day/section, double-period support | Admin can build a weekly section schedule without opening a modal for every slot |
| 3. Validation | Prevent mistakes before saving | Teacher/section/room conflict previews, workload and subject frequency warnings, server-side publish validation | Every blocking issue points to the exact day, period, resource and resolution |
| 4. Versions and seasons | Safe school-wide and section-specific schedules | School default + complete section overrides; date-bounded draft/published versions; automatic seasonal resolution | Date-based resolver selects the right published schedule; overlap rules enforced server-side |
| 5. Publish and history | Changes are predictable and reversible | Impact preview, publish confirmation, immutable historical snapshots, audit trail and replacement workflow | Future changes cannot rewrite past schedules; attendance remains untouched |
| 6. Views and outputs | Timetable is easy to consume | Class, teacher and room views; date lookup; print/PDF/CSV; teacher/student-facing permission-safe views | Users can find and print the timetable they need without admin-only data |
| 7. Hardening | Production readiness | Accessibility, responsive coverage, tenant isolation, query/performance audit, migration rollback and regression suite | Focused tests and final cross-page regression are green; docs match shipped behavior |

## Phase 0 — Immediate usability improvements

**Progress: Complete (2026-12-08).** Day filtering, empty-slot editor launch, local assignment search, responsive weekday navigation (including tablet portrait), selected-section empty state, accessible table headers/caption, and loading/error/empty-state announcements are implemented. The focused Playwright spec covers phone/tablet keyboard navigation, tablet and phone horizontal-overflow checks, accessible table semantics, reduced-motion behavior, field-validation focus/associations, and the removal-confirmation flow. The user-confirmed focused suite passed all 4 tests, including conflict preview, read-only permission boundaries, timetable load recovery and initial academic-year retry. Frontend typecheck/design-token check and production build had passed in the preceding application-code validation batch; the latest retry-fixture batch changed only tests and documentation. Phase 0 exit criteria are met; proceed to Phase 1 with a data-contract and existing-period compatibility audit before implementation.

**UI consistency follow-up (2026-12-19):** Re-audited the timetable workspace against `docs/design/DESIGN-TOKENS.md`. The header uses one right-aligned Add action with period/class choices; version-name, priority, section and weekday validation is inline and accessible; helper text and errors use shared form typography/semantic colors; disabled/destructive/info states use semantic tokens. A second CSS pass aligned remaining timetable spinner, action, pagination, empty-state and mobile spacing/geometry with shared tokens. Responsive checks cover the period editor and published operational week, minimum action targets, Add chooser and version-field validation. Latest CSS commit: `9cccd062e328bf164309509fb538d215c618d665`. Exact-head Frontend CI is running; do not mark validated until it completes. Manual Light/Dark visual acceptance remains a separate local acceptance gate.

Do this before adding complex version-management controls:
- Keep the weekly grid as the default desktop view.
- Add a simple day selector so a user can focus on one day without scrolling a wide table.
- Keep class/section and academic-year context visible.
- Make empty states tell the user the next action.
- Keep the common actions obvious: configure periods, add classes, refresh.
- Do not fetch new data merely to change a local view filter.

## Phase 1 — Guided school-day setup

Use a short setup flow:
1. Select academic year.
2. Choose working days (default Mon–Sat; school can change it).
3. Choose whether all working days use the same schedule or some days differ.
4. Define school timings and breaks in a simple ordered list.
5. Preview the day timeline and save.

Advanced options such as Saturday half-day and zero period should be available without cluttering the initial path.

## Phase 2 — Class-first timetable builder

Primary workflow:
1. Choose class/section.
2. See the week and periods as an editable grid.
3. Select a class/section and click an empty cell in the weekly grid.
4. The selected day and period are prefilled; search/type to find the assigned subject/teacher and show matching assignments only.
5. Confirm the slot and see conflicts immediately.
6. Copy a day or another section when useful.
7. Review the completed class timetable.

The system should never require scrolling a long teacher list. Search should be debounced if it calls the server; local filtering should remain local.

## Phase 3 — Validation and conflict guidance

Validate teacher, section and room collisions, active academic assignment, teaching/break period, working-day eligibility, period times, daily/weekly workload and configured subject frequency. Recheck on the server at save and publish. Distinguish hard errors from explainable warnings.

## Phase 4 — School default, section override and seasonal versions

Implement the locked decisions:
- A school-wide default applies to every section without an applicable override.
- A section override is a complete schedule for that section, not a cell-by-cell merge.
- Each published version has an inclusive effective date range within one academic year.
- Seasonal versions activate automatically from their date ranges.
- School-default versions cannot overlap one another; overrides cannot overlap for the same section. Different sections may have overlapping overrides.
- Gaps show an explicit unconfigured state.
- Drafts can overlap while being prepared, but invalid overlaps cannot be published.

## Phase 5 — Safe publishing and history

Preview the impact on sections, teachers, rooms and dates before replacing a future published schedule. Keep published history immutable. Any correction creates a new revision/replacement with who/when/why audit data. Past attendance and timetable snapshots are never modified.

## Phase 6 — Timetable views and exports

Offer class/section, teacher, room/lab and date-specific views using the same effective-version resolver. Add print-friendly PDF/CSV export. Student/teacher-facing access must be permission-scoped and must not leak other classes' information.

## Phase 7 — Release gates

- Backend: tenant isolation, date-range constraints, overlap rules, effective-version resolution, concurrency-safe publication, immutable history.
- Frontend: keyboard-accessible grid, readable mobile day view, shared form components, clear empty/error/loading states.
- Tests: repository integration, service/handler validation, Playwright setup/editor/publish flows, season boundaries, section fallback/override, teacher/room/section conflicts, historical preservation.
- Operations: migration forward/backward review, existing timetable data migration, no destructive backfill.
- Final broad regression remains grouped with the rest of the application's planned final test pass.

## Implementation sequencing and guardrails

- Implement phases in order; do not build seasonal UI on top of the current year-wide periods table because that table cannot represent independent timing sets safely.
- Before versioning migrations, audit all existing timetable consumers, substitutions and academic-assignment lifecycle hooks. Preserve stable references to old entries.
- Avoid changing academic-assignment lifecycle behavior without a dedicated compatibility test.
- Ship a usable slice at each phase; do not expose controls before their backend rules exist.
- The current weekly timetable is the compatibility baseline until the new version resolver and migration are complete.


## Existing timetable consumer audit — 2026-12-08

**Audit status:** Initial schema, repository, service, handler, route, substitution and academic-assignment lifecycle review completed. No schema change is approved by this audit.

### Confirmed dependencies and safeguards

- `timetable_entries` is the stable recurring weekly allocation record. Each row is school/year/section/subject/teacher/teacher-subject-assignment/period scoped with composite foreign keys.
- Database unique indexes enforce one class per section slot and one section per teacher slot. The entry trigger requires an active teacher-subject assignment, active section/subject/teacher, open academic year and a non-break period.
- Teacher-subject assignment history is protected from deletion/identity mutation. The assignment-end workflow previews and locks all linked timetable entries, requires an explicit remove-or-replace resolution for every live dependency, and performs those resolutions atomically with the end date. When linked entries exist, the current workflow restricts the end date to the current IST date.
- Dated staff substitutions reference the recurring timetable entry and period with `ON DELETE RESTRICT`; therefore an entry with any substitution history cannot be deleted. Substitution records retain snapshots of class, section, subject, staff names, period timing and room.
- Current/future active substitutions block changes to their recurring timetable entry. Past/completed substitution history remains retained and does not block a future recurring-entry update. The substitution validation and timetable writes share advisory-lock coordination to prevent slot races.
- Periods are academic-year-wide today. Their time ranges cannot overlap within the year. Entries reference periods, and substitutions also reference periods; period deletion is therefore restricted while referenced. Editing a period changes the recurring timetable's displayed time because entries join the live period row, while existing substitution snapshots preserve their historical timing.
- Existing backend routes already support `PATCH /school/timetable/entries/:entryID` and `PATCH /school/timetable/periods/:periodID`. Repository save methods support update-by-ID and audit create/update actions.
- The current timetable page only calls the create-entry client path and exposes Remove; it does not expose Edit. The workload report endpoint exists and is permission-scoped, but is not yet surfaced in the page.


- **Additional assignment-lifecycle caveat:** the teacher-assignment end flow offers explicit remove-or-replace decisions for each linked timetable entry. Removal is still rejected when any substitution history references the entry (including cancelled/past history), because the FK/history guard preserves the referenced row. Replacement updates retain the same timetable entry and are allowed only when current/future active substitution guards permit it. The dependency preview now exposes retained substitution history and current/future active substitution blockers. The UI hides removal for entries with any history and requires current/future active substitutions to be cancelled before replacement; backend constraints remain authoritative.

### Implementation implications

1. A safe **Edit class** action can use the existing entry PATCH contract; no new table or migration is needed for that slice. The UI must seed the existing values, exclude the edited row from client-side section/teacher conflict checks, preserve the linked assignment identity unless the user deliberately selects another valid active assignment, and display server-side substitution/history errors clearly.
2. Do not offer Delete for entries with substitution history. **Implemented:** timetable entry reads expose a minimal `has_substitution_history` boolean via SQL `EXISTS`; the UI disables Remove for those entries, while the database trigger remains authoritative for races.
3. Editing a period is higher impact than editing one class: it changes the displayed time for every recurring entry using it. Before exposing period editing, add an impact preview listing affected entries and ensure current/future substitution rules and historical snapshots are respected.
4. Do not build seasonal timing sets, school-wide defaults or section overrides on the current academic-year-wide period model. Those require the versioned schedule model in the specification and a separate migration/consumer compatibility plan.
5. Before a versioning migration, extend this audit to every frontend/backend query and consumer of `timetable_periods` and `timetable_entries`, including any reporting/export or future attendance consumers, and test migration rollback with existing substitution history.

**Edit-class slice implemented:** the page now exposes Edit on each scheduled class, preloads the existing section/assignment/period/day/room, uses the existing PATCH endpoint, excludes the edited row from local teacher/section conflict checks, and labels the modal/save action clearly. Server errors for current/future substitution protection and retained substitution history now return specific conflict codes/messages instead of a generic invalid-input response. The focused Playwright spec now covers the edit form and PATCH payload; run it locally before treating this slice as verified.

**Edit-class repository coverage:** the PostgreSQL workflow integration test now exercises update behavior with active, cancelled and completed substitution coverage and verifies that historical snapshots remain unchanged. The broader consumer compatibility inventory is recorded below.

### Edit-action layout regression — 2026-12-08

- Local validation reported that the Edit and Remove controls occupied the same absolute-positioned coordinates because the legacy `.timetable-entry button` rule still applied to both buttons.
- The action group now overrides the legacy absolute positioning, gives both controls separate 28px hit areas, and preserves danger styling only for Remove.
- The focused Playwright test now asserts the Edit and Remove hit areas do not overlap before clicking Edit.
- Re-run typecheck, build and the focused timetable Playwright spec after pulling this fix; this change is not yet locally validated.


### Assignment dependency preview — 2026-12-08

- The assignment-end dependency response now reports whether each recurring timetable entry has any substitution history and how many dated substitutions are currently active.
- The resolution UI no longer offers removal when substitution history exists; it explains that the recurring entry must be retained and replaced instead.
- Entries with current/future active dated substitutions cannot be resolved until those substitutions are cancelled. The preview must be reopened after cancellation so the server-provided dependency state is refreshed.
- Backend database constraints remain authoritative; the preview is guidance, not a replacement for transactional checks.
- Focused E2E coverage now distinguishes an entry with retained substitution history from one with no history. Local validation is pending.


### Period edit impact preview — 2026-12-08

- The weekly grid exposes an Edit action on each period header for timetable managers.
- The edit dialog lists every loaded recurring entry using that period, including weekday, class/section, subject and teacher, with a total count. This uses entries already fetched for the selected academic year; opening the preview makes no additional API request.
- The existing period PATCH endpoint is used for updates. The UI excludes the period being edited from duplicate-number and overlap checks.
- The backend locks recurring entries before the period row (matching substitution-write lock order) and rejects period name, number, timing or break-state changes while a linked current/future active dated substitution exists. Past/cancelled substitution history does not block a period change; saved substitution snapshots remain unchanged.
- A period with scheduled classes cannot be converted into a break; the UI previews the affected classes and blocks this invalid transition before sending a request, with a server-side guard as well.
- The server remains authoritative if substitution state changes after the preview opens.
- Focused Playwright coverage checks the impact list, no-extra-fetch behavior, break-period guard and PATCH payload. Local validation passed on 2026-12-08: typecheck/design-token check, production build, focused Playwright (1/1), backend repository/handler/service tests and go vet ./....


### Timetable substitution-history deletion guard — implementation added

- Timetable entry reads now include a boolean `has_substitution_history`, computed with a correlated SQL `EXISTS`; substitution rows and snapshot payloads are not loaded into the timetable list.
- The timetable management page disables the Remove action for entries with substitution history and explains that the historical record must be retained.
- The repository maps the database history-protection trigger to `ErrTimetableHistoryProtected` during deletion, allowing the handler to return the existing clear HTTP 409 conflict instead of an internal-server error. The database trigger remains authoritative for races after the list was loaded.
- Handler serialization and PostgreSQL integration coverage were added for the flag and protected delete path; Playwright coverage verifies the disabled action and explanatory tooltip.
- **Validation passed on 2026-12-08:** frontend typecheck (including design-token check), production build, focused Playwright (1/1), focused PostgreSQL integration test, backend repository/handler/service suites and `go vet ./...`.

### Timetable consumer compatibility audit — 2026-12-08

**Audit status:** Application-level consumers and database dependencies have been traced for the current schema. This is a compatibility inventory, not approval for a versioning migration.

| Consumer | Current read/write behavior | Compatibility requirement |
|---|---|---|
| Timetable Management page | Reads current academic year, year-scoped periods and recurring entries; creates/updates/deletes entries and creates/updates periods. | Keep the existing API contract working until the version resolver is shipped. Period timing changes affect every recurring entry using that period. |
| Staff Substitution workspace | Reads the current year and recurring entries to choose a lesson; creates dated coverage against the recurring entry. History list/export reads immutable substitution snapshots (including period timing and room), not the current period row. | Preserve stable recurring-entry references and all substitution snapshot fields. Do not rebuild historical substitution displays from the current timetable. |
| Staff workload profile panel | Reads current-year periods and teacher-scoped recurring entries, then derives weekday totals and grid display in the browser. | New schedule resolution must supply the correct effective periods and entries for the selected year/date; do not treat an empty slot as staff availability. |
| School-wide / teacher workload report | Reads the workload endpoint, which aggregates recurring entries and joins periods for period-number bounds. School Admin scope is school-wide; Teacher scope is self-only. | Preserve the endpoint's permission boundary and report meaning (recurring lessons only); ensure version resolution does not double-count multiple drafts or historical versions. |
| Teacher-subject assignment lifecycle | Dependency preview and end-with-resolutions lock/read linked recurring entries, join periods for display, and atomically replace/remove entries with assignment end date and audit records. | Preserve entry identity where substitutions reference it; retain explicit dependency resolution and transaction/lock ordering. |
| Staff substitution repository | Creates cover by reading the recurring entry's period; dated coverage rows retain a period FK plus immutable class/section/subject/staff/period/room snapshots. | Keep historical rows readable after recurring timetable changes; maintain period and entry FK semantics or provide a deliberate history-preserving migration. |
| Database constraints/triggers | V26 enforces year/school scoping, active assignment and teaching-period validity, section/teacher slot uniqueness and period overlap. V60/V61/V63 protect substitution history and serialize recurring schedule/substitution writes. | Reproduce tenant, assignment, slot, substitution and concurrency invariants in any new versioned schema before switching reads/writes. |

**Migration guardrails confirmed:**
- timetable_entries is referenced by dated substitutions with restrictive deletion behavior; an entry with any substitution history cannot be hard-deleted.
- staff_substitutions.period_id is also retained as a foreign-key reference, while snapshot columns remain the historical source for substitution display/export.
- Workload is computed from recurring entries, not dated substitute coverage. The workload panel additionally consumes the raw periods list; the school-wide report joins periods inside its repository query.
- Teacher-assignment end/replacement is a transactional consumer and must be included in migration rehearsals, not treated as a timetable-page-only change.
- Existing V26/V60/V61/V63 triggers and advisory-lock ordering are part of the compatibility contract. No table rename/drop or destructive backfill is authorized by this audit.

**Repository regression coverage added and validated:** the PostgreSQL substitution workflow integration test exercises the production repository paths for recurring-entry updates and period edits. Current/future active coverage blocks both entry and period timing changes with ErrTimetableSubstitutionConflict. After cancellation, period timing edits are allowed and the dated substitution's original room/class/section/subject/period/teacher/time snapshots remain unchanged. Past completed coverage likewise allows recurring period timing changes without rewriting its saved period name or times. A period with recurring timetable entries cannot be converted into a break (ErrTimetablePeriodInUse). Run the focused PostgreSQL integration test and backend package/vet suite before treating this expanded batch as verified.


### Timetable entry deletion-safety batch — validation record (2026-12-08)

- `npm run typecheck` passed, including the design-token check.
- `npm run build` passed.
- `npx playwright test e2e/timetable-conflict-preview.spec.ts --workers=1` passed (1/1).
- Focused PostgreSQL integration `TestStaffSubstitutionV60DatabaseGuardsPostgresIntegration` passed.
- `go test -count=1 ./internal/repository ./internal/handlers ./internal/services` passed; `go vet ./...` completed without errors.
- An earlier Windows temporary executable lock interrupted one combined run; rerunning the backend suite separately completed successfully. This was an environment/process lock, not a test failure.


### Active-substitution period identity guard — implementation added (validation pending)

- The period update transaction now locks and reads the existing period number and name alongside its timing and break state.
- Any change to period number, name, start/end time or break state is rejected with `ErrTimetableSubstitutionConflict` while a linked current/future active dated substitution exists. This prevents the live recurring schedule from diverging from the context already saved for a future cover.
- Cancelled or completed/past substitution history continues to allow period identity/timing changes; immutable substitution snapshots remain unchanged.
- The PostgreSQL workflow integration test now asserts that active cover blocks period name and number changes, while cancelled/past history permits period name, number and timing edits.
- Validation pending: focused PostgreSQL integration test, backend repository/handler/service suite and `go vet ./...`.


### Active-substitution period identity guard — validation record (2026-12-08)

- Focused PostgreSQL integration test `TestStaffSubstitutionV60DatabaseGuardsPostgresIntegration` passed.
- Backend repository, handler and service test suites passed with `-count=1`.
- `go vet ./...` completed without errors.
- The focused run printed a Windows temporary `repository.test.exe` cleanup lock after the test itself passed; rerunning the backend package suite separately completed successfully.


### Adjacent period reordering — implementation added (validation pending, 2026-12-08)

- Timetable managers now have adjacent Up/Down controls on each period row. The first period cannot move up and the last period cannot move down; controls are disabled while a reorder request is in progress.
- Reordering swaps the selected period number with its adjacent neighbour. Period names, start/end times, break state, timetable-entry period IDs and class allocations are not rewritten.
- Added a tenant- and academic-year-scoped `POST /school/timetable/periods/:periodID/reorder` operation. The repository performs the two-number exchange in one transaction using a temporary unused positive period number to satisfy the existing unique constraint; it writes one audit event and returns the refreshed period list.
- The transaction locks affected recurring entries before period rows, follows the existing period-edit lock order, and rejects a swap if either period has a current/future active dated substitution. Existing cancelled/completed substitution snapshots remain unchanged.
- A stale request at the first/last boundary returns a clear HTTP 409 conflict. The UI refreshes the schedule if a reorder request fails.
- Existing manual Period Number editing remains available for explicit number changes; Up/Down is the convenient adjacent-reorder workflow.
- Added handler validation, PostgreSQL integration assertions for successful atomic swap and active-substitution protection, and Playwright coverage for edge-disabled controls and the reorder request.
- **Validation pending:** frontend typecheck/design-token check, production build, focused timetable Playwright test, focused PostgreSQL integration test, backend package suite and `go vet ./...`.


#### Adjacent period reordering — validation passed (2026-12-08)

- Frontend `npm run typecheck` passed, including the centralized design-token check.
- Frontend production `npm run build` passed.
- Focused `e2e/timetable-conflict-preview.spec.ts` passed (1/1), including disabled boundary controls and successful reorder request/UI order refresh.
- PostgreSQL `TestStaffSubstitutionV60DatabaseGuardsPostgresIntegration` is included in the repository package run and passed with the repository suite.
- Backend repository, handler and service package suites passed.
- `go vet ./...` completed without errors.


### Period-set mutation serialization — implementation added (validation pending, 2026-12-08)

- Follow-up concurrency review found that two simultaneous reorder operations could independently choose the same temporary `MAX(period_number)+1` value. A concurrent manual period create/update could also claim that temporary number.
- Added a transaction-scoped PostgreSQL advisory lock keyed by tenant and academic year. Both `SaveTimetablePeriod` and `ReorderTimetablePeriod` acquire the same lock before reading or changing the period set.
- This serializes period creation, manual number edits and adjacent swaps for one academic year without blocking period changes in other schools or academic years.
- The existing entry-first row-lock order and active-substitution protection remain in place after the advisory lock is acquired.
- **Validation passed (2026-12-08):** focused PostgreSQL integration test `TestStaffSubstitutionV60DatabaseGuardsPostgresIntegration` passed (1.730s); backend repository (2.736s), handler (1.709s) and service (22.379s) package suites passed with `-count=1`; `go vet ./...` completed without errors. A Windows temporary `repository.test.exe` cleanup lock interrupted the first combined run after the focused test passed; rerunning the backend suite separately completed successfully. Frontend code is unchanged by this hardening.

### Mobile day navigation and section empty state — implementation added (validation pending, 2026-12-08)

- Added a compact weekday navigation strip for mobile. Selecting All or a weekday changes only the already-loaded timetable view; it does not issue another timetable API request.
- The existing desktop Show days filter remains the control on larger screens; the mobile strip replaces that select at the mobile breakpoint to make day switching easier to reach.
- Selecting one day uses the existing single-day grid layout, so the period column and selected weekday remain readable without forcing the full seven-day grid width onto a phone.
- When an administrator filters to a section with no scheduled classes, the page now explains that the section is empty and offers an Add first class action. Empty period cells remain directly actionable.
- Added focused Playwright assertions for mobile navigation, single-day rendering, no additional API fetch on day/section filtering, and the empty-section call to action.
- **Validation passed (2026-12-08):** frontend typecheck/design-token check and production build passed; after correcting the accessible-name assertion to include the selected section, the focused `timetable-conflict-preview.spec.ts` Playwright test passed (1/1).


### Mobile day navigation and section empty state — validation record (2026-12-08)

- Frontend `npm run typecheck` passed, including the centralized design-token check.
- Frontend production `npm run build` passed.
- Focused `e2e/timetable-conflict-preview.spec.ts --workers=1` passed (1/1), including mobile weekday navigation, single-day rendering, no-extra-fetch filtering and the empty-section call to action.
- No backend files changed in this slice; backend tests were not rerun.


### Tablet portrait day navigation — validated (2026-12-08)

- Extend the focused day navigator to viewports up to 820px so common tablet-portrait widths do not compress the seven-day grid.
- Keep day changes client-side; no timetable API request is introduced.
- Extend the focused Playwright scenario to verify tablet portrait navigation, keyboard activation with Enter, single-day rendering and no document-level horizontal overflow at 768px.
- Existing phone-width checks continue to verify the selected-section empty state and first-class action.
- **Validation passed (2026-12-08):** frontend typecheck/design-token check, production build and focused `timetable-conflict-preview.spec.ts` Playwright test (1/1).


### Destructive timetable entry confirmation — validated (2026-12-08)

- Replaced the browser-native `window.confirm` prompt for removing a recurring timetable class with the shared accessible `Modal` component.
- The confirmation identifies the subject, class, section and weekday, and uses the shared modal action classes with Cancel first and the danger action second.
- The delete action now has an explicit pending state; repeated confirmation clicks are ignored and the action stays disabled while the request is in flight.
- Successful removal uses the global toast with the actual action described. A failed request leaves the confirmation open and reports the error for recovery.
- The focused Playwright test verifies the in-app confirmation content, action order, cancel behavior and successful DELETE request.
- **Validation passed (2026-12-08):** `npm run typecheck` (including design-token check), `npm run build`, and `npx playwright test e2e/timetable-conflict-preview.spec.ts --workers=1` (1/1).


### Timetable keyboard focus visibility — validated (2026-12-08)

- Added a consistent 2px semantic focus-ring outline to custom timetable actions: primary/secondary/refresh actions, state retry buttons, entry edit/remove actions, period move/edit actions and empty-slot launch buttons.
- Kept focus treatment on `:focus-visible` so pointer users do not get a persistent outline.
- Extended the focused Playwright test to assert the primary Add period action receives the visible focus ring.
- Styling uses the defined shared `--color-focus` semantic token; no undefined token or hard-coded theme colour is introduced.
- **Validation passed (2026-12-08):** frontend typecheck/design-token check, production build and focused `timetable-conflict-preview.spec.ts` Playwright test (1/1). The initial test failure exposed an undefined token reference (`--color-focus-ring`); replacing it with the project's defined `--color-focus` token resolved the visible-outline assertion.

### Timetable table and state accessibility — validated (2026-12-08)

- Added an accessible, visually hidden table caption that identifies the academic year and selected section when one is active.
- Added explicit column and row header scopes so screen readers can associate each schedule cell with its weekday and period.
- Loading now announces itself as a polite status; load failures use an alert; no-year, no-period and no-class states expose status semantics. Decorative spinner/calendar icons are hidden from assistive technology.
- Extended the focused Playwright test to assert the table's accessible name and header scopes. No API or database behavior changed.
- **Validation passed (2026-12-08):** frontend typecheck/design-token check, production build and focused `timetable-conflict-preview.spec.ts` Playwright test (1/1), including the accessible table name and header-scope assertions.


### Timetable reduced-motion support — validated (2026-12-08)

- The timetable loading spinner and interactive action transitions respect the operating-system `prefers-reduced-motion` setting.
- The focused Playwright spec emulates reduced motion and verifies the spinner animation is disabled and the action transition resolves to zero duration.
- **Validation passed (2026-12-08):** frontend `npm run typecheck` (including design-token check), production `npm run build`, and `npx playwright test e2e/timetable-conflict-preview.spec.ts --workers=1` (1/1).


### Timetable no-op edit protection — implementation added (validation pending, 2026-12-08)

- Editing a period or recurring class and submitting an unchanged normalized draft now shows the informational **No changes to save.** notification and skips the PATCH request.
- Period comparison covers period number, trimmed name, start/end times and break state. Entry comparison covers section, subject, teacher, assignment, period, weekday and normalized optional room.
- Playwright coverage verifies unchanged period and class submissions issue no update request, while a subsequent real edit still submits normally.
- Follows UX Standards: save only actual changes; no-op outcomes use information feedback rather than success.
- Validation pending: frontend typecheck/design-token check, production build and focused timetable Playwright spec.


### Timetable no-op edit protection — validation passed (2026-12-08)

- Frontend `npm run typecheck` passed, including the centralized design-token check.
- Frontend production `npm run build` passed.
- Focused `npx playwright test e2e/timetable-conflict-preview.spec.ts --workers=1` passed (1/1), including unchanged period and class submissions issuing no update request.
- No backend behavior changed in this slice; backend tests were not rerun.


### Timetable form validation accessibility — implementation added (validation pending, 2026-12-08)

- Both period and timetable-class forms now move keyboard focus to the first invalid control after submission, following a stable field priority.
- Required fields show an inline `*`; the room field uses the prescribed `(Optional)` marker on the same label line.
- The period break checkbox exposes `aria-invalid` and an associated `aria-describedby` error message when the schedule-impact guard blocks conversion.
- Changing the weekday clears its field error, matching the other timetable controls.
- E2E coverage asserts required/optional labels, first-invalid focus, Select error association, error clearing after correction, and checkbox error semantics/focus.
- Apply the shared UX standards for field-level validation and dialog keyboard accessibility. No API or database behavior changed.


### Period form validation focus coverage — 2026-12-08

- Extended the focused timetable Playwright flow to exercise the period create form's ordered validation path: period name, start time, then end time after the default period number is valid.
- Each step verifies focus moves to the first invalid control, `aria-invalid` and `aria-describedby` point to the field-specific message, and correcting a field clears its invalid state.
- Required markers for all four period fields are asserted. This adds no application API behavior or extra data fetching.
- **Validation passed (2026-12-08):** frontend typecheck (including design-token check) and production build passed; after correcting the test flow to wait for the successfully saved edit dialog to close, focused `e2e/timetable-conflict-preview.spec.ts --workers=1` passed (1/1). No application behavior changed in the test-flow correction; backend tests were not rerun.

### Academic-year switch loading isolation — implementation added (validation pending, 2026-12-08)

- Changing the selected academic year now clears the previous year's periods, recurring entries, sections and teacher-subject assignments immediately, while the selected year remains visible in the filter.
- Year-scoped reference-data requests share an AbortController. A subsequent year selection, refresh or effect cleanup cancels the older request so a late response cannot replace the currently selected year's data.
- Refresh and post-mutation timetable reloads use the same request coordination, preventing an older reload from winning a race against a newer selection.
- The implementation passes the existing AbortSignal through the existing API helpers; it adds no endpoints, queries or extra data requests.
- Focused Playwright coverage switches between two academic years with a deliberately delayed response, checks that old timetable entries disappear during loading, rapidly switches back to the current year before the delayed response arrives and verifies that stale data cannot overwrite it; it also confirms the previous year can subsequently load normally.
- **Validation passed (2026-12-08):** frontend `npm run typecheck` (including the centralized design-token check) and production `npm run build` passed. The focused `npx playwright test e2e/timetable-conflict-preview.spec.ts --workers=1` passed (1/1) after the rapid-switch stale-response regression was added; the test verifies stale previous-year data cannot overwrite the current year and that the previous year can subsequently load normally. No backend/API contract changed; backend tests were not rerun.

### Timetable read-only and recovery states — implementation added (validation pending, 2026-12-08)

- Users with `timetable.read` but without `timetable.manage` now see an explicit read-only explanation while retaining access to the schedule, academic-year/day filters and Refresh.
- Existing permission gates continue to hide all mutation actions; the read-only page does not request class-section or teacher-assignment reference data.
- Added focused Playwright coverage for the read-only permission boundary and for a transient timetable-entry load failure followed by a successful retry. The retry test verifies the failed load does not render partial/stale timetable data and that recovery makes only the expected second entries request.
- The existing alert and Try again interaction remain the recovery path; no new endpoint or background retry was introduced.
- **Validation passed (2026-12-08):** frontend `npm run typecheck` (including centralized design-token check) and production `npm run build` passed. Focused `e2e/timetable-conflict-preview.spec.ts --workers=1` passed (3/3), covering the existing conflict/year-switch flows plus read-only permissions and transient load failure/retry. No backend/API contract changed; backend tests were not rerun.

### Initial academic-year load retry — implementation added (validation pending, 2026-12-08)

- Fixed the initial-load recovery path: if fetching the academic-year list/current year fails before a year is selected, the existing Try again action now retries year discovery rather than calling the timetable schedule loader with year ID zero.
- The retry re-enters the existing year-loading effect, clears the prior error and announces loading; after a year is resolved, the normal year-scoped timetable effect loads periods and entries.
- Added a focused Playwright regression where the first academic-year request returns a transient 503 and the retry succeeds. It asserts exactly two year-list requests and one schedule-period request, with no duplicate timetable fetch.
- No endpoint, database query or new background request was added.
- **Validation pending:** frontend typecheck/design-token check, production build and focused timetable Playwright spec.



### Initial academic-year retry — first validation exposed test navigation race (2026-12-08)

- The first validation run passed frontend typecheck, design-token checks, and production build, but the new Playwright regression test failed because it asserted the initial error state immediately after a history-based route change, before explicitly waiting for the Timetable page to mount.
- The test now waits for the Timetable page heading before asserting the initial academic-year error and retry behavior. This is a test synchronization correction; the retry implementation remains subject to a clean rerun of the focused suite.
- Validation status: pending rerun; do not mark this regression as passed until all four focused Playwright tests pass.


### Initial academic-year retry — second validation still failing (2026-12-08)

- The first synchronization edit had matched the read-only test instead of the initial academic-year retry test; it did not change the failing test's wait sequence.
- Corrected the retry test itself to wait for the Timetable heading and explicitly poll until the first `/school/academic-years` request has been observed before checking the alert. This will distinguish route/mount timing from missing error-state rendering.
- The application fix is not validated. Re-run the focused suite; if it still fails, inspect the new failure location and captured trace rather than relaxing assertions.


### Initial academic-year retry — isolate the timetable route in E2E (2026-12-08)

- The repeated year requests were caused by the regression test logging in on `/` (Dashboard) and navigating to `/timetable` only after authentication. Dashboard itself requests academic years, so those unrelated requests polluted the timetable request count and could consume the mocked first-failure response.
- The test now opens `/timetable` before login, allowing the application to mount the requested page directly after authentication. The request-count assertion can now accurately measure the timetable's initial academic-year load.
- This is a test setup correction; retry validation remains pending until the focused suite passes.


### Initial academic-year retry — account for React StrictMode effect replay (2026-12-08)

- The isolated timetable-route test still observed two initial academic-year requests. The app is intentionally mounted under `React.StrictMode`, which replays mount effects in the development/test build; the first request is cleaned up and its result ignored, while the second attempt owns the visible page state.
- The fixture now returns a transient 503 for both initial discovery attempts, so the active attempt deterministically displays the error and the explicit Try again action becomes request three and succeeds.
- Assertions now verify two initial discovery requests, three total after the user retry, and exactly one periods request after recovery. This preserves the meaningful recovery assertion without treating StrictMode's development-only effect replay as a product retry or adding any application API traffic.
- **Validation passed (2026-12-08):** the user reran `npx playwright test e2e/timetable-conflict-preview.spec.ts --workers=1`; all four tests passed (4/4), including the initial academic-year failure, visible error state, explicit retry, successful schedule recovery and request-count assertions.


### Initial academic-year retry — validation passed (2026-12-08)

- The user pulled the StrictMode-aware fixture and reran `npx playwright test e2e/timetable-conflict-preview.spec.ts --workers=1`.
- **All four focused tests passed (4/4)**: teacher conflict preview, read-only permissions, timetable entry failure/recovery, and initial academic-year failure/retry.
- The academic-year retry regression confirms two initial discovery attempts are failed, the explicit user retry succeeds, and only one timetable-period request is made after recovery.
- This validates the focused Playwright suite. It does not replace a fresh typecheck/build run if application source changes later; this batch changed only the E2E fixture and documentation.


### Phase 0 — UX foundation complete (2026-12-08)

- Confirmed the Phase 0 exit criteria against the implemented page and focused E2E coverage: year/section/day context, mobile and tablet day navigation, actionable empty states, accessible table/state semantics, keyboard interaction, reduced-motion handling and responsive overflow.
- The latest user-run focused Playwright suite passed **4/4**.
- No schema or API changes are required to close Phase 0.
- **Next:** Phase 1 guided school-day setup. Begin with a read-only audit of the existing period API/repository constraints and timetable consumers; do not introduce a migration or change the academic-year-wide period contract without a separate compatibility proposal and approval.


## Phase 1 — Existing school-day model compatibility audit (2026-12-08)

**Audit status:** Read-only source review completed for the current period/entry schema, repository/service/handler contracts, frontend API, timetable workspace, teacher workload panel and dated substitution references. No migration or API change is approved by this audit.

### Current contract

- `timetable_periods` is scoped only by school and academic year. Its period number is unique for that entire year; each row has one name, start/end time and break flag. There is no timing-set ID, weekday scope, working-day configuration or effective date.
- A timetable entry references one `period_id` and one `day_of_week`. Teacher/section uniqueness is enforced for that weekday + period ID, not by comparing arbitrary clock-time ranges across different period definitions.
- A database trigger prevents time overlap between any two periods in the same school and academic year. Therefore two different weekday schedules cannot safely reuse period numbers with different clock times in the current catalogue.
- The current period list API and write DTO expose only academic year, period number, name, start/end and break status. There is no existing endpoint or persisted setting for working days or per-weekday timing sets.
- The timetable workspace and `StaffWorkloadPanel` both consume the same academic-year-wide period list. The workload grid renders that one period catalogue against every weekday; introducing day-specific period sets without updating this consumer would display misleading schedules.
- Dated staff substitutions retain both the recurring timetable-entry reference and period reference; substitution reporting joins the period record. Period/timing changes therefore have downstream historical and active-substitution implications already covered by the existing period guards.

### Consequences for Phase 1

1. A simple guided wizard that only creates the existing year-wide period list can support one shared timing pattern, but it cannot persist which weekdays are working days or represent a Saturday half-day independently.
2. Creating separate period rows for each weekday is not a safe workaround: the current schema does not bind a period to a weekday, and the global period overlap constraint plus consumers assume one year-wide catalogue.
3. Working-day eligibility must eventually be enforced server-side for timetable allocations; hiding days in the UI alone would not protect API writes or concurrent changes.
4. Supporting the specification's same-pattern and different-weekday-pattern options requires a deliberate model for version-scoped working days and timing sets, plus coordinated updates to timetable reads/writes, conflict validation, staff workload, dated substitutions and historical snapshots.
5. The already-locked school-default/section-override and date-effective version architecture remains the target. Do not add a temporary weekday-only schema that would need to be replaced by that model.

### Phase 1 — versioning/migration proposal (2026-12-08)

**Proposal documented; implementation approval pending.** See [TIMETABLE-VERSIONING-MIGRATION-PROPOSAL.md](TIMETABLE-VERSIONING-MIGRATION-PROPOSAL.md).

The proposal defines:
- Version-scoped school defaults and complete section overrides with inclusive academic-year-bounded effective dates.
- Version-owned timing sets, configurable working weekdays and weekday-to-timing-set mapping; Saturday half-day does not require duplicate weekday period rows.
- Safe evolution of the existing period/entry identities where possible, preserving recurring-entry IDs, period IDs and restrictive substitution references.
- Immutable published versions and replacement drafts, with a shared effective-date resolver and explicit unconfigured gaps.
- Expand/backfill/verify/shadow-read/switch/contract migration stages, including reconciliation of workload output and immutable substitution snapshots.
- Compatibility requirements for timetable management, substitutions, workload reports, academic-assignment end/replacement and future attendance context.
- Server-side time-interval conflict checks, tenant/scope-specific publish locking, API boundaries, performance rules and repository/handler/Playwright acceptance coverage.

**No schema, API, resolver or UI implementation was added.** Existing timetable behavior remains unchanged. Four product/architecture decisions remain open before implementation: how to confirm legacy weekdays with no entries, exact replacement/split-range semantics, authoritative school timezone, and modeling of one-off exam/event days.


### Versioning proposal — source review and recommended decisions (2026-12-08)

- Inspected the existing school, academic-year and timetable foundation migrations. The current school table has no timezone field; academic years already provide school-scoped DATE boundaries; V26 has year-wide period numbering/overlap and no persisted working-day configuration.
- Added recommended defaults to [TIMETABLE-VERSIONING-MIGRATION-PROPOSAL.md](TIMETABLE-VERSIONING-MIGRATION-PROPOSAL.md): legacy weekdays remain explicitly `needs_review` rather than being inferred from empty timetable entries; existing Indian schools receive an explicit persisted `Asia/Kolkata` timezone default; published schedule content stays immutable while an append-only publication/supersession record controls effective dates; one-off day exceptions are a separate later phase.
- These recommendations avoid inventing school working days, relying on the server timezone, mutating published schedules or overloading the weekly pattern with exceptional dates.
- **Approval still required.** No application code, schema, migration or endpoint was changed.


### Timetable versioning — external platform review and decision locked (2026-12-08)

- Compared official Untis documentation for term/time-range and multi-week timetable handling, PowerSchool SIS documentation for date-specific bell schedules, and WebUntis API documentation for date-range reads, incremental changes and local-time versus UTC semantics.
- **Decision locked:** date-effective weekly timetable versions; explicit administrator review of unknown legacy weekdays; persisted school-level IANA timezone (`Asia/Kolkata` for existing Indian schools); immutable published version content with an append-only publication/supersession ledger; one-off date exceptions deferred to a separate phase.
- The publication ledger, not mutable `effective_to` edits on a version, is authoritative for effective-date history. A replacement publication records its effective-from date and predecessor; the resolver preserves the old publication for earlier dates. Retroactive corrections require a separately audited privileged operation and are excluded from the initial rollout.
- Updated the versioning proposal with the platform comparison, final schema consequences, resolver invariants and staged implementation gates. Earlier “approval pending/open decision” language is superseded by the final decision section.
- **Next:** detailed ERD, SQL constraints, lock ordering, publication-chain rules and expand/backfill/reconciliation design review. No application code or database migration has been implemented in this decision batch.

### Timetable versioning — detailed schema and migration design (2026-12-08)

- Added [TIMETABLE-VERSIONING-SCHEMA-DESIGN.md](TIMETABLE-VERSIONING-SCHEMA-DESIGN.md) with ERD and concrete table contracts for school timezone, immutable versions, version-owned timing sets, seven weekday states, periods/entries and append-only publication lineage.
- Specified composite tenant/year/scope FK strategy, root/successor uniqueness, strict forward-only publication dates, published-content immutability, publish/resolver transactions and actual-interval conflict checks.
- Documented expand/backfill/reconciliation/shadow-read/switch/contract gates, preservation of existing period/entry IDs and substitution snapshots, index/query expectations, and five read-only repository checks required before exact SQL.
- **No application code, schema, migration, API or UI changed.** Next: inspect substitution FKs/joins, assignment/substitution lock order, migration runner behavior, tenant timezone evidence and composite-FK feasibility. Only then finalize exact DDL and migration tests.

### Timetable versioning — substitution and migration-runner audit (2026-12-08)

- Read V60 substitution schema/validator and repository reads: dated cover rows retain both recurring entry and period FKs, full class/section/subject/staff/period/room snapshots, restrictive history references and append-only identity semantics. Historical list reads use snapshots, not current timetable joins.
- Confirmed the compatibility lock prefix: recurring timetable-entry row is locked before the shared teacher/weekday/period advisory key; staff/assignment eligibility locks are also involved. V61 hardening and V63 future-active guard are described in the Staff Management roadmap, but their exact SQL still needs to be fetched before final lock-order approval.
- Found hard-coded `Asia/Kolkata` date calculations in the current V60 substitution logic. Future local-date consumers must migrate to persisted school timezone in a separately reviewed step; timezone backfill cannot assume every tenant is India-based without an inventory.
- Migration command uses golang-migrate `m.Up()`; driver/version transaction semantics still need verification before assuming whole-migration atomicity.
- Updated the schema design with these findings and corrected the candidate lock order so resource advisory locks are not acquired before existing entry-row locks.
- **No application/schema/migration changes.** Remaining read-only checks: fetch exact V61/V63 SQL, inspect assignment-end/replacement lock order, verify tenant timezone geography and prove composite FK compatibility.

### Timetable versioning — assignment-lock and migration-runner follow-up (2026-12-08)

- Audited V26/V60 SQL and current `academic_assignment_repository.go`: period overlap currently uses a school/year advisory lock; substitution creation locks the recurring entry, then staff/user and substitute assignment eligibility rows, snapshots legacy schedule values and takes a teacher/day/period advisory lock; assignment-end resolution locks the assignment row, then all linked timetable entries in ascending ID order before applying replacement/removal.
- This confirms multiple lock families and a potential concurrency interaction that must be tested rather than papered over with an assumed global lock order. Added six forced-concurrency scenarios to the schema design exit gate.
- Class-in-charge replacement locks the previous assignment and creates a successor atomically; it does not directly rewrite timetable entries.
- Verified backend dependency is golang-migrate v4.20.1. Under the configured default PostgreSQL driver path, each migration file is sent as one query and PostgreSQL's implicit transaction applies to the multi-statement query; migration chain as a whole is not one transaction. Non-transactional statements such as CREATE INDEX CONCURRENTLY need separate handling.
- Confirmed `schools` has no reliable timezone/geography column. Asia/Kolkata cannot be assigned to every tenant based only on existing code assumptions; an authoritative per-school timezone mapping must be confirmed by the operator before backfill.
- Exact V61/V63 migration SQL still has not been located/fetched, so their detailed trigger predicates and lock order remain unverified. No schema or application changes.
- Updated [TIMETABLE-VERSIONING-SCHEMA-DESIGN.md](TIMETABLE-VERSIONING-SCHEMA-DESIGN.md) with the source facts, transaction semantics, test matrix and remaining gates.


### Timetable versioning — exact V61/V63 migration audit (2026-12-08)

- Located and read `000061_serialize_staff_substitution_slot_writes.up.sql` and `000063_allow_timetable_edits_after_completed_substitutions.up.sql` directly from the active branch.
- V61's `trg_lock_v61_staff_substitution_slot` sorts before V60's validation trigger, locks the referenced timetable-entry row, then acquires the shared substitute-teacher/weekday/period advisory key before V60 eligibility validation. V60 later reacquires the same transaction lock.
- V63 preserves the hard DELETE guard for any substitution history. Recurring-entry UPDATE and weekly-slot reuse are blocked only by active substitutions whose cover date is today or later in IST; past active/cancelled records and their snapshots remain historical.
- Identified a versioning gap: V61/V63 key and compare by `period_id`. Different timing sets may contain distinct period IDs with overlapping clock intervals, so the versioned conflict guard must use a canonical interval-aware lock and half-open interval overlap checks across timing sets.
- Identified a timezone migration gap: V60/V63 lifecycle guards and V67's login guard still hard-code `Asia/Kolkata`; V67 fixes session-date drift but is not school-timezone-aware. All substitution/staff/assignment/principal lifecycle date consumers must migrate consistently after per-school timezone inventory is confirmed.
- Existing assignment-end flow still locks assignment before linked entries, while substitution creation locks entry before shared slot resources. The six forced-concurrency scenarios remain required; source inspection alone does not prove deadlock freedom.
- Updated [TIMETABLE-VERSIONING-SCHEMA-DESIGN.md](TIMETABLE-VERSIONING-SCHEMA-DESIGN.md) with exact trigger ordering, predicates, interval-lock implications and timezone consumers.
- **No runtime, schema or migration changes.** This batch is documentation/source-audit only.


### Timetable versioning — leave/substitution concurrency dependency audit (2026-12-08)

- Extended the source review beyond V61/V63 to V71/V72. V71 serializes approved leave against dated substitution; V72 changes leave approval to acquire all affected weekday/period advisory slot locks in deterministic order across the requested leave range.
- Verified existing PostgreSQL tests: V61 concurrent substitution slot assignment (exactly one cover wins), V61 trigger row-before-advisory-lock ordering, and V72 leave approval versus substitution assignment (exactly one commits).
- Corrected the schema design's exact V61 filename to `000061_serialize_staff_substitution_slot_writes.up.sql`.
- New versioned timing sets make V61/V63/V72 period-ID slot locks insufficient: the same teacher may have distinct period IDs whose clock intervals overlap. Timetable writes, dated substitution, leave approval and publication must share a date-resolved interval-aware conflict key/predicate.
- Current branch does not yet have a forced assignment-end/replacement versus substitution-creation concurrency test. That is the critical missing deadlock test because assignment-end locks assignment then entries, while substitution creation locks entry then shared slot and eligibility rows.
- **No application, API, schema or migration change.** Updated the detailed schema design and retained all concurrency scenarios as pre-DDL exit gates.


### Timetable UI — shared motion and border token alignment (2026-12-19)

- Replaced page-local 150ms transition timings with the shared `--motion-normal` token across timetable actions and interactive states.
- Replaced one-pixel border declarations with `--border-width-thin` and two-pixel keyboard focus outlines with `--border-width-strong`; retained the spinner's distinct two-pixel ring and layout-specific dimensions.
- No markup, behavior, API, data, database, migration or test changes.
- Validation: source-level token scan confirms no remaining `.15s`, `1px solid` or hard-coded two-pixel focus-outline declarations in the timetable stylesheet. CI remains running for the current branch head; visual acceptance in the local app remains pending.


### Timetable UI — tablet filter density (2026-12-19)

- Reworked the filter panel at tablet widths (561–820px) into a balanced two-column grid so academic year and class/section controls share a row, with week navigation and refresh aligned below.
- Kept phone widths (≤560px) as a single-column stack with full-width week navigation and refresh; the existing compact mobile weekday navigation remains unchanged.
- CSS-only presentation change; no filter state, responsive behavior outside the panel, timetable data, API, database, migration or tests changed.
- Validation: source review confirms tablet and phone breakpoints are explicit. Browser visual acceptance remains pending.


### Timetable modal content — inline dynamic values (2026-12-19)

- Updated the timetable-version modal so version scope, section, weekday mask, priority and status read as one compact paragraph instead of separate dynamic-data lines.
- Kept readiness counts, publication-impact metadata and each version allocation's class/section/subject/teacher/room details inline; dynamic values use the shared brand text token and semibold weight for quick scanning.
- This is presentation-only: no state, data, API, database, migration, permission or test behavior changed. Shared modal shell/scroll behavior was reviewed and left unchanged.
- Validation: source-level review confirms the targeted modal summaries are single paragraphs with inline value styling. Browser visual acceptance remains pending.

- Follow-up modal polish: the period-edit schedule-impact list now keeps weekday, class, section, subject and teacher on one flowing paragraph per affected class, with the dynamic values visually emphasized. Multiple affected classes remain separate readable records.


### Timetable weekly grid — persistent period context (2026-12-19)

- Kept the period name and time column pinned to the left edge while the full weekly grid scrolls horizontally, so weekday columns remain navigable without losing row context.
- Raised the top-left header cell above the sticky weekday headers and body period cells; single-day responsive layout and timetable data/behavior are unchanged.
- CSS-only presentation improvement. Source review confirms separate stacking levels for the corner header and period row headers; browser visual acceptance remains pending.


### Timetable entry modal — inline slot review details (2026-12-19)

- Changed teacher/section conflict details to concise paragraphs, with the conflicting subject and class/section emphasized inline.
- Changed each teacher-day and section-day schedule list into a flowing paragraph separated by compact middle dots; period numbers use the same dynamic-value treatment.
- Kept the review headings and explanatory safety note intact. No conflict calculation, validation, save behavior, API, database, migration or tests changed.
- Source review confirms slot-review class details render in paragraphs rather than repeated list rows. Browser visual acceptance remains pending.


### Published operational timetable — read-only card spacing (2026-12-19)

- Removed the unused action-button right padding from published operational class cards, which are read-only in this view.
- Kept each slot's class cards in a compact grid with consistent spacing and safe wrapping for long subject, section, teacher and room values.
- The shared editable weekly-grid card spacing is unchanged. No timetable data, permissions, interactions, API, database, migration or tests changed.
- Source review confirms the override is scoped only to .timetable-operational-slot; browser visual acceptance remains pending.


### Timetable version configuration — timing sets and weekday calendar (2026-12-19)

- Grouped each timing set into a compact responsive editor card: name and display order stay together, the save action has a predictable position, and its period editor spans the full card width.
- Reworked weekday calendar rows into a three-column desktop layout (weekday, work-state, timing set), a two-column tablet layout, and a single-column phone layout. Long labels remain shrinkable/wrappable.
- Added markup hooks and scoped CSS only; timing-set save/reorder behavior, weekday state changes, timing-set assignment, data, API, database, migration and tests are unchanged.
- Source-level verification: dedicated classes exist on timing-set cards and weekday rows, with explicit 700px and 420px breakpoints. Browser visual acceptance remains pending.


### Timetable allocation list — narrow-screen actions (2026-12-19)

- Let allocation descriptions take the available width and wrap long class/subject/teacher values without forcing the action area wider than its card.
- On phone widths, Edit/Remove actions now share the available row width with flexible button sizing; the existing stacked allocation-card layout is preserved.
- CSS-only and scoped to the version allocation list; allocation editing/removal behavior and all data/API/database/migration/test surfaces are unchanged.
- Source review confirms flexible content sizing and phone-width action sizing; browser visual acceptance remains pending.

### Timetable week navigation — assistive-technology semantics (2026-12-19)

- Marked the previous/current/next week controls as a labelled control group instead of relying on an aria-label on a generic container.
- Marked the displayed week-start date as a polite, atomic live region so screen-reader users are informed when the week changes.
- No visual styling, navigation logic, timetable data, API, database, migration or test behavior changed. Source review confirms the group label and live announcement are present; browser/screen-reader acceptance remains pending.

### Timetable forms — keyboard focus treatment (2026-12-19)

- Scoped the timetable form and assignment-search input focus outlines to `:focus-visible`, matching the keyboard-focused treatment used by the page's action controls and shared modal fields.
- Mouse clicks no longer leave a prominent keyboard ring on these inputs; keyboard navigation retains a visible focus indicator. No form behavior, data, API, database, migration or tests changed. Source-level selector check completed; browser keyboard acceptance remains pending.

### Timetable publication preview — status announcements (2026-12-19)

- Added a polite, atomic live announcement to the publication-preview readiness label so the transition between preview-required, blocked and ready states is exposed to assistive technology.
- Conflict and blocker details remain in their existing alert regions. No publication rules, actions, data, API, database, migration or tests changed; source-level markup check completed and screen-reader acceptance remains pending.

### Timetable filters — semantic responsive hook (2026-12-19)

- Replaced the tablet breakpoint's positional second-label selector with a dedicated day-filter class. The day selector still yields to the compact weekday navigation at tablet/phone widths, but unrelated future filter insertions can no longer hide the wrong control.
- No filter state, layout outside the existing breakpoint, timetable behavior, data, API, database, migration or tests changed. Source review confirms the semantic hook and responsive rule; browser visual acceptance remains pending.

### Timetable version modal — single scroll surface (2026-12-19)

- Removed the fixed-height nested scroll area from version-impact, readiness and publication-detail lists. Long blocker/conflict details now wrap and remain in the modal's single content scroll region.
- This avoids nested scroll traps while preserving the shared modal's sticky header and content scrolling. No publication behavior, data, API, database, migration or tests changed; source-level CSS check completed and narrow-screen visual acceptance remains pending.

### Timetable allocations — explain history-locked removal (2026-12-19)

- When an allocation has dated substitution history, the allocation summary now states why removal is locked; the disabled Remove control also exposes a descriptive accessible name and hover title.
- This makes the existing safety restriction understandable without changing its condition or removal behavior. No timetable data, API, database, migration or tests changed; source-level markup/style checks completed and browser visual acceptance remains pending.

### Timetable version configuration — consistent empty states (2026-12-19)

- Applied one compact, semantic empty-state treatment to the no-versions, no-timing-sets, empty timing-set and no-allocations messages.
- Each state is exposed with `role=status`; the in-card empty timing-set message uses reduced padding. Existing loading/error states and all configuration behavior remain unchanged. Source-level class/role checks completed; browser visual acceptance remains pending.


### Timetable version form — focus the first invalid field (2026-12-19)

- When draft-version validation fails, keyboard focus now moves to the version name, priority, section selector or weekday group that needs attention.
- The weekday fieldset is programmatically focusable so its validation message is not left below the user's current focus. Existing inline error text and validation rules are unchanged.
- Presentation/accessibility-only change; no version creation, configuration, publication, API, database, migration or test behavior changed. Source-level check completed; browser keyboard and screen-reader acceptance remains pending.


### Timetable weekly grid — keyboard-accessible horizontal scrolling (2026-12-19)

- Exposed the horizontally scrollable weekly timetable as a labelled region that can receive keyboard focus, allowing keyboard users to scroll the full seven-day grid without relying on a pointer or switching to the single-day filter.
- Added a visible semantic focus outline to the scroll region. Grid dimensions, sticky period context, cell actions and responsive single-day behavior are unchanged.
- Accessibility/presentation-only change; no timetable behavior, data, API, database, migration or tests changed. Source-level markup/style check completed; browser keyboard acceptance remains pending.


### Timetable version configuration — announce asynchronous progress (2026-12-19)

- Added a concise polite status message while draft timing-set, period, weekday or allocation changes are saving, rather than relying only on changing button labels/toasts.
- Added a matching live status while publication impact preview is being checked. Existing errors, blockers, saving guards and publication rules are unchanged.
- Presentation/accessibility-only change; no data, API, database, migration or test behavior changed. Source-level markup/token check completed; browser and screen-reader acceptance remains pending.

### Timetable configuration — focus invalid fields (2026-12-19)

- When a draft timing-set period fails client-side validation, keyboard focus now moves to the first relevant number, name or time field; duplicate period numbers and overlapping intervals return focus to the number/start-time field.
- Invalid timing-set name/order and incomplete or conflicting version allocations now move focus to the field that needs correction. Existing validation messages, server checks, save rules and conflict detection remain unchanged.
- Added stable input IDs only for focus targeting. No data, API, database, migration, permission or test behavior changed. Source-level checks completed; browser keyboard acceptance remains pending.

### Timetable publication inputs — inline guidance (2026-12-19)

- Clarified the effective-date field with required semantics and a concise explanation of what the date controls.
- Clarified that a publication reason is mandatory and limited to 500 characters; the textarea now exposes required semantics and a live character count aligned to the end of the field.
- Kept the existing disabled-state and publication guard conditions unchanged. No publication workflow, API, data, database, migration or tests changed. Source-level checks completed; browser/screen-reader acceptance remains pending.

### Timetable version configuration — required field cues (2026-12-19)

- Added visible required markers to the four period properties (number, name, start and end) in both existing-period editing and new-period entry; matching native required semantics are now exposed on those inputs.
- Marked class/section, teacher/subject, working weekday and teaching period as required in the version-allocation editor. Room remains explicitly optional.
- This is form-guidance/accessibility-only: validation rules, focus handling, save actions, allocation logic, API, data, database, migrations and tests are unchanged. Source-level checks completed; browser and assistive-technology acceptance remains pending.

### Timetable configuration — required custom-select semantics (2026-12-19)

- Extended the shared Select control with an optional `required` accessibility prop that exposes `aria-required` without changing selection behavior or affecting callers that omit it.
- Applied required semantics to the version scope, weekday scope, section and allocation selectors. The weekday calendar now marks each weekday state as required, and a working day's timing-set selector is explicitly identified as required.
- Added the required marker to the weekday label and clarified the timing-set placeholder. No validation, save, allocation, publication, API, data, database, migration or test behavior changed. Source-level checks completed; browser and screen-reader acceptance remains pending.

### Timetable class editor — required custom-select semantics (2026-12-19)

- Applied the shared Select control's required accessibility semantics to Class / section, Teacher and subject assignment, Period and Day of week in the recurring timetable Add/Edit Class dialog.
- The visible required markers and existing client-side validation remain unchanged; the custom controls now also expose `aria-required` consistently with their required status. Room remains optional. No selection, validation, save, conflict, API, data, database, migration or test behavior changed.
- Source-level checks completed; browser and screen-reader acceptance remains pending.

### Timetable modal, action and filter polish — 2026-12-19

- Applied consistent shared-token typography and semantic status colours to timetable modal content and confirmation descriptions; Remove timetable class now highlights the class, section and weekday values inline.
- Slot review keeps teacher/section status panels separated, gives the lower other-classes groups additional spacing and a spaced divider, and renders dynamic period/subject/teacher values in a stronger neutral text colour.
- Normalized Versions, Add Period and Add Class header actions, retained icon cues and the requested order. Add Class remains last.
- Advanced filters remain collapsed by default; the expanded row has no separator line and keeps Show days beside the week navigation.
- A single-day grid now has a bounded width and its timetable entry cards no longer stretch across the full available column.
- Source-level review only; browser visual acceptance remains pending.

### Timetable header — separate add actions (2026-12-19)

- Replaced the combined Add/chooser flow with two direct header actions: **Add Class** opens the recurring class editor and **Add Period** opens the period editor.
- Kept both actions aligned in the timetable header. Add Class retains its existing prerequisite guard for teaching periods, active sections and teacher-subject assignments; Add Period remains available whenever an academic year is selected.
- Removed the intermediate chooser dialog. No timetable validation, save, conflict, API, data, database, migration or test behavior changed. Source-level checks confirm both direct actions, the class prerequisite guard and removal of the chooser; browser visual acceptance remains pending.


### Timetable modal, header and filter consistency — 2026-12-19

- Added a timetable-only modal variant using shared modal typography and semantic design tokens; applied consistent spacing, readable Slot review hierarchy, darker highlighted dynamic values, and info/success/error/warning treatments across the timetable's class, period, removal and version dialogs.
- Aligned the three header actions to the same secondary button system and order: Versions (with icon), Add Period, Add Class.
- Reorganized filters into an always-visible first row (Academic year, Class/section, Advanced filters toggle, Refresh) and a collapsed-by-default second row (Show days and week navigation). The toggle exposes/hides the second row without changing filter values.
- Constrained the single-day grid width so filtering to Monday or another day does not stretch each period card across the entire workspace; narrow screens retain a predictable horizontal scroll width.
- Source-level edits only; no timetable rules, data, permissions, API, database, migration or tests changed. Browser Light/Dark and responsive visual acceptance remains pending.

### Timetable version period editor — full-width responsive fields (2026-12-19)

- Expanded the existing-period and add-period editors to use the full timing-set card width, with Number and Period name paired on the first row and Starts and Ends paired on the second row.
- Separated Break, period move controls and Save/Add actions into predictable lower rows; narrow screens stack fields and make the primary action full width.
- Applied shared form tokens, semantic borders/surfaces, focus treatment and native date/time picker styling to timetable modal calendar/time controls.
- CSS-only presentation change. No timetable validation, period ordering, save behavior, API, data, database, migration or tests changed. Source-level CSS review completed; browser Light/Dark and responsive visual acceptance remains pending.

### Timetable version period actions and date/time pickers — 2026-12-19

- Moved the Add period action to the left directly beneath the Break checkbox. Existing period Save now follows the same left-aligned placement.
- Kept the Up/Down controls because they reorder a saved period within its timing set; grouped them together on the Break row, opposite the checkbox, with boundary states disabled for the first/last period.
- Replaced the publication Effective from native date input with the shared DatePicker component, including the modal-aware calendar popover and the standard formatted date display.
- All timetable time inputs now open the browser's native time picker when clicked. Existing keyboard input and native accessibility behavior are retained.
- CSS/interaction changes only; no timetable rules, API, data, database, migration or tests changed. Source-level verification completed; browser visual and picker interaction acceptance remains pending.


### Timetable version periods — compact table and change-aware editing (2026-12-19)

- Replaced the stack of expanded period forms with a compact table: one row per saved period, showing number, name, start/end time and whether it is a break or teaching period. The list remains compact as the timing set grows; narrow screens can scroll the table horizontally inside its own wrapper.
- Each row has its own Edit action. Only the selected row opens inline fields with Save and Cancel; other rows stay read-only. Up/Down reorder controls remain available on read-only rows and are temporarily disabled while a row is being edited.
- Save is disabled until one of that period's values actually changes. The save handler also compares the draft to the persisted values and exits without an API request if there is no difference.
- No API contract, timetable data model, database, migration, publication rule or permission changed. Source-level review completed; browser visual/interaction acceptance and focused frontend validation remain pending.

- Follow-up: period-row edit mode keeps the Break checkbox and its caption side-by-side on one horizontal line, vertically centered, rather than stacking the caption below the checkbox.


### Timetable version periods — Break checkbox and editable columns (2026-12-19)

- Replaced the browser-dependent checkbox tick with a consistent custom checked indicator, visible focus ring and disabled state while retaining the native checkbox input and keyboard interaction.
- Removed the Type column from the period table because the same value is controlled by the Break checkbox in the row editor; the table now shows only editable period data plus actions.
- No API, timetable data, validation, database, migration or publication behavior changed. Source-level markup/style review completed; browser Light/Dark and checked/unchecked visual acceptance remains pending.


### Follow-up correction — preserve period row layout (2026-12-19)

- Restored the Break checkbox to its own existing table cell; it is no longer nested under the period name. The editor uses the same `timetable-checkbox` treatment as Add period.
- Removed the custom checkbox drawing and period-name wrapper styles that altered the prior layout. The native checkbox appearance is retained to match Add period.
- Kept the non-editable Type column removed. Existing operational timetable period controls (Up, Down, Edit) were not changed by this patch.
- Browser visual acceptance remains pending.

### Weekly timetable grid — restore period and class action controls (2026-12-19)

- Scoped the main weekly grid's period Up/Down/Edit controls to a compact, single horizontal action row directly beneath the period name and time.
- Restored the Monday–Sunday class-card Edit/Remove controls as aligned square icon buttons in their own action row; Edit uses the neutral/brand hover treatment and Remove uses the semantic danger treatment.
- Removed the inherited absolute-positioning behavior from weekly-grid class-card actions so the two icons cannot overlap or cover class details. Changes are scoped to the main weekly grid; version editor and published read-only view are unchanged.
- CSS-only; no timetable data, actions, permissions, API, database, migration or tests changed. Browser visual acceptance remains pending.

### Weekly timetable grid — compact icon-only actions (2026-12-19)

- Reduced the main weekly grid's period move/edit and class edit/delete controls to compact 28px icon buttons.
- Removed the visible "Edit" text from the period action; the control remains accessible by its aria-label and shows an "Edit period" hover tooltip.
- Added concise hover titles for period move, class edit and class delete actions. Delete remains disabled with an explanatory tooltip when substitution history prevents removal.
- Changes remain scoped to the main weekly grid. Browser visual acceptance pending.


### Version modal — Add period card UI polish (2026-12-19)

- Applied shared design-token spacing, padding, label/control typography, input geometry, focus styling and semantic colors to the Add period form card.
- Aligned Number and Period name on the first field row, Starts and Ends on the second, then Break and Add period action on a clean final row. The narrow-screen layout stacks fields and makes the primary action full width.
- All selectors are scoped to the Add period card. The saved period list, inline edit rows, ordering controls, period data and save behavior are unchanged.
- CSS-only change; source-level review completed. Browser Light/Dark and responsive visual acceptance remains pending.


### Add period card — spacing and native time controls correction (2026-12-19)

- Restored the Add period button to its previous position directly below the Break option; the earlier attempt to move it beside Break was not intended.
- Reduced only the Add period card's vertical grid gap and removed extra minimum-height/padding around the Break checkbox row.
- Applied theme-token input colors and transparent browser spin/calendar affordances to the Add period time fields. The hours/minutes/AM-PM popup itself is browser-native; its palette follows the browser's supported color-scheme and cannot be fully styled with page CSS.
- Saved period list and inline row editing remain untouched. CSS-only; browser visual acceptance pending.
