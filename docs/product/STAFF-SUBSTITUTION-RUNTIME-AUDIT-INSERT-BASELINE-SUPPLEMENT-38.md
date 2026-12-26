# Runtime Audit Insert Baseline Denial (Supplement 38)

> **Runtime privilege evidence reconciliation (12 Dec 2026):** The denial recorded here is specifically the earlier SELECT-only baseline fixture. It is not the desired final write-workflow privilege state: later operation fixtures deliberately grant narrowly scoped audit INSERT where repository Create/Cancel/Replace paths require it, while preserving audit UPDATE/DELETE/TRUNCATE denial. See the consolidated [operation grant matrix, Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md), and the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md). The current backend suite passed in run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680) on source head `528df2243cd37527968cf2b6a549af0f35ecda76`; no production grant approval follows from that disposable-fixture result.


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
