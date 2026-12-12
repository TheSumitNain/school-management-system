# Staff Substitution Runtime Non-Empty List CI Correction — Supplement 40

> **Runtime privilege evidence reconciliation (12 Dec 2026):** This supplement's dated CI status, pending-work list and grant statements are a historical checkpoint, not the current release decision. The current backend evidence is run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680), PASS on application source head `528df2243cd37527968cf2b6a549af0f35ecda76`, including the full Go/PostgreSQL integration suite and `go vet`. For the consolidated operation-by-operation disposable-fixture privilege boundary, use [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md); current CI and release gates remain in the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Do not use this historical note as a production grant instruction or independent proof that every scenario in this supplement has been separately re-certified.


Date: 2026-12-11

## Batch 56 CI finding

Backend workflow run [48720166107](https://github.com/TheSumitNain/school-management-system/actions/runs/48720166107) completed its database provisioning, migration-owner separation, migration application, restricted-runtime privilege audit, and protected-object ownership assertions successfully.

The Go test step failed before package tests could compile because the import block in `backend/internal/repository/staff_substitution_runtime_role_integration_test.go` contained the literal characters `\\n\\t` between the `errors` and `fmt` imports. Go reported `illegal character U+005C '\\'` at line 5. This is a source-formatting defect, not a PostgreSQL privilege or fixture failure. `go vet` was skipped because the test step failed.

## Correction

Commit `406f2c5aee1a40169fcce7100f4113c7c5ace9c3` replaces that malformed literal sequence with a normal comma/newline-separated Go import declaration. No test behavior, grants, migrations, runtime role attributes, or database setup was changed.

## Validation status

- Correction is committed to `feature/academic-assignment-lifecycle`.
- A fresh backend CI run must pass the full Go/PostgreSQL suite and `go vet` before Batch 56 is considered validated.
- The positive non-empty list proof remains unconfirmed until that run passes.
- No persistent or production database was modified.
