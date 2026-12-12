# Restricted Runtime Tenant-Isolation Check (Supplement 37)

> **Runtime privilege evidence reconciliation (12 Dec 2026):** This supplement's dated CI status, pending-work list and grant statements are a historical checkpoint, not the current release decision. The current backend evidence is run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680), PASS on application source head `528df2243cd37527968cf2b6a549af0f35ecda76`, including the full Go/PostgreSQL integration suite and `go vet`. For the consolidated operation-by-operation disposable-fixture privilege boundary, use [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md); current CI and release gates remain in the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Do not use this historical note as a production grant instruction or independent proof that every scenario in this supplement has been separately re-certified.


**Date:** 2026-12-11  
**Batch:** 54

## Verified baseline

Batch 53 backend CI completed successfully, including:
- Disposable migration owner/login setup and assertions.
- Migrations applied as the disposable owner role.
- Runtime privilege inventory as `school_runtime`.
- Protected object ownership assertions.
- Full `go test -count=1 -p 1 ./...` including the restricted runtime list test.
- `go vet ./...`.

The positive runtime list call returned an empty list for a newly created fixture school, proving the configured runtime login could pass the live authorization path and execute the list SELECT with the narrow relation grants.

## Batch 54 addition

The same runtime repository instance now attempts a second list call using a separately created tenant ID while retaining the first tenant's principal ID. The expected result is `ErrStaffSubstitutionAccessDenied`.

This checks the application authorization boundary before cross-tenant list access. The repository's SQL also retains its explicit `school_id=$1` predicate. The second school is created only in the disposable integration database through the privileged setup pool.

No additional privileges are granted. The runtime login remains SELECT-only for the list test; no writes are performed through it.

## Validation

The new cross-tenant assertion is committed but requires the next backend CI run. No pass is claimed for Batch 54 until that run completes.

## Remaining scope

This still does not prove that a non-empty substitution row is visible only within its tenant, nor does it prove successful runtime create/cancel/replace, audit INSERT, trigger side effects, row-lock privileges, audit immutability after legitimate grants, or permission revocation. Those remain separate proof points.
