# Staff Substitution V105 Runtime Privilege Review — Supplement 28

> **Historical static-review snapshot.** Migration counts, privilege inventories and pending-work statements below describe the repository state on 10 Dec 2026 and are not current migration inventory. Later operation-level runtime evidence is in [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md); current CI and production provisioning status are in the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Re-scan the current migration chain before relying on any count or privilege conclusion.

**Date:** 2026-12-10  
**Branch:** `feature/academic-assignment-lifecycle`  
**Scope:** Reconcile the existing runtime privilege inventory with migrations V103–V105 and the Staff Substitution uncovered-period repository. Static source review only; no live database grants were changed.

## Migration inventory freshness

The branch currently contains **107 up migrations and 107 down migrations**. The previous complete SQL privilege inventory (Supplement 27) scanned 102 migration pairs, so its count and completeness statement are now stale. V103–V107 must be included in the next full-chain scan.

V107 adds an invoker-context trigger on `staff_substitutions` that locks and reads the referenced `staff_leave_requests` row, requiring the same SELECT/row-lock path already used by V60. It adds no table or sequence. The trigger rejects an optional original-teacher leave reference when the cover date falls in the suffix released by partial cancellation.

## V105 database behavior and required runtime paths

V105 creates `public.staff_substitution_uncovered_periods` and three trigger functions:

- `guard_v105_staff_substitution_uncovered_period()`: validates inserts and the one-way open-to-resolved update; on insert it locks and reads the matching timetable entry, snapshots class/section/subject/teacher/period data, validates academic-year and weekday scope, and checks active substitution coverage.
- `audit_v105_staff_substitution_uncovered_period()`: writes audit events on mark and resolve.
- `resolve_v105_staff_substitution_uncovered_period()`: after a substitution insert, updates the matching open uncovered decision to resolved.

All three functions are ordinary invoker-context trigger functions (not SECURITY DEFINER). Therefore their SQL runs under the invoking database identity. The runtime privilege matrix must explicitly cover trigger side effects; repository-level permission checks do not replace PostgreSQL object privileges.

Observed repository operations:

| Application path | Direct table operation | Trigger side effects to include |
|---|---|---|
| Mark uncovered lesson | INSERT, then SELECT the inserted row | SELECT/row-lock timetable entry and related snapshot tables; INSERT audit event |
| List uncovered history | SELECT and COUNT | SELECT uncovered table |
| Create substitution when an open uncovered decision exists | INSERT substitution | UPDATE uncovered row to resolved; INSERT audit event |
| Resolve uncovered record | No separate direct repository UPDATE; resolution is automatic on substitution INSERT | Same V105 guard and audit triggers |

The uncovered table must not be granted DELETE or TRUNCATE for ordinary runtime operation. The guard rejects DELETE regardless, but database ACLs should also deny it. The runtime role must not own this table or its trigger functions. Audit-event ownership and append-only restrictions from V4 remain in force.

This is a **required grant-matrix review**, not a claim that a particular live runtime role currently has or lacks a specific privilege: the developer database previously audited did not contain `school_runtime`, and production grants remain unverified.

## V106 employment end-date guard

V106 adds `guard_v106_staff_substitution_employment_end_date()` as an invoker-context trigger on substitution inserts and changes to school/date/teacher identity. It locks both teacher profile rows `FOR SHARE` in principal-ID order before checking the inclusive `employment_end_date`, serializing against employment lifecycle updates. Both the original teacher and substitute must have no end date or a final working date on/after the cover date. The repository candidate query applies the same date rule, and the PostgreSQL integration workflow covers candidate exclusion plus database rejection for both teacher roles. The runtime grant review must include the trigger's `SELECT`/row-lock access to `staff_profiles`; no new table or sequence is introduced by V106.

## Security and migration implications

1. The V105 trigger functions are invoker-context. A runtime test must execute mark, list, substitution assignment, and automatic resolution as the intended restricted runtime role—not as `postgres`.
2. Assignment creation must have the exact additional UPDATE privilege on the uncovered table needed by the AFTER INSERT resolution trigger. Omitting it can make otherwise valid substitution creation fail only when an open uncovered record exists.
3. Marking an uncovered lesson invokes snapshot reads and a timetable row lock. The restricted-role integration test must verify all required read/lock permissions for the actual trigger body.
4. Audit-event INSERT must remain possible through the intended audit design, while UPDATE, DELETE, TRUNCATE, ownership changes and trigger disabling remain denied to runtime.
5. No broad grant should be inferred from the fact that a table is school-scoped. PostgreSQL RLS is not configured in the audited local database; tenant scoping continues to require a separate security review.
6. Do not add ad-hoc grants to the migration itself until the project's migrator/object-owner/runtime role model and full grant matrix are approved. No live or shared database should be modified for this review.

## CI status at review time

Frontend production build passed in run [48550092324](https://github.com/TheSumitNain/school-management-system/actions/runs/48550092324), but its Playwright step remained in progress with no conclusion or artifacts at the last check. Backend CI run [48550092385](https://github.com/TheSumitNain/school-management-system/actions/runs/48550092385) passed migrations, Go/PostgreSQL integration tests and `go vet`; it uses the existing PostgreSQL superuser test identity and therefore does not validate the restricted runtime grant model.

## Next validation gates

- Refresh the complete migration privilege scan across all 105 up/down pairs, including V103–V105.
- Derive an explicit least-privilege grant matrix for tables, sequences, routines, schemas and trigger side effects.
- In an isolated ephemeral PostgreSQL cluster, apply migrations with the intended migrator/object owner and run focused Staff Substitution workflows as the restricted runtime identity.
- Assert expected application operations succeed and DDL, ownership changes, audit mutation/deletion/truncation, and unauthorized tenant access fail.
- Do not call Staff Substitution or database role separation complete until those gates and frontend Playwright acceptance are green.

## Change boundary

This supplement documents findings only. No application code, migration SQL, role, grant, runtime configuration, CI credential, shared database or production setting was changed. PR #8 remains Draft and unmerged.
