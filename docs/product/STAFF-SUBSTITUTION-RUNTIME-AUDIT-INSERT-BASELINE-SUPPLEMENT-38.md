# Runtime Audit Insert Baseline Denial (Supplement 38)

**Date:** 2026-12-11  
**Batch:** 55

## Change

Extended `TestStaffSubstitutionRuntimeRoleBoundaryPostgresIntegration` with an explicit negative assertion:

```sql
INSERT INTO public.audit_events DEFAULT VALUES;
```

The assertion expects PostgreSQL SQLSTATE `42501` for the current restricted baseline role. This confirms that the runtime login cannot append audit events before the write-workflow grant stage has been deliberately designed and reviewed.

The test already checks UPDATE, DELETE and TRUNCATE denial. Together, these checks distinguish the current SELECT-only list-test grant from the future minimum write grant surface.

## Important interpretation

This is a baseline denial test, not the desired final application state. The future successful create/cancel/replace workflow will need narrowly scoped audit INSERT access while preserving UPDATE/DELETE/TRUNCATE denial. That positive INSERT and immutability proof has not yet been implemented.

## Validation

Commit `9eb5a8d` adds the assertion. The Batch 54 CI run was still executing when this supplement was prepared; a passing result for this new assertion requires a subsequent CI run.

No persistent database grants or production changes were made.
