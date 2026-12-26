# School Timezone Migration Preflight and Dirty-Version Recovery — Supplement 28

**Date:** 2026-12-13  
**Branch:** `feature/academic-assignment-lifecycle`  
**Scope:** Operational contract for the V95–V99 school-timezone migration boundary. This document does not authorize production migration, database edits, or inferred tenant timezone values.

## 1. Migration sequence and fail-closed contract

The current migration chain defines the following boundary:

| Migration | Responsibility | Existing-school requirement |
|---|---|---|
| V95 | Add nullable `schools.timezone` and reject blank/non-trimmed configured values | Existing rows may remain NULL |
| V96 | Add `public.school_local_date(school_id, instant)` | Calls fail closed for missing, NULL, blank or invalid timezone |
| V97 | Replace the staff-attendance future-date trigger with school-local date logic | Every school must have an explicitly configured valid PostgreSQL IANA timezone |
| V98 | Replace the student-attendance future-date trigger | Same all-schools preflight |
| V99 | Replace student DOB/physical-date constraints with school-scoped triggers | Same all-schools preflight |

V97's first SQL statement is a preflight DO block. It rejects any school whose timezone is NULL, blank, padded, or absent from PostgreSQL `pg_timezone_names`, using SQLSTATE `PZ002`. Only after that block succeeds does the migration replace `validate_staff_attendance_date()`. V98 and V99 repeat the all-schools preflight before changing their respective guards.

This is intentional: a nullable timezone column is not permission to activate tenant-local date enforcement while any tenant remains unresolved.

## 2. Required reconciliation before V97

Before applying V97 or later migrations that repeat this preflight:

1. Enumerate every existing school and its configured-timezone state.
2. Resolve each tenant's timezone from an authoritative tenant/deployment record or an explicit Platform Admin decision. Do not infer it from the operator's location, server region, school name, language, currency, or the fact that the product is India-oriented.
3. Use the supported Platform Admin school-timezone workflow, with the required permission, reason and audit event. Preserve the exact accepted IANA identifier; do not silently trim or canonicalize it.
4. Confirm that the exact identifier is accepted by both application timezone validation and the target PostgreSQL `pg_timezone_names` catalogue.
5. Re-run the all-schools preflight read-only and confirm that no unresolved or invalid rows remain.
6. Only then schedule the migration chain.

A tenant-by-tenant decision is required. Never add a blanket `UPDATE schools SET timezone = 'Asia/Kolkata'` to a migration or deployment script.

## 3. Dirty version after a preflight failure

A migration runner can mark a version dirty when an `Up` migration fails. The dirty marker alone does not establish which statements took effect.

For a database reported as dirty at V97:

- Stop the migration runner. Do not repeatedly retry it.
- Do not run `force 97`, `force 96`, or edit `schema_migrations` based only on the error message.
- Inspect the exact V97 file at the deployed commit, all schools' timezone values, the installed definition of `public.validate_staff_attendance_date()`, and the existence/definition of `public.school_local_date(BIGINT, TIMESTAMPTZ)`.
- Compare the installed trigger function with the pre-V97 definition and verify the V97 replacement did not take effect. Also verify no later migration ran.
- Reconcile every school through the supported audited workflow, then have the database operator follow the approved migration-history recovery procedure for the exact migration-driver version.
- Re-run V97 and verify the installed function definition and trigger binding before proceeding to V98.

Because the V97 preflight is the first statement and the function replacement follows it, a failure at that preflight should occur before the V97 function replacement. This ordering is useful evidence, but it is not a substitute for inspecting the live database state.

The checked-in `backend/cmd/migrate` runner currently calls `m.Up()` and does not expose a guarded force/recovery command. Do not add an automatic force-on-retry behavior: it could hide partial DDL from a failure at a later statement. Any future recovery command must require an explicit target version, verify the expected dirty version and migration checksum/source identity, and refuse to proceed when installed objects do not match the known preflight-failure state.

## 4. Verification evidence required after recovery

Record the following against the exact branch commit and database environment:

- Current `schema_migrations.version` and `dirty` state.
- Per-school timezone reconciliation count; unresolved and invalid counts must both be zero.
- The installed `school_local_date` function signature, owner and definition.
- The installed staff-attendance trigger function definition and trigger binding.
- V97 completion, followed by V98/V99 completion and their corresponding trigger/constraint checks.
- Migration owner and runtime identity separation; migration success under a privileged local test identity is not production runtime-role proof.
- The exact migration command, tool/driver version, operator and backup reference.

Do not report the API authentication issue as fixed solely because migrations complete. Validate the API using the intended restricted runtime identity and an authenticated request in the target environment.

## 5. Current code/release boundary

This supplement documents the migration preflight and recovery contract only. It does not change V95–V99 SQL, infer or persist any tenant timezone, alter database grants, change API runtime credentials, or close production deployment and acceptance gates.

Related source of truth: [School Timezone Rollout Design](SCHOOL-TIMEZONE-ROLLOUT-DESIGN.md).