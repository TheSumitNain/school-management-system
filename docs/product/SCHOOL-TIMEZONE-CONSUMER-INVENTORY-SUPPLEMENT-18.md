# School Timezone Consumer Inventory — Supplement 18

**Date:** 2026-12-09  
**Scope:** Backend read paths whose authorization/visibility or preview results depend on the school-local current date.

## Findings and changes

### Student enrollment history visibility

`AcademicRepository.ListStudentEnrollments` calculates the school-local current date and uses it to decide whether a teacher currently has a class-in-charge assignment. The method already runs inside a transaction, but previously did not hold the school timezone row lock between calculating `today` and executing the visibility query.

**Change:** It now obtains the authenticated Calendar timezone, then calls `lockAndVerifySchoolTimezone` before the date-sensitive query. This keeps the school timezone stable for the full read/audit transaction and preserves the established school-row-before-domain-read lock order.

### Teacher assignment dependency preview

`AcademicRepository.PreviewTeacherSubjectAssignmentDependencies` calculates school-local today to count active substitutions whose cover date is today or later. Previously it authorized and ran two separate pool-level reads without a transaction or a timezone stability lock.

**Change:** It now:
1. Opens a read transaction.
2. Authorizes through that transaction.
3. Resolves the authenticated Calendar snapshot.
4. Locks/verifies the school timezone row before either preview query.
5. Runs both reads in the same transaction.
6. Closes the result rows and commits the read transaction.

This ensures the blocking-substitution preview uses one stable school timezone and a consistent transaction snapshot. It does not modify assignment or substitution records.

## Scope boundaries

- No fixed-IST replacement or DATE/TIMESTAMPTZ schema change was needed in these two paths.
- No trigger lock order was changed.
- Existing write paths continue to acquire the school timezone lock before their domain locks.
- Integration CI must validate the code changes; this document does not claim tests were run locally.

**Code commits:** `aa6c5b6fc7100b9007ca62083abfac607785bd3b`, `90453b6f79e5fce5c1abe3000d666a107d512eb0`.
