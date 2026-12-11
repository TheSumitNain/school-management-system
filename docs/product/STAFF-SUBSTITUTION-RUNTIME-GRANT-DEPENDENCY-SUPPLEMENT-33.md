# Staff Substitution Runtime Grant Dependency Analysis — Supplement 33

**Date:** 2026-12-11  
**Batch:** 50  
**Scope:** Derive candidate PostgreSQL object privileges from the current repository SQL and V60 trigger definition. This is a dependency analysis, not a grant script.

## Decision

Do not apply grants yet. The repository's successful-operation path is wider than the three feature tables. In particular, every operation first runs live RBAC authorization, and V60 trigger writes acquire row locks on related tables. A grant matrix based only on direct statements in `staff_substitution_repository.go` would fail at runtime or omit authorization dependencies.

## Repository-level authorization dependencies

`authorizeAcademic` and `loadEffectivePermissions` establish these read dependencies:

| Relation | Why runtime reads it |
|---|---|
| `auth_principals`, `users`, `schools` | Verify active staff principal, same-school identity, user and school status |
| `principal_roles`, `roles`, `role_permissions`, `permissions` | Resolve active role grants and active permission catalogue |
| `role_permission_delegations` | Validate exact active delegation for custom-role grants |
| `user_permission_overrides` | Apply user-specific ALLOW and DENY overrides |
| `staff_profiles` | Validate active teaching staff in role grant and trigger paths |

The School Admin special-case check also reads `principal_roles` and `roles`. Runtime access must be read-only for these authorization relations in this feature path; permission revocation must take effect through fresh live reads.

## Direct feature repository statements

| Relation | Candidate operation | Evidence |
|---|---|---|
| `timetable_entries` | SELECT; V60 BEFORE INSERT trigger takes FOR UPDATE | CreateStaffSubstitution lookup + V60 trigger |
| `staff_substitutions` | SELECT; INSERT; UPDATE status for cancellation/replacement | List/create/cancel/replace repository methods |
| `audit_events` | INSERT | Assignment, cancellation and replacement audit records |
| `schools` | SELECT and row lock through timezone verification helper | `lockAndVerifySchoolTimezone` |
| `academic_years` | SELECT in V60 validation | V60 trigger |
| `staff_profiles` | SELECT; V60 FOR UPDATE / FOR UPDATE OF sp | V60 original/substitute staff validation |
| `users` | SELECT; V60 FOR UPDATE OF u | V60 substitute enabled-login validation |
| `teacher_subject_assignments` | SELECT; V60 FOR UPDATE | V60 active matching assignment validation |
| `staff_leave_requests` | SELECT in V60 optional approved-leave validation; later guard versions add row-share checks | V60 trigger + previously documented V107 inspection |
| `sections`, `classes`, `subjects`, `timetable_periods` | SELECT for immutable snapshot construction | V60 trigger |

Important PostgreSQL detail: row-locking reads such as `SELECT ... FOR UPDATE` / `FOR SHARE` are not covered by a plain SELECT-only grant. The exact minimum column/table privilege combination must be tested against PostgreSQL 18 in CI; do not assume a broad UPDATE grant is acceptable.

## Trigger-owned side effects

- V60 trigger validation runs as a non-SECURITY DEFINER trigger function; its SQL executes in the invoking role's privilege context.
- V60 locks the timetable entry, original/substitute staff profile rows, and substitute user row, and locks the matching teacher-subject assignment row.
- V60 reads academic year, leave request (when supplied), section, class, subject, and timetable-period data to validate and snapshot the assignment.
- The existing V105 uncovered-period AFTER INSERT path has a previously recorded dependency on updating `staff_substitution_uncovered_periods` when an open decision exists. That write must be exercised under runtime identity, not inferred from a trigger ACL.
- V106 and V107 employment/leave guards add FOR SHARE dependencies on `staff_profiles` and `staff_leave_requests` respectively.

Trigger function EXECUTE ACL alone is not the acceptance test. Successful DML must fire the trigger under the actual runtime login and prove all internal reads/locks/writes succeed.

## Candidate privilege shape (not yet grants)

1. Read-only SELECT on the authorization relations above.
2. Read-only SELECT on timetable, academic, staff, section/class/subject and leave validation relations.
3. Feature table SELECT + INSERT + narrowly scoped UPDATE on `staff_substitutions`; no DELETE or TRUNCATE.
4. INSERT only on `audit_events`; no UPDATE, DELETE, TRUNCATE, REFERENCES or TRIGGER.
5. Required row-lock privilege on V60/V106/V107 lock targets, narrowed to columns if PostgreSQL permits and runtime test confirms.
6. Any V105 uncovered-period update must be restricted to the specific required columns/table and proven through the trigger path.
7. No schema CREATE, database CREATE, object ownership, owner-role membership, or migration DDL privileges.

No sequence grant is presumed for identity columns. PostgreSQL 18 CI must prove the actual INSERT path before any sequence privilege is added.

## Acceptance tests required before a grant set is approved

- List feature records with runtime login and same-school RBAC.
- Create substitution without leave reference and with valid approved leave reference.
- Cancel and replace an eligible record.
- Exercise the V105 uncovered-period trigger path.
- Exercise V106 employment-end and V107 effective-leave-end guards (both accepted and rejected boundary cases).
- Verify audit rows are inserted, then verify UPDATE / DELETE / TRUNCATE on audit_events still fail with SQLSTATE 42501 after all legitimate API grants.
- Verify direct DELETE of staff_substitutions fails and trigger-protected identity fields cannot be changed.
- Verify no cross-school data is returned or changed.
- Verify permission revocation / DENY override immediately blocks the same runtime actor.

## Evidence boundary

The analysis above is derived from the current repository implementation and previously recorded V105–V107 trigger review. The current V105–V107 migration files still need to be loaded into the executable CI test design before grants are finalized. Backend CI run 48718150003 has now passed: the restricted-login privilege inventory, migration-owner checks, full Go/PostgreSQL integration suite, and go vet all succeeded. This run does not yet prove successful Staff Substitution operations under school_runtime; those remain explicit acceptance tests.

## Safety

No role grants, schema migrations, persistent database changes, or production configuration changes were made in this batch.
