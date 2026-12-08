# Timetable UX Roadmap

**Updated:** 2026-12-08  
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

**Progress:** Day filter shipped and verified. The next editor slice now lets an administrator with a selected section open an empty weekly slot directly; day, period and section are prefilled. Teacher/subject assignments can be filtered instantly by typing locally (no per-keystroke API calls). The focused Playwright test covers slot prefill and local search. Phase 0 remains in progress; broader mobile and empty-state polish is still pending.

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
