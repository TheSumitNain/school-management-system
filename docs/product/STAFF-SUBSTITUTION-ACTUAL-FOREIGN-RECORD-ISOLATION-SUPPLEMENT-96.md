# Staff Substitution Actual Foreign-Record Isolation — Supplement 96

> **Historical evidence note.** This supplement records a focused authorization/tenant-security scenario and the evidence checkpoint available when it was written. Current backend CI and release-gate decisions are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Dated pending-validation wording below must not be treated as the live dashboard.

**Date:** 2026-12-11  
**Branch:** `feature/academic-assignment-lifecycle`  
**Scope:** Strengthen actual second-school record-ID isolation assertions; no schema or grant changes.

## Existing fixture and coverage

`TestStaffSubstitutionRejectsActualForeignSchoolRecordsPostgresIntegration` builds a real second-school graph in a rollback-scoped transaction: school, staff users/profiles, school roles, Academic Year, class, section, subject, periods, teacher-subject assignments, timetable entries, substitution and uncovered decision. It then uses the authorized home-school actor and home-school ID while supplying actual foreign identifiers.

Existing assertions cover:
- Home-school substitution list does not contain the foreign substitution ID.
- Cancel and Replace using the actual foreign substitution ID return `ErrStaffSubstitutionNotFound`.
- Home-school uncovered history does not contain the foreign uncovered decision ID.
- Mark using an actual foreign timetable-entry ID is rejected.
- Candidate lookup using an actual foreign timetable-entry ID returns `ErrStaffSubstitutionNotFound`.

## Batch 96 strengthening

The test now additionally verifies postconditions after attempted foreign mutations:

1. The foreign substitution remains `active` after home-school Cancel and Replace attempts.
2. Exactly one foreign substitution row remains for that foreign lesson/date; no replacement row was created.
3. Marking an uncovered period using the foreign timetable-entry ID creates zero home-school uncovered rows.

This makes the isolation proof assert both denial/result shape and that no foreign or home-school side effect occurred.

## Change

- Source commit: `db5fb2e4f6c2c5b765c98364dd463ecfab766e00`.
- Authorization review Supplement 29 now points to the existing real foreign-record test rather than describing it as pending.
- No persistent grants, migrations, schema changes or deployment settings were modified.

## Validation boundary

The source change is committed. It must be included in the latest backend PostgreSQL integration CI run before being counted as executed proof. Backend run [48788094336](https://github.com/TheSumitNain/school-management-system/actions/runs/48788094336) predates this Batch 96 assertion strengthening and therefore does not validate this exact new postcondition code.

Staff Substitution release remains open pending latest backend CI, completed frontend Playwright, final effective grant/deployment review and authenticated School Admin acceptance.