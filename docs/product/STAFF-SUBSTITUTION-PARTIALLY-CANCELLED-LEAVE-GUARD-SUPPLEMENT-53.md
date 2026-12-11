# Partially Cancelled Approved Leave Guard (Supplement 53)

**Date:** 2026-12-11  
**Batch:** 69  
**Status:** Runtime PostgreSQL integration test committed; CI validation pending.

## Guard under test

Migration V107 validates the linked original-teacher leave on substitution INSERT/UPDATE. It must use the generated `staff_leave_requests.effective_end_date`, not the immutable original `end_date`.

## Test scenario

The restricted-runtime integration fixture now:

1. Seeds a valid approved full-day leave for the original teacher, beginning on the previous school-local date and ending on 2027-01-04.
2. Partially cancels it through `StaffLeaveRepository.Cancel` with a reason.
3. Verifies the request remains `approved` while `effective_end_date` is the previous day. The historical original `end_date` remains unchanged.
4. Attempts substitution creation through the separate `school_runtime` connection, linking that partially cancelled leave to 2027-01-04.
5. Requires the V107 guard to reject the operation and verifies no substitution row or assignment audit event was written.
6. Continues with the existing valid, fully approved 2027-01-04 leave fixture and successful restricted-runtime Create path.

The fixture inserts the historical approved request directly because normal leave-request creation correctly rejects backdated applications. The partial cancellation itself goes through the real repository workflow, including its timeline lock, effective-date update, projection cleanup, and audit transaction.

## Security boundary

- Fixture seeding and assertions use the privileged integration pool.
- Partial cancellation uses the privileged fixture repository, not the restricted runtime identity.
- The substitution attempt uses `school_runtime`.
- No broad runtime UPDATE grant or production database change is introduced.

## Validation

- Test commit: `80ff4a7f94705152ef8d4088e2ad36e38a8b54ab`.
- Error-mapping assertion commit: `767471c952ae0c1fb89970fd1db13e9b9f5d0755`.
- Backend PostgreSQL integration and `go vet` are pending CI.
