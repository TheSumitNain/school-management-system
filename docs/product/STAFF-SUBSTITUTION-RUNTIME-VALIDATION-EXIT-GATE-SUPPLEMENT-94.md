## Latest cancel-only privilege checkpoint — Batch 102

- Source commit: `f3a056146988008456a61417815fe158d79a0591` adds a restricted-runtime Cancel proof after revoking `INSERT` on `staff_substitutions`; the test asserts the privilege is absent, retains audit INSERT and narrow lifecycle UPDATE, and successfully cancels the replacement row.
- Documentation commit: `bd945b2c8438fc5f2a48f4acaf2d74d526a802df` adds Supplement 102.
- Latest PR head: `53ac37b8c61f7c14882fd3db1efa964ede96c8c2`. Backend run [48790784250](https://github.com/TheSumitNain/school-management-system/actions/runs/48790784250) has completed container initialization and checkout; Go setup is in progress, with role provisioning, PostgreSQL integration and vet still pending. Frontend run [48790784262](https://github.com/TheSumitNain/school-management-system/actions/runs/48790784262) has passed dependency installation, TypeScript/Vite build and Chromium setup; Playwright is in progress. These are in-progress runs, not green workflows.
- Cancel-only privilege assertion: implemented, CI pending. Frontend CI and deployment role proof also remain outstanding.



## Replace least-privilege checkpoint — Batch 104

Batch 104 adds runtime-connection assertions for the Replace write boundary and exact old-row cancellation/new-row assignment audit events. The existing rollback path still verifies that a failed replacement preserves the original active row and its original assignment audit only. These assertions are implemented but pending backend CI on the new source commit. No production grants are approved.
