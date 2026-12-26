# Restricted Runtime Replacement Rollback Proof (Supplement 49)

**Date:** 2026-12-11  
**Batch:** 65  
**Status:** Test implementation committed; CI validation pending.

## Purpose

Prove that a failed replacement does not leave the old substitution cancelled, does not persist a replacement row, and does not persist a cancellation audit event.

## Test path

The existing two-pool runtime integration fixture first creates a valid active substitution through the restricted `school_runtime` connection. Before the successful replacement path, it attempts replacement using the fixture School Admin actor principal as the new substitute. That principal is not assigned as the timetable's eligible teaching substitute, so the database trigger is expected to reject the replacement INSERT.

The repository method performs the old-row cancellation UPDATE and cancellation audit INSERT before attempting the replacement INSERT. The test therefore checks the atomicity boundary after the trigger rejects the later write.

## Required post-failure assertions

Using only the privileged setup/assertion pool, the test verifies:

- The original substitution remains `active`.
- Exactly one substitution row remains for the timetable/date.
- Exactly one lifecycle audit event remains for the original row: its earlier successful assignment event.
- The test then continues with a valid replacement and cancellation workflow.

The failure path is considered proven only if the rejected replacement returns an error and all three database assertions hold.

## Security and scope

- The failing repository operation executes through the separate `school_runtime` pool.
- The privileged pool is used only for fixture setup and read-only assertions.
- No production database, migration, or persistent grant is changed.
- This test does not yet prove past-date rejection or cross-tenant Cancel/Replace denial.

## Validation

- Test change: `3d1d0c05cd411fe3ad721a050a7eca6045b86000`.
- Backend CI for the preceding corrected fixture commit `fb5a0a776d170bca780aef3ef81d679c335962e2` was still executing backend integration tests when this supplement was written.
- The rollback test is in a newer commit and requires its own backend CI run. Do not mark it validated until the runtime integration test and `go vet` pass.
