## Latest cancel-only privilege checkpoint — Batch 102

- Source commit: `f3a056146988008456a61417815fe158d79a0591` adds a restricted-runtime Cancel proof after revoking `INSERT` on `staff_substitutions`; the test asserts the privilege is absent, retains audit INSERT and narrow lifecycle UPDATE, and successfully cancels the replacement row.
- Documentation commit: `bd945b2c8438fc5f2a48f4acaf2d74d526a802df` adds Supplement 102.
- At the latest PR-head check (`cd06dbf12b3405288c6799e7ce9a75451b5748f2`), no PR workflow run was returned. Do not interpret the absence of a run as success. Re-check Actions after the latest documentation head and ensure the backend suite includes source commit `f3a0561` or its descendants.
- Cancel-only privilege assertion: implemented, CI pending. Frontend CI and deployment role proof also remain outstanding.

