- **2026-12-18 V138 clock-time overlap guard (VALIDATION PASS):** V138 preserves the V114 assignment-date/lock behavior and rejects overlapping operational timetable intervals across different period/timing-set IDs using the V135 publication-date resolver. The reversible down migration and PostgreSQL integration regression cover both overlapping and non-overlapping controls. Exact-head Backend push CI [50310806955](https://github.com/TheSumitNain/school-management-system/actions/runs/50310806955), Backend PR CI [50310816340](https://github.com/TheSumitNain/school-management-system/actions/runs/50310816340), and Frontend PR CI [50310816079](https://github.com/TheSumitNain/school-management-system/actions/runs/50310816079) all **PASSED** on `922da24b96a7e1fc8e15404637f0fe71cd400398`; backend migration/privilege audits, PostgreSQL integration suite and `go vet`, plus frontend production build and all four Playwright shards passed. Tests were executed in disposable CI PostgreSQL only; **no local or persistent `school_management` migration was run**. Local branch fast-forwarded to the exact head. Next: continue the existing release gates—deployment-owner confirmation and reviewed proof for the PostgreSQL HMAC primitive/extension authority/trusted schema/ACL model, then authenticated School Admin workflow and desktop/mobile Light/Dark acceptance in an approved school environment. Do not apply V138 to `school_management` or activate the timetable publisher without explicit approval and completed safety gates.

- **2026-12-18 substitution clock-overlap guard (RUNNING):** source review found the candidate query used half-open clock-time overlap across published timing sets while the final database trigger still compared only period IDs. Added V138 to preserve V114 assignment-date/lock behavior and reject overlapping operational timetable intervals through the V135 publication-date resolver; added a rollback migration and a PostgreSQL integration regression covering overlapping different-timing-set periods plus a non-overlap control. Commits: `ed55abcb128a4c5655bb76f6d21fc33f6b2f1bda`, `ed5a8caf08b614ba4b9f1a628271afe1bcb8d7f6`, `c39e9eabf08f4d3b1dbd9abd36f76d34b72b71f5`. First Backend CI run `50306824638` applied V138 and passed privilege/ownership checks, but exposed a test-fixture ordering error: the Teacher role was granted before the substitute profile was marked active Teaching. Corrected the fixture to update the profile first, then grant the role (`c97f09da520d47065249f1c964455b2b38ae6fb0`). Exact-head Backend CI run `50307399088` is currently running; migration and privilege/ownership checks have passed, PostgreSQL integration tests are still in progress. **Tests NOT EXECUTED locally.** No migration applied and no live database touched. Next: wait for exact-head CI integration tests, deployment-script checks and `go vet` before marking V138 validated.

- **Verified branch:** `feature/academic-assignment-lifecycle`
- **PR #8:** **OPEN + DRAFT**, base `work`, head branch `feature/academic-assignment-lifecycle`. Read the live branch/PR head from GitHub at the start of each continuation; do not treat a commit hash recorded in this rolling status file as the current head.
- Staff Substitution UI/business flow remains closed for redesign; current engineering focus is timetable publication correctness, authorization boundaries and shared schedule-writer concurrency.
- **2026-12-16 publisher boundary batch:** repository now separates runtime DB access from the explicit timetable-publisher dependency. The publication writer fails closed with ErrTimetablePublisherUnavailable when that dependency is absent; it never falls back to the runtime pool. Publication integration fixtures inject the publisher dependency explicitly, using the same disposable fixture pool for now (not restricted-role proof). API startup validates the optional publisher identity/key configuration and opens a dedicated publisher pool only when the complete configuration is present; otherwise publishing remains disabled. The publisher pool never falls back to runtime credentials. This opt-in connection path is implemented, but restricted-role end-to-end proof remains a separate gate. Source commits: 01810e25627e49fd215ca07b66fb19a54e2a4aa7, 95e1cb4b3190ae744b66287d63d33430aba95613, d1001b5a19ff9566e5003db4b7a16b829bfbfd8f, 814d3689f5fe1fb46290c4d772b3ae4b6396600b, 9fb150eaf68af8dfb10ad44f78ca8faeb59e8ce7. Tests NOT EXECUTED.
- **2026-12-16 fail-closed regression coverage:** added focused repository tests for missing publisher configuration and verified in the test source that runtime Begin is never called; normal assignment setup remains on the runtime repository constructor. Commits: 82b03507c7d18a29b15a29a91943f45cb32991f8, 8c15dda17eba9f4c9c152062a9a895e0988636c0. Tests NOT EXECUTED.
- **2026-12-16 opt-in publisher connector:** added `database.ConnectTimetablePublisher`: no credentials means disabled/no pool; partial or invalid credentials fail closed; configured credentials connect only as `school_timetable_publisher`. Added disabled/partial/runtime-identity tests. The connector is wired into API startup as an opt-in dependency: absent credentials/key configuration leaves the publisher pool disabled; partial or invalid configuration fails closed; configured credentials connect only as `school_timetable_publisher`. No runtime-pool fallback is permitted. V129 actor-provenance limitation was rechecked: SQL validates active school membership and the schedule mutex, but the principal ID remains caller-supplied; Go authorization is not independently verifiable by SQL. Commits: 4e70ff52c90fb759ef480472937911f402f1e20c, b7bb0877f54387d2c3a7bccae633e810acab65d2, 089cdd72304c216b767ac6ee4d4a5a806948e25a (normalize validated login before connecting). Tests NOT EXECUTED.
- **2026-12-16 V129 actor-provenance design proposal:** documented a signed, operation-scoped HMAC assertion issued only after live Go authorization, bound to all publication arguments, passed transaction-locally and verified by an owner-controlled SECURITY DEFINER verifier using protected DB-side key material plus atomic nonce replay protection. Added threat model, rejected alternatives, key custody/rotation, canonicalization and restricted-role test gates. This is a proposal only—not approved or implemented; V129, grants, secrets and startup remain unchanged. Audit section 111, commit `42a3850c0444f706de1e50a2437232a37b040c37`.
- **2026-12-16 V129 call-chain review:** traced authenticated handler → TimetableService → publisher-backed repository transaction. Confirmed the HTTP body does not supply actor ID; repository rechecks live `timetable.manage`, locks timezone + schedule mutex, reloads impact and only then invokes V129. The signed assertion must be generated inside this transaction after the final publication plan is known and bound to the exact V129 arguments; repository/integration tests will need explicit test signing keys once verification is implemented. Audit section 112, commit `d76492b441c65b57ec0778fa882ae307a8fd3b83`. Source review only; no runtime validation.
- **2026-12-16 assertion key-ID regression:** added test-source coverage for the 64-byte ASCII allowlist boundary and rejection of overlength, whitespace/separator and non-ASCII IDs. Audit section 145. Commit: `80f459eba93ec4d1817f06142a5288a481dd76ed`; tests NOT EXECUTED.
- **2026-12-16 assertion timestamp regression:** corrected the same-second fixture: the original +100ms adjustment crossed from `.987s` into the next Unix second; it now uses -100ms and asserts identical `Unix()` seconds. Audit section 144. Correction commit: `977b09bf4bae7acaebd0dcf1832cebc292368aad`; tests NOT EXECUTED.
- **2026-12-16 assertion crypto-boundary regression:** added source tests rejecting invalid UTF-8 reason bytes, zero issuance time and all-zero nonce; asserted exact 32-byte HMAC-SHA-256 output and rejection of short keys / malformed signature lengths. Commit `30546049`; audit section 147. Tests NOT EXECUTED.
- **2026-12-16 assertion field-binding regression:** completed a source-level 13-field Go canonical payload review against the documented contract and V129 arguments; added a test proving each of the ten variable assertion fields changes the canonical payload. V129 still does not independently verify HMAC/freshness/replay. Commit `0f8e5ded`; audit section 146. Go tests and go vet NOT EXECUTED.
- **2026-12-16 Go assertion primitives:** added deterministic length-prefixed canonical payload serialization (13 ordered fields), HMAC-SHA-256 signing/constant-time helper verification, 256-bit random nonce generation, and focused unit-test source for canonical bytes, predecessor nullability, tampering, wrong/short keys and input validation. These primitives are NOT wired into API/repository/V129 yet; DB-side verifier and replay ledger are still required. Audit section 113. Tests NOT EXECUTED; no gofmt/compiler result claimed.
- **2026-12-16 migration preflight/rollback specification:** inspected V122/V124/V129 down migrations, complete migration directory and `backend/cmd/migrate` runner. Confirmed 127 up migrations (V1–V124 and V127–V129), V125/V126 absent, and next unused numeric candidate V130 pending live-version check. Documented read-only owner/membership/schema/function inventory queries, fail-closed assertions, and rollback constraints. Audit section 124. Commits: `3ae2a12f`, `1438f983`. No migration or DB changes; tests NOT EXECUTED.
- **2026-12-16 SECURITY DEFINER dependency closure:** inspected V122 and V124 migrations in addition to V129; established that hardening must cover all six SECURITY DEFINER timetable-version functions, not only the publisher/readiness pair. Added regression-test source for preserving ordinary `42501` and unrelated `23505` mappings, and for wrapped `PZ001` errors not leaking database detail. Audit section 123. Commits: `3c4a2425`, `3881a015`, `0d2bfb52`. Tests NOT EXECUTED; no SQL/ACL/database changes.
- **2026-12-16 SECURITY DEFINER ownership/ACL contract:** inspected actual V129 migration; confirmed `school_owner` ownership, `pg_catalog, public` path, PUBLIC EXECUTE revocation and runtime EXECUTE grant. Documented private `sms_security` namespace, owner/NOLOGIN and role-membership gates, qualified helper calls, extension ACL requirements, effective-privilege checks and adversarial restricted-role tests. Audit section 122; design only, no DDL/ACL/extension changes. Commit: `189364cc`. Tests NOT EXECUTED.
- **2026-12-16 dedicated verifier error boundary:** reserved SQLSTATE `PZ001`, added a repository sentinel with narrow mapping, generic HTTP 403 response and regression-test source for existing conflict/validation mappings and response secrecy. This does not activate verification; no verifier SQL or migration exists. Audit section 121. Commits: `feb58a07`, `92aba94a`, `4bed7700`, `a66cb233`, `2ded602e`, `c758204b`. Tests NOT EXECUTED; gofmt/compiler not run.
- **2026-12-16 verifier failure contract:** specified fail-closed SQLSTATE behavior, replay-constraint isolation from existing 23505 timetable-conflict mapping, dedicated Go/HTTP authorization-error mapping before activation, transaction rollback invariants, safe diagnostics and telemetry limits. Audit section 120; design only, no code/SQL/logging/migration changed. Commit: `6609db6203346dd7369e45746d3299a2dd115618`.
- **2026-12-16 transaction-local assertion transport:** specified fixed custom-GUC names, parameterized transaction-local `set_config(..., true)`, strict metadata/nonce/MAC parsing, exact reconstruction from actual V129 arguments, DB-side constant-time MAC requirement, safe failure behavior and SECURITY DEFINER boundaries. Audit section 119; proposal only, no GUC/verifier/SQL/migration/grant/secret changed. Commit: `91b22caa1ff06b0cbd1c8b8bd3dab7387d023063`.
- **2026-12-16 assertion key lifecycle:** documented immutable key IDs, staged/active/verify-only/revoked states, coordinated DB/API rotation order, rollback and emergency revocation, DB-time freshness checks, and deployment acceptance tests. Proposed 60s age / 5s skew / 10m overlap remain unapproved policy values. Audit section 118; design only, no secrets/SQL/roles/migrations changed. Commit: `8200a18d3e8f178556a4f4b6c9596e373f93cfb1`.
- **2026-12-16 replay-protection contract:** documented global nonce uniqueness across key rotation, MAC/argument/age verification before atomic consume, same-transaction rollback semantics, bounded retention and concurrency/ACL test cases. Audit section 117. Design only; no replay table/verifier/grant/migration created. Commit: `ca7e32c1919aa747abe726aceca3ebc99b02f6a6`.
- **2026-12-16 PostgreSQL DATE parity hardening:** Go canonicalization now rejects year-zero effective dates because PostgreSQL DATE has no year zero; a focused regression-test source was added. Audit section 116. Commits: `11ed06a8bd342d4cd9034a9a609053e9461980b3`, `97855fbb69a909202df3bee59d733e3ff66aafe9`. Tests NOT EXECUTED.
- **2026-12-16 assertion canonicalization regression:** added source-level coverage for delimiter/newline/non-ASCII reason preservation and distinct NULL/non-NULL predecessor payloads. This is not SQL parity evidence and does not wire the assertion into publication. Commit: `bb455adbc034b741b0f7aab4f8510ff40a99a11f`; audit section 115. Tests NOT EXECUTED.
- **2026-12-16 PostgreSQL verifier dependency review:** V129 currently validates the reason with `octet_length(convert_to(btrim(p_reason),'UTF8'))`, matching Go's 1–500 UTF-8-byte rule and ASCII-space trimming; the earlier character-count mismatch was corrected in the existing migration, not left outstanding. Go also rejects NUL, which PostgreSQL text cannot represent. The future independent DB HMAC verifier must preserve this exact byte-level contract. Repository migrations contain no evidence of pgcrypto/HMAC provisioning, so verifier implementation remains blocked on deployment proof of extension availability, install authority, trusted schema and ACL model. No extension/migration/DB object changed. Audit section 114. Tests NOT EXECUTED.
- **DONE / source coverage added:** publication impact preview authorization-before-version-lookup, malformed/nonpositive publication path IDs and missing authenticated middleware scope; detached-cover blocking for empty replacement drafts; same-scope competing draft publication successor race; and publication interleavings against leave approval and approved-leave cancellation, assignment revocation/end, and linked assignment-end replacement resolution in both lock-queue orders.
- **VALIDATION PASS (2026-12-18):** Backend CI run [50215211365](https://github.com/TheSumitNain/school-management-system/actions/runs/50215211365), on test commit `b17aaeb8d0d53772ce2def9c44e22e5965e5d1a8`, ran with `RUN_POSTGRES_INTEGRATION_TESTS=1` against disposable PostgreSQL 18 database `school_management_test`. Migration-owner/runtime and publisher privilege audits, full Go/PostgreSQL integration suite (including the publication assertion and schedule-writer concurrency coverage), and `go vet` all passed. This is CI fixture evidence only; it does not prove deployed `school_runtime` grants or production readiness.
- **PENDING:** deployment-owner confirmation of the supported PostgreSQL HMAC primitive (pgcrypto/OpenSSL), extension installation authority, trusted schema and ACL model; then independently implement/test PostgreSQL byte reconstruction, protected key storage, verifier and replay ledger before any grant/migration change. Keep publisher activation disabled unless explicitly provisioned. Remaining release acceptance: authenticated School Admin workflow and desktop/mobile Light/Dark visual acceptance in an approved school environment. Do not repeat CI for unchanged heads or use CI polling instead of code review.
- **OPEN / SECURITY DESIGN REVIEW:** V129 direct SQL-call provenance proposal is documented in audit section 111; its Go canonical payload contract is implemented as standalone primitives in section 113. DB-side reconstruction/verifier, protected key custody, replay semantics, grants and rotation remain unimplemented and require review before activation.
- **BLOCKED / NOT APPROVED:** production DB-role provisioning and deployment-equivalent restricted-runtime proof require deployment-owner provisioning evidence and review.
- No persistent `school_management` database, migration, role, grant, secret, deployment setting or operational timetable read path was changed in the current publication review. Integration tests are guarded to require `school_management_test`.
- **Next task:** obtain deployment-owner confirmation for the supported PostgreSQL HMAC primitive (pgcrypto/OpenSSL), extension install authority and trusted schema/ACL model. Until that prerequisite is evidenced, continue only with source-level review and Go-side contract hardening; do not add/activate a DB verifier migration or change V129 grants. Once approved, implement DB byte reconstruction + protected key/replay verifier, wire transaction-local signing, and validate the complete negative/replay/rollback matrix on disposable school_management_test. Keep publisher activation disabled unless explicitly provisioned; API startup may open the dedicated pool only when complete opt-in credentials/key configuration is present. Operational timetable reads remain on the existing runtime path until all release gates are accepted.



- 2026-12-16 follow-up: added a separate PostgreSQL barrier scenario for approved future leave cancellation racing publication. It now covers cancellation-first and publication-first queue order in separate tests, observing the designated first writer before starting its competitor. Both commit; the leave becomes cancelled, its attendance projections are removed, and the timetable candidate is published. Source commits `831fbbc9c0a0a23d244836b5d43af78529a862e4` and `138d9211f0e02341e7746006c7475460f03f3dd4`; **NOT EXECUTED**. Exact-head PostgreSQL integration and `go vet` remain pending.

---
- **2026-12-16 publisher credential boundary follow-up:** extended the environment-loading regression so a nonblank publisher password containing leading spaces and a trailing tab is preserved byte-for-byte through `config.Load` and remains valid under the explicit nonblank publisher policy. This confirms no secret normalization at the environment boundary; no production code change or DB connection. Audit section 150. Tests and go vet **NOT EXECUTED**.
- **2026-12-16 publisher boundary re-review:** rechecked the opt-in connector, explicit repository publisher dependency, live authorization, timezone/advisory-lock order, impact reload, V129 transaction scope, URL credential escaping and fail-closed/error-mapping tests. No additional source defect established; source inspection only, not runtime/restricted-role proof. Audit section 151. Tests and go vet **NOT EXECUTED**.

---

## 2026-12-14 — Exact current PR-head CI and release-gate reconciliation

- PR #8 / branch head: `914e175a4253679438dcad20afff7619480e6663` (base `work`), **OPEN + DRAFT**.
- Backend PR CI [49210581591](https://github.com/TheSumitNain/school-management-system/actions/runs/49210581591): **SUCCESS** on exact head `914e175a` — Go/PostgreSQL integration, disposable migration-owner/runtime-role separation, full migration chain, restricted-runtime privilege audit, protected-object ownership checks and `go vet` passed.
- Frontend PR CI [49210581646](https://github.com/TheSumitNain/school-management-system/actions/runs/49210581646): **SUCCESS** on exact head `914e175a` — TypeScript/Vite production build and Playwright shards 1/4, 2/4, 3/4 and 4/4 all passed.
- **DONE:** exact current PR-head automated frontend/backend CI and all four Playwright shards. Do not rerun unchanged passing workflows.
- **OPEN / PENDING:** authenticated School Admin live workflow acceptance and actual desktop/mobile Light/Dark visual acceptance. Perform only in an authenticated approved school environment and record observed evidence.
- **BLOCKED / NOT APPROVED:** production DB-role provisioning and deployment-equivalent restricted-runtime proof pending the deployment owner's actual provisioning artifact/procedure and explicit review. Disposable CI role checks are not production approval.
- **RUNNING:** no active workflow remains for the two runs above.
- PR #8 remains **OPEN + DRAFT**. Persistent `school_management`, local DB roles/migrations, production grants, secrets and settings remain untouched.

---

## 2026-12-14 — Exact latest PR-head CI and Staff Substitution release gates

- PR #8 / branch head: `9175e1e50eb2059d44e435b0cdd8a3f04c1fd3` (base `work`), **OPEN + DRAFT**.
- Frontend PR CI [49208886157](https://github.com/TheSumitNain/school-management-system/actions/runs/49208886157): **SUCCESS** on exact head `9175e1e5` — TypeScript/Vite production build and Playwright shards 1/4, 2/4, 3/4 and 4/4 all passed.
- Backend PR CI [49208886115](https://github.com/TheSumitNain/school-management-system/actions/runs/49208886115): **SUCCESS** on exact head `9175e1e5` — disposable migration-owner/runtime-role separation, full migration chain, restricted-runtime privilege audit, protected-object ownership checks, Go/PostgreSQL integration and `go vet` all passed.
- **DONE:** exact latest PR-head automated frontend/backend CI and all four Playwright shards. Do not rerun unchanged passing workflows.
- **OPEN / PENDING:** authenticated School Admin live workflow acceptance and actual desktop/mobile Light/Dark visual acceptance. Use the existing manual run sheet only in an authenticated approved school environment; record observed evidence, not assumptions.
- **BLOCKED / NOT APPROVED:** production DB-role provisioning and deployment-equivalent restricted-runtime proof pending the deployment owner's actual provisioning artifact/procedure and explicit review. Disposable CI roles are not production approval.
- **RUNNING:** no active workflow or implementation process remains for these two CI runs; both completed successfully.
- Persistent `school_management`, local DB roles/migrations, production grants, secrets and settings remain untouched.

### Manual acceptance run sheet — pending evidence, not yet performed

Use this checklist only in an authenticated, approved school test environment. Do not record PASS from CI fixtures or screenshots of a mocked session. Capture the application build/commit, environment, school timezone, actor/role, browser and viewport, theme, timestamp, outcome, and a redacted evidence reference for each run.

**School Admin workflow**
- [ ] Confirm an authorized School Admin can open Staff Substitution; confirm a role without `staff.substitutions.manage` cannot perform restricted actions.
- [ ] Create dated cover: choose affected lesson/date, verify eligible candidates and workload ordering, assign substitute, then confirm saved record and audit/history entry.
- [ ] Replace active cover: verify old cover remains active until confirmation succeeds; confirm old/new substitute and replacement reason are retained in history.
- [ ] Cancel an eligible today/future cover; verify completed/past cover cannot be cancelled and cancelled history remains visible.
- [ ] Record an uncovered lesson with mandatory reason; verify it appears as open history and resolves only after a successful cover assignment.
- [ ] Verify date/staff filters, pagination, page reset/recovery, and CSV export preserve the selected filters and do not download partial data on an export error.
- [ ] Verify conflict/validation recovery (leave, timetable slot, ineligible candidate, stale candidate) leaves no false success and allows a safe retry.
- [ ] Verify tenant isolation and teacher-facing visibility: a substitute sees only their own upcoming covers.

**Visual acceptance matrix**
- [ ] Desktop Light
- [ ] Desktop Dark
- [ ] Mobile Light
- [ ] Mobile Dark
- [ ] Assign substitute modal: viewport containment, vertical scroll ownership, visible actions, textarea/control surface parity, and no horizontal overflow.
- [ ] History/filter/export controls remain usable at phone and tablet widths, including landscape.

**Evidence disposition:** leave each item unchecked until observed in the live authenticated environment. Record defects with exact page, role, viewport/theme, reproduction steps and redacted screenshot/trace; do not infer production DB-role approval from this acceptance run.

---

## 2026-12-14 — Exact current PR-head CI verified (latest refresh)

- PR #8 / branch head at verification: `03f04c4a655ee553ba64f592f6edb8bb07ea2fac`. This checkpoint is documentation-only; it does not alter application, test, migration or CI inputs.
- Backend PR CI [49200863474](https://github.com/TheSumitNain/school-management-system/actions/runs/49200863474): **SUCCESS** on this exact head.
- Frontend PR CI [49200863475](https://github.com/TheSumitNain/school-management-system/actions/runs/49200863475): **SUCCESS** on this exact head, including the configured frontend build and browser test workflow.
- Exact current-head automated CI is **DONE**. Do not rerun unchanged passing workflows.
- **OPEN:** authenticated School Admin live workflow acceptance and actual desktop/mobile Light/Dark visual acceptance. Both require a real authenticated school environment and recorded evidence; automated CI is not a substitute.
- **BLOCKED / NOT APPROVED:** production DB-role provisioning and deployment-equivalent restricted-runtime proof pending the deployment owner's actual provisioning artifact/procedure and explicit review. Disposable CI roles do not approve production provisioning.
- PR #8 remains **OPEN + DRAFT**, base `work`; do not merge or mark ready. Persistent `school_management`, local DB roles/migrations, production grants, secrets and settings remain untouched.

---

## 2026-12-14 — Exact current PR-head CI verified

- PR #8 / branch head: `27a013e732e6255be9aee6872a5533eba34e8386`. This head contains documentation reconciliation only beyond the validated application/test tree.
- Backend PR CI [49200293874](https://github.com/TheSumitNain/school-management-system/actions/runs/49200293874): **SUCCESS** on this exact PR head — migration-owner/runtime-role separation, full migration chain, restricted-runtime privilege audit, protected-object ownership assertions, Go/PostgreSQL integration tests and `go vet`.
- Frontend PR CI [49200293854](https://github.com/TheSumitNain/school-management-system/actions/runs/49200293854): **SUCCESS** on this exact PR head — TypeScript/Vite production build and all four Playwright shards.
- This supersedes the earlier `00784a69...` exact-head evidence immediately below. Automated CI is **DONE**; do not rerun unchanged passing workflows.
- **OPEN:** authenticated School Admin live workflow acceptance and actual desktop/mobile Light/Dark visual acceptance. Both require an authenticated school environment and recorded evidence; CI is not a substitute.
- **BLOCKED / NOT APPROVED:** production DB-role provisioning and deployment-equivalent restricted-runtime proof pending the deployment owner's actual provisioning artifact/procedure and explicit review. Disposable CI roles do not approve production provisioning.
- PR #8 remains **OPEN + DRAFT**, base `work`; do not merge or mark ready. Persistent `school_management`, local DB roles/migrations, production grants, secrets and settings remain untouched.

---

## 2026-12-14 — Exact latest PR-head CI completed successfully

- Verified PR #8 head `00784a697dc8b72ca188d96fd7b2871e08851f64`.
- Backend PR CI [49199783970](https://github.com/TheSumitNain/school-management-system/actions/runs/49199783970): **SUCCESS**. Disposable migration-owner/runtime-role provisioning, role separation, complete migration chain, restricted-runtime privilege audit, protected-object ownership assertions, Go/PostgreSQL integration tests and `go vet` all completed successfully.
- Frontend PR CI [49199783955](https://github.com/TheSumitNain/school-management-system/actions/runs/49199783955): **SUCCESS**. TypeScript/Vite production build and Playwright shards 1/4, 2/4, 3/4 and 4/4 all completed successfully.
- This is the latest exact-head automated CI evidence and supersedes the prior `d403f41c...` head reference above. Do not rerun unchanged passing workflows.
- **DONE:** exact PR-head backend and frontend CI, including all four browser shards.
- **OPEN:** authenticated School Admin live acceptance and actual desktop/mobile Light/Dark visual acceptance. These require a real authenticated school environment and recorded results; CI does not substitute for them.
- **BLOCKED / NOT APPROVED:** production DB-role provisioning and deployment-equivalent restricted-runtime proof remain dependent on the deployment owner's actual provisioning artifact/procedure and approval. Disposable CI roles are not production approval.
- PR #8 remains **OPEN + DRAFT**, base `work`; do not merge or mark ready. No persistent `school_management` database, local DB roles/migrations, production grants, secrets or settings were changed.

---

## 2026-12-14 — Exact PR-head CI completed successfully

- Verified branch / PR #8 head `d403f41c970e5468fd0af9fb28a4729a874312d4`; this is documentation-only beyond the already validated application/test checkpoint.
- Backend PR CI [49197903945](https://github.com/TheSumitNain/school-management-system/actions/runs/49197903945): **SUCCESS**. Disposable migration-owner/runtime-role provisioning, role separation, complete migration chain, restricted-runtime privilege audit, protected-object ownership assertions, full Go/PostgreSQL integration tests and `go vet` all completed successfully.
- Frontend PR CI [49197903948](https://github.com/TheSumitNain/school-management-system/actions/runs/49197903948): **SUCCESS**. TypeScript/Vite production build and Playwright shards 1/4, 2/4, 3/4 and 4/4 all completed successfully.
- This closes the exact current PR-head automated CI gate. Do not rerun unchanged passing workflows.
- **DONE:** corrected application/test checkpoint CI and exact current PR-head backend/frontend CI.
- **OPEN:** authenticated School Admin live acceptance and actual desktop/mobile Light/Dark visual acceptance. These require a real authenticated school environment and recorded results; CI does not substitute for them.
- **BLOCKED / NOT APPROVED:** production DB-role provisioning and deployment-equivalent restricted-runtime proof remain dependent on the deployment owner's actual provisioning artifact/procedure and approval. Disposable CI roles are not production approval.
- PR #8 remains **OPEN + DRAFT**, base `work`; do not merge or mark ready. No persistent `school_management` database, local DB roles/migrations, production grants, secrets or settings were changed.

---

## 2026-12-14 — Corrected modal regression CI verified

- Verified the existing exact correction runs (no rerun): frontend [49196617741](https://github.com/TheSumitNain/school-management-system/actions/runs/49196617741) completed **SUCCESS**. TypeScript/Vite production build and Playwright shards 1/4, 2/4, 3/4 and 4/4 all completed successfully.
- Backend PR [49196617724](https://github.com/TheSumitNain/school-management-system/actions/runs/49196617724) and backend push [49196582037](https://github.com/TheSumitNain/school-management-system/actions/runs/49196582037) both completed **SUCCESS**; Go/PostgreSQL integration and `go vet` passed.
- This closes the automated CI gate for corrected application/test checkpoint `e57c82d61fc4c6915f87147699f29fd17145fdec`. The scroll-owner correction is test-only; `.app-modal-content` correctly owns vertical scrolling while `.app-modal` keeps its chrome stationary.
- **DONE:** current corrected frontend build + all four browser shards, and backend PR/push CI. Do not repeat these unchanged passing workflows.
- **OPEN:** authenticated School Admin live acceptance and actual desktop/mobile Light/Dark visual acceptance. These are manual environment-dependent gates; no evidence has been supplied that they were performed.
- **BLOCKED / NOT APPROVED:** production DB-role provisioning and deployment-equivalent restricted-runtime proof pending the deployment owner's actual provisioning artifact/procedure. Disposable CI role evidence is not production approval.
- PR #8 remains **OPEN + DRAFT**. Persistent `school_management`, local DB roles/migrations, production grants, secrets and settings remain untouched. The project-level status ledger records the same gate state.

---
## 2026-12-14 — Modal scroll-owner assertion correction

- Corrected the new modal viewport E2E to assert vertical scrolling on `.app-modal-content`, not the outer `.app-modal`. The shared modal stylesheet intentionally sets the outer dialog to `overflow: hidden` so its chrome stays stationary; the content region owns `overflow-y: auto`. This was a test expectation mismatch, not a runtime layout defect.
- Previous exact-head frontend run [49196033435](https://github.com/TheSumitNain/school-management-system/actions/runs/49196033435): build **PASS**; Playwright shards 1/4, 2/4 and 3/4 **PASS**; shard 4 **61 passed / 1 failed** solely at the incorrect scroll-owner assertion in `staff-substitution-responsive.spec.ts:308` (retry reproduced it). Backend runs [49196033817](https://github.com/TheSumitNain/school-management-system/actions/runs/49196033817) and [49196027719](https://github.com/TheSumitNain/school-management-system/actions/runs/49196027719): **PASS**.
- Test-only correction commit: `b3bda7d18903eed2d40d4f7839ee5c9d5738ce6c`. No application runtime, API, backend, migration or database change. Fresh CI is required for this changed assertion; do not treat the prior shard-4 failure as a product defect or repeat the already-passing backend validation.
- Authenticated School Admin live acceptance and manual desktop/mobile Light/Dark visual acceptance remain **OPEN**. Production DB-role provisioning remains **BLOCKED / NOT APPROVED** pending deployment-owner evidence and deployment-equivalent restricted-runtime proof. PR #8 remains **OPEN + DRAFT**; persistent `school_management` and production roles/settings remain untouched.

---

## 2026-12-14 — Modal theme and viewport acceptance added

- Added the missing automated modal-specific visual/layout matrix to the existing dedicated responsive E2E: Light and Dark root theme tokens × 320/390/768/1024/1440px.
- For each combination, the test opens and closes the actual Assign substitute modal and checks viewport containment, modal/content horizontal fit, modal vertical-scroll ownership, reason textarea surface parity, visible actions and document horizontal overflow. Existing populated history checks across standard widths and phone/tablet landscape remain intact.
- Code/test commit: `c2e0d2ace1875abb86ca0ec22d39ba5b91298467`. This is E2E-only; no app runtime, API, DB or migration change. No local/persistent database was accessed.
- Exact-head CI has started: backend runs [49195511504](https://github.com/TheSumitNain/school-management-system/actions/runs/49195511504) and [49195517139](https://github.com/TheSumitNain/school-management-system/actions/runs/49195517139) are currently in disposable PostgreSQL setup. Frontend Playwright result is not yet available for this commit.
- **Current gate:** new modal theme/viewport regression is IMPLEMENTED / CI PENDING; do not mark visual acceptance complete until the exact-head Playwright result is green and authenticated desktop/mobile visual acceptance is recorded. Authenticated School Admin live acceptance remains OPEN. Production DB-role provisioning remains BLOCKED / NOT APPROVED pending deployment-owner procedure/evidence and deployment-equivalent restricted-runtime proof. PR #8 remains OPEN + DRAFT.


## 2026-12-14 — Full current-branch CI confirmation

- CI-tested application/test tree: `b59cafed0503dffa02b350fb5b412f6614c70063`; this status-ledger commit changes documentation only.
- Frontend CI [49133959597](https://github.com/TheSumitNain/school-management-system/actions/runs/49133959597): **PASS** on that exact application/test tree — TypeScript/Vite production build and all four Playwright shards (1/4 through 4/4) passed.
- Backend CI [49133959626](https://github.com/TheSumitNain/school-management-system/actions/runs/49133959626): **PASS** on that exact application/test tree — Go tests, PostgreSQL integration and `go vet`.
- PR #8 remains **OPEN + DRAFT**, base `work`; do not merge or mark ready.
- This closes the full repository automated browser/build gate for the current branch head, in addition to the Staff Substitution focused functional and responsive evidence below. The older targeted-validation-needed note in the 13 Dec filter-polish checkpoint is superseded by this current-head result.
- Remaining release gates are external/manual: authenticated School Admin live acceptance; desktop/mobile Light/Dark visual acceptance; and deployment-owner production DB-role provisioning evidence plus deployment-equivalent restricted-runtime proof (**BLOCKED**). Do not infer these from CI.
- No persistent DB, local DB roles, migrations, production grants, secrets or settings were changed. Do not repeat passing CI without relevant source/test changes. PR #8 remains Draft; do not merge or mark ready.

---

## 2026-12-13 — Staff filter autocomplete and date-range polish

- Replaced the browser-native datalist popup with an in-page, theme-token autocomplete listbox. Suggestions display staff name and employee code/username, support pointer selection plus Arrow Up/Down, Enter and Escape, and apply the exact selected principal ID (including when names are duplicated).
- Kept the history toolbar sequence as full-width staff search first, then Start date and End date. Start date is now capped by the selected End date and End date remains bounded by Start date, preventing invalid ranges at selection time.
- Retained the right-aligned Add substitution page action, shared DatePicker controls, debounced server-side staff lookup, date filters, paging and CSV propagation. Updated the existing debounced staff lookup E2E assertion to target the visible listbox suggestion.
- No API, backend, migration, business-rule or persistent DB changes. Targeted frontend validation is required for the changed autocomplete interaction.

## 2026-12-13 — Dated coverage staff filter simplification

- Removed the redundant second staff dropdown (including its “All staff” option) from Dated coverage records. The single staff search field now provides name/username/employee-code suggestions through an autocomplete list; an exact selected suggestion applies the existing `staff_principal_id` backend filter. Leaving the field empty shows all staff.
- Clear filters now also clears the staff search text and resets the staff filter. Existing date filtering, server-side pagination, export filter propagation, and school-scoped access remain unchanged.
- Updated Staff Management Playwright coverage to use the single search field and verify suggestions rather than interacting with a separate dropdown.
- No API, backend, migration, business-rule, or persistent DB changes.

## 2026-12-13 — Assign substitute modal + global UI adoption

- User clarified the requested UI work is on the **Staff Substitution** page: move the Assign substitute workflow out of the always-visible page panel and into a modal.
- Replaced the inline create form with a **New substitution** launcher and the shared `Modal` component. The replacement-cover flow opens the same modal automatically; its existing confirmation remains a separate confirmation dialog. Closing/cancelling the editor clears only the unsaved form state; successful create closes the modal, and failed validation/server responses remain visible inside it.
- Applied the existing global UI contract from `docs/design/UI-DESIGN-SYSTEM.md`: shared modal shell/header/content scrolling, shared form typography and spacing tokens, `FieldLabel`, shared `Select`/`DatePicker`, neutral `--color-surface` controls, shared `.app-modal-actions`, responsive wrapping, and no nested form scroll container. The form remains content-sized and the modal body owns overflow.
- Updated the six relevant Staff Substitution Playwright flows to open the modal through the launcher. The primary assignment flow now asserts modal visibility, shared form rendering, textarea surface parity with the modal, and no horizontal overflow.
- The modal change is now validated on the corrected current head `b412236f8b3381f61b5befa5c3ebbbedb9d94419`. Frontend CI [49133399825](https://github.com/TheSumitNain/school-management-system/actions/runs/49133399825) **PASS**: production build plus all four Playwright shards. Backend CI [49133399835](https://github.com/TheSumitNain/school-management-system/actions/runs/49133399835) **PASS**: Go tests, PostgreSQL integration and vet. See the 13 Dec corrected-head validation entry below.
- The older 40f6e2df and 1ecc20fb running/cancelled workflow notes are historical checkpoints only and are superseded by the successful current-head run.
- Remaining independent acceptance: desktop/mobile Light/Dark visual acceptance and authenticated School Admin live acceptance. Production DB-role provisioning remains BLOCKED pending deployment-owner evidence. No persistent DB was changed. PR #8 remains OPEN + DRAFT.

## 2026-12-13 — Frontend E2E pending-badge token correction / CI checkpoint

- On code head `58d4ad194a2804c7d716f435ed6157a0baec6442`, backend CI [49121736881](https://github.com/TheSumitNain/school-management-system/actions/runs/49121736881) passed; frontend CI [49121736946](https://github.com/TheSumitNain/school-management-system/actions/runs/49121736946) completed with **248 passed / 1 failed**. Design-token check and TypeScript/Vite production build passed.
- The sole failure was `staff profile creates education, certification and experience records` at `expectTokenTextColor` (test line 2857), on both initial attempt and retry. The pending badge is explicitly styled with `color: var(--color-warning)` in `StaffWorkspace.profile-shared.css` (rule `.staff-record-status.is-pending`); the E2E incorrectly expected `--color-text-muted`. This was a test expectation mismatch, not a runtime defect.
- Corrected the helper's allowed token and the pending badge assertion to use `--color-warning`. Code commit: `82ceacbb4bd1b33d13b0ce5b8f9b537807b37eec` (`test: assert pending record badge warning token`).
- Fresh CI for the corrected code head is running: Frontend [49122792478](https://github.com/TheSumitNain/school-management-system/actions/runs/49122792478); Backend runs [49122792508](https://github.com/TheSumitNain/school-management-system/actions/runs/49122792508) and [49122789336](https://github.com/TheSumitNain/school-management-system/actions/runs/49122789336). Do not claim the corrected E2E passes until the frontend run completes.
- Staff Substitution has no failure in the completed Playwright run; its visible scenarios (including uncovered-history filters, directory search, pagination recovery, date-range filtering, CSV cancellation and export locking) passed. No substitution runtime/test source changed in this batch.
- PR #8 remains OPEN + DRAFT. Persistent `school_management` and local DB roles/migrations remain untouched. Production role provisioning remains BLOCKED pending deployment-owner evidence; authenticated School Admin live acceptance remains OPEN.

---

## Latest local test-database preflight + active CI checkpoint — 13 Dec 2026, `77744f97`

- Exact feature branch head: `77744f974d664c6f339c010fb9e706bcef8b7861` (latest commit: `test(e2e): await selected attendance status before color checks`). PR #8 remains OPEN + DRAFT.
- Backend PR CI [49115799252](https://github.com/TheSumitNain/school-management-system/actions/runs/49115799252): **PASS**. Frontend PR CI [49115799265](https://github.com/TheSumitNain/school-management-system/actions/runs/49115799265): TypeScript/Vite build and Chromium setup passed; existing Playwright job `151085733416` was **CANCELLED** before producing a test summary. The same cancelled job was retried once with GitHub's job re-run action (not a new workflow); retry job `151088423117` was also **CANCELLED during `actions/checkout`** before Node setup, build or Playwright ran. Its log ends with `The operation was canceled`; no Playwright result exists for this code checkpoint. Do not loop retries without a fresh CI trigger.
- User supplied the read-only local preflight output for `school_management_test`: connected database/user `school_management_test / postgres`; `schema_migrations` is version **103**, `dirty=false`; roles `school_owner`, `school_migrator`, `school_runtime` are all **absent**; no memberships for runtime/migrator; all nine returned protected tables (`audit_events`, `auth_principals`, `schools`, `staff_leave_requests`, `staff_profiles`, `staff_substitutions`, `teacher_subject_assignments`, `timetable_entries`, `users`) are owned by **postgres**; `staff_substitution_uncovered_periods` was not returned by the catalog query. This is a legacy superuser-owned v103 test database, not a provisioned restricted-role database.
- **Local DB gate:** migration is clean but the expected owner/migrator/runtime roles and ownership model are absent. Keep local V104–V112 application and runtime-role assertions **BLOCKED** until the disposable/test DB provisioning path is identified and reviewed. Do not create roles, transfer ownership, grant privileges or run migrations against this database in this batch. The persistent `school_management` database remains untouched.
- The earlier local preflight gate is now **evidence received / reviewed**; it is not a greenlight to mutate the DB. Production role provisioning remains **BLOCKED / NOT APPROVED** pending deployment-owner procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains **OPEN**.
- No Staff Substitution code or tests changed; no substitution-specific failure has been evidenced. Do not rerun its passing scenarios.
- The backend CI provisioning path is now traced in `.github/workflows/backend-ci.yml`: it starts a fresh disposable PostgreSQL 18 service, creates `school_owner` as NOLOGIN, creates a NOINHERIT non-superuser `school_migrator` and grants it `school_owner`, creates a restricted `school_runtime`, applies migrations as the migrator with `DB_MIGRATION_ROLE=school_owner`, audits runtime privileges and asserts protected-object ownership. This is **not** a recipe to retrofit the existing local v103 database: CI begins empty, whereas the supplied local database already has nine protected relations owned by postgres. Do not create roles in or migrate that existing database as a shortcut.
- **Next:** recover a clean frontend CI execution for the changed E2E code after the cancelled checkout attempt; classify the previous unrelated failures only when a complete run produces evidence. For local restricted-role verification, use a separately named, disposable, initially empty database and reproduce the checked-in CI provisioning order there; first confirm the proposed database name does not already exist. Keep PR #8 Draft; no overall percentage.

**Live checkpoint:** 13 Dec 2026 · branch head `77744f974d664c6f339c010fb9e706bcef8b7861` · backend PASS `49115799252` · frontend run `49115799265` CANCELLED before Playwright; targeted retry `151088423117` CANCELLED at checkout · local test DB v103 clean but unprovisioned/superuser-owned · no persistent DB touched.
---

## Latest exact PR-head CI reconciliation — 13 Dec 2026, `ceaf6900`

- PR #8 / `feature/academic-assignment-lifecycle` remains **OPEN + DRAFT** at head `ceaf690027757a9aa6bc7864a2a21253a9b97f8a`; frontend workflow checked out merge commit `9ce5c9a932cb7e1f494b24bace9ce4f9742db280`.
- Backend PR CI [49113149438](https://github.com/TheSumitNain/school-management-system/actions/runs/49113149438): **PASS**.
- Frontend PR CI [49113149433](https://github.com/TheSumitNain/school-management-system/actions/runs/49113149433): design-token check, TypeScript/Vite production build and Chromium setup **PASS**; Playwright **FAIL — 244 passed / 4 failed / 1 flaky**. Completed Playwright job `151077323316`; diagnostics artifact [16675713297](https://github.com/TheSumitNain/school-management-system/actions/runs/49113149433/artifacts/16675713297).
- Four failures are outside Staff Substitution: Platform Admin onboarding (non-exact `School` combobox resolves to both filter and required school fields); Staff Management attendance date-scope scenario (semantic status-color hue assertion receives a 150.6° difference against an 18° threshold); shared Staff Management responsive scenario (non-exact `Holiday calendar` heading also matches `School holiday calendar`); Student Management (circular medical-history fixture at `route.fulfill`, followed by missing previous-history summary). Teacher Assignments class-in-charge scenario is **flaky**: `teacher.two` option was not found on the initial attempt but passed on retry.
- Staff Substitution remains absent from the failure/flaky list. No substitution-specific regression is evidenced; do not change or rerun already-passing substitution source/tests for unrelated failures.
- **Gate status:** backend CI PASS; full repository browser acceptance FAIL; local `school_management_test` read-only ownership preflight output still awaited; local V104–V112/role checks remain blocked pending review; production DB-role provisioning **BLOCKED / NOT APPROVED** pending deployment-owner provisioning artifact/procedure and deployment-equivalent restricted-runtime proof; authenticated School Admin live acceptance **OPEN**. Persistent `school_management` remains untouched.
- No application/runtime or E2E source changed in this reconciliation. Keep PR #8 Draft; no overall percentage.

**Live checkpoint:** 13 Dec 2026 · PR head `ceaf690027757a9aa6bc7864a2a21253a9b97f8a` · backend PASS `49113149438` · frontend Playwright 244 passed / 4 failed / 1 flaky `49113149433` · artifact `16675713297` · PR #8 Draft.
---

## Latest docs-head CI reconciliation — 13 Dec 2026, `47e2f977`

- PR #8 / `feature/academic-assignment-lifecycle` is **OPEN + DRAFT**. This CI run was triggered by docs head `47e2f977d30f495a4ca570a95da4b7e00902293c`; branch head was confirmed at that commit before this reconciliation.
- Backend PR CI [49111812599](https://github.com/TheSumitNain/school-management-system/actions/runs/49111812599): **PASS**. Disposable migration-owner/runtime-role provisioning, migration chain, restricted-runtime privilege audit, protected-object ownership assertions, PostgreSQL integration tests and `go vet` passed.
- Frontend PR CI [49111812440](https://github.com/TheSumitNain/school-management-system/actions/runs/49111812440): design-token check, TypeScript/Vite production build and Chromium setup **PASS**; Playwright **FAIL — 244 passed / 5 failed**. Diagnostics job `151073086373`; fetchable job log reviewed.
- Five failed tests are outside Staff Substitution: Platform Admin onboarding (ambiguous School combobox), Staff Management employee profile (numeric precision assertions), Staff Management attendance date scoping, shared Staff Management responsive (duplicate Holiday calendar headings), and Student Management (circular medical-history fixture serialization followed by missing history summary). No flaky count was reported in the final summary.
- Staff Substitution export scenario appears as PASS in the same log; no substitution-specific failure appears in the five-test failure list. No Staff Substitution source change or repeat test is justified.
- **Gate status:** backend CI PASS; full repository browser acceptance FAIL; local `school_management_test` ownership preflight output still awaited; local V104–V112/role checks blocked pending preflight review; production DB-role provisioning **BLOCKED / NOT APPROVED** pending deployment-owner provisioning artifact/procedure and deployment-equivalent restricted-runtime proof; authenticated School Admin live acceptance **OPEN**. Persistent `school_management` remains untouched.
- No application/runtime or E2E source was changed in this batch. Keep PR #8 Draft; no overall percentage.

**Live checkpoint:** 13 Dec 2026 · CI trigger head `47e2f977d30f495a4ca570a95da4b7e00902293c` · backend PASS `49111812599` · frontend Playwright 244 passed / 5 failed `49111812440` · PR #8 Draft.
---

## Latest docs-head CI reconciliation — 13 Dec 2026, `7942864d`

- PR #8 / `feature/academic-assignment-lifecycle` remains **OPEN + DRAFT**. Exact current PR head: `7942864d004ef50d94810110112f4a6fd9f621e6`; base: `d439bae9dea5cd50fc5837dfc12ad7239335b4f0`. This checkpoint records CI triggered by the prior documentation-only head `7942864d004ef50d94810110112f4a6fd9f621e6`.
- Backend PR CI [49110615051](https://github.com/TheSumitNain/school-management-system/actions/runs/49110615051): **PASS**. Disposable migration-owner/runtime-role provisioning, migrations, restricted-runtime privilege audit, protected-object ownership assertions, PostgreSQL integration tests and `go vet` passed.
- Frontend PR CI [49110615023](https://github.com/TheSumitNain/school-management-system/actions/runs/49110615023): design-token check, TypeScript/Vite production build and Chromium setup **PASS**; Playwright **FAIL — 241 passed / 4 failed / 4 flaky**. Diagnostics artifact [16674828769](https://github.com/TheSumitNain/school-management-system/actions/runs/49110615023/artifacts/16674828769); completed job `151069273326`.
- Four failed tests are outside Staff Substitution: Platform Admin onboarding, Staff Management attendance draft, shared Staff Management responsive, and Student Management admission/profile. Four flaky tests are in Teacher Assignments (3) and Timetable read-only permission (1); the log shows strict-locator ambiguity around the Academics navigation and multiple `role=status` elements. Do not expand this Staff Substitution batch into unrelated pages.
- Staff Substitution scenarios remain absent from the failure/flaky list; no substitution-specific regression is evidenced. Do not change or rerun its already-passing runtime/E2E work based on these unrelated failures.
- **Gate status:** backend CI PASS; full repository browser acceptance FAIL; local `school_management_test` read-only ownership preflight output still awaited; local V104–V112/role checks remain blocked pending review; production DB-role provisioning remains **BLOCKED / NOT APPROVED** pending deployment-owner provisioning artifact/procedure and deployment-equivalent restricted-runtime proof; authenticated School Admin live acceptance remains **OPEN**. Persistent `school_management` remains untouched.
- No application/runtime or E2E source was changed by this batch. PR #8 remains Draft. Do not publish an overall percentage.

**Live checkpoint:** 13 Dec 2026 · docs CI head `7942864d004ef50d94810110112f4a6fd9f621e6` · current PR head `7942864d004ef50d94810110112f4a6fd9f621e6` · backend PASS `49110615051` · frontend Playwright 241 passed / 4 failed / 4 flaky `49110615023` · artifact `16674828769` · PR #8 Draft.
---

## Latest exact PR-head CI reconciliation — 13 Dec 2026, `7247b114`

- PR #8 / `feature/academic-assignment-lifecycle` is open and Draft at exact application/test head `7247b1143cf97371a6d5caaeed704a4db4c936e7`. Frontend CI checked out merge commit `63e4ed13164085746e232bf98e19170e6ff77f2a` (PR head merged with base `d439bae9dea5cd50fc5837dfc12ad7239335b4f0`); no later source change is included in this result.
- Backend PR CI [49109593629](https://github.com/TheSumitNain/school-management-system/actions/runs/49109593629): **PASS**. Disposable migration-owner/runtime-role provisioning, migrations, restricted-runtime privilege audit, protected-object ownership assertions, PostgreSQL integration tests and `go vet` passed.
- Frontend PR CI [49109593596](https://github.com/TheSumitNain/school-management-system/actions/runs/49109593596): design-token check, TypeScript/Vite production build and Chromium setup **PASS**; full Playwright **FAIL — 245 passed / 4 failed / 0 flaky**. Diagnostics artifact [16674408935](https://github.com/TheSumitNain/school-management-system/actions/runs/49109593596/artifacts/16674408935); completed job `151066144333`.
- Exact failure review: Platform Admin onboarding (1; ambiguous non-exact `School` combobox locator), Staff Management attendance draft (1; semantic status-color hue assertion mismatch), shared Staff Management responsive (1; non-exact `Holiday calendar` heading locator matches two headings), and Student Management (1; circular medical-history fixture serialization, followed by missing history summary). These are outside Staff Substitution and are not permission to modify unrelated pages in this work batch.
- The five previously failing Teacher Assignments lifecycle tests now **PASS** on this head; the two revoke-history/date display assertions and three timezone fixture gaps are validated. This closes that specific test-fix loop; do not repeat it.
- The same run includes passing Staff Substitution responsive phone/tablet-landscape coverage and all logged substitution scenarios; **no Staff Substitution-specific test appears in the four-failure list**. Runtime source remains `d300f56f01bb70e610920eaadab656b81d071c8c`; dedicated responsive E2E source remains `76b02aad9ae068269eaabf5e53cb82eb2fe834a0`. No substitution source change is justified.
- Full repository browser acceptance remains **FAIL**; build success is not a full browser-suite pass. Backend CI is green.
- Independent release gates remain: local `school_management_test` read-only ownership preflight output awaited; local V104–V112 application/role checks remain blocked until that output is reviewed; production DB-role provisioning remains **BLOCKED / NOT APPROVED** pending deployment-owner provisioning artifact/procedure and deployment-equivalent restricted-runtime proof; authenticated School Admin live acceptance remains **OPEN**. Persistent `school_management` remains untouched.
- PR #8 remains Draft. Do not publish a precise overall completion percentage; no agreed weighted checklist exists.

**Live checkpoint:** 13 Dec 2026 · exact tested application/test head `7247b1143cf97371a6d5caaeed704a4db4c936e7` · backend PASS `49109593629` · frontend build/Chromium PASS, Playwright 245 passed / 4 failed / 0 flaky `49109593596` · artifact `16674408935` · PR #8 Draft.
---


## Latest CI-tested application-head reconciliation — 13 Dec 2026, `57d19870`

- Exact PR head tested by the latest workflows: `57d198700dd99167533b36fba5ce759e3524a954`. The subsequent commits in this documentation batch update evidence pointers only; no application/runtime or E2E source changed. PR #8 remains open and Draft.
- Backend PR CI [49106620607](https://github.com/TheSumitNain/school-management-system/actions/runs/49106620607): **PASS on exact docs head `15952c7fc192ffe127f57f493f939b65deb5434a`**. Disposable migration-owner/runtime-role provisioning, migrations through V112, restricted-runtime privilege audit, protected-object ownership assertions, PostgreSQL integration tests and `go vet` all passed. Earlier source-head backend run [49103543164](https://github.com/TheSumitNain/school-management-system/actions/runs/49103543164) also passed.
- Frontend PR CI [49106620581](https://github.com/TheSumitNain/school-management-system/actions/runs/49106620581): TypeScript/Vite production build, design-token check and Chromium installation **PASS**; full Playwright browser acceptance **FAIL — 239 passed / 9 failed / 1 flaky**. Diagnostics artifact [16673461285](https://github.com/TheSumitNain/school-management-system/actions/runs/49106620581/artifacts/16673461285).
- Reviewed completed Playwright job log (job `151056620980`) on exact PR head `15952c7fc192ffe127f57f493f939b65deb5434a`. All nine failures remain outside Staff Substitution: Platform Admin onboarding (1), Staff Management attendance (1), Staff Management responsive (1), Student Management (1), and Teacher Assignments lifecycle (5). One flaky test is in Teacher Assignments lifecycle. No Staff Substitution-specific test appears in the failure list; substitution scenarios passed. Do not patch Staff Substitution for these unrelated failures.
- This run does **not** justify changing Staff Substitution runtime or its dedicated E2E source. Do not rerun the passing backend suite or repeat Staff Substitution tests unless relevant source/intent changes.
- Repository deployment-artifact review remains unchanged: no deployment-owner provisioning artifact/procedure is present in the repository. Supplement 98 remains the deployment-role review record; disposable-CI provisioning is not production approval.
- Local DB gate remains pending: the previously requested read-only ownership preflight for `school_management_test` has not yet been supplied. Do not create/alter roles, transfer ownership, or apply V104–V112 locally until that exact output is reviewed. `school_management` remains out of scope and untouched (known V97 dirty state).
- **Release remains NOT COMPLETE.** Production DB-role provisioning remains **BLOCKED / NOT APPROVED** pending the deployment owner's actual provisioning artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains **OPEN**. PR #8 remains Draft.
- Do not publish a precise overall completion percentage; no agreed weighted checklist exists. Report progress by the gate matrix.

**Live checkpoint:** 13 Dec 2026 · current docs/PR head at this reconciliation `15952c7fc192ffe127f57f493f939b65deb5434a` (subsequent status-only commit recorded below) · application runtime source `d300f56f01bb70e610920eaadab656b81d071c8c` · dedicated responsive E2E source `76b02aad9ae068269eaabf5e53cb82eb2fe834a0` · backend docs-head CI PASS `49106620607` · frontend docs-head CI: build/Chromium PASS, Playwright 239 passed / 9 failed / 1 flaky `49106620581` · PR #8 remains open and Draft.

## Latest exact PR-head reconciliation — 13 Dec 2026, `76dbf461`

- Backend PR CI [49070646779](https://github.com/TheSumitNain/school-management-system/actions/runs/49070646779): **PASS** on exact PR head `76dbf4619ff7c737f124705f0cf5ddd4bcf4b87e`. Disposable migration-owner/runtime-role provisioning, migrations, restricted-runtime privilege audit, protected-object ownership assertions, PostgreSQL integration tests and `go vet` passed.
- Frontend PR CI [49070646775](https://github.com/TheSumitNain/school-management-system/actions/runs/49070646775): TypeScript/Vite production build and Chromium installation **PASS**; full Playwright completed **240 passed / 9 failed** in 7.3 minutes. Diagnostics artifact [16658516457](https://github.com/TheSumitNain/school-management-system/actions/runs/49070646775/artifacts/16658516457).
- Reviewed the completed Playwright job log. The nine failures are outside Staff Substitution: Platform Admin onboarding (1), Staff Management attendance (1), Staff Management responsive (1), Student Management (1), and Teacher Assignments lifecycle (5). No Staff Substitution-specific test appears in the failure list.
- **25 passing test names containing “substitution”** were identified in the full log. Coverage includes phone/tablet-landscape responsive, teacher timetable visibility, dated cover creation/cancellation, leave eligibility, obsolete candidate-request cancellation, stale-candidate race recovery, history pagination/filters, CSV safeguards, export cancellation/locking and no-eligible-substitute handling. No substitution-specific failure is recorded.
- Staff Substitution runtime source remains `d300f56f01bb70e610920eaadab656b81d071c8c`; dedicated Staff Substitution responsive E2E source remains `76b02aad9ae068269eaabf5e53cb82eb2fe834a0`. No Staff Substitution runtime change is justified by this run.
- **Release remains NOT COMPLETE.** Production DB-role provisioning remains **BLOCKED / NOT APPROVED** pending the deployment owner's actual provisioning artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains **OPEN**. PR #8 remains Draft. No production grants, secrets, persistent DB settings or production migrations were changed.
- Do not publish a precise overall completion percentage; no agreed weighted checklist exists. Report progress by the gate matrix.

**Live checkpoint:** 13 Dec 2026 · latest fully tested PR head `76dbf4619ff7c737f124705f0cf5ddd4bcf4b87e` · Staff Substitution runtime source checkpoint `d300f56f01bb70e610920eaadab656b81d071c8c` · dedicated Staff Substitution E2E source checkpoint `76b02aad9ae068269eaabf5e53cb82eb2fe834a0` · PR #8 remains open and Draft.


## Latest exact PR-head reconciliation — 13 Dec 2026, `651ec5e6`

- This validation run was triggered on exact PR head `651ec5e61ca04db57ba21e8554d3bb237ea5c08f`. The subsequent commits `c76f5c47`, `3596c2c0`, `62b5ae68`, `a37aede9` and `895e1401` are documentation-only evidence reconciliations; PR #8 remains open and Draft.
- Backend CI [49068499583](https://github.com/TheSumitNain/school-management-system/actions/runs/49068499583): **PASS** on exact PR head. Disposable migration-owner/runtime-role provisioning, migrations through V112, restricted-runtime privilege audit, protected-object ownership assertions, PostgreSQL integration tests and `go vet` passed.
- Frontend CI [49068499555](https://github.com/TheSumitNain/school-management-system/actions/runs/49068499555): TypeScript/Vite production build and Chromium installation **PASS**; full Playwright **240 passed / 9 failed**. Diagnostics artifact [16657093535](https://github.com/TheSumitNain/school-management-system/actions/runs/49068499555/artifacts/16657093535).
- Reviewed the completed Playwright job log and uploaded failure artifact. All nine failures are outside Staff Substitution: Platform Admin onboarding (1), Staff Management attendance (1), shared Staff Management responsive (1), Student Management (1), and Teacher Assignments lifecycle (5). **No Staff Substitution-specific test appears in the failure list.** No flaky tests were reported in this run. Do not patch Staff Substitution for these unrelated failures.
- Compared with the dedicated source checkpoints, Staff Substitution runtime source remains `d300f56f01bb70e610920eaadab656b81d071c8c` and dedicated E2E source remains `76b02aad9ae068269eaabf5e53cb82eb2fe834a0`; this docs-only head does not change either.
- **Release remains NOT COMPLETE.** Production DB-role provisioning remains **BLOCKED / NOT APPROVED** pending the deployment owner's actual provisioning artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains **OPEN**. PR #8 remains Draft. No production grants, secrets, persistent DB settings or production migrations were changed.
- Do not publish a precise overall completion percentage; no agreed weighted checklist exists. Report progress by the gate matrix.

## Historical exact PR-head reconciliation — 13 Dec 2026, `837e218f`

- Verified PR #8 and branch `feature/academic-assignment-lifecycle` are aligned at exact head `837e218fd8b72a1e694cab4d3aa6bcb4f9419a68`; PR remains open and Draft.
- Backend CI [49067628960](https://github.com/TheSumitNain/school-management-system/actions/runs/49067628960): **PASS**. Disposable migration-owner/runtime-role provisioning, migrations through V112, restricted-runtime privilege audit, protected-object ownership assertions, PostgreSQL integration and `go vet` passed.
- Frontend CI [49067628967](https://github.com/TheSumitNain/school-management-system/actions/runs/49067628967): TypeScript/Vite production build and Chromium installation **PASS**; Playwright **237 passed / 10 failed / 2 flaky** in 8.7 minutes. Diagnostics artifact [16656474308](https://github.com/TheSumitNain/school-management-system/actions/runs/49067628967/artifacts/16656474308).
- Exact Playwright log review: every Staff Substitution-specific scenario passed, including dedicated phone/tablet-landscape responsive, teacher-owned dated cover visibility, cover create/cancel and retained history, leave eligibility, obsolete candidate request cancellation, stale-candidate recovery, no-eligible-substitute explanation, history pagination/filtering and CSV export safeguards. No Staff Substitution-specific test appears in the failure or flaky lists.
- The 10 failed tests are in Platform Admin onboarding (1), Staff Management directory/profile and attendance (2), shared Staff Management responsive (1), Student Management (1), and Teacher Assignments lifecycle (5). The two flaky tests are Staff monthly report CSV and Teacher Assignments academic-year pagination. These are separate page/shared-suite issues; do not patch Staff Substitution for them.
- Compared with the dedicated Staff Substitution checkpoints, no Staff Substitution runtime file or dedicated substitution responsive/timetable E2E file changed. The range includes a migration-runner role-startup change and unrelated/shared E2E fixture edits; backend CI above validates the migration runner.
- **Release remains NOT COMPLETE.** Production DB-role provisioning is **BLOCKED / NOT APPROVED** until the deployment owner supplies the actual provisioning artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains **OPEN**. PR #8 remains Draft. No production grants, secrets, persistent DB settings or production migrations were changed.
- Do not publish a precise overall completion percentage; there is no agreed weighted checklist. Report progress by the gate matrix.



- Latest exact PR-head Backend CI [49066609816](https://github.com/TheSumitNain/school-management-system/actions/runs/49066609816): **PASS**. Disposable migration-owner/runtime-role provisioning, migrations through V112, restricted-runtime privilege audit, protected-object ownership assertions, PostgreSQL integration tests and `go vet` passed.
- Latest exact PR-head Frontend CI [49066609842](https://github.com/TheSumitNain/school-management-system/actions/runs/49066609842): TypeScript/Vite production build and Chromium setup **PASS**; full Playwright **239 passed / 10 failed**. Diagnostics artifact [16657120249](https://github.com/TheSumitNain/school-management-system/actions/runs/49066609842/artifacts/16657120249).
- The full run log confirms the Staff Substitution-specific scenarios passed, including responsive phone/tablet landscape, teacher timetable visibility, dated cover creation/cancellation, leave eligibility, stale-candidate race recovery, history filters/pagination, uncovered history, debounced 50-row lookup, CSV safeguards, export cancellation/locking and no-eligible-substitute handling. No Staff Substitution-named test appears in the 10-failure list. 25 distinct passing test names containing “substitution” were identified in the log; some shared Staff Management tests exercise substitution workflows.
- The 10 failures are in Platform Admin onboarding; Staff Management directory/attendance/shared responsive; Student Management; and five Teacher Assignments lifecycle scenarios. Do not change Staff Substitution code for these unrelated failures.
- **Release remains NOT COMPLETE.** Production DB-role provisioning is **BLOCKED / NOT APPROVED** pending the deployment owner's actual provisioning artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains **OPEN**. PR #8 remains Draft.
- Do not publish a precise overall completion percentage as a measured fact; no agreed weighted checklist makes one reproducible. Never run migrations against persistent `school_management`.

## 1. Current decision

**Automated Staff Substitution and repository CI gates are green on the corrected application/test checkpoint.** Frontend build and all four Playwright shards passed in [49196617741](https://github.com/TheSumitNain/school-management-system/actions/runs/49196617741); backend PR and push checks passed in [49196617724](https://github.com/TheSumitNain/school-management-system/actions/runs/49196617724) and [49196582037](https://github.com/TheSumitNain/school-management-system/actions/runs/49196582037). Exact corrected application/test checkpoint: `e57c82d61fc4c6915f87147699f29fd17145fdec`. The later `e402a6c9` change updates documentation only.

**Release remains NOT COMPLETE.** Authenticated School Admin live acceptance and actual desktop/mobile Light/Dark visual acceptance remain **OPEN**. Production DB-role provisioning and deployment-equivalent restricted-runtime proof remain **BLOCKED / NOT APPROVED** pending the deployment owner's actual provisioning artifact/procedure and review. PR #8 remains OPEN + DRAFT.

Do not publish a precise overall completion percentage as a measured fact; there is no agreed weighted checklist. Report progress by the gate matrix below. Do not run migrations against persistent `school_management`.

## 2. Verified implementation and repository baseline

- Core Staff Substitution UI/API/database lifecycle, eligibility, employment-date, leave, concurrency and timezone guards remain implemented as documented in the completion specification and backend contract.
- Latest corrected modal test verifies `.app-modal-content` as the vertical scroll owner; this matches the shared modal CSS contract. No runtime behavior was changed by this correction.
- Frontend [49196617741](https://github.com/TheSumitNain/school-management-system/actions/runs/49196617741): TypeScript/Vite production build and Playwright shards 1/4, 2/4, 3/4 and 4/4 all **PASS**.
- Backend PR [49196617724](https://github.com/TheSumitNain/school-management-system/actions/runs/49196617724) and backend push [49196582037](https://github.com/TheSumitNain/school-management-system/actions/runs/49196582037): Go tests, PostgreSQL integration, disposable migration-owner/runtime-role setup, restricted-runtime privilege audit, protected-object ownership assertions and `go vet` **PASS**.
- User-supplied local Windows focused responsive run remains historical evidence: 1/1 PASS (13.6s) on code/test head `76b02aad`. It does not replace the authenticated live Admin acceptance gate.
- Disposable CI PostgreSQL roles and local lab role checks are test/lab evidence only; they do not authorize production grants or close deployment-owner provisioning.
- Do not rerun passing CI or substitution tests without a relevant source/test change or newly reproduced failure. Do not patch substitution code for unrelated failures.

## 3. Gate matrix

| Gate | Current state | Evidence / closure condition |
|---|---|---|
| Backend Go + PostgreSQL integration + vet | **PASS on corrected application/test checkpoint `e57c82d6`** | Backend PR [49196617724](https://github.com/TheSumitNain/school-management-system/actions/runs/49196617724) and push [49196582037](https://github.com/TheSumitNain/school-management-system/actions/runs/49196582037) passed Go tests, PostgreSQL integration, disposable migration-owner/runtime-role setup, runtime privilege audit, protected-object ownership assertions and `go vet`. Production provisioning remains blocked. |
| Frontend typecheck / production build | **PASS on corrected application/test checkpoint `e57c82d6`** | Frontend [49196617741](https://github.com/TheSumitNain/school-management-system/actions/runs/49196617741): design-token check and TypeScript/Vite production build passed. |
| Staff Substitution dedicated browser scenarios | **PASS as part of the corrected full Playwright suite** | Frontend [49196617741](https://github.com/TheSumitNain/school-management-system/actions/runs/49196617741): all four Playwright shards passed, including the corrected responsive modal coverage. |
| Full repository Playwright browser acceptance | **PASS on corrected application/test checkpoint `e57c82d6`** | Frontend [49196617741](https://github.com/TheSumitNain/school-management-system/actions/runs/49196617741): TypeScript/Vite production build and shards 1/4, 2/4, 3/4 and 4/4 all succeeded. |
| Production DB-role provisioning | **BLOCKED / NOT APPROVED** | Deployment owner must provide the actual provisioning artifact/script or managed-database procedure, followed by review and deployment-equivalent restricted-runtime testing. |
| Authenticated School Admin live acceptance | **OPEN** | Record actor, environment/build, create/replace/cancel/uncovered/history/filter/permission scenarios, results and defects. Automated fixtures do not substitute. |
| Local Windows focused responsive validation | **PASS** | User-supplied 1/1 PASS (13.6s) on code/test head `76b02aad`; do not rerun unless source/test changes. |

## Local Windows validation — supplied terminal log, 12 Dec 2026

The user supplied the following local run output. The source commit SHA was later supplied as `b7d9dc222df1faabedf3b4aa8c014a5cd1a6ea7f`. GitHub commit ancestry confirms it is 467 commits before the `/auth/me` school-timezone fixture correction `b98108c` and 667 commits before current application source `d300f56f`. This strongly explains why the local test run's date-dependent UI state diverged, but the nine failures remain unclassified until rerun against the current branch; do not patch the current code based on this stale run. The terminal output exposes Playwright trace ZIP paths and shows disabled history/export/assignment controls plus missing pagination/filter requests. The trace ZIP was subsequently attached and inspected; see the later **Trace archive inspection** section. The two inspected traces confirm the stale `/auth/me` timezone fixture contract in the old checkout. The current branch fixture fix [b98108c](https://github.com/TheSumitNain/school-management-system/commit/b98108c8b35178b4cea46352a5856f87a86c24e6) changed `/auth/me` fixture fields from legacy `timezone` / `timezone_configured` to `school_timezone` / `school_timezone_configured`; this fix is an ancestor of application source `d300f56f`. The confirmed local checkout is before that fix by 467 commits, making stale fixture/API contract a strong explanation for the disabled/date-dependent cluster. The trace ZIP was subsequently inspected as recorded below; the old failures are not current-code defects unless reproduced after syncing.

| Command | Observed result |
|---|---|
| `go test -count=1 -p 1 ./...` | Every printed Go package reported `ok` or `[no test files]`, but Go then failed to remove `api.test.exe`: Windows reported that the file was being used by another process. Treat the command as **not cleanly completed**, not as a full PASS. |
| `go vet ./...` | Command returned to the prompt with no diagnostics shown. |
| `npm run typecheck` | **PASS**, including the centralized design-token check and TypeScript build. |
| `npm run build` | **PASS**, including design-token check and Vite production build (1706 modules). |
| `npm run test:e2e -- e2e/staff-management.spec.ts e2e/staff-responsive.spec.ts e2e/staff-substitution-timetable.spec.ts` | **FAILED: 99 passed / 65 failed** out of 164 tests (24.3 minutes). |

### Staff Substitution failures in that local Playwright run

The failed-test list includes these nine substitution scenarios:

- `staff substitution history exports every matching page` — expected 51-row pagination text was not present.
- `staff substitution export rejects a failed later page without downloading partial CSV` — export button remained disabled while the workspace was still loading.
- `staff substitution assigns a dated cover, validates the timetable weekday and retains cancellation history` — timed out waiting for the assignment action to become available.
- `staff substitution clears a stale candidate after the server rejects an availability race` — listed as failed; inspect its attached error context/trace before classifying the cause.
- `substitution history clamps to the last valid page when the server-side total shrinks` — listed as failed; inspect trace.
- `substitution list staff filter can be reset without changing the default date window` — listed as failed; inspect trace.
- `completed substitute coverage remains visible without a cancellation action` — listed as failed; inspect trace.
- `staff substitution explains when no eligible substitute is available` — expected the exact `Uncovered` text after the explicit decision but it was not found.
- `uncovered history resets to the first page when its date filter changes` — expected 51-row pagination text was not present.

These are test-run observations, not yet proven product defects. Several errors show disabled actions or missing fixture/pagination expectations; the pasted log alone does not establish whether the root cause is application behavior, fixture state, asynchronous loading, local environment or stale data. Do not change production code or weaken assertions based only on this output. First capture the local HEAD and inspect the corresponding Playwright traces/error contexts, then reproduce only the affected substitution tests.

The same run also has failures in Leave, Academic Assignments, Staff Directory, Attendance, reports and the shared responsive test. The shared responsive test times out on the Leave/Holiday button before its remaining viewport checks; it does not establish a Staff Substitution landscape failure.

## 4. Exit checklist — close with evidence

### Automated browser acceptance
- [x] Frontend workflow completes successfully on the current application source: run 49133399825, head b412236f8b3381f61b5befa5c3ebbbedb9d94419.
- [x] Full Playwright browser suite passes: all four shards passed; no cancellation counted as a pass.
- [x] Failures in the immediately preceding run were diagnosed from shard-3 job logs and corrected in test code before the successful full run.
- [x] Record exact workflow run and source SHA: Frontend 49133399825, Backend 49133399835, source b412236f8b3381f61b5befa5c3ebbbedb9d94419. Shard artifact was not needed for the successful run.

### Production deployment-role proof
- [ ] Deployment owner supplies the actual provisioning artifact or managed-database procedure.
- [ ] Review effective grants operation-by-operation against the documented minimum privilege matrix.
- [ ] Verify API connects as `school_runtime`, without owner/migrator membership or DDL rights.
- [ ] Verify migration job uses the separate migrator/owner path.
- [ ] Run deployment-equivalent tests proving protected tables/functions cannot be mutated directly by runtime.
- [ ] Record reviewer, environment, artifact revision and test evidence. Until then, status remains **NOT APPROVED**.

### Live and local acceptance
- [ ] Authenticated School Admin completes create, replace, cancel, uncovered-period, history/filter and permission scenarios; record results. This remains a separate live-acceptance gate; automated/local fixtures do not close it.
- [x] Local Windows focused validation is run and recorded with exact commands and outcomes. Latest populated responsive fixture: `npm run test:e2e -- e2e/staff-substitution-responsive.spec.ts` — **1/1 PASS (13.6s)** on code/test head `76b02aad`; see the 12 Dec current-head evidence below.

### Release decision
- [ ] All required gates above are closed or the product owner explicitly approves a documented deferral.
- [ ] Completion spec and backend contract agree with shipped behavior.
- [ ] PR #8 is no longer Draft only after all required evidence is reviewed.

## 5. Work already completed — do not repeat without a reason

- Core Staff Substitution UI/API/database lifecycle implementation and associated eligibility, employment-date, leave, concurrency and timezone guards are documented in the completion spec and backend contract.
- V111 preserves the V94 academic-year overlap lock scope in both migration directions.
- V112 migrates the legacy `users.status` login-disable guard to school-local date handling.
- V112 behavioral integration coverage was added in `d9e6a679` and backend CI passed on `528df224`.
- CI migration-owner/runtime-role fixture and runtime privilege audit passed in the backend workflow on `528df224`.
- Do not rerun already-passing backend suites merely to create activity. Rerun only after relevant source, migration, test or workflow changes.

## 6. Documentation ownership and no-repeat workflow

For every future Staff Substitution batch:

1. Read this file first, then the completion spec, backend contract and deployment supplement.
2. Select the first genuinely open item from section 4; do not revisit a completed item unless new evidence invalidates it.
3. Work only on documentation when the user has instructed that documentation is the sole scope. Do not make application-code changes, alter DB grants, run deployment actions or change PR state under that instruction.
4. Update this ledger's gate matrix and evidence links, plus the relevant detailed document, in the same documentation batch.
5. Keep historical checkpoints labelled as historical. Do not describe an old source SHA as the current branch head.
6. Verify branch head and PR head after documentation commits; state separately the current documentation head and the application source SHA to which CI applies.
7. Never report a cancelled, queued or in-progress workflow as a pass. Never convert an external blocker into a claimed completion.
8. End each batch with: files changed, commit SHA(s), exact gate advanced (if any), and remaining blockers. If no gate advanced, say so plainly.

## 7. Detailed references

- [Staff Substitution completion specification](STAFF-SUBSTITUTION-PAGE-COMPLETION-SPEC.md) — product behavior, UI scope, acceptance criteria, requirement-to-contract-to-verification traceability matrix and historical implementation checkpoints.
- [Staff Substitution supplement index](STAFF-SUBSTITUTION-SUPPLEMENT-INDEX.md) — filename-indexed map of 73 numbered product supplements across security, runtime roles, candidate lifecycle, create/replace/cancel, uncovered periods, history/export, employment/leave and UI lifecycle.
- [Backend Staff Substitutions contract](../backend/STAFF-SUBSTITUTIONS.md) — endpoints, authorization, persistence, locks, migrations and backend invariants.
- [Deployment role provisioning review supplement 98](STAFF-SUBSTITUTION-DEPLOYMENT-ROLE-PROVISIONING-REVIEW-SUPPLEMENT-98.md) — production role model, grant review and required deployment-owner evidence.


## Documentation consolidation batch — 12 Dec 2026

- Created this authoritative ledger in commit `9ebcd8e4804780a63e080e8ed8d91055de0a930c`.
- Linked the completion specification, backend contract and deployment supplement to this ledger in commits `e8d0e659a3d3a0df0f2be25eb2ee5451d86ac447`, `9b695e095b1be2ad3b483f3099144cc45bb50ce5` and `8b8bf5b8e1aa2ecb9d059fcb8929b1e3f6dd76a1` respectively.
- Re-verified that branch and PR #8 head matched at `8b8bf5b8e1aa2ecb9d059fcb8929b1e3f6dd76a1` and PR remains Draft. The documentation-only batch does not change the application source head `528df224` or its backend CI evidence.
- Rechecked frontend run `48932310900`: completed **CANCELLED**. Retry job `150498920976` was cancelled during the frontend build step; Playwright was skipped. Browser acceptance remains open; no pass is claimed.
- This batch is documentation-only. No application source, migrations, database grants, deployment secrets or PR state were changed. No release gate was closed by this documentation batch.


## Historical-checkpoint clarification batch — 12 Dec 2026

- Added explicit archive notices before the dated checkpoint sections in the completion specification, backend contract and deployment-role supplement. This prevents old queued/running/pending/cancelled CI states from being mistaken for current status.
- Commits: completion spec `fdf3b27b671960fa746ffeb96778a66c5b660a0c`; backend contract `4fb9c98cf5e1bc12e34cc34b975a2f73fbc65557`; deployment supplement `d42a93070f611252fd0f62e84f7d6acc0b4b53e4`.
- Documentation-only changes. No application source, test, migration, DB privilege, deployment or PR-state changes. No release gate was closed.


## Requirement traceability documentation batch — 12 Dec 2026

- Added a product requirement → backend contract → verification-layer matrix to the completion specification. It maps lesson lookup, candidate eligibility, create, replace, cancel/history, uncovered decisions, substitute-facing visibility, authorization/tenant boundaries, database invariants and UI acceptance. Deferred notifications, half-day precision and excluded-candidate explanations are explicitly identified as deferred rather than missing implementation.
- Added a reciprocal navigation link from the backend contract to the matrix.
- Product specification commit: `8af7d18d31f41e6d687eefc1b91b1ebf69d9ac26`. Backend contract reciprocal-link commit: `ed73c29e87f99f48b6497c3e9858ce098b08d804`.
- Rechecked branch/PR alignment before this ledger update; PR #8 remains open and Draft. The application source SHA remains `528df2243cd37527968cf2b6a549af0f35ecda76`; this documentation batch does not alter CI evidence or close any release gate.
- Documentation-only. No source, tests, migrations, grants, deployment configuration or PR state changed.


## Traceability hierarchy and evidence-reference correction — 12 Dec 2026

- Aligned the traceability matrix heading with the product specification's existing section hierarchy; the matrix remains a peer subsection of the implementation audit and remaining-gaps list.
- Recorded the exact backend reciprocal-link commit `ed73c29e87f99f48b6497c3e9858ce098b08d804`.
- The branch and PR #8 were aligned at `c5f6286eef6040916f2d3aae31780a5777df2b2f` before this ledger-only commit. PR remains open and Draft. Application source remains `528df2243cd37527968cf2b6a549af0f35ecda76`; no CI or release gate status changed.


## Documentation inventory and checkpoint correction batch — 12 Dec 2026

- Added [STAFF-SUBSTITUTION-SUPPLEMENT-INDEX.md](STAFF-SUBSTITUTION-SUPPLEMENT-INDEX.md), indexing all 73 numbered Staff Substitution product supplements into eight topic groups. Grouping is based on filenames; the index explicitly warns that an entry is not current-status or acceptance evidence.
- Corrected stale branch/source-checkpoint wording in this ledger. Branch and PR #8 were read immediately before this ledger update and both pointed to `27e9caca1b2c316d90f85eeeab3fcfb39b4a9fea`; PR state: open, Draft: true. This is the pre-ledger documentation checkpoint, not the post-commit branch head.
- Application source SHA remains `528df2243cd37527968cf2b6a549af0f35ecda76`. No application code, tests, migrations, DB grants, deployment configuration or PR state changed. No acceptance/release gate was closed.
- The product supplements were inventoried by filename; their individual historical claims were not re-certified in this batch. Use the current-status ledger and exact linked evidence for any gate decision.


## Supplement evidence-boundary reconciliation batch — 12 Dec 2026

- Added explicit evidence-scope notices to Supplement 94 (historical exit-gate log), Supplement 99 (disposable-CI operation grant matrix, not production approval), Supplements 31 and 34 (early runtime boundary/harness snapshots), and Supplement 28 (historical static migration/privilege inventory).
- Added a caution section to the supplement index so readers do not mistake those dated snapshots for current CI, migration inventory or production approval.
- Supplement commits: 94 `03a50c5a5a0318f49dcc34392385a3fb317c5881`; 99 `732d2890c0060b9846472fd41ba0847e36cbb281`; 31 `b4adeb2dcc95ecb944f447b149454674913a6852`; 34 `99141ffb3298db1bf8cb10797e29f53213a09726`; 28 `accb3364d26c6f022d8bfed4b85d6d04ca8f80c9`; index `bba52d5d14d47ed0da851e88b7bc46f3f888aabb`.
- Branch and PR #8 were checked before this ledger update at `bba52d5d14d47ed0da851e88b7bc46f3f888aabb`; PR state is open, Draft: true. Application source remains `528df2243cd37527968cf2b6a549af0f35ecda76`.
- This was documentation-only. No grants were applied, no production approval was issued, no source/tests/migrations changed, and no release gate was closed. The five historical supplements were scope-labelled, not fully re-audited line by line.


## Guard-evidence cross-reference reconciliation batch — 12 Dec 2026

- Audited the current supplement index against the focused runtime-grant, deployment-role, uncovered-period, employment-boundary and leave-resolution records. The operation grant matrix (99) remains disposable-CI evidence only; the deployment-role review (98) still requires an actual deployment-owner provisioning artifact/procedure and deployment-equivalent restricted-runtime proof.
- Added checkpoint-era evidence notices to Supplements 52, 58, 64 and 67. Their original “pending CI” statements are now explicitly historical and direct readers to this ledger for later backend-suite evidence; the underlying trigger contracts and test scenarios were not rewritten or re-certified individually.
- Updated the supplement index evidence cautions so readers can find those scope notices.
- Documentation commits: Supplement 52 `fe92336b4f80002198ce071c1fd8ba4fd0201994`; Supplement 58 `ec5b6804e356bd34bed0f6c8617ecfd25669f77b`; Supplement 64 `a9b42f0cb15563d187008f0468b7d3e7ca5c52ea`; Supplement 67 `88324fea91d3857f7ed4d85fbab1dee7559b23c7`; index `d6152b261b9a3f4f003d35681649d22671d377d6`.
- Branch and PR #8 were verified aligned at `88324fea91d3857f7ed4d85fbab1dee7559b23c7` before this ledger-only commit; PR remains open and Draft. Application source remains `528df2243cd37527968cf2b6a549af0f35ecda76`.
- Documentation-only. No application source, tests, migrations, database grants, deployment settings or PR state changed. No release gate was closed. Historical supplement claims were scope-labelled, not fully re-audited line by line.


## Uncovered-period evidence checkpoint reconciliation batch — 12 Dec 2026

- Extended the evidence-boundary audit across the V105 uncovered-period trigger records: active-coverage guard (57), open-first lifecycle (58), weekday guard (59), closed-Academic-Year guard (60), Academic-Year date boundary (61), snapshot immutability (62), single-open-decision constraint (63), decision immutability (54), link integrity (55), and restricted-runtime workflow (91).
- Added historical-evidence notices to all nine records. Focused “pending CI” statements now explicitly describe the checkpoint at which they were written and direct readers to this ledger for current full-suite evidence. No trigger contract, expected SQLSTATE, test assertion or historical result was changed or re-certified individually.
- Updated the supplement index to expose this evidence boundary.
- Documentation commits: 57 `4662f5dc5c43f01bdc4c307dad852dc73d2ca30f`; 54 `62cc17f54abfb166179316d510bcd0075c2515b0`; 55 `c3beefd8064af7430fa7a87e0e15559385e54d95`; 59 `ab2b7f408e030d2e544a40a677b1cc781e3d17f6`; 60 `bae089fc56e0c068015873479e554c058ab3ba81`; 61 `e0a36e68a70641778910973984ecfc09fc2a1388`; 62 `1c3f2d407c98fda02b01b8b168d993619d012f07`; 63 `c75cbbc7aacc29f14a611b3c8d08cd74a24e8bd6`; 91 `fed2a791349135e200d48db5313501f66cb55ea5`; index `19911611d2488a481718b63f13faf141b190c019`.
- Branch head was verified at `fed2a791349135e200d48db5313501f66cb55ea5` before this ledger-only commit. Application source remains `528df2243cd37527968cf2b6a549af0f35ecda76`.
- Documentation-only. No application source, tests, migrations, grants, deployment configuration or PR state changed. No release gate was closed. The nine supplements were scope-labelled, not fully re-audited line by line.


## Employment and leave boundary evidence reconciliation batch — 12 Dec 2026

- Reviewed the indexed employment/leave boundary records: inclusive final working date (65), joining-date database guard (70), historical-fixture employment boundary (73), partially-cancelled approved leave (53), and cancelled-history employment edit (68).
- Added historical-evidence notices and clarified checkpoint-era pending-CI statements. The documented contract remains unchanged: both teachers' employment interval is inclusive, joining-date lower bounds are enforced at the database boundary, cancelled/replaced history does not freeze employment dates, and approved leave validation uses its effective end date after partial cancellation.
- Updated the supplement index to point readers to the ledger for current CI state. The individual historical test descriptions and prior failure narratives were not re-certified line by line.
- Documentation commits: 65 `cdaf4b7211351353c1a22fbb875b74dc9a43edd7`; 70 `e065695213fcf49c43b17a2441dc55eb4bdcb5cf`; 73 `8e43672fbe68c7102d9c17117de2c48cbd22d894`; 53 `a2320e07a7f5c6c2f39b4b47ad21c4b909b65f77`; 68 `c6f134efdb3ae822f09700d100e10b5515d2bca8`; index `f42827c2194031f974f8aa40a2096bc472b1d456`.
- Branch head was verified at `c6f134efdb3ae822f09700d100e10b5515d2bca8` before this ledger-only commit. Application source remains `528df2243cd37527968cf2b6a549af0f35ecda76`.
- Documentation-only. No source, tests, migrations, grants, deployment configuration or PR state changed. No release gate was closed.


## Timezone and archived-head wording reconciliation batch — 12 Dec 2026

- Cross-checked the V111/V112 school-timezone lifecycle contract in the backend document against the completion specification and this ledger. The technical contract is consistent: V111 applies the secured school-row lock and `school_local_date()` to the V70/V72 guards while preserving V94's overlapping-Academic-Year lock scope; V112 applies the same protocol to the legacy `users.status` guard. Backend CI on source head `528df224` remains the verified full-suite result.
- Corrected two historical-head statements so the backend contract and completion specification no longer phrase the old `e576eec6` branch/PR checkpoint as current. Also labelled the completion-spec source checkpoint and its queued retry state as historical.
- Documentation commits: backend contract `11fcc6a8737a38c67fc99b6b5fe221d002fe5c07`; completion spec `0460953f8d65d60dccb32b42c85afa722de0fe04`.
- Branch head was verified at `0460953f8d65d60dccb32b42c85afa722de0fe04` before this ledger-only commit. Application source remains `528df2243cd37527968cf2b6a549af0f35ecda76`.
- Documentation-only. No migration, source, test, grant or deployment change. No release gate was closed; the current gate matrix above remains authoritative.


## History, export and request-lifecycle evidence reconciliation batch — 12 Dec 2026

- Reviewed the indexed history/export/UI lifecycle records: spreadsheet-safe CSV (74), date-filter pagination (79), CSV filter-lock (80), CSV filter consistency (81), CSV pagination integrity (82), staff-filter pagination (83), history refresh pagination (84), mutation invalidation (85), history refresh count (86), history request cancellation (87), tab lifecycle (89), and date-context/query efficiency (72).
- Added a historical-evidence notice to all 12 supplements. Their focused browser-test and pending-validation wording now directs readers to this ledger; no historical test result was upgraded and no live browser acceptance gate was closed.
- Updated the supplement index evidence cautions.
- Documentation commits: 80 `3500ba90b4947f0924c7a76380b73be03f3b5a72`; 81 `2f73e8717e4a825aed84c371ce96a9b5d941444b`; 82 `457a05e32ebb6dd64b14b761a7f7415901793471`; 79 `b29991851de29d093ef1c6b0802fbc13962d2621`; 86 `ea8e4eeb325639ce2a9241c4543f5159065247cf`; 84 `81dd544e11409bec11a245a331523d0dbed812ad`; 74 `985217b032166a90dd74cbf9d586a574ec053ffa`; 83 `284d8de051d13b11315813bd4c4bb7f624467dea`; 87 `c3452473ac31824adf6c0efabe2958d30d7ec755`; 89 `ed63da938ceb438aeff3052215c7f4d9fe83220b`; 72 `c397580a6b53def5ebdbafe6a1c1363b9426e9b4`; 85 `567c008318ef244a12a562f694ba234d5e43cb2a`; index `409604839946edefdc16041f7b5a5bbabad53dd1`.
- Branch and PR #8 were verified aligned at `567c008318ef244a12a562f694ba234d5e43cb2a` before this ledger-only commit; PR remains open and Draft. Application source remains `528df2243cd37527968cf2b6a549af0f35ecda76`.
- Documentation-only. No source, tests, migrations, grants, deployment settings or PR state changed. No release gate advanced. Historical UI/export supplements were scope-labelled, not fully re-audited line by line.


## Candidate and lesson lookup evidence reconciliation batch — 12 Dec 2026

- Reviewed the candidate/lesson lookup records: candidate query validation (75), replacement stale-candidate recovery (76), candidate request lifecycle (77), lesson-search stale-option guard (78), and candidate cache invalidation (88).
- Added historical-evidence notices to all five supplements. Their focused backend/Playwright validation notes now direct readers to this ledger; no old pending or unverified status was converted into a pass, and no live release gate was closed.
- Updated the supplement index evidence cautions.
- Documentation commits: 75 `d64320bbccb8c543a826716861c6af827fcaf956`; 76 `faaf1da4047820d186ac0472775a47f951a39a26`; 77 `867f6c6fc0681d93896441af174f519fb31da680`; 78 `fd679d2ed64c46fc73cf2ea6e1909edf198c34c7`; 88 `8fd9117b453029243da7c8be561af65d1dcacf52`; index `2b6908fd0a0eb46ce2ed1c590e22be052bac7ea4`.
- Branch and PR #8 were verified aligned at `8fd9117b453029243da7c8be561af65d1dcacf52` before this ledger-only commit; PR remains open and Draft. Application source remains `528df2243cd37527968cf2b6a549af0f35ecda76`.
- Documentation-only. No source, tests, migrations, grants, deployment settings or PR state changed. No release gate advanced. Focused candidate/lesson supplements were scope-labelled, not fully re-audited line by line.


## Authorization and tenant-isolation evidence reconciliation batch — 12 Dec 2026

- Reviewed permission-downgrade request cancellation (90), uncovered authorization ordering (95), actual foreign-record isolation (96), and API route/tenant-security execution (97).
- Added historical-evidence notices to all four records. This makes the boundary explicit between the old focused CI checkpoint and the current backend PASS recorded in the ledger; Batch 96's additional foreign-record no-side-effect assertions must not be mistaken as individually proven by the older run 48788094336.
- Updated the supplement index evidence cautions.
- Documentation commits: 90 `460417c4461f35c85245083b52436e7dc15699e8`; 95 `63a45fa833ad0ccad6cce3d634d38afb8f500f60`; 96 `a5a0226dd7ae9e504c7ed4dde6eedbebdbe70c28`; 97 `d312b0a37276eefac07f6ede42ce4f635b188816`; index `ce379eee898d8bf0d9b0d0febff55f3c971cfdef`.
- Branch and PR #8 were verified aligned at `d312b0a37276eefac07f6ede42ce4f635b188816` before this ledger-only commit; PR remains open and Draft. Application source remains `528df2243cd37527968cf2b6a549af0f35ecda76`.
- Documentation-only. No source, tests, migrations, grants, deployment settings or PR state changed. No release gate advanced. The four security supplements were scope-labelled, not fully re-audited line by line.


## Runtime privilege supplement evidence reconciliation — 12 Dec 2026

- Audited Supplements 102 (Cancel-only privilege proof), 104 (Replace privilege proof), 99 (operation grant matrix), and 98 (deployment-role provisioning review) against the current ledger, backend contract and indexed supplement inventory.
- Added explicit current-evidence pointers to Supplements 102 and 104: their earlier source-head CI paragraphs remain historical; the current backend evidence is run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680), PASS on application source head `528df2243cd37527968cf2b6a549af0f35ecda76`, including full Go/PostgreSQL integration and `go vet`. This is CI fixture evidence only, not production provisioning approval.
- Clarified Supplements 98 and 99 so their dated workflow checkpoints cannot be mistaken for current CI or production approval. Production role provisioning remains blocked pending the deployment owner's actual artifact/procedure and deployment-equivalent restricted-runtime validation.
- Updated the supplement index with the 102/104 evidence boundary and recorded that no Supplement 103 file exists in the repository inventory at this checkpoint. The numbering gap is not treated as an inferred missing requirement.
- This batch is documentation-only. No source, tests, migrations, grants, deployment settings or PR state changed; no release gate closed. Frontend browser acceptance, production provisioning, authenticated School Admin acceptance and local Windows validation remain open.
- Pre-batch branch and PR #8 head were verified aligned at `e46f2f1b1e7b33a997a243d8aeb79e68171edf18`; PR was open and Draft. Application source SHA remains `528df2243cd37527968cf2b6a549af0f35ecda76`. Post-batch branch/PR alignment is verified after the final documentation commit below.


## Historical runtime-grant supplement reconciliation — 12 Dec 2026

- Reconciled the staged runtime privilege records: Supplements 33, 35–50 and 56, including list-only, tenant-isolation, create, trigger-boundary, Cancel/Replace dependency and audit-baseline checkpoints. Added evidence-scope notices so old pending-CI states and “next batch” plans are not mistaken for current work queues.
- Supplement 38 is explicitly scoped as an earlier SELECT-only baseline denial; it is not the final write-workflow privilege state. Later operation-specific grants are consolidated in Supplement 99, with Cancel and Replace negative-privilege proofs in Supplements 102 and 104.
- Current backend evidence remains run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680), PASS on application source head `528df2243cd37527968cf2b6a549af0f35ecda76`, including full Go/PostgreSQL integration and `go vet`. Historical supplement notices do not independently re-certify every assertion described in each old record.
- Updated the supplement index to identify the 33/35–50/56 evidence boundary. No application source, tests, migrations, database grants, deployment configuration or PR state changed. No release gate closed.
- PR #8 remains Draft; production provisioning, final browser acceptance, authenticated School Admin live acceptance and local Windows focused validation remain open.


## API identity and authorization evidence reconciliation — 12 Dec 2026

- Audited Supplements 29 (route authorization source review), 30 (API/migration identity split) and 32 (runtime audit identity baseline) against later route/tenant-security evidence, the operation grant matrix and current CI.
- Added scope notices so old missing-route lists, bootstrap-only CI limitations and deny-all-only audit baselines are not mistaken for current implementation or validation status. Later authorization/tenant records 90 and 95–97, plus runtime grant records 99/102/104, are now cross-referenced from the index.
- The API process continues to use its configured `DB_USER`/`DB_PASSWORD`; the migration process can use the separate `DB_MIGRATION_ROLE` startup role. CI's restricted runtime tests do not prove that production secret stores actually use `school_runtime` or that production provisioning has been applied.
- Current backend CI remains PASS on application source head `528df2243cd37527968cf2b6a549af0f35ecda76` (run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680)). No source, tests, migrations, grants, deployment configuration or PR state changed. No release gate closed.


## Live CI and pending-work checkpoint — 12 Dec 2026

- Re-read the live GitHub branch and PR #8. Both were aligned at documentation head `0507a535514b5cec52237b9ea9bd45b5a1d626a3`; PR remains open and Draft. Application source head remains `528df2243cd37527968cf2b6a549af0f35ecda76`.
- Backend run [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113) completed **SUCCESS** on the documentation head. All steps passed: disposable migration-owner provisioning, migration login/owner separation, all migrations, restricted-runtime privilege audit SQL, protected-object ownership checks, Go/PostgreSQL integration tests and `go vet`.
- Frontend run [48936493938](https://github.com/TheSumitNain/school-management-system/actions/runs/48936493938) is **IN PROGRESS** on the documentation head. TypeScript/Vite production build and Chromium installation completed successfully; Playwright browser acceptance is running. No browser pass is claimed until the workflow completes successfully.
- The earlier source-head backend PASS [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680) remains valid for application source head `528df224`. The new documentation-head workflows are a fresh revalidation, not a reason to change the application source SHA.
- Production database-role provisioning remains **BLOCKED / NOT APPROVED**: no deployment-owner provisioning artifact/procedure or deployment-equivalent restricted-runtime proof has been supplied. Authenticated School Admin live acceptance and local Windows focused validation also remain open.
- This ledger update records live workflow state only. No application source, tests, migrations, grants, deployment settings, production secrets or PR state changed. PR #8 remains Draft. No release gate is closed by this checkpoint.


## Backend docs-head revalidation completion — 12 Dec 2026

- Rechecked backend run [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113) after the prior in-progress checkpoint. It completed **SUCCESS**; the PostgreSQL integration test step and `go vet` both passed, as did disposable migration-owner/runtime separation, all migrations, restricted-runtime privilege audit SQL and protected-object ownership checks.
- This is CI fixture evidence on the documentation head; it does not close production provisioning, browser acceptance, authenticated School Admin live acceptance or local Windows validation.
- Frontend run [48936493938](https://github.com/TheSumitNain/school-management-system/actions/runs/48936493938) completed its build and Chromium setup, but was subsequently **CANCELLED** when a newer documentation-only push superseded its head; Playwright did not complete. New runs [48936797737](https://github.com/TheSumitNain/school-management-system/actions/runs/48936797737) (Frontend) and [48936797762](https://github.com/TheSumitNain/school-management-system/actions/runs/48936797762) (Backend) were queued on docs head `66b8de2e`. This ledger update creates a new docs head and triggers a fresh pair; the final live run state must be read from Actions after the push.
- No source, tests, migrations, grants, deployment settings or PR state changed. PR #8 remains Draft.


## Frontend supersession and latest queued workflow checkpoint — 12 Dec 2026

- Frontend run [48936493938](https://github.com/TheSumitNain/school-management-system/actions/runs/48936493938), on documentation head `0507a535`, was observed in progress after build and Chromium setup, then completed **CANCELLED** after a subsequent documentation-only push. Playwright did not complete; it is not a browser pass.
- Backend run [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113), also on `0507a535`, completed **SUCCESS**, including Go/PostgreSQL integration and `go vet`.
- On documentation head `66b8de2e`, fresh Frontend run [48936797737](https://github.com/TheSumitNain/school-management-system/actions/runs/48936797737) and Backend run [48936797762](https://github.com/TheSumitNain/school-management-system/actions/runs/48936797762) were observed **QUEUED**. This ledger-only update creates another docs head and will trigger a fresh workflow pair; do not treat these superseded run IDs as final-head evidence.
- The application source SHA remains `528df2243cd37527968cf2b6a549af0f35ecda76`. No source, test, migration, database grant, deployment setting, production secret or PR state changed. PR #8 remains Draft.


## Final workflow-state correction — 12 Dec 2026

- Rechecked jobs for docs-head run [48936797737](https://github.com/TheSumitNain/school-management-system/actions/runs/48936797737): TypeScript/Vite build and Chromium installation passed, but Playwright was **CANCELLED**. No browser suite result or pass is available.
- Rechecked docs-head backend run [48936797762](https://github.com/TheSumitNain/school-management-system/actions/runs/48936797762): migration-owner/runtime separation, migrations, restricted-runtime audit and object-ownership steps passed, but the PostgreSQL integration step was **CANCELLED** and `go vet` was skipped. It is not a backend pass.
- The preceding docs-head backend run [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113) remains **SUCCESS**, including PostgreSQL integration and `go vet`. Application source remains `528df2243cd37527968cf2b6a549af0f35ecda76`; the later commits were documentation-only.
- No new workflow run was returned for the then-current documentation head `1b029f5e` when checked. Therefore the final browser gate remains open; do not interpret the cancelled runs as pending or passed.
- Immediately before this final ledger-only correction, branch and PR #8 were aligned at `1b029f5e88b995b7991cc815d9e6d0b98c76dace`. After the correction commit, branch and PR #8 were rechecked and aligned at `3b12efb77d1606b89e4e84b6b00293e6ba712bfa`; PR remains open and Draft. No source, tests, migrations, database grants, deployment settings or production secrets changed. No release gate closed.


## Completion-spec / backend-contract cross-check batch — 12 Dec 2026

- Re-read the current-status ledger, the full product completion specification, the backend contract and the supplement index before selecting this batch. Confirmed the authority chain is consistent: ledger decides live gates; completion spec defines product scope and acceptance; backend contract defines endpoint/database behavior; supplements provide focused historical evidence.
- Verified the completion spec's requirement-to-contract-to-verification matrix explicitly says test locations are not proof of current pass, and directs live CI status to this ledger. Verified the backend contract links back to the matrix and documents the V111/V112 school-local timezone behavior, V94 overlap-lock preservation, atomic replacement, eligibility, uncovered decisions and employment-date guards.
- No product/backend contract mismatch was established from these documents. No contract behavior was rewritten or inferred. The explicit deferred boundaries remain: period-level half-day leave compatibility, persisted notification delivery, and other items already called out in the spec.
- Corrected this ledger's branch/PR checkpoint to the verified pre-update head `d7d574ed5e2d90ccd93870c31d4b49262883adb6`. Application source remains `528df2243cd37527968cf2b6a549af0f35ecda76`.
- Current CI evidence remains bounded to completed successful backend runs [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680) and [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113). Later backend run [48936797762](https://github.com/TheSumitNain/school-management-system/actions/runs/48936797762) was cancelled during PostgreSQL integration; `go vet` was skipped. Frontend runs [48936493938](https://github.com/TheSumitNain/school-management-system/actions/runs/48936493938) and [48936797737](https://github.com/TheSumitNain/school-management-system/actions/runs/48936797737) were cancelled before Playwright completed. Browser acceptance remains OPEN.
- Production DB-role provisioning remains BLOCKED / NOT APPROVED; authenticated School Admin live acceptance and local Windows focused validation remain OPEN. PR #8 remains Draft.
- Documentation-only. No source, tests, migrations, grants, deployment configuration, production secrets or PR state changed. No release gate advanced in this batch.


## Documentation cross-reference synchronization — 12 Dec 2026

- Added a current-evidence boundary to the completion specification so the requirements/verification matrix cannot be mistaken for a current pass report; it points readers to this ledger and identifies the verified application source SHA.
- Added the reciprocal current-verification boundary to the backend contract; it points to the completion matrix and this ledger and explicitly distinguishes disposable-CI role evidence from production provisioning approval.
- Commits: completion specification `9ceafd045700aed1222fd8dcc64c82e6e8a1dedf`; backend contract `c9268b066c2f81feab4bae08a6adb3128cd9f1b7`.
- This ledger update was prepared against the verified pre-update branch/PR head `c9268b066c2f81feab4bae08a6adb3128cd9f1b7`. Application source SHA remains `528df2243cd37527968cf2b6a549af0f35ecda76`.
- No requirement or backend invariant was changed because no mismatch was established. No application code, tests, migrations, grants, deployment settings, production secrets or PR state changed. No release gate advanced. Browser acceptance, production provisioning, authenticated School Admin acceptance and local Windows validation remain open.


## Runtime identity and operation-grant documentation audit — 12 Dec 2026

- Re-read Supplements 98, 99, 102, 104, 30 and 32 against this ledger. Confirmed the current least-privilege evidence is operation-specific and confined to disposable CI: Candidate lookup is read-only; Create does not need lifecycle UPDATE; Cancel succeeds without substitution INSERT; Replace uses only the four lifecycle UPDATE columns plus required INSERTs; uncovered-period trigger effects use the SECURITY DEFINER path. None of these is a production grant manifest.
- Updated Supplement 30 to distinguish the older shared/bootstrap integration-fixture limitation from the later focused two-connection runtime tests. The runtime connection is the one passed to the Staff Substitution repository operation; setup/assertion work remains privileged and separate.
- Updated Supplement 32 to label its deny-all baseline and pending table as historical, and point to later positive-operation and negative-privilege assertions. Tenant record-ID authorization remains a separate application-level boundary.
- Updated Supplement 99's current evidence pointer to include successful backend docs-head run [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113), while retaining its explicit disposable-CI-only limitation.
- Commits: Supplement 30 `31f344b1518c60f78b0def2848a2270b074ca0ac`; Supplement 32 `aef364975e4755b0429709aa5604a9032cac6016`; Supplement 99 `05991a89603a0d3dcf78622250360f5960fba521`.
- The backend PASS on source `528df224` and docs checkpoint `0507a535` remains valid. Later docs-only rerun [48936797762](https://github.com/TheSumitNain/school-management-system/actions/runs/48936797762) was cancelled during PostgreSQL integration; `go vet` was skipped. The frontend run [48936797737](https://github.com/TheSumitNain/school-management-system/actions/runs/48936797737) was cancelled before Playwright completed. No new completed workflow was returned for the then-current docs head when checked.
- Production provisioning remains BLOCKED / NOT APPROVED. Authenticated School Admin acceptance, Playwright browser acceptance and local Windows validation remain OPEN. No application code, tests, migrations, grants, deployment settings, production secrets or PR state changed. No release gate advanced.


## Privilege evidence pointer synchronization — 12 Dec 2026

- Refreshed the top evidence pointers in Supplements 98, 102 and 104 to include successful backend docs-checkpoint run [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113), alongside the original application-source run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680). Both completed the Go/PostgreSQL integration suite and `go vet`; docs-checkpoint run revalidated unchanged application source `528df224`.
- Commits: Supplement 102 `e5677895ddd2d090870e8476a8287619a929d593`; Supplement 104 `9a07cd0e69e277f0946bc6752b2f36ccd8f0645a`; deployment review Supplement 98 `a774931d8e898cec62f25eaa8cb976a3741cbdd9`.
- This update was prepared against pre-batch branch/PR head `797f0b6846b5665a493bca56c59dff31511758b7`. Application source remains `528df2243cd37527968cf2b6a549af0f35ecda76`.
- The latest known frontend Playwright runs remain cancelled before suite completion. Production deployment provisioning, authenticated School Admin acceptance and local Windows focused validation remain open. No source, tests, migrations, grants, deployment configuration or production secrets changed; PR #8 remains Draft.


## Timezone, employment and uncovered-lifecycle documentation audit — 12 Dec 2026

- Re-read the actual contents of Supplements 53–73 (present files only), Supplement 91, Supplement 94, the backend substitution contract and the School Timezone Rollout Design. Cross-checked V105 uncovered-decision guards, V106 inclusive employment end date, V107 effective leave end date, V109 employment-period update guard, V110 joining-date lower bound, V92 lock ordering, and V111/V112 school-local lifecycle date guards.
- No trigger-contract contradiction was established. The important lock invariant remains V92's profile/user FOR SHARE eligibility locks; Supplement 71 explains why restoring V60's original FOR UPDATE profile locks caused an assignment-end concurrency deadlock. V111/V112 timezone work must not change that lock contract.
- The School Timezone Rollout Design opening status was stale: it described the earlier V102-era state as though fixed-IST substitution guards were still pending. Updated its status boundary to identify that paragraph as historical and record V111 (V70 principal/profile + V72 leave-overlap guards) and V112 (V67 legacy users.status guard), while explicitly avoiding a claim that the whole-app timezone rollout is complete.
- Updated Supplement 69 with the later cumulative backend pass for terminal lifecycle immutability; updated Supplement 71 with the passing cumulative backend evidence while preserving the V92 lock rationale; updated Supplement 91 to label Batch 94 validation as historical and point to the later cumulative backend pass.
- Updated the supplement index to make these evidence boundaries discoverable. Commits: timezone rollout design 938c2fafa71dd18726817d2d6b9422662cc45269; Supplement 69 69cd83c67db951168092df9b33745d25c5e76375; Supplement 71 ee5c768d29d7d55a9be9dcd02092b750a386f6e3; Supplement 91 33715e9e4b881c41a5440fea4e6b2cabc6017d12; supplement index 0881660407717e1c95283cae51aab36557bf6949.
- Backend run [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113) remains the latest completed full backend PASS in the verified evidence set: migrations, disposable restricted-runtime privilege audit, ownership checks, PostgreSQL integration suite and go vet; it ran on docs checkpoint 0507a535 with unchanged application source 528df224. Later docs-only backend run [48936797762](https://github.com/TheSumitNain/school-management-system/actions/runs/48936797762) was cancelled during integration and is not a pass. The later frontend runs remain cancelled before Playwright completion.
- No application code, tests, migrations, grants, deployment settings, production secrets or PR state changed. Browser acceptance, production provisioning artifact/deployment-equivalent restricted-role proof, authenticated School Admin acceptance and local Windows validation remain open. PR #8 remains Draft.


## Latest source / documentation head and live CI correction — 12 Dec 2026

- A commit-level audit corrected the source-SHA label: `d9e6a6792e25b70882ca8816922669c34db53cd4` is the latest source-changing commit (V112 legacy `users.status` behavior test). `528df2243cd37527968cf2b6a549af0f35ecda76` is the subsequent documentation-only backend-contract commit; backend run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680) passed on that commit and therefore tested the source tree containing `d9e6a679`. The successful docs-checkpoint run [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113) likewise revalidated the unchanged source tree.
- Current branch and PR #8 head before this ledger update: `be6e670f3f70169fa39d5bd9f10ca0bfaccce35a`; PR open, Draft. All commits after `d9e6a679` are documentation-only.
- Fresh CI was discovered on that current docs head: backend run [48937608053](https://github.com/TheSumitNain/school-management-system/actions/runs/48937608053) is running PostgreSQL integration after successful migration-owner/runtime setup, migrations, restricted-runtime privilege audit and ownership checks; `go vet` has not started. Frontend run [48937608033](https://github.com/TheSumitNain/school-management-system/actions/runs/48937608033) has passed dependency install, TypeScript/Vite build and Chromium installation; Playwright is in progress. Neither workflow has a final result yet.
- These running workflows supersede the older statement that no workflow was returned for the latest docs head. The older cancelled runs remain cancelled historical results, not passes.
- Release gates remain open: successful completed Playwright run, deployment-owner production provisioning artifact plus deployment-equivalent restricted-runtime proof, authenticated School Admin live acceptance, and local Windows focused validation. PR #8 remains Draft. No source, tests, migrations, grants, deployment settings or production secrets changed in this documentation-only correction.


## Source-SHA cross-reference synchronization — 12 Dec 2026

- Corrected the completion specification and backend contract so they distinguish the latest source-changing commit `d9e6a6792e25b70882ca8816922669c34db53cd4` from successful backend workflow commit `528df2243cd37527968cf2b6a549af0f35ecda76` (a docs-only commit containing the same source tree). This avoids mislabelling a documentation commit as the application source head.
- Completion specification commit: `d0abb977adbc433559e59b99fe75386f9eb1eddf`; backend contract commit: `ef575334115052fd129b688cc893d4ee5794de89`.
- These are documentation-only changes; no application code or tests changed. The latest source-changing commit remains `d9e6a679`.


## CI completion refresh — 12 Dec 2026

- Backend run [48937608053](https://github.com/TheSumitNain/school-management-system/actions/runs/48937608053) on docs head `be6e670f` has now completed **SUCCESS**. PostgreSQL integration and `go vet` both passed after migration-owner/runtime separation, migrations, restricted-runtime privilege audit and ownership checks. This revalidates source tree through `d9e6a679`; intervening commits were documentation-only.
- Frontend run [48937608033](https://github.com/TheSumitNain/school-management-system/actions/runs/48937608033) on the same docs head completed **CANCELLED**: TypeScript/Vite build and Chromium setup passed, but Playwright was cancelled. It is not a browser pass.
- New frontend PR run [48937916936](https://github.com/TheSumitNain/school-management-system/actions/runs/48937916936) has started on the next documentation head; at the time of this ledger update, the build and Playwright steps were still pending. This run must finish successfully before the browser gate closes.
- No application source, tests, migrations, grants, deployment settings or production secrets changed. Production provisioning proof, authenticated School Admin acceptance and local Windows focused validation remain open.


## Final exit-gate supplement synchronization — 12 Dec 2026

- Updated Supplement 94 with the latest verified source-changing commit, backend PASS [48937608053](https://github.com/TheSumitNain/school-management-system/actions/runs/48937608053), cancelled browser steps and cancelled backend retry. Supplement 94 remains a historical evidence log; this ledger remains the live gate dashboard.
- Supplement 94 commit: `bdbad0bece75b334819ead37ce05392a68ad4f7f`.
- Frontend run [48937916936](https://github.com/TheSumitNain/school-management-system/actions/runs/48937916936) passed build and Chromium setup but its Playwright step was cancelled; the overall workflow had no final conclusion when checked. Backend run [48937916880](https://github.com/TheSumitNain/school-management-system/actions/runs/48937916880) was cancelled before integration tests and vet. No Playwright pass is claimed.
- No PR workflow run was returned for docs head `afbd0e615e218851595a2643d3f553703d9f7e0c` at the time checked. Application source remains `d9e6a679`; all updates in this batch were documentation-only.
- Production provisioning artifact/proof, authenticated School Admin acceptance, successful Playwright completion and local Windows focused validation remain open. PR #8 remains Draft.


## Runtime/deployment supplement reconciliation — 12 Dec 2026

- Refreshed the evidence pointers in Supplements 98, 99, 30 and 32. Each now distinguishes latest source-changing commit `d9e6a6792e25b70882ca8816922669c34db53cd4` from docs-only backend-contract commit `528df224`, and points to successful backend run [48937608053](https://github.com/TheSumitNain/school-management-system/actions/runs/48937608053).
- That backend run completed migration-owner/runtime setup, migrations, restricted-runtime privilege audit, object-ownership checks, PostgreSQL integration and `go vet`. It is strong disposable-CI evidence but not production provisioning proof.
- Supplement 98 still correctly blocks production approval: no actual deployment-owner production provisioning artifact/procedure or deployment-equivalent restricted-runtime proof has been supplied/verified. Supplements 22–27 remain earlier design/inventory/lab evidence; they do not supersede this gate or establish production role state.
- Supplement Index updated in commit `49523bec0495e6eb10cfa983226314cea300e0b7`; Supplements 98, 99, 30 and 32 updated in commits `b1cb8dd4`, `a99fb7ef`, `5bb1301b`, `08fce24d`.
- Frontend run [48937916936](https://github.com/TheSumitNain/school-management-system/actions/runs/48937916936) has now completed **CANCELLED**. Dependency install, TypeScript/Vite build and Chromium setup passed; Playwright was cancelled. No browser pass exists. Its paired backend run [48937916880](https://github.com/TheSumitNain/school-management-system/actions/runs/48937916880) was cancelled before integration tests or vet.
- Remaining gates: successful Playwright completion, actual production provisioning artifact plus deployment-equivalent restricted-runtime proof, authenticated School Admin live acceptance, and local Windows focused validation. PR #8 remains Draft. No application code, tests, migrations, grants, deployment settings or production secrets changed in this documentation-only batch.


## Playwright coverage and current-head audit — 12 Dec 2026

- Audited the actual frontend/e2e/staff-management.spec.ts, frontend/e2e/staff-substitution-timetable.spec.ts, frontend/playwright.config.ts, frontend/e2e/README.md, frontend/package.json, frontend CI workflow and completion-spec traceability rows. This corrects an initial narrow reading of the dedicated teacher-facing spec: the School Admin workflows are intentionally in the shared Staff Management E2E spec, not missing from the repository.
- Found 25 explicitly named substitution/cover/uncovered tests in staff-management.spec.ts. Coverage includes dated-cover assignment and weekday validation, cancellation history, no-eligible-candidate messaging, uncovered-history pagination/date reset, candidate request abort and stale-candidate races, replacement, history pagination/filter/page recovery, CSV multi-page export and filter preservation, malformed/failed export protection, formula neutralization, permission-only read access, tab lifecycle, and export locking. The dedicated teacher-facing spec separately covers authenticated teacher scope, dated cover rendering, 50-row pagination and responsive widths/orientations.
- Completion-spec traceability rows 84 and 205 correctly identify both E2E files and their responsibilities. No unsupported claim that the dedicated teacher spec covers admin workflows should be repeated; no test-file split is required merely for organization.
- Current Frontend CI run [48938201103](https://github.com/TheSumitNain/school-management-system/actions/runs/48938201103) on d1ff2441 has passed dependency install, TypeScript/Vite build and Chromium installation; the Playwright step remains **IN PROGRESS**. Backend run [48938201088](https://github.com/TheSumitNain/school-management-system/actions/runs/48938201088) on the same head is **PASS**. No new browser failure diagnosis is claimed while the current job is still running; the earlier 218-pass/30-fail checkpoint in the completion spec remains historical evidence, not the current run result.
- This audit changed documentation only. No application source, E2E tests, migrations, DB grants, deployment settings/secrets or PR state changed. Remaining release gates: completed full Playwright PASS; deployment-owner production provisioning artifact plus deployment-equivalent restricted-runtime proof; authenticated School Admin live acceptance; and local Windows focused validation. PR #8 remains Draft.


## Current-head CI refresh after browser-run cancellation — 12 Dec 2026

- Frontend run [48938201103](https://github.com/TheSumitNain/school-management-system/actions/runs/48938201103) on `d1ff2441` is now **CANCELLED**. Install, TypeScript/Vite build and Chromium installation passed; its Playwright step was cancelled before producing a result. This is not a browser pass or a test failure.
- Current branch/PR head `ccba2db52b75e8956606a74951786921cbb39155` triggered frontend run [48938527635](https://github.com/TheSumitNain/school-management-system/actions/runs/48938527635) and backend run [48938527747](https://github.com/TheSumitNain/school-management-system/actions/runs/48938527747). At this checkpoint frontend dependency installation passed and build was in progress; Chromium and Playwright had not started. Backend disposable migration-owner/runtime setup, all migrations, restricted-runtime privilege audit and ownership checks passed; PostgreSQL integration was in progress and vet pending.
- This new docs-only commit did not change application source or tests; latest source-changing commit remains `d9e6a679`. The current workflow runs are the required final-head verification attempts; older cancelled attempts remain historical only.
- The audit reconfirmed the frontend workflow runs Playwright serially after build and Chromium installation, with a 60-minute job timeout and `concurrency.cancel-in-progress: true`. Therefore advancing the PR head while a browser run is executing can cancel that run; avoid unnecessary documentation commits while the current-head CI is running. No workflow change is made in this documentation-only batch.
- Release gates remain open: successful full Playwright run, production deployment-owner provisioning artifact and deployment-equivalent restricted-runtime proof, authenticated School Admin live acceptance, and local Windows focused validation. PR #8 remains Draft. No application code, tests, migrations, grants, deployment settings or secrets changed.


## Current-head evidence refresh — 12 Dec 2026, `cf215ff2`

- Exact branch and PR #8 head: `cf215ff27aa00d28f7576b4e14a05fb981c0b043`; PR remains open and Draft.
- Backend [48938633189](https://github.com/TheSumitNain/school-management-system/actions/runs/48938633189) is **PASS** on this exact head. All backend steps, including PostgreSQL integration and `go vet`, completed successfully.
- Frontend [48938633184](https://github.com/TheSumitNain/school-management-system/actions/runs/48938633184) remains **IN PROGRESS**. Build and Chromium installation passed; Playwright is running. No final browser result is claimed.
- Latest source-changing commit remains `d9e6a6792e25b70882ca8816922669c34db53cd4`; this docs checkpoint does not change the tested application source.
- A complete recursive tree response was not truncated and showed no checked-in production deployment manifest or provisioning procedure. External platform configuration was not inspected and must not be described as absent.
- No application source, tests, migrations, database grants, deployment secrets/settings or PR state were changed in this documentation-only preparation.


## Documentation-only publication — 12 Dec 2026

- Published coordinated documentation commit `53f1d230f283e4a9d54dced94faeace19079788e` to `feature/academic-assignment-lifecycle`; PR #8 head was verified aligned and remains open/Draft.
- Exactly four documentation files changed: this current-status ledger, the page completion specification, deployment-role provisioning Supplement 98, and the supplement index. No application source, automated tests, migrations, database grants, deployment settings/secrets or PR state were changed.
- **Workflow-filter correction:** Frontend CI uses PR-level path filtering; because the overall PR diff contains `frontend/**` changes, a docs-only commit to this PR can still retrigger the frontend workflow. Backend CI's `paths-ignore` likewise does not suppress the run while the overall PR diff still includes backend paths. This was verified operationally: frontend run [48938633184](https://github.com/TheSumitNain/school-management-system/actions/runs/48938633184) was cancelled after the docs push; fresh PR runs [48940200251](https://github.com/TheSumitNain/school-management-system/actions/runs/48940200251) and [48940200272](https://github.com/TheSumitNain/school-management-system/actions/runs/48940200272) started on the resulting head. Do not push further commits while waiting for the current full Playwright suite; a new PR head may supersede it. Backend PASS run [48938633189](https://github.com/TheSumitNain/school-management-system/actions/runs/48938633189) remains valid for the unchanged application source tree, but the latest docs-head rerun must also complete.
- This publication closes a documentation synchronization task only; it does not close browser acceptance, production provisioning, authenticated School Admin acceptance or local Windows validation.


## CI cancellation and PR path-filter correction — 12 Dec 2026

A docs-only commit can still retrigger workflows for this PR because GitHub evaluates path filters against the PR's overall changed-file set, which still includes frontend/backend source changes. The earlier assumption that docs-only commits would not start or cancel CI was incorrect. Frontend run [48938633184](https://github.com/TheSumitNain/school-management-system/actions/runs/48938633184) was cancelled during Playwright after build and Chromium setup passed. Runs [48940200251](https://github.com/TheSumitNain/school-management-system/actions/runs/48940200251) (Frontend) and [48940200272](https://github.com/TheSumitNain/school-management-system/actions/runs/48940200272) were observed on pre-correction head `a4d3e9b130f22538c058462750037585dbfdcab4`; this correction itself changes the PR head, so only the newly triggered current-head runs can establish final CI status. Avoid further documentation commits while those runs execute.


## Focused browser failure correction — 12 Dec 2026

- Inspected completed Playwright job logs and isolated the only Staff Substitution failure: the assignment/replacement/cancellation workflow expected the *total* lesson-options request count to equal 1, but the page legitimately issued 3 reads including initial/unfiltered lookup activity. The test already separately proves exactly one debounced `search=Mathematics&page_size=50` lookup.
- Corrected the test to capture the settled lesson lookup count immediately after selecting the lesson, then assert create, replace and cancel do not increase that baseline. This preserves the intended no-refetch regression without incorrectly constraining initial page-load reads.
- Run [48957256715](https://github.com/TheSumitNain/school-management-system/actions/runs/48957256715) completed with 222 passed and 26 failed. The only Staff Substitution failure was this assertion; other substitution tests in the same run passed. The remaining 25 failures are outside the Staff Substitution page and are not silently reclassified as substitution defects.
- Backend run [48957256712](https://github.com/TheSumitNain/school-management-system/actions/runs/48957256712) is PASS on the pre-batch head. This batch changes one E2E assertion and documentation; a new frontend run is required to verify the fix.
- Production DB-role provisioning remains BLOCKED / NOT APPROVED; authenticated School Admin acceptance and local Windows focused validation remain OPEN. PR #8 remains Draft.


## School-local fixture date batch — 12 Dec 2026

- The V60 workflow, V61 slot concurrency, V72/V94 leave races, assignment lifecycle concurrency and timetable-period concurrency fixtures previously used fixed IST offsets; some also used session `CURRENT_DATE` for academic-year bounds. The tenant-isolation fixture also used a fixed IST calculation for a foreign school configured to Asia/Kolkata.
- A shared `integrationSchoolCalendarDateAt` helper now derives dates from the configured school calendar for those fixtures; academic-year bounds use the same school-local date as a bound parameter. The foreign-tenant fixture now configures `America/Los_Angeles` and calculates its Monday from that separate tenant calendar. This is a test-fixture correction; no production behavior or grants change.
- Backend contract updated to document the shared school-calendar fixture helper and correct the earlier stale V112 note: behavioral rejection of `users.status='disabled'` during a future active substitution is already covered.
- Backend CI [48958969120](https://github.com/TheSumitNain/school-management-system/actions/runs/48958969120) passed on parent `b76e7605`. The school-calendar fixture changes require a new backend integration run.
- Frontend Playwright [48958969117](https://github.com/TheSumitNain/school-management-system/actions/runs/48958969117) was still in progress when this checkpoint was prepared; do not infer its outcome.
- Production role provisioning remains **NOT APPROVED / BLOCKED**; authenticated School Admin live acceptance and local Windows focused validation remain **OPEN**. PR #8 remains Draft.


## School-calendar CI and replacement lookup trace — 12 Dec 2026

- Backend PR run [48960687351](https://github.com/TheSumitNain/school-management-system/actions/runs/48960687351) and push run [48960682560](https://github.com/TheSumitNain/school-management-system/actions/runs/48960682560) both completed **PASS** on `8dfaa802`, including migration-owner/runtime-role separation, migrations, restricted-runtime privilege audit, PostgreSQL integration tests and `go vet`.
- Frontend run [48960687382](https://github.com/TheSumitNain/school-management-system/actions/runs/48960687382) completed with **222 passed / 26 failed**. Build and Chromium setup passed. The Staff Substitution failure is the create/replace/cancel lifecycle test; eight other substitution scenarios passed.
- Artifact [16611327878](https://github.com/TheSumitNain/school-management-system/actions/runs/48960687382/artifacts/16611327878) was inspected. Its trace shows replacement opening issues two GETs for exact timetable entry `81`: first with the previous `search=Mathematics`, then with `search=` after debounce settles. Clearing the search on replacement is intentional; the stale-debounce query is redundant. The UI correction uses an empty query immediately when `replaceTarget` exists, and the E2E now asserts exactly one exact-entry lookup while still prohibiting mutation-triggered lesson-list refetches.
- The other 25 failures are outside Staff Substitution and are not counted as defects in this page. Full browser acceptance remains open until a fresh full run passes.
- Production provisioning remains **BLOCKED / NOT APPROVED**; authenticated School Admin acceptance and local Windows focused validation remain **OPEN**. PR #8 remains Draft.


## Windows evidence documentation batch — 12 Dec 2026

- Reconciled the gate matrix and current decision with completed CI on docs checkpoint `32ec2704`: backend [48969856963](https://github.com/TheSumitNain/school-management-system/actions/runs/48969856963) **PASS**; frontend [48969857038](https://github.com/TheSumitNain/school-management-system/actions/runs/48969857038) **FAILED, 223 passed / 25 failed** (build and Chromium passed).
- Added the supplied Windows command output as a separate, unpinned local evidence record because the terminal log did not contain the local Git SHA. It records typecheck/build pass, Go test cleanup error, and Playwright **99 passed / 65 failed**, including nine substitution-related scenarios requiring trace review.
- Updated the completion specification with the same local validation checkpoint and explicit non-attribution of root cause.
- Documentation commits in this batch: ledger `9fe4c0f49e4209d7a172dd0e3d46b058adec511d`; completion specification `ccc7a3998938648213bdac3708ad60f96da0d9c2`. Both are documentation-only. The second commit is the last recorded commit from this batch; confirm the branch/PR head before any further write.
- No application code, tests, migrations, database grants, deployment settings or PR state changed. No release gate was closed. PR #8 remains Draft.


## Exact PR-head CI refresh — 12 Dec 2026

- Verified PR #8 remains open and Draft; its head SHA and `feature/academic-assignment-lifecycle` branch head both equal `764754f47c50e384d0f67644cfef58963eccdd58`.
- Backend PR workflow [48973619252](https://github.com/TheSumitNain/school-management-system/actions/runs/48973619252) completed **PASS** on that exact head. Disposable migration-owner/runtime-role provisioning, role separation, complete migrations, restricted-runtime privilege audit, protected-object ownership checks, PostgreSQL integration tests and `go vet` all passed.
- Frontend PR workflow [48973619266](https://github.com/TheSumitNain/school-management-system/actions/runs/48973619266) is still **IN PROGRESS**. TypeScript/Vite production build and Chromium installation passed; Playwright browser acceptance is running. No frontend or substitution E2E outcome is claimed until the workflow completes.
- This refresh changes documentation only. It does not change application source, tests, migrations, DB grants, deployment configuration or PR state. The local Windows 99/65 result and nine substitution-related failures remain separate, unclassified evidence because the supplied log omitted its source SHA and trace files.


## Local failure-pattern triage — 12 Dec 2026

- Read the uploaded Windows terminal log's detailed failure sections. The export pagination test never sees `Showing 1–50 of 51`; the failed-export test sees a disabled `Export all CSV` button; assignment and stale-candidate tests time out on a disabled `Assign substitute` button; history/filter tests do not observe their expected list/filter requests; the completed-cover row is absent; the uncovered decision confirmation closes but the expected `Uncovered` result is absent.
- The current branch fixture's `staffUser` includes `school_timezone: "Asia/Kolkata"` and `school_timezone_configured: true`, with `timezoneConfigured=true` by default. Commit `b98108c` made this exact contract correction; `d300f56f` is 200 commits ahead of that fixture commit. The local test log's file line numbers also differ from the current branch file, and the local SHA is absent.
- **Working hypothesis only:** the local checkout may predate the auth-fixture correction, which would leave the school date unresolved and disable date-dependent substitution history/form actions. This hypothesis is consistent with the failure cluster but is not confirmed by the terminal log alone. No app code or test assertions were changed. Next evidence required: `git rev-parse HEAD` from the local checkout and the referenced `error-context.md` / `trace.zip` for one history failure plus one assignment failure. If local HEAD is before `b98108c`, sync to the branch before rerunning; if it is at/after `b98108c`, inspect the traces for a different cause.


## Local checkout ancestry confirmation — 12 Dec 2026

- User supplied `git rev-parse HEAD`: `b7d9dc222df1faabedf3b4aa8c014a5cd1a6ea7f`.
- GitHub ancestry comparison confirms `b7d9dc2` is an ancestor of fixture correction `b98108c` (**467 commits behind**) and application source `d300f56f` (**667 commits behind**). This is a stale local checkout, not the current PR source.
- Consequently the earlier local Windows Playwright result (99 passed / 65 failed) is not valid evidence of defects in current PR code. Do not spend time patching or rerunning the old tree. First sync the local branch to the intended remote PR branch, then rerun only the focused Staff Substitution suite against the current source; inspect failures only if they reproduce.
- The trace ZIP was subsequently attached and inspected; see the **Trace archive inspection** section below. This supersedes the earlier statement that trace content was unavailable.


## Trace archive inspection — 12 Dec 2026

- Inspected the user's uploaded `staff-substitution-triage.zip`. It contains two Playwright trace archives:
  1. `history exports every matching page` (trace archive with 40 entries).
  2. `assigns a dated cover, validates the timetable weekday and retains cancellation history` (trace archive with 222 entries).
- Both traces were recorded against the same stale local app at `http://127.0.0.1:4173`, with Chromium 141 on Windows. Both `/api/auth/me` mocked responses contain the legacy fields `timezone: "Asia/Kolkata"` and `timezone_configured: true`; they do **not** contain the current contract fields `school_timezone` and `school_timezone_configured`.
- In the dated-cover trace, the rendered page explicitly displays: **“Timezone is unresolved. Select a manual date range to view history; active/completed status and cancellation actions remain unavailable until the school timezone is configured.”** The history panel also reports **“Select both a From date and a To date.”** This directly confirms that the old fixture contract leaves the UI in the unresolved-timezone state.
- In that same trace, the uncovered-history request is answered with a mocked **404**, while the dated substitution list request is mocked as **200**. The assignment form's submit button remains disabled; the candidate selector still shows **“Select eligible substitute”** in the captured snapshot. These observations are consistent with the stale fixture/test setup and do not establish a defect in current application source.
- In the history-export trace, the test fails waiting for `Showing 1–50 of 51`; its recorded `/api/auth/me` response likewise uses the legacy timezone property names. The captured request log contains only auth refresh/login/me calls, with no substitution-history request. The page therefore never reaches the expected date-filtered history state.
- **Triage conclusion:** the two supplied traces positively confirm the stale `/auth/me` fixture contract and unresolved school-timezone UI state in the old local checkout. This explains the missing history pagination and disabled date-dependent controls in these two traces. It does **not** prove that every one of the nine local substitution failures has the same cause, and it is not evidence of a current-PR regression. Do not change current application code or weaken E2E assertions based on these stale traces.
- The corrective fixture contract is already present in commit [`b98108c`](https://github.com/TheSumitNain/school-management-system/commit/b98108c8b35178b4cea46352a5856f87a86c24e6), which is 467 commits ahead of local SHA `b7d9dc2` and an ancestor of current application source `d300f56f`.
- Current PR #8 head and branch head were checked at `7a4fdaeb61bf931ec7296e0a4cb22a39c0d19608`; PR remains open/Draft. Backend CI [48974451184](https://github.com/TheSumitNain/school-management-system/actions/runs/48974451184) is **PASS** on that exact head. Frontend CI [48974451186](https://github.com/TheSumitNain/school-management-system/actions/runs/48974451186) is **IN PROGRESS**; no browser pass is claimed.
- No application source, test, migration, database grant, deployment setting or PR state was changed in this triage batch. This batch updates evidence only. Next local action is to inspect `git status --short --branch`, fetch the remote branch and compare local/remote HEAD before any sync; do not reset or discard uncommitted work. After a clean sync, run only the focused Staff Substitution tests against current source.


## Current PR-head CI and substitution browser evidence — 12 Dec 2026

- User fast-forwarded the local Windows branch to `324117e74e039411afcb3b2a84ae4408be80be4b` (the PR head). All five pre-existing untracked items were preserved; no reset/clean operation was used.
- Backend CI [48974903986](https://github.com/TheSumitNain/school-management-system/actions/runs/48974903986) **PASS** on exact PR head `324117e74e039411afcb3b2a84ae4408be80be4b`. The job confirms disposable migration owner/runtime role separation, migrations, restricted-runtime privilege audit, protected-object ownership, PostgreSQL integration and `go vet` all completed successfully.
- Frontend CI [48974903963](https://github.com/TheSumitNain/school-management-system/actions/runs/48974903963) **FAILED** after TypeScript/Vite build and Chromium setup passed; Playwright result was **223 passed / 25 failed**. The 25 failed test names contain no Staff Substitution functional test.
- Direct inspection of the Playwright job log confirms successful current-head runs for substitution history export/pagination, filtered CSV export, failed-later-page export safety, malformed CSV metadata, spreadsheet-formula neutralization, empty-history export state, read-only history permission, unresolved-timezone history state, dated cover assignment/cancellation history, partial-leave eligibility, obsolete candidate request cancellation, candidate availability races, stale candidate clearing, history page clamping, staff-filter reset, tab filter persistence, completed coverage visibility, no-eligible-substitute explanation, uncovered-history filter reset, debounced staff lookup, history pagination refresh and CSV cancellation/locking on tab changes. These are log-observed passes, not a claim that every possible product behavior was exhaustively tested.
- The shared `staff-responsive.spec.ts` test runs through the Substitution tab before it fails later at the Holiday row content assertion (`staff-responsive.spec.ts:174`). Its Substitution workspace/panel fit assertions pass at widths 320, 360, 390, 768, 1024, 1270 and 1440px. Because the Holiday row assertion fails before the final landscape block, Staff Substitution landscape fit remains unverified.
- The frontend failure list also includes Academic Assignments, Attendance, Leave/Reports, Student Management, Teacher Assignments, Timetable and Workspace responsive scenarios. Do not change Staff Substitution source or weaken its assertions based on those unrelated failures without a reproduced causal link.
- Detailed behavior/traceability spec updated in commit `7a0bff7aed0e02d6952af03dce00f1942fdcbbe7` with the same current-head browser evidence.
- No application source, test, migration, DB grant, deployment setting or PR state changed in this evidence refresh. PR #8 remains Draft. Remaining gates: full browser acceptance, Staff Substitution landscape acceptance, current-source local focused validation, production DB-role provisioning evidence, and authenticated School Admin live acceptance.


## Current Windows focused Staff Substitution acceptance — 12 Dec 2026

- User confirmed successful fast-forward from `324117e7` to exact PR head `19f8369c43b7a1758b4493b84a5813bb0b524d34`. The merge changed only the two Staff Substitution status/spec documents; all pre-existing untracked items remained preserved.
- Exact command run from `frontend`:
  ```cmd
  npm run test:e2e -- e2e/staff-management.spec.ts e2e/staff-substitution-timetable.spec.ts --grep "substitution|substitute|uncovered"
  ```
- Result: **26 passed / 26, 0 failed**, two workers, 1.8 minutes. Includes the teacher timetable dated substitute-cover scenario and the substitution history/export/permission/timezone/dated assignment/cancellation/leave eligibility/candidate race/debounce/pagination/uncovered-history scenarios.
- This closes the focused local Windows Staff Substitution functional E2E gate. It does not establish full frontend-suite acceptance, landscape responsive acceptance, full backend Go test cleanliness, production role provisioning or authenticated School Admin live acceptance.
- Backend CI [48977128388](https://github.com/TheSumitNain/school-management-system/actions/runs/48977128388) passed on exact head `19f8369c`. Frontend CI [48977128431](https://github.com/TheSumitNain/school-management-system/actions/runs/48977128431) has passed build/Chromium setup and is running the full Playwright suite; do not record a pass until it completes.


## PR-head and responsive-gate correction — 12 Dec 2026

- Re-verified PR #8 directly: open, Draft, base `work`, current PR/documentation head `9cf3dcbd1be084338a53a19a2df056f83b7fe578`. Application source remains `d300f56f01bb70e610920eaadab656b81d071c8c`; the PR commits after that source checkpoint are documentation-only.
- Current backend run [48977514431](https://github.com/TheSumitNain/school-management-system/actions/runs/48977514431) and frontend run [48977514423](https://github.com/TheSumitNain/school-management-system/actions/runs/48977514423) are in progress on exact head `9cf3dcbd`. Backend migration-owner/runtime-role setup, migrations, restricted-runtime privilege audit and protected-object ownership steps passed; PostgreSQL integration is still running and `go vet` is pending. Frontend build and Chromium setup passed; Playwright is still running.
- Prior frontend run [48977128431](https://github.com/TheSumitNain/school-management-system/actions/runs/48977128431) was cancelled during its Playwright step. It must not be reported as in progress or passed.
- Reviewed `frontend/e2e/staff-responsive.spec.ts`: substitution tab and its workspace/history panels are checked at 320, 360, 390, 768, 1024, 1270 and 1440px before the Leave/Holiday step. The landscape loop (including 844×390 and 1024×768 substitution checks) occurs only after a Holiday row assertion. The prior shared responsive run failed at the Holiday assertion, so the substitution landscape checks were never executed. This is a test-order/isolation gap, not evidence of a substitution layout defect.
- Focused local Windows substitution Playwright result remains 26/26 PASS on local SHA `19f8369c`; no repeat run was made. Production DB-role provisioning and authenticated School Admin live acceptance remain external/open gates. PR #8 remains Draft.
- This batch changes documentation only. No application code, test code, migrations, DB grants, deployment configuration or PR state was changed.


## Documentation-head reconciliation — 12 Dec 2026

- The current-status ledger and completion spec have been updated in a documentation-only sequence. Latest known PR/documentation head before this ledger write: `d1caf207a1cb3af532d6d265a21f0f421652220a`; application source remains `d300f56f01bb70e610920eaadab656b81d071c8c`.
- Workflows [48977514431](https://github.com/TheSumitNain/school-management-system/actions/runs/48977514431) (backend) and [48977514423](https://github.com/TheSumitNain/school-management-system/actions/runs/48977514423) (frontend) were triggered on documentation head `9cf3dcbd` and test the same application source. Later docs-only commits do not create fresh test evidence; the run status must be rechecked before any pass/fail claim.
- This is documentation-only; no application or test source, migration, DB grant, deployment configuration or PR state changed. PR #8 remains Draft.


## Final CI cancellation reconciliation — 12 Dec 2026

- Rechecked jobs for backend [48977514431](https://github.com/TheSumitNain/school-management-system/actions/runs/48977514431) and frontend [48977514423](https://github.com/TheSumitNain/school-management-system/actions/runs/48977514423). Both workflows ended **CANCELLED** overall.
- Backend migration-owner/runtime-role setup, migrations, restricted-runtime privilege audit, protected-object ownership, PostgreSQL integration test step and `go vet` step completed successfully before the overall cancellation. This is strong step-level evidence, but not a complete workflow PASS.
- Frontend TypeScript/Vite build and Chromium setup passed; Playwright was cancelled. Full browser-suite acceptance remains open.
- The current documentation sequence before this ledger write reached `471c9ece8f358ab8a6af6855eefac0551f819116`; application source remains `d300f56f01bb70e610920eaadab656b81d071c8c`. All changes in this sequence are documentation-only.
- PR #8 remains open and Draft. Focused local Staff Substitution Playwright remains 26/26 PASS on local source `19f8369c`; landscape, full browser suite, production role provisioning and authenticated admin live acceptance remain open.

- This ledger reconciliation itself was committed as `de40c3a1102904779118cc3b77a0bb0bedf52074`; no application source changed.


## Isolated responsive test implementation batch — 12 Dec 2026

- Added `frontend/e2e/staff-substitution-responsive.spec.ts` so the Staff Substitution landscape assertions no longer depend on reaching the landscape section after the shared Leave/Holiday fixture path.
- It exercises the existing seven widths (320, 360, 390, 768, 1024, 1270, 1440px), then independent 844×390 landscape-phone and 1024×768 landscape-tablet checks for page overflow, substitution workspace fit and history-panel fit.
- Commits: initial isolated test `3acec05ff0c2c1c545b2aa2c69ed1a4f4015693f`; small follow-up `c5796860f1f71c066bef24e2901e646290938c95`; completion spec updated in `0f608f3ec1ff680b9e9a19cd15decacaa420f777`.
- **Validation is pending.** The new Playwright spec has not been run in this batch. Do not count it as a pass until the exact command `npm run test:e2e -- e2e/staff-substitution-responsive.spec.ts` completes successfully from `frontend`.
- Existing focused Staff Substitution functional E2E remains 26/26 PASS on the user's local source SHA `19f8369c`; this is separate from the newly added responsive test. Current application source checkpoint remains `d300f56f01bb70e610920eaadab656b81d071c8c`; the new test is test-only. PR #8 remains Draft.

- The current-status ledger update that records this test-only batch is commit `d5219779845ac3bb9a468e271cd9ae840ca02df6`; application source remains `d300f56f01bb70e610920eaadab656b81d071c8c`.


## Local isolated responsive acceptance — 12 Dec 2026

- User synced the Windows checkout from `19f8369c` to `b5b3dec8` with a fast-forward; three files arrived: current-status ledger, completion spec and new `frontend/e2e/staff-substitution-responsive.spec.ts`.
- Exact command from `frontend`: `npm run test:e2e -- e2e/staff-substitution-responsive.spec.ts`.
- Result: **1 passed / 1, 0 failed**; test duration **8.0s**, total Playwright duration **13.1s**.
- Coverage: the existing seven viewport widths (320, 360, 390, 768, 1024, 1270, 1440px), plus 844×390 landscape phone and 1024×768 landscape tablet; page-level overflow, substitution workspace fit and history-panel fit.
- This closes the isolated Staff Substitution responsive/landscape acceptance gate on the user's current local checkout. It does not close the full browser suite, production DB-role provisioning or authenticated School Admin live acceptance.
- Current local branch was synced to `b5b3dec8698e3cad77d9f92c1480c8a1cccb0dcc` before the test. No application source was modified by this validation.


## Authoritative local responsive PASS update — 12 Dec 2026

This section supersedes older statements in historical checkpoint/gate-matrix text that say the substitution landscape gate is pending or unexecuted.

- User fast-forwarded local Windows branch to `b5b3dec8698e3cad77d9f92c1480c8a1cccb0dcc` and ran `npm run test:e2e -- e2e/staff-substitution-responsive.spec.ts` from `frontend`.
- **Result: 1 passed, 0 failed; 8.0s test duration; 13.1s total.**
- The isolated test covers seven standard widths (320, 360, 390, 768, 1024, 1270, 1440px), 844×390 landscape phone and 1024×768 landscape tablet. It checks document horizontal overflow, substitution workspace fit and history panel fit.
- The dedicated responsive/landscape gate is now **CLOSED — PASS locally**. The prior shared responsive test's Holiday assertion no longer blocks this isolated acceptance path.
- Focused substitution functional E2E remains **26/26 PASS** from the previously reported local run. Full frontend browser-suite acceptance, production DB-role provisioning and authenticated School Admin live acceptance remain open. PR #8 remains open and Draft.
- The completion spec's matching result update is committed in `cb48b5c2ae88fc3e90a89ad67cbf1aaabe03bdd7`. This current-status write is documentation-only; application source remains `d300f56f01bb70e610920eaadab656b81d071c8c`.

- This ledger now reflects the user's local responsive acceptance result and latest known documentation head. It remains a documentation-only update; application source remains `d300f56f01bb70e610920eaadab656b81d071c8c`.


## Historical CI reconciliation — 12 Dec 2026, ff21f891 (superseded by 469b469b)

- PR #8 remains open and Draft at exact head ff21f891ff9b59c69b9c543e6e9fcf8121735de0; application source remains d300f56f01bb70e610920eaadab656b81d071c8c. This reconciliation is documentation-only.
- Backend PR workflow [48978514885](https://github.com/TheSumitNain/school-management-system/actions/runs/48978514885) completed PASS on the exact PR head. Migration-owner/runtime-role separation, migrations, restricted-runtime privilege audit, protected-object ownership, PostgreSQL integration tests and go vet passed.
- Frontend PR workflow [48978514881](https://github.com/TheSumitNain/school-management-system/actions/runs/48978514881) completed with 224 passed / 25 failed. Build and Chromium setup passed; full browser-suite acceptance remains open.
- Every dedicated Staff Substitution functional scenario reported in the job log passed, including dated assignment/cancellation, leave eligibility, candidate availability races, history pagination/filtering, uncovered handling and CSV export protections. The dedicated e2e/staff-substitution-responsive.spec.ts also passed in CI, covering seven standard widths plus 844x390 phone landscape and 1024x768 tablet landscape.
- The shared e2e/staff-responsive.spec.ts failed later on a Leave/Holiday assertion. This does not overturn the independent substitution responsive pass. Do not patch Staff Substitution without a reproduced substitution-specific defect.
- Diagnostics were uploaded as artifact [16619421726](https://github.com/TheSumitNain/school-management-system/actions/runs/48978514881/artifacts/16619421726). The 25-failure full-suite gate remains open.
- Production DB-role provisioning remains BLOCKED / NOT APPROVED pending deployment-owner artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains open. PR #8 stays Draft.


## Historical CI reconciliation — 12 Dec 2026, `469b469b` (superseded by the responsive-fixture update)

- PR #8 and `feature/academic-assignment-lifecycle` are aligned at exact head `469b469b8c6f05cc6279949a82de7a21242c316d`; PR remains open and Draft. Application source checkpoint remains `d300f56f01bb70e610920eaadab656b81d071c8c`; the head update is documentation-only.
- Backend PR workflow [48980413764](https://github.com/TheSumitNain/school-management-system/actions/runs/48980413764) completed **PASS** on the exact PR head. Migration-owner/runtime-role separation, migrations, restricted-runtime privilege audit, protected-object ownership, PostgreSQL integration and `go vet` passed. This is disposable-CI evidence only, not production provisioning approval.
- Frontend PR workflow [48980413782](https://github.com/TheSumitNain/school-management-system/actions/runs/48980413782) completed **FAILED** on the exact PR head. TypeScript/Vite build and Chromium setup passed; full Playwright completed **223 passed / 25 failed / 1 flaky** in 18.0 minutes.
- Every Staff Substitution-named test in the full browser log passed: dedicated admin responsive/landscape, teacher-owned substitution timetable, dated assignment/cancellation, leave eligibility, stale-candidate races, history pagination/filtering, uncovered history and CSV export protections. No Staff Substitution-specific Playwright failure is present in this run.
- The shared `staff-responsive.spec.ts` failed while the page snapshot was on the Leave tab, before Substitutions was selected. This failure does not test or overturn the isolated Substitution responsive PASS. Other failures are in Platform Admin, Academic Assignments, Attendance, Staff Reports/Leave, Student Management, Teacher Assignments, Timetable and Workspace flows; the single flaky test is Staff experience form date-picker focus.
- Diagnostics artifact: [16620475524](https://github.com/TheSumitNain/school-management-system/actions/runs/48980413782/artifacts/16620475524). Full frontend-suite acceptance remains **OPEN**; do not change Staff Substitution source for failures outside its test paths.
- Existing local focused functional Playwright remains **26/26 PASS** on source `19f8369c43b7a1758b4493b84a5813bb0b524d34`; isolated responsive/landscape remains **1/1 PASS** on the synced `b5b3dec8698e3cad77d9f92c1480c8a1cccb0dcc` checkout. These local focused results do not substitute for full-suite CI.
- Production DB-role provisioning remains **BLOCKED / NOT APPROVED** pending the deployment owner's actual provisioning artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains **OPEN**. No production grants, secrets or database settings were changed. PR #8 stays Draft.


## Responsive acceptance fixture enhancement — 12 Dec 2026

- The prior isolated responsive spec passed with empty substitution and uncovered history lists. Audit found this proved container fit but did not exercise populated history cards or their action controls.
- Strengthened `frontend/e2e/staff-substitution-responsive.spec.ts` with one dated active cover and one open uncovered decision. Fixture text deliberately includes long class/section/subject labels, teacher names, room names and reasons; cover date is derived from the school's Asia/Kolkata local date so it remains inside the default current-month filter.
- At each standard viewport and both landscape orientations, the spec now asserts both history records, each record's details area, the overall workspace and panels fit without horizontal overflow. Active-cover Replace/Cancel controls are present in the populated record.
- This is a test-only enhancement; application runtime source remains `d300f56f01bb70e610920eaadab656b81d071c8c`. The previous current-head frontend run [48982704209](https://github.com/TheSumitNain/school-management-system/actions/runs/48982704209) was cancelled while Playwright was executing because the test file changed. Its build/Chromium steps had passed; no test result is claimed. The new branch head requires fresh backend/frontend CI.
- Production provisioning and authenticated School Admin live acceptance remain open. PR #8 remains Draft.


## Current PR-head reconciliation — 12 Dec 2026, `23a95aa8`

- This checkpoint supersedes the stale opening summary and gate matrix above older run IDs/heads. PR #8 remains open and Draft at `23a95aa8cb4469292400d36933b30835a00e4878`.
- Backend PR workflow [48983997591](https://github.com/TheSumitNain/school-management-system/actions/runs/48983997591) completed PASS on the exact current PR head.
- Frontend PR workflow [48983997605](https://github.com/TheSumitNain/school-management-system/actions/runs/48983997605) passed TypeScript/Vite build and Chromium installation; Playwright was still running at the time of this documentation update. No browser conclusion is inferred.
- The nine commits after the last reported local checkout `b5b3dec8698e3cad77d9f92c1480c8a1cccb0dcc` affect `frontend/e2e/staff-substitution-responsive.spec.ts` and Staff Substitution documentation only. Application runtime source remains `d300f56f01bb70e610920eaadab656b81d071c8c`.
- The strengthened responsive fixture now contains populated active-cover and uncovered-history records with long text and record/action fit assertions. Its current-head CI execution is part of the in-progress Playwright job; the earlier local 1/1 PASS predates this enhancement.
- Production provisioning remains BLOCKED / NOT APPROVED; authenticated School Admin live acceptance remains OPEN. No production grants, secrets or database settings were changed. PR #8 stays Draft.


## Documentation-head and CI evidence boundary — 12 Dec 2026, `344dbc32`

- Current PR/documentation head is `344dbc32439ec8813efa60a3f1a35a6645dfb3cf`. The two commits after CI-tested code head `23a95aa8cb4469292400d36933b30835a00e4878` update only the Staff Substitution current-status ledger and completion specification; they do not change application runtime or E2E test source.
- Backend run [48983997591](https://github.com/TheSumitNain/school-management-system/actions/runs/48983997591) passed on exact tested code head `23a95aa8`.
- Frontend run [48983997605](https://github.com/TheSumitNain/school-management-system/actions/runs/48983997605) passed build and Chromium installation; Playwright remained in progress at the last check on tested code head `23a95aa8`. The documentation-only commits do not alter the test inputs. No full-suite result is claimed until the run completes.
- PR #8 remains Draft. Production DB-role provisioning remains BLOCKED / NOT APPROVED, and authenticated School Admin live acceptance remains OPEN.

## Current-head verification and local responsive result — 12 Dec 2026, code/test head `76b02aad`

- User fetched `origin/feature/academic-assignment-lifecycle` and fast-forwarded local checkout to `76b02aad9ae068269eaabf5e53cb82eb2fe834a0`. The merge changed only Staff Substitution documentation and `frontend/e2e/staff-substitution-responsive.spec.ts`; no application runtime source changed.
- Local command `npm run test:e2e -- e2e/staff-substitution-responsive.spec.ts` completed **1 passed (13.6s)**. Test: “Staff Substitution remains usable in phone and tablet landscape” (8.3s). This validates the populated cover/uncovered fixture and responsive layout locally at the updated test head. Do not repeat unchanged.
- Backend PR CI [48986172332](https://github.com/TheSumitNain/school-management-system/actions/runs/48986172332) passed on exact code/test head `76b02aad`.
- Frontend PR CI [48986172195](https://github.com/TheSumitNain/school-management-system/actions/runs/48986172195) completed build/Chromium successfully and Playwright **223 passed / 26 failed**. All Staff Substitution-named scenarios in the log passed, including enhanced responsive, dated cover lifecycle, replacement stale-candidate handling, history pagination/filtering, uncovered decisions and CSV export. The 26 failures are in other feature/shared suites; see artifact [16621914699](https://github.com/TheSumitNain/school-management-system/actions/runs/48986172195/artifacts/16621914699). Full repository browser acceptance remains OPEN.
- Production DB-role provisioning remains **BLOCKED / NOT APPROVED** pending deployment-owner evidence and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains **OPEN**. PR #8 remains Draft.


## Latest documentation-head CI result — 12 Dec 2026, PR head `c8f25496`

- PR #8 remains open and Draft at documentation head `c8f254963a5e20fa6f70febb1096f6bd77d80f34`. Application runtime source remains `d300f56f01bb70e610920eaadab656b81d071c8c`; the CI-tested E2E/application code head remains `76b02aad9ae068269eaabf5e53cb82eb2fe834a0`. The intervening commits are documentation-only; do not attribute the run to a changed runtime/test source.
- Backend PR workflow [48989020407](https://github.com/TheSumitNain/school-management-system/actions/runs/48989020407) completed **PASS**. Frontend PR workflow [48989020417](https://github.com/TheSumitNain/school-management-system/actions/runs/48989020417) completed **FAIL**: TypeScript/Vite build and Chromium setup passed; Playwright completed **223 passed / 26 failed** in 17.0 minutes. Diagnostics: [artifact 16623961140](https://github.com/TheSumitNain/school-management-system/actions/runs/48989020417/artifacts/16623961140).
- The 26 failed tests are in Platform Admin onboarding, Academic Assignments/Staff Management attendance, staff reports/responsive, Student Management, Teacher Assignments, Timetable retry and workspace-responsive suites. **No `staff-substitution`-named test appears in the failure list.** This confirms no substitution-specific failure in this run; it does not close the full browser-suite gate. Do not patch Staff Substitution based on failures in other feature suites.
- Local Windows focused responsive validation is **COMPLETE** for the current populated fixture: user-reported 1/1 PASS (13.6s) on code/test head `76b02aad`, including phone/tablet landscape. It is no longer grouped with authenticated School Admin live acceptance in the checklist.
- Production DB-role provisioning remains **BLOCKED / NOT APPROVED** pending deployment-owner artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains **OPEN**. Full browser acceptance remains **OPEN**. No production grants, secrets or DB settings changed. PR #8 remains Draft.


## Current branch and CI reconciliation — 12 Dec 2026, `bd6c3819`

- Verified branch and PR #8 head: `bd6c3819cb8b46f4e3284e9f8f2dd99974b766c9`; PR remains open and Draft.
- Compared `76b02aad` to `bd6c3819`: nine commits ahead. Five are Staff Substitution documentation reconciliations; four are E2E fixture/selector corrections in other feature areas. The Staff Management spec diff is limited to the Academic Assignments teacher selector. No Staff Substitution runtime source or dedicated `staff-substitution-responsive.spec.ts` file changed in this range.
- Backend PR CI [48993131150](https://github.com/TheSumitNain/school-management-system/actions/runs/48993131150) completed **PASS** on exact head `bd6c3819`.
- Frontend PR CI [48993131111](https://github.com/TheSumitNain/school-management-system/actions/runs/48993131111) completed **FAIL** overall after build/Chromium passed; Playwright recorded **237 passed / 11 failed / 1 flaky**. Artifact [16625400885](https://github.com/TheSumitNain/school-management-system/actions/runs/48993131111/artifacts/16625400885).
- All logged Staff Substitution scenarios passed in this run: populated responsive/landscape, teacher-owned dated cover visibility, cover create/cancel, partially-cancelled leave eligibility, obsolete candidate request cancellation, replacement stale-candidate recovery, no-eligible-candidate explanation and CSV export safeguards. The shared `staff-responsive.spec.ts` failure is not a dedicated substitution test failure; do not change substitution source without a reproduced substitution-specific defect.
- Full repository Playwright remains **OPEN** because failures/flaky tests remain in Platform Admin, shared Staff responsive, Attendance, Student Management, Teacher Assignments and Timetable conflict preview. This run does not close the full browser gate.
- Production DB-role provisioning remains **BLOCKED / NOT APPROVED** pending deployment-owner artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains **OPEN**. No production grants, secrets or database settings changed.


## Runtime grant matrix source audit — 12 Dec 2026, CI head `bd6c3819`

- Re-read Supplements 98, 99, 102 and 104, then cross-checked the actual restricted-runtime grant statements and repository SQL on branch head `bd6c3819cb8b46f4e3284e9f8f2dd99974b766c9`.
- The operation-by-operation **disposable-CI fixture matrix is already consolidated** in [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md). This batch makes that status explicit in Supplement 98 instead of leaving its earlier “must still be consolidated” sentence stale.
- Cross-checked source: `staff_substitution_runtime_role_integration_test.go`, `staff_substitution_runtime_uncovered_integration_test.go`, `staff_substitution_repository.go`, `staff_substitution_candidates.go`, and `staff_substitution_uncovered_repository.go`.
- Confirmed operation boundaries: List/Candidate use SELECT-only relation access plus the shared authorization read surface; Create uses scoped SELECT dependencies plus substitution INSERT and direct audit INSERT; Cancel uses substitution SELECT, UPDATE only on `status`, `cancelled_by_principal_id`, `cancelled_at`, `updated_at`, and direct audit INSERT; Replace combines that narrow UPDATE with substitution INSERT and two direct audit INSERT events; Mark/List Uncovered use uncovered-history SELECT and Mark additionally uses INSERT, while the V105 SECURITY DEFINER trigger appends the audit event without runtime audit INSERT.
- Confirmed trigger boundary: substitution insert may resolve an open uncovered decision through trusted trigger execution; the runtime does not receive UPDATE on uncovered history. Uncovered mark audit is also trigger-produced. Audit history remains without runtime UPDATE/DELETE/TRUNCATE; uncovered history remains without runtime UPDATE/DELETE/TRUNCATE. Trigger-only SECURITY DEFINER functions are not directly executable by the runtime role.
- Backend PR CI [48993131150](https://github.com/TheSumitNain/school-management-system/actions/runs/48993131150) passed on exact code/test head `bd6c3819`, validating the disposable runtime-role fixture. This does not approve production privileges.
- **Gate advanced:** documentation now accurately records the CI-fixture matrix as consolidated and cross-checked against current repository SQL. **Gate not closed:** production effective grants still require the actual deployment-owner provisioning artifact/procedure, full shared authorization resolver reconciliation, deployment-equivalent execution and reviewer approval. No production grants or deployment settings were changed.


## Frontend CI reconciliation — 12 Dec 2026, head `79c7e59e`

- Frontend PR workflow [48994755172](https://github.com/TheSumitNain/school-management-system/actions/runs/48994755172) completed **FAIL** on exact head `79c7e59e76bcea2ff9069c1161cf0ec46818a34f`. TypeScript/Vite production build and Chromium installation passed; Playwright completed **236 passed / 11 failed / 2 flaky**. Diagnostic artifact: [16625633571](https://github.com/TheSumitNain/school-management-system/actions/runs/48994755172/artifacts/16625633571).
- Exact Playwright log review confirms all Staff Substitution-specific scenarios passed, including dedicated `staff-substitution-responsive.spec.ts` (phone/tablet landscape), teacher-owned dated cover visibility, cover create/cancel and retained history, partially-cancelled leave eligibility, obsolete candidate request cancellation, stale-candidate recovery, timezone-unresolved history state, no-eligible-candidate explanation, uncovered-history pagination, debounced 50-row staff lookup, history filters/pagination, CSV full-page export, malformed/failed-page safeguards, formula neutralization, empty-history disabled state, read-only history permission and abort/lock behavior during CSV export. No Staff Substitution-specific failure or flaky test appears in the log.
- The 11 failures are confined to Platform Admin school onboarding, Staff Management attendance draft color/date behavior, shared Staff Management responsive navigation, Student Management, Teacher Assignments, and Timetable retry/error handling. Two flaky tests are Staff profile education/experience and Teacher Assignment preview race. Do not patch Staff Substitution based on these unrelated failures.
- Backend PR workflow [48994755158](https://github.com/TheSumitNain/school-management-system/actions/runs/48994755158) completed **PASS** on the same head. Full repository browser acceptance remains **OPEN**; the dedicated substitution browser coverage is green for this run.
- PR #8 remains open and Draft. Production DB-role provisioning remains **BLOCKED / NOT APPROVED** pending deployment-owner artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains **OPEN**. No production grants, secrets or database settings changed.


## Latest exact PR-head CI reconciliation — 12 Dec 2026, `c5da239e`

- PR #8 remains open and Draft at exact head `c5da239e024dabe38e883562d854014329dc5b64`. Application runtime source checkpoint remains `d300f56f01bb70e610920eaadab656b81d071c8c`; this checkpoint contains documentation changes only relative to the application source.
- Backend PR workflow [48995883424](https://github.com/TheSumitNain/school-management-system/actions/runs/48995883424) completed **PASS** on the exact PR head, including Go tests, PostgreSQL integration and `go vet`. This is disposable-CI evidence, not production deployment-role approval.
- Frontend PR workflow [48995883332](https://github.com/TheSumitNain/school-management-system/actions/runs/48995883332) completed **FAIL overall** on the exact PR head. TypeScript/Vite production build and Chromium installation passed; Playwright completed **237 passed / 11 failed / 1 flaky**. Diagnostic artifact: [16625269741](https://github.com/TheSumitNain/school-management-system/actions/runs/48995883332/artifacts/16625269741).
- All 11 failures are in Platform Admin, Staff Management attendance/shared responsive, Student Management, Teacher Assignments and Timetable. The one flaky test is in Teacher Assignments. No Staff Substitution-specific test appears in the failure or flaky lists; the dedicated substitution scenarios remain green in this run. Do not change Staff Substitution runtime code for unrelated failures.
- Full repository Playwright acceptance remains **OPEN**. Production DB-role provisioning remains **BLOCKED / NOT APPROVED** pending deployment-owner artifact/procedure and deployment-equivalent restricted-runtime proof. Authenticated School Admin live acceptance remains **OPEN**. No production grants, secrets or database settings changed.


## Dated coverage filter and action hierarchy — 13 Dec 2026

- Removed the informational “School-scoped and audited” pill from the page heading; the primary **Add substitution** action now occupies the right side of the heading, matching other Staff workspace Add actions. The action remains permission-gated and opens the existing shared assignment modal.
- Reordered dated-history filters so the staff search/autocomplete is the first, full-width field, followed by Start date and End date. The date controls retain the shared DatePicker and use explicit start/end labels and placeholders; the end-date picker cannot select a date earlier than the start date, and invalid ranges remain blocked by the existing range validation.
- Normalized filter control height, label typography, focus treatment, spacing and neutral surface to shared form tokens. Responsive layout stacks cleanly on mobile. Search remains debounced through the existing shared staff-search flow; no API, backend, migration, permission or persistent database changes.


## Dated coverage toolbar and compact filter row — 13 Dec 2026

- Reordered the dated-history actions so **Export all CSV** appears before **Refresh**.
- Put Search staff, Start date and End date into one three-column row at desktop widths; tablet/mobile layouts retain deliberate responsive stacking to avoid squeezed controls or horizontal overflow.
- Rebuilt the staff search control as one coherent themed field: single border/surface, aligned search icon and text, consistent control height, clear placeholder, and no nested browser input border/focus ring. Existing autocomplete, keyboard selection, debounced staff lookup and filter behavior are preserved.
- No API, backend, database, permission or migration changes.


## Dated coverage toolbar spacing and search surface — 13 Dec 2026

- Added a consistent 8px gap between Export all CSV and Refresh so the adjacent actions no longer visually collide.
- Changed the staff search control surface from the page background token to the panel surface token. The input remains transparent inside the single bordered control, matching the dated-history card surface in both light and dark themes.
- No behavior, API, backend, database, permission or migration changes.


## Staff substitution filter proportions — 13 Dec 2026

- Increased the desktop staff-search column share and reduced the minimum/fractional widths of Start date and End date. The desktop grid now allocates proportionally more space to staff search while retaining both date controls on the same row.
- Existing tablet/mobile breakpoints remain unchanged, including stacked layouts at narrow widths.
- No behavior, API, backend, database, permission or migration changes.


## Frontend CI design-token failure — 13 Dec 2026

- Investigated Frontend CI run `49128053659` for head `492fc48c905d19b5b94e83c9c0b1fea4d1cf3b42`. The job failed at `npm run check:styles`, before TypeScript, Vite build, or Playwright ran.
- Exact violation: `.staff-substitution-autocomplete-options` used `box-shadow: var(--shadow-lg, 0 8px 24px rgb(0 0 0 / 12%))`. The checker scans the complete box-shadow declaration and flags raw RGB colors even inside a `var()` fallback.
- Replaced the undeclared `--shadow-lg` fallback with the existing shared `--shadow-md` token. This preserves the shared theme-aware shadow contract and removes the literal fallback.
- No Academic Assignment/Timetable lifecycle code or backend/DB behavior was implicated. Validation will be read from the CI run triggered by this fix; the failed run itself did not reach build or browser tests.

## Frontend CI runtime and parallel browser execution — 13 Dec 2026

- Root cause of the long browser phase: the workflow ran the entire E2E suite in one job, and Playwright had `fullyParallel: false` with CI's default single worker. The suite currently contains 255 tests across 18 spec files; `staff-management.spec.ts` alone contains 180 tests. CI also retries failed tests once, which remains enabled for flake detection.
- Audited the current spec files before enabling test-level parallelism: no `beforeAll`/ `afterAll` hooks or serial describe suites were found. Each Playwright test retains its isolated browser context; file-level `test.use` settings remain scoped to their respective spec files.
- Changed Frontend CI to a separate TypeScript/Vite build gate followed by four independent Playwright shards. Each shard uses two workers and distributes individual tests (not just files), preventing the 180-test Staff Management spec from becoming one serial bottleneck. Shards run with `fail-fast: false` so all four produce diagnostics even if one shard fails.
- Each failed shard uploads its own `test-results` artifact. The one-retry policy is retained; no test is skipped or removed to make CI appear green.
- The previous single-job run [49128357462](https://github.com/TheSumitNain/school-management-system/actions/runs/49128357462) was still running its serial Playwright step when this change was prepared; its incomplete state is not a pass/fail result. The new sharded workflow is the validation gate for this change.
- Design-token fix `70c3bea6` is confirmed by the current workflow's successful `npm run build` step. Backend CI remains independent and passed on that prior head.
- No Staff Substitution runtime, API, backend, database, migration or permission behavior changed. PR #8 remains OPEN + DRAFT; persistent databases remain untouched. Full browser acceptance stays OPEN until all four shards pass.

## Playwright shard failure triage and fixture/locator corrections — 13 Dec 2026

- Current sharded run `49129927796`: production build PASS; Playwright shard 1 PASS; shards 2, 3 and 4 FAIL; Backend CI PASS. Overall Frontend CI FAIL. Failure artifacts were inspected, including screenshots, error-context snapshots and traces.
- Confirmed stale E2E selectors after the Staff Substitution toolbar/autocomplete UI update: tests still searched for the old date labels `Substitution list from/to date` and a `searchbox` role, while the rendered controls expose `Substitution history start/end date` and a `combobox`. Updated affected Staff Management and responsive tests to use the current accessible names/roles.
- Confirmed the shared `signInAndOpenStaff` API fixture omitted the GET `/school/staff-substitutions/uncovered` endpoint. This caused its generic “Unmocked E2E API request” 404, leaving uncovered history in an error state for tests that did not add their own route. Added a deterministic empty paginated response to the shared fixture; test-specific routes remain able to override it.
- Confirmed a Teacher Assignments test clicked an unscoped `Academics` button, which resolved to both the main navigation and dashboard workspace action. Scoped all such navigation actions to the named Main navigation landmark.
- Date-picker focus assertion in the experience-form retry test remains a separate flaky accessibility issue; it is not masked or weakened in this batch.
- Next validation is the new current-head Frontend CI run. No test was skipped, no retry policy changed, and no application API/backend/database behavior changed. PR #8 remains OPEN + DRAFT; production database remains untouched.


## Current-head Playwright failure reconciliation — 13 Dec 2026 (run 49131453307, head f1bcc56e)

- TypeScript/Vite production build **PASS**; Playwright shard 1 **PASS**. Shards 2, 3 and 4 failed; Frontend CI remains **FAIL** overall. The four-shard run completed its browser phase in approximately four minutes, reducing the previous single-job serial bottleneck, but does not yet satisfy the browser gate.
- Shard 2: **61 passed / 1 failed**. The remaining failure is the export-error recovery assertion at staff-management.spec.ts:4476, which still queried the staff filter as role searchbox; the actual control is the combobox already used elsewhere. This last stale selector is corrected in the follow-up test batch.
- Shard 3: **60 passed / 5 failed**. All five failures timed out waiting for the former New substitution action. The current approved page action is Add substitution (the heading action was deliberately renamed); update the affected E2E selectors to the live accessible name. No runtime behavior defect is indicated by these failures.
- Shard 4: **60 passed / 2 failed**. One failure shares the stale New substitution selector. The uncovered-history date-filter test also used an obsolete dialog name and a day-button accessible-name regex from the prior DatePicker markup. The shared DatePicker currently exposes Choose substitution history start date and full localized day labels; the test is updated to use that exact dialog name and the existing schoolDateLabel helper.
- The follow-up edits are limited to E2E selectors/assertions and this evidence log. No app runtime/API/backend/database/migration/permission changes; no tests skipped, no retries weakened. PR #8 remains OPEN + DRAFT; production DB remains untouched.
- Next validation: run Frontend CI once on the corrected head, then triage only any remaining failures from that run. The date-picker focus issue recorded earlier remains separate and must not be masked.


## Shard 3 modal-flow failure fixes — 13 Dec 2026 (run 49132199468)

- Frontend build **PASS**; Playwright shards 1, 2 and 4 **PASS**; shard 3 **FAIL (60 passed, 2 failed)**. Backend CI **PASS**. This narrowed the previous 3 failing shards to 1 failing shard after the accessible-name/role corrections.
- Failure 1 (`staff-management.spec.ts:5974`): the test queried `.app-modal` as a descendant of the element that already *is* the `.app-modal` dialog. Playwright locator descendants exclude the current element, so the assertion waited until timeout even though the modal was visible. Corrected the computed-background assertion to evaluate the dialog element itself; the `.app-modal-content` overflow assertion remains a descendant query.
- Failure 2 (`staff-management.spec.ts:6294`): the test opened the Add substitution modal and then tried to change the page-level history date filters behind its blocking backdrop. Reordered the test so it sets the history range first, verifies the record, then opens the assignment modal before continuing the replacement race. This corrects the test sequence; no application behavior was changed.
- Follow-up test-only commit: `4aceb8c4afbddf26f6badd770fb8dbde5ba053a3`. No database, migration, permission, or runtime API changes. Next step is the current-head Frontend CI result; Backend CI on the previous head passed. PR #8 remains OPEN + DRAFT, base `work`.


## Current-head shard 3 failure correction — 13 Dec 2026 (run 49132767324, head 6c90cb9c)

- Backend CI **PASS**; TypeScript/Vite production build **PASS**; Playwright shards 1, 2 and 4 **PASS**; shard 3 **FAIL (60 passed, 2 failed)**. The two failures were confirmed from the exact shard-3 job log, not inferred from the summary.
- Failure 1 (staff-management.spec.ts:6086): the dated-history test opened the Assign substitute modal, then attempted to click page-level history date filters behind the modal backdrop. The test now closes the untouched assignment dialog before changing history filters, then reopens it and restores the selected recurring lesson before continuing the cover-date flow. The shared application behavior is unchanged.
- Failure 2 (staff-management.spec.ts:6351): the availability-race test opened Add substitution immediately before clicking Replace cover on the existing history record. The modal backdrop intercepted the record action. Removed the unrelated Add substitution click; the test now opens the replacement flow directly from the record.
- Follow-up test-only commits: 5cf6da85 and 00742f03. No application runtime/API/backend/database/migration/permission changes. No production database touched. PR #8 remains OPEN + DRAFT, base work.
- Next validation: allow the current-head Frontend and Backend CI workflows to run on the corrected test head; do not rerun the prior passing shards manually.


## Corrected-head CI validation — 13 Dec 2026 (head b412236f)

- Frontend CI run 49133399825: **SUCCESS**. TypeScript/Vite production build passed and all four Playwright shards (1/4, 2/4, 3/4, 4/4) passed.
- Backend CI run 49133399835: **SUCCESS**. Go tests, PostgreSQL integration tests, and go vet passed.
- This validates the two modal/backdrop test corrections recorded above. No reruns of the passing jobs requested; no application or database changes in this validation batch.
- PR #8 remains OPEN + DRAFT with base branch work. Continue with the next still-pending Staff Substitution checklist item; do not repeat completed CI checks.

## Current-head CI validation — 14 Dec 2026 (head e57c82d6)

- Frontend CI [49196617741](https://github.com/TheSumitNain/school-management-system/actions/runs/49196617741): **SUCCESS** on exact branch head `e57c82d61fc4c6915f87147699f29fd17145fdec`. TypeScript/Vite production build **PASS**; Playwright shards 1/4, 2/4, 3/4 and 4/4 **PASS**.
- Backend PR CI [49196617724](https://github.com/TheSumitNain/school-management-system/actions/runs/49196617724): **SUCCESS**. Backend push CI [49196582037](https://github.com/TheSumitNain/school-management-system/actions/runs/49196582037): **SUCCESS**. Both completed Go tests, PostgreSQL integration and `go vet`.
- This validates the modal scroll-owner assertion correction committed in `b3bda7d1`; the test now checks vertical scrolling on `.app-modal-content`, matching the existing modal CSS contract. The associated documentation correction was committed in `e57c82d6`.
- Do not rerun these passing CI checks or change Staff Substitution runtime/test code without a new relevant defect. No production or persistent database was accessed or changed.
- Remaining release gates are manual: authenticated School Admin workflow acceptance and desktop/mobile Light/Dark visual acceptance. Production DB-role provisioning and deployment-equivalent restricted-runtime proof remain **BLOCKED** pending deployment-owner evidence and approval. PR #8 remains **OPEN + DRAFT**; do not merge or mark ready based on CI alone.


## 2026-12-15 — V115 mutex guard test correction and CI

- Backend CI [49464055393](https://github.com/TheSumitNain/school-management-system/actions/runs/49464055393) exposed a test-ordering issue, not a V115 runtime failure: the direct lifecycle UPDATE assertion ran while the create-only runtime fixture had no UPDATE grant, so PostgreSQL returned `42501` before the trigger. The test expected `55000` incorrectly.
- The current branch test keeps the create-only privilege assertion intact and checks direct lifecycle UPDATE rejection later, in the Replace phase where the runtime has only the approved lifecycle-column UPDATE grants. This exercises the V115 trigger and expects `55000`.
- Current application/test head: `68df2ba8402586ef77a7774796a1b0a711464740`. Current exact-head Backend CI [49465598796](https://github.com/TheSumitNain/school-management-system/actions/runs/49465598796) is initializing disposable containers; Frontend CI [49465598778](https://github.com/TheSumitNain/school-management-system/actions/runs/49465598778) is running the production build. Earlier attempts were cancelled before backend tests / during frontend build. Keep both gates pending until these current runs complete.
- **PENDING:** inspect those exact-head CI results, then continue the broader timetable writer/interval-lock proof recorded in the Timetable Concurrency Lock Audit. Existing Staff Substitution UI/runtime acceptance is not being repeated.
- No local or persistent database, role, grant or production setting was changed.

 
## 2026-12-15 — Schedule mutex writer matrix expansion

- The shared timetable/schedule concurrency work now has 17 real repository writer paths in `TestScheduleMutexRepositoryWriterPrefixesPostgresIntegration`, including substitution create/cancel/uncovered decision and staff leave create/decision/cancel, plus timetable period/entry, assignment and staff lifecycle writers.
- Latest code commit: `ba008905df9139e80286195b069fb2055e702a6e`. The five newly added probes are period reorder, assignment create, assignment end, leave create and leave cancellation.
- Backend CI [49465788430](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788430): migration/owner/runtime ACL preflight steps passed; PostgreSQL integration tests running; `go vet` pending.
- Frontend CI [49465788439](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788439): production build passed; Playwright shards running.
- **PENDING:** await these exact-head CI results; then continue the distinct-period-ID interval-conflict matrix. Existing Staff Substitution UI and business acceptance are not being repeated.
- No persistent/local database or role/grant change. PR #8 remains OPEN + DRAFT.

 
## 2026-12-15 — Shared schedule writer matrix CI accepted

- **Backend PASS:** [49465788430](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788430) completed full Go/PostgreSQL integration and `go vet`, including all 17 schedule writer-prefix cases.
- **Frontend PASS:** [49465788439](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788439) completed TypeScript/Vite production build and all four Playwright shards.
- Tested code head: `ba008905df9139e80286195b069fb2055e702a6e`. Later changes were documentation-only.
- No additional Staff Substitution UI or acceptance reruns are needed from this batch. The next shared timetable task is a remaining runtime DML writer inventory; timing-set interval tests depend on schema that does not yet exist.
- Production DB-role proof remains blocked on deployment-owner evidence. No local/persistent DB or role/grant was changed. PR #8 remains OPEN + DRAFT.

 
## 2026-12-15 — Runtime schedule-source privilege audit expansion

- The restricted runtime integration test now audits table-level and column-level DML on all core school/academic/timetable source relations, including timetable periods and academic-year/section/subject/class catalogs. Added in commit `e26c36ee75aa842e63184c6bc9f2cb595c93d80f`.
- Workflow-specific substitution/uncovered/audit write grants remain separately tested with their narrow privilege rules.
- Exact-head Backend push CI [49466456639](https://github.com/TheSumitNain/school-management-system/actions/runs/49466456639) is initializing; PR Backend [49466465087](https://github.com/TheSumitNain/school-management-system/actions/runs/49466465087) and Frontend [49466465086](https://github.com/TheSumitNain/school-management-system/actions/runs/49466465086) are queued/pending. Do not claim this expanded audit passed until backend integration and vet complete.
- The 17-writer matrix remains validated by Backend [49465788430](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788430) and Frontend [49465788439](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788439).
- No persistent/local database, role or grant changed. Production provisioning remains blocked on deployment-owner evidence.

 
## 2026-12-15 — Class in-charge lifecycle mutex coverage

- Shared schedule mutex review found class in-charge Create/Revoke/Replace/End were not participating in the common writer prefix, despite validating active teacher employment and mutating staff responsibility history.
- Commit `8ed1d2cc72112a719cd817ebab9bf0a73445d4b4` adds the mutex after the timezone lock in all four paths and adds four writer-prefix probes (21 total).
- Backend CI [49467132827](https://github.com/TheSumitNain/school-management-system/actions/runs/49467132827): PostgreSQL integration suite passed; `go vet` running. Frontend CI [49467132945](https://github.com/TheSumitNain/school-management-system/actions/runs/49467132945): production build passed; all four Playwright shards running. Keep the class in-charge mutex change pending until both workflows finish.
- Previous restricted runtime source DML audit is validated by Backend [49466465087](https://github.com/TheSumitNain/school-management-system/actions/runs/49466465087) and Frontend [49466465086](https://github.com/TheSumitNain/school-management-system/actions/runs/49466465086).
- No database/role/grant changed. Production provisioning remains blocked on deployment-owner evidence.

## 2026-12-15 — Timetable version metadata work remains separate from substitution UI

- Current branch work is on the Timetable page versioning/concurrency workflow, not a reopening of Staff Substitution UI/business acceptance.
- V119 provides restricted SECURITY DEFINER list/create-draft metadata functions; the Timetable page draft version manager/API client is present. Runtime receives function EXECUTE, not direct version-table DML.
- Exact-head scanner/signature corrections are in 54b162c5. Backend push [49488987301](https://github.com/TheSumitNain/school-management-system/actions/runs/49488987301), Backend PR [49488994221](https://github.com/TheSumitNain/school-management-system/actions/runs/49488994221), and Frontend PR [49488994185](https://github.com/TheSumitNain/school-management-system/actions/runs/49488994185) are running.
- No substitution UI/business acceptance was repeated. No persistent/local/production database, role or grant changed.


## 2026-12-16 — Timetable publication transaction and lock-order coverage

- Source review confirms the version publication workflow is implemented separately from Staff Substitution: the timetable UI exposes a read-only publication impact preview and a confirm-publish action; the backend re-runs impact validation inside the publication transaction rather than trusting the earlier preview.
- `backend/internal/repository/timetable_publication_writer.go` acquires the school timezone lock and shared school schedule mutex before loading publication impact, then appends the immutable publication through `publish_timetable_version(...)` in the same transaction. The transaction commits only after the publication function (including its audit write) succeeds.
- `backend/internal/repository/timetable_publication_impact_loader_integration_test.go` covers audit-failure rollback (publication ledger remains unchanged and candidate version remains draft), one-winner/one-conflict for two concurrent publishers, and both lock-order races:
  - Writer-first: a period writer holds the period row; both publishers must queue behind the shared schedule mutex until the writer commits.
  - Publisher-first: publication holds the timezone/schedule locks while waiting on the candidate version row; a real period writer must wait at the timezone lock until publication commits.
- The same integration fixture verifies the published ledger row, published version status and exactly one matching audit event. These are source-level test assertions; they are not reported as executed by this checkpoint.
- The latest previously documented exact-head CI for the earlier V119 signature correction (commit `54b162c5a00c08ee64f7080087e9db0ef0c18d95`) passed Backend PR [49488994221](https://github.com/TheSumitNain/school-management-system/actions/runs/49488994221), Frontend PR [49488994185](https://github.com/TheSumitNain/school-management-system/actions/runs/49488994185), and Backend push [49488987301](https://github.com/TheSumitNain/school-management-system/actions/runs/49488987301). This is not evidence that the later publication writer/integration-test head passed.
- **PENDING:** identify the exact commit containing the publication writer and integration race matrix, then verify its Backend CI (PostgreSQL integration + vet) and Frontend CI. Do not repeat the already-passing V119 CI.
- **BLOCKED:** deployment-equivalent `school_runtime` privilege proof still requires deployment-owner provisioning evidence and approval. No persistent database, role, grant or production setting was changed. PR #8 remains OPEN + DRAFT.


## 2026-12-16 — Publication race observer scan correction

- Backend PostgreSQL integration exposed a test-observer decoding failure in `waitForSchoolScheduleMutexWaiters`: the LEFT JOIN to `pg_stat_activity` can yield a NULL query for a lock row whose activity row is absent, and pgx cannot scan a NULL array element into `[]string`.
- Corrected the observer aggregation to normalize each nullable query with `COALESCE(a.query, '<unknown>')` before `array_agg`. The waiter count and advisory-lock matching remain unchanged; the fallback only keeps diagnostic query collection scan-safe.
- Code/test commit: `f039b35855dfbb7566ff5d20d37cddd85fe4d1a8`. This is a test-harness correction, not a runtime/schema/permission change.
- **PENDING:** exact-head Backend CI must complete PostgreSQL integration and `go vet`; Frontend CI must complete its production build and Playwright shards. Do not treat the observer fix or publication race matrix as validated until those workflows finish on the exact head.
- No persistent/local database, role, grant or production setting was changed. Operational timetable reads remain on the legacy path; do not migrate consumers before publication race proof is accepted.


## 2026-12-16 — Publication lock observer NULL-query hardening

- Follow-up review found the companion `waitForPublicationLockWait` observer also aggregated `pg_stat_activity.query` without normalizing nullable values. Although its current lock-wait filter usually selects client sessions, PostgreSQL activity rows can expose a NULL query (for example, worker/session edge cases), which would recreate the same pgx array-scan failure.
- Updated the aggregation to use `array_agg(COALESCE(query, '<unknown>'))`. This is diagnostic-only test harness hardening; lock predicates, waiter counts and production behavior are unchanged.
- Code/test commit: `eff4df197ef6876449779bd84ca92f232aa6b48e`. Exact-head CI remains pending; no test pass is claimed here.
- No database, schema, role, grant or deployment setting was changed.


## 2026-12-16 — Publication preview authorization before version lookup

- Review found `LoadTimetablePublicationImpactForVersion` resolved a school-scoped version's academic-year ID before checking `timetable.manage`. Although the lookup was tenant-scoped, its not-found versus authorization errors could let an unauthorized school actor probe version IDs.
- The repository now authorizes `timetable.manage` before resolving the requested version. The existing downstream impact loader retains its own authorization guard for direct callers.
- Added PostgreSQL integration assertions using a teacher without timetable-management permission: both an existing version ID and a deliberately absent version ID must return `ErrTimetableAccessDenied`.
- Code/test commits: `d30d983d75df005b0f5787a4917fa6e4e3d0af53` and `75d0e06fc98068b76c7372a872c74b78214d78f2`. Exact-head Backend PostgreSQL integration + `go vet`, and Frontend production build + Playwright validation remain pending; no pass is claimed.
- No migration, database, role, grant, or operational timetable read path changed.


## 2026-12-16 — Schedule-writer source inventory follow-up

- Reviewed the remaining academic curriculum repository write paths while extending the schedule-writer inventory: `SaveSectionClassCurriculumWithConfirmations` updates section curriculum subject/group snapshots, and `SaveStudentEnrollmentSubjects` updates an individual student's enrollment subject choices.
- These paths do not write teacher-subject assignments, timetable entries/periods, staff availability, leave, substitutions, or teacher-role membership. The current timetable/assignment repositories validate against the teacher-subject assignment and timetable records directly; no direct curriculum-table dependency was found in the assignment repository. They are therefore recorded as adjacent academic-data writers, not added to the shared schedule-mutex matrix on the evidence inspected.
- This is a bounded source-review conclusion, not a guarantee against future coupling: if timetable eligibility begins reading curriculum membership, these curriculum mutations must join the same timezone-lock → schedule-mutex protocol and receive barrier coverage before that dependency ships.
- No code, migration, database, role, grant, or deployment setting changed in this inventory pass. Publication race acceptance remains pending; operational timetable consumers stay on legacy reads.


## 2026-12-16 — Schedule availability dependency inventory

- Extended the writer inventory across school timezone, staff records and attendance paths. `UpdateSchoolTimezone` takes `SELECT timezone FROM schools ... FOR UPDATE` in its transaction; the schedule-writer prefix takes the same school's timezone row in a compatible shared mode before the schedule mutex. The exclusive timezone update therefore waits for in-flight schedule writers and prevents later writers from proceeding with a stale timezone snapshot. It is recorded as a serialized boundary, not as a missing mutex writer.
- Reviewed staff qualification/certification/experience CRUD: those records are not read by the current substitution candidate eligibility query and do not mutate employment status, teacher-role membership or teacher-subject assignments. They remain outside the schedule mutex unless a future eligibility rule starts depending on them.
- Reviewed general staff attendance status updates and the live substitution-candidate SQL. Candidate eligibility currently checks active employment, active user, effective teacher-subject assignment, recurring slot occupancy, approved leave and active dated covers; it does not read general attendance status. Manual Leave mark/update and leave workflow paths remain covered separately by the shared writer matrix.
- These are source-level dependency findings only. No runtime behavior or database state changed; no test result is inferred. Publication writer-first/publisher-first race acceptance remains pending before operational timetable reads can move to the publication ledger.


## 2026-12-16 — Distinct-draft publication successor race coverage

- Extended `TestTimetablePublicationImpactAndAtomicPublishPostgresIntegration` with two separately created, fully configured draft versions in the same school-default scope and the same next effective date. Both publication calls start concurrently and contend for the same school schedule mutex.
- The new assertions require exactly one publication success and one stable `ErrTimetablePublicationConflict`; the prior chain tip must have exactly one successor, the winning version must become published with one ledger row, and the losing version must remain draft.
- This closes a test gap not covered by the existing same-draft/two-publisher race, which only proved duplicate requests against one version. It does not yet constitute runtime proof: the exact-head PostgreSQL integration test and `go vet` have not been run/accepted for this change.
- Code/test commits: `49752b0f96f96c1b574eea2a0b2788c25aa906f4` (test) and `4e4a36c36708937891e91ce48589a41fa000295a` (effective-date fixture correction).
- No migration, persistent database, role, grant, deployment setting, or operational timetable read path changed. PR #8 remains OPEN + DRAFT.


## 2026-12-16 — Empty-draft detached-cover blocker correction

- Source review found that the publication impact loader ran the future operational-cover scan only inside `if len(impactEntryIDs) > 0`. A valid empty timetable draft can still replace a legacy schedule and detach old lessons, so it can have zero candidate entry IDs while old future lessons still carry active substitutions or open uncovered decisions.
- Widened the guard to run the validation block when either candidate entries or detached future entry IDs exist. The teacher-assignment query remains harmless for an empty candidate (empty unnested input), while the independent substitution/uncovered scan now executes.
- Added a PostgreSQL regression to `TestTimetablePublicationBlocksDetachedLegacyUncoveredDecisionPostgresIntegration`: after validating a populated replacement, it builds a ready empty Monday version (weekday + timing set + period, no entries) and requires the existing future uncovered decision and active substitution to remain explicit blockers; publish must return `ErrTimetablePublicationBlocked`.
- Code/test commits: `d87c21944761bc9686ac3adbb920f91133d3779a` (loader fix) and `420ae4ba98e47b30e85fd025f2cec6d1babacc73` (empty-draft regression) and `baaa9c501e7983711f6a93c3752f8dae16459abc` (explicit `can_publish=false` assertion). Exact-head PostgreSQL integration and `go vet` have not yet been run/accepted; no test pass is claimed.
- No migration, persistent database, role, grant, deployment setting or operational timetable read path changed.


## 2026-12-16 — V129 direct-call authorization boundary follow-up

- Traced the supported publication call site and the live RBAC evaluator. Go authorizes `timetable.manage` and obtains the timezone-row-lock → schedule-mutex prefix before calling V129.
- The SECURITY DEFINER function accepts actor principal ID as a caller-supplied argument and is executable by `school_runtime`. A SQL-side permission join alone would not bind that argument to the authenticated HTTP actor, and it must preserve exact delegation revocation, ALLOW/DENY override and School Admin allow-list semantics.
- The advisory mutex can be inspected by the function; the preceding timezone row lock has no equivalent simple lock-token check. The database boundary therefore needs a trusted provenance mechanism or a narrower execution API before changing V129/grants.
- **Status:** design/security review OPEN; no migration or runtime code changed. No persistent DB, role, grant or operational timetable read path changed. Exact-head PostgreSQL publication/concurrency validation remains pending; no test pass is claimed.


## 2026-12-16 — Publication resolver source review

- Reviewed date-based publication selection, append-plan validation, effective interval derivation, and the repository ledger loader. Section override precedence/fallback, priority/date/ID tie-breaks, chain lineage validation, academic-year bounds, and unpublished-version ledger guard are present in source and covered by existing unit/PostgreSQL integration tests.
- No reproducible resolver defect was identified, so no speculative runtime change or duplicate test was added.
- **PENDING:** exact-head PostgreSQL integration and `go vet` acceptance for the publication writer/race matrix; authenticated School Admin live acceptance and desktop/mobile Light/Dark visual acceptance remain outstanding. Operational timetable reads remain on legacy resolution.



## 2026-12-16 — Publication handler path validation coverage

- Source review confirmed publication preview/publish handlers use authenticated middleware actor/school context and reject malformed/nonpositive version path IDs before calling the service. Repository methods still perform authoritative `timetable.manage` checks and tenant-scoped version resolution.
- Added handler regression cases for nonnumeric, zero and negative version IDs on both preview and publish endpoints; each asserts HTTP 400 and no service invocation. Commit: `4ba7daccda7964aefb8e92802865b8d5db9b215e`.
- **PENDING:** run focused handler tests, then exact-head PostgreSQL integration + `go vet`; no test pass is claimed. Persistent DB, migrations, roles, grants and operational timetable reads remain unchanged.

- Compile-readiness follow-up added the missing `net/http` test import in commit `9d3e64462c757e5ae408dc72a7988e98a6e7bcfe`; focused tests remain pending.

- Publication handler boundary coverage now also includes missing authenticated middleware scope for preview and publish (HTTP 401; no service call), commit `f4c4d768940c52e80c790e7f36e24460cb791ee4`. Focused handler tests and exact-head integration validation remain pending.


## 2026-12-16 — Publication/write-lock cross-domain review

- Compared publication's timezone-row-lock → school-schedule-mutex prefix with assignment create/revoke/end/resolve, substitution create/cancel/replace, and leave create/decide/cancel. All inspected supported mutators acquire the same outer serialization boundary before their domain-specific locks.
- Leave approval then acquires the per-staff timeline lock and V72 substitution-slot locks; assignment end takes assignment/entry row locks after the school mutex. No source-level lock-order inversion was demonstrated.
- Publication impact checks assignment/employment eligibility and detached future substitution/uncovered records. Approved leave remains date-specific operational absence, not an assignment revocation; no product invariant currently justifies treating every approved leave as a publication blocker.
- **PENDING:** deterministic PostgreSQL publication-vs-leave and publication-vs-assignment lifecycle interleavings, followed by exact-head PostgreSQL integration and `go vet`. No tests run or pass claimed; no persistent DB, migration, roles/grants, or operational timetable reads changed.


## 2026-12-16 — Publication/leave interleaving regression coverage added

- Added a PostgreSQL integration test that holds the exact school schedule mutex, starts timetable publication and staff leave approval concurrently, confirms both transactions are waiting on that mutex, then releases the barrier.
- The expected final state is both valid operations committed: leave approved and timetable version published. The test deliberately does not treat dated leave as a publication blocker.
- New test file: `backend/internal/repository/timetable_publication_leave_concurrency_integration_test.go`.
- **RUNNING / NOT YET ACCEPTED:** test source committed; execution and exact-head PostgreSQL integration/`go vet` validation have not been performed.
- **PENDING:** publication versus assignment lifecycle interleavings; then exact-head integration and vet. No persistent database, migration, roles/grants, or operational timetable reads changed.


## 2026-12-16 — Publication/assignment revocation interleaving coverage added

- Extended the new PostgreSQL integration test file with publication racing a teacher-subject assignment revocation. The fixture creates a valid assignment without linked timetable entries, holds the shared school schedule mutex, and requires both repository transactions to wait before release.
- Expected final state: assignment revoked and independent empty timetable candidate published.
- **RUNNING / NOT YET ACCEPTED:** both leave-approval and assignment-revocation interleaving test cases are committed but have not been executed.
- **PENDING:** exact-head PostgreSQL integration and `go vet`; inspect any fixture/test failure before expanding to replacement/end-assignment variants. No persistent DB, migration, roles/grants, or operational timetable reads changed.

- 2026-12-16 follow-up: added PostgreSQL publication-vs-`EndTeacherSubjectAssignment` mutex barrier coverage (no linked timetable entries). It asserts both writers queue on the shared school mutex and then independently commit, preserving the inclusive assignment end date and published candidate. Source is committed but **not executed**; exact-head PostgreSQL integration and vet remain pending.

- 2026-12-16 follow-up: added an unexecuted PostgreSQL integration scenario for publication racing linked teacher-assignment end-with-resolution. It checks shared-mutex serialization and the final removed-entry, assignment-end, and publication states. Exact-head integration and vet remain pending.

- Fixture correction: linked assignment-end resolution race now creates a dedicated active academic year spanning school-local today and the next Monday, rather than reusing the leave fixture's future-only year. Test remains unexecuted.


## 2026-12-16 — Publication/assignment resolution fixture follow-up

- Reviewed the linked-entry impact path: when no prior publication exists, the existing-state resolver selects legacy entries as the before-state; an empty school-default candidate detaches that future legacy entry. The linked assignment-end race now replaces the old teacher/assignment with a separately eligible teacher/assignment. If publication wins the mutex, it sees the eligible legacy assignment and no active cover blocker; if replacement resolution wins, publication reloads the same recurring entry under its new eligible assignment. Both serial orders are expected to commit.
- Corrected the test's academic-year fixture to span school-local today and the next Monday. This resolves the mismatch between the leave fixture's 2027-only year and the linked assignment end-date rule.
- The lock-wait helper filters on the exact school-schedule advisory lock key and only ungranted advisory locks; it waits for both operations before releasing the barrier.
- **NOT EXECUTED:** source review only. Exact-head PostgreSQL integration and `go vet` remain pending.


- 2026-12-16 replacement-path follow-up: the linked assignment-end/publication race now exercises `ReplacementAssignmentID` rather than `Remove`. It creates a separate active teaching principal, Teacher role and eligible assignment, then verifies the recurring entry is reassigned to that exact principal/assignment while publication commits. Source commits `bab93f44` and `9a768da9`; still **NOT EXECUTED**.


## 2026-12-16 — Ordered linked-assignment resolution/publication race

- Tightened TestTimetablePublicationAndTeacherAssignmentEndResolutionShareSchoolScheduleMutexPostgresIntegration: assignment resolution must first be observed waiting on the shared school schedule mutex; only then is publication started and observed waiting. This removes nondeterminism in which transaction entered the advisory-lock queue first.
- Code/test commit: 6694108691452c75f1d38a47b80737db2f86057d.
- **NOT EXECUTED:** PostgreSQL integration and go vet remain pending. Publisher-first ordering remains a separate coverage item. No production code, migration, persistent DB, role/grant, or operational timetable read path changed.


## 2026-12-16 — Both linked assignment-resolution/publication lock orders

- Added a second deterministic PostgreSQL integration case for publisher-first ordering. The existing assignment-first case remains separate; both share one setup helper and assert the same replacement/end/publication outcome.
- Code/test commit: 5b43b8ca73907eb1591337c5cb59ad0816dfa0d6.
- **NOT EXECUTED:** PostgreSQL integration tests and go vet remain pending. No production code, migration, persistent DB, role/grant, or operational timetable read path changed.


- 2026-12-16 follow-up: reviewed the linked assignment-resolution/publication race helper, both queue-order wrappers, waiter observer and PostgreSQL fixture lifecycle. The first-writer barrier is sequential, the session advisory lock has explicit normal/failure cleanup, and the integration fixture rejects any database other than `school_management_test`. Race-specific records are isolated test data; minimal school/principal fixtures are intentionally retained by the shared integration harness. No source defect found; PostgreSQL tests and `go vet` remain **NOT EXECUTED**.


- 2026-12-16 follow-up: completed the invalid publication version-ID test matrix for both preview and publish handlers (nonnumeric, zero and negative IDs; HTTP 400 and no service call). Source commit `82bb0626ee6b37e2d5c924e7bbe23e84c3cf8fe6`. Focused handler tests and exact-head PostgreSQL/vet validation remain **NOT EXECUTED / PENDING**.


- 2026-12-16 follow-up: made the approved-leave-cancellation/publication race assertions non-vacuous by requiring exactly one pre-existing future attendance projection, then verifying it is removed and both cancellation audit events are written. Source commit `c6171df974b9e7f726b68ae9ee111414173d960d`; PostgreSQL tests remain **NOT EXECUTED**.


- 2026-12-16 follow-up: publication-vs-leave/assignment race tests now derive their next future Monday from the leave fixture's academic-year bounds and school-local calendar instead of hard-coding 2027-01-04. Assignment start/end and publication/leave dates share that derived date. The broader leave fixture and holiday workflow still use a fixed 2027 dataset; suite-wide fixture expiry is a separate pending maintenance item. Source commits: `f7439852`, `5cd0d9b2`, `c3f7ce49`, `dc41f7af`. **NOT EXECUTED:** PostgreSQL tests and `go vet` remain pending.


- 2026-12-16 follow-up: removed fixed 2027/2028/2029 dates from the shared staff-leave workflow/holiday integration fixture. The fixture now creates the next school-local calendar year's academic year; leave/report/holiday dates and relative request offsets derive from that year, including the separate cross-year Academic Year scenario. Publication race dates remain derived from the same fixture bounds. Source commits: `510edca8`, `0cee73a0`, `f6a69373`, `93c62936`, `dd7d64ab`. **NOT EXECUTED:** Go/PostgreSQL integration and `go vet` remain pending.


- 2026-12-16 follow-up: the publication-detachment integration test no longer embeds the isolated 2026–2027 academic year or 2027-01-04. Its academic-year window and assignment/publication dates now derive from school-local today and the next Monday. Source commit: `63a87172a2b7e6e81b5edb739d81354eaa7a2e05`. PostgreSQL integration and `go vet` remain **NOT EXECUTED**.


- 2026-12-16 follow-up: pinned the dynamic fixture year/timezone on each `staffLeaveIntegrationFixture` instance, so date helpers cannot drift across a New Year boundary during a long test run. Source commit: `9d2c6ae7a8b5b0564e6725fcec083bcd7ddadce1`. Tests and `go vet` remain **NOT EXECUTED**.


- 2026-12-16 V129 authorization boundary follow-up: confirmed the application currently uses one shared database pool/credential for all repositories, while V129 EXECUTE is granted to `school_runtime`. The supported HTTP publication path performs live `timetable.manage` authorization and the complete lock/impact transaction, but the SECURITY DEFINER function cannot bind its caller-supplied actor ID to that authenticated middleware principal. The concurrency audit now records a dedicated publisher-login/pool design, ACL test requirements, and a hard approval gate. **DESIGN ONLY — NOT IMPLEMENTED:** no migration, role, grant, secret, pool, or production DB changed. Explicit approval is required before those changes.


- 2026-12-16 V129 publisher-pool follow-up: source review mapped exact future code seams in `database/connection.go`, `config.Config`, `cmd/api/main.go`, and `timetable_publication_writer.go`. The publication transaction must start on a dedicated publisher pool while retaining the same transaction for authorization, timezone/schedule locks, impact reload, V129 and commit; ordinary academic/guardian/attendance/timetable/substitution operations must stay on the runtime pool. A nil publisher dependency must fail closed—no default/variadic runtime fallback. The concurrency audit now records config, startup, transaction-identity, role-membership and ACL acceptance tests. **PLANNING ONLY:** no application code/config, migration, DB role/grant, secret or production DB changed. The role/credential change approval gate remains open.


## 2026-12-16 — Publisher dependency call-site inventory (source review only)

- Confirmed the single production transaction boundary is `AcademicRepository.PublishTimetableVersion`; it begins on `r.db` and performs authorization, timezone lock, schedule mutex, impact reload, V129 and commit through the same transaction. The nested impact-loader repository must remain transaction-bound.
- Enumerated direct publication integration callers: detachment (2), impact-loader (6), and publication/leave concurrency (5). These are the fixtures that will require an explicit isolated publisher connection. Resolver and uniqueness integration tests do not invoke the writer; the race file contains lock-wait helpers only.
- Production wiring currently shares one runtime-backed AcademicRepository across academic, guardian, attendance, timetable and substitution services. The publisher connection must be injected only for publication while every other method remains on runtime.
- **NOT IMPLEMENTED / NOT EXECUTED:** no code, config, fixture, role, ACL, migration or database change. Do not infer tests passed. Publisher role/credential and ACL changes remain behind the explicit approval gate.


## 2026-12-16 — Publisher role fixture isolation refinement

- PostgreSQL login roles are cluster-wide, not scoped to school_management_test. Automatically creating, altering, or dropping school_runtime / school_timetable_publisher from an integration test could affect other databases on the same PostgreSQL cluster, including school_management.
- The concurrency audit now specifies a safer role-boundary test contract: use a dedicated disposable PostgreSQL instance/cluster, pre-provision runtime and publisher logins outside the test, and make integration tests connect read-only with explicit credentials and assert identity, membership options, V129 EXECUTE ACLs, runtime direct-call denial, and successful publisher-path execution.
- No role DDL, grants, credentials, migrations, application code, or database changes were made. Tests remain NOT EXECUTED. Do not treat a database-name guard by itself as sufficient isolation for cluster-wide role changes.


## 2026-12-16 — Concrete publisher wiring design (source review only)

- Confirmed `TimetableService` can retain its current interface. The narrow seam is an `AcademicRepository` with separate runtime and publication DB dependencies: ordinary methods and publication preview remain on runtime; only `PublishTimetableVersion` begins on the dedicated publisher pool. Its authorization, timezone/schedule locks, impact reload, V129 call and commit remain on one publisher transaction; nested impact loading must use that transaction.
- `main.go` must keep Academic, Guardian, Attendance and Staff Substitution repositories on runtime. Only the repository supplied to TimetableService receives both DB dependencies. Missing publisher dependency must fail closed with no runtime fallback.
- Publisher user/password are an all-or-nothing pair; no default to runtime credentials. Common host/port/database/SSL settings are reused. Validate the expected publisher login name before connecting. Register each pool's close immediately after successful connection so every subsequent startup error closes both.
- **NOT IMPLEMENTED / NOT EXECUTED:** this is design documentation only. No application/config code, tests, role, ACL, migration, secret or database change. Do not activate the publisher connector until dedicated role provisioning and the V129 ACL boundary have been approved.


## 2026-12-16 — Publisher connection groundwork implemented (inactive)

- Added optional environment loading and strict validation for the dedicated `school_timetable_publisher` credential pair. Both unset remains valid before rollout; partial credentials, blank password and any other login name are rejected.
- Refactored `database.Connect` through explicit-identity `database.ConnectAs`, preserving shared endpoint/SSL validation and forbidding implicit credential fallback.
- Added config unit tests for the validation matrix and environment loading. **NOT EXECUTED.**
- The new connector and validator are not wired into `run()`; API still opens only the existing runtime pool. No publisher role, secret, ACL, migration or DB setting was changed. Do not activate until deployment provisioning and V129 privilege boundary are approved.
- **2026-12-16 exact SECURITY DEFINER dependency review:** inspected complete V122/V124/V129 function bodies and recorded all six function signatures, schema-qualified application relations, implicit `pg_catalog` built-ins/operators, and the disposable execution/shadow-object proof still required. Added audit section 125. Added section 126 separating a reversible path-only hardening candidate from the HMAC verifier migration, with exact ACL-set and rollback constraints. Source-level review only; no executable migration, SQL, grants, roles, schemas, extensions or DB state changed. Tests NOT EXECUTED.
- **2026-12-16 publisher EXECUTE prerequisite:** traced the dedicated `school_timetable_publisher` pool to its direct call of V129. The current V129 migration grants EXECUTE only to `school_runtime`; no source evidence proves an approved publisher membership/grant path. Added audit section 127 and corrected the ACL matrix: publisher must receive only a narrow, explicitly provisioned V129 capability, not broad runtime membership. Pool remains opt-in and API startup remains runtime-only. No role/grant/database change; deployment provisioning remains blocked.
- **2026-12-16 publisher read-footprint review:** traced `authorizeAcademic`, live effective-permission loading, publication-impact queries and writer call sites. The dedicated publisher requires more than V129 EXECUTE; current direct reads span actor/RBAC, academic, timetable, staff and substitution/leave relations. Broad base-table SELECT could expose cross-school rows unless RLS/views/column grants prove otherwise. Added audit section 128; publisher credentials remain disabled pending a complete query/column ACL manifest and tenant-isolation design. No code/SQL/ACL/DB change.
- **2026-12-16 publisher SQL footprint batch:** traced actual publisher reads through actor validation, live RBAC/delegations/overrides, timezone lock, readiness, publication ledger, candidate/legacy entries, assignment eligibility and future operational detachment. Identified the timezone lock helper as an additional function ACL dependency and confirmed dynamic operational table names are limited to two internal constants. Added audit section 129 with three architecture alternatives (signed API assertion + narrow DB surface, owner-controlled query boundary, or rigorously non-forgeable RLS) and explicit cross-school probe gates. Broad base-table SELECT grants are not approved. No code/SQL/ACL/DB changes; tests NOT EXECUTED.
- **2026-12-16 V103 timezone helper security finding:** inspected migration runner startup-role behavior, V103 up/down SQL and lockAndVerifySchoolTimezone. V103 SECURITY DEFINER helper has no explicit owner assignment/assertion, grants general runtime EXECUTE, accepts any school ID without membership binding, and can be abused to hold cross-school row locks (availability/DoS). Dedicated publisher also lacks an evidenced EXECUTE path, but must not receive this broad capability unchanged. Added audit section 130 with separate API/trigger helper remediation contract and adversarial tests. No SQL, ACL, role, migration or DB changes; tests NOT EXECUTED.
- **2026-12-16 timezone-lock caller inventory:** inspected V103, V111, V112, V113 SQL and Go lock helper/integration test. Confirmed trigger-function dependencies across attendance, student profile, teacher/class assignments, substitutions, leave, login and timetable substitution history; confirmed Go date-sensitive timetable writes and publication use the same row lock before schedule/advisory locks. Added audit Section 131 with split-capability design, required trigger/catalog inventory and lock-order invariants. No source SQL/ACL/role/DB changes; tests NOT EXECUTED.


- **2026-12-16 timezone trigger attachment audit:** source-level migration review now maps all 13 timezone-lock trigger functions to their concrete trigger names, tables and timing/events (V020, V058, V060, V071, V087–V089, V093, V099; later V103/V111–V113 replace function bodies). The trigger functions are source-declared SECURITY INVOKER by default; V103 lock helper is SECURITY DEFINER; V096 local-date helper is ordinary STABLE PL/pgSQL without explicit owner/path/ACL clauses. This is migration-source evidence only, not live pg_trigger/pg_proc/ACL proof. Exact map and remaining deployment-equivalent catalog gates are in Section 132 of TIMETABLE-CONCURRENCY-LOCK-AUDIT.md. No SQL, migration, role, grant, trigger, production DB or runtime code changed; tests NOT EXECUTED.


- **2026-12-16 Go caller audit (verified subset):** inspected seven production repository files; identified 19 direct shared-timezone-lock call/delegation sites across timetable publication, academic assignments, substitutions, leave, staff attendance and student attendance. The inventory is explicitly incomplete because all 294 backend Go files were not scanned and GitHub code search returned no indexed matches. See Section 133 in TIMETABLE-CONCURRENCY-LOCK-AUDIT.md. No application code, SQL, role/grant or database changes; tests NOT EXECUTED.


- 2026-12-16 timezone-lock caller follow-up: traced the attendance wrappers to their transitive production uses. Student-attendance wrapper: 2 invocations; staff-attendance wrapper: 6 invocations. The wrappers preserve the shared helper delegation and validated calendar snapshot; these are transitive uses, not extra direct helper calls. Audit section 134 records the exact scope and keeps the repository-wide scan explicitly incomplete. No code/SQL/ACL/role/DB changes; tests NOT EXECUTED.


- 2026-12-16 expanded timezone-lock scan: retrieved the exact feature-branch recursive Git tree (294 backend Go files; not truncated) and inspected additional repository files. Found additional direct helper use in student enrollment history, student basic details, student physical details, student archive, uncovered-period recording, and seven timetable period/entry operations. Also traced six callers of the academic schedule wrapper, which itself delegates to the shared timezone helper. Audit section 135 records exact scope. This is still not a completed 294-file scan; no code/SQL/ACL/role/DB changes; tests NOT EXECUTED.


- 2026-12-16 caller scan extension: all 15 production handler files, 31 production service files, and 18 other production Go files outside repository/handler/service directories were inspected for shared timezone-lock symbols; no additional direct DB lock callers were found there. Found the staff-profile timezone wrapper in user_repository.go with four lifecycle callers, plus four additional academic schedule wrapper callers in timetable_version_repository.go. The audit records the remaining repository-file/test-file reconciliation and raw SQL inventory as pending. No code/SQL/ACL/role/DB changes; tests NOT EXECUTED.


- 2026-12-16 source reconciliation: all 115 production backend Go files were reviewed for timezone-lock/schedule-lock references; all 51 production repository files are now accounted for. A targeted set of 55 relevant test filenames was selected; 52 unique test files were inspected for lock and timezone assertions (not all 119 repository tests). Historical V049/V058/V060/V067 IST implementations were compared with V096–V103 and V111–V113 replacements. V103's helper owner depends on running migrations with effective role school_owner; CI sets DB_MIGRATION_ROLE=school_owner and its catalog test expects that owner. No live DB catalog inspection, tests, code/SQL/ACL/role changes were performed.


- 2026-12-16 assertion timestamp lower-bound regression: source review found that non-zero pre-Unix-epoch timestamps were accepted by Go canonicalization. CanonicalBytes now rejects UTC Unix-second values <= 0, with a focused pre-epoch regression case. Audit section 148; commits `83d123dd` and `5f24fad1`. Tests and go vet NOT EXECUTED; DB verifier/freshness policy remains blocked on deployment-owner confirmation.


- 2026-12-16 connection identity validation correction: generic `ConnectAs` now treats PostgreSQL passwords as opaque and rejects only an exactly empty password; blank usernames remain rejected. Publisher-specific config still rejects blank publisher passwords. Added focused source tests. Audit section 149; commits `a072f079` and `992e835f`. Tests and go vet NOT EXECUTED; no DB connection or persistent DB/security change performed.


- **2026-12-16 publication reason validation parity:** fixed an HTTP-boundary mismatch where `strings.TrimSpace` rejected non-breaking-space reason text even though the Go assertion contract and V129 PostgreSQL `btrim` contract trim ASCII spaces only. Handler now uses ASCII-space-only trimming for the empty-reason check; a handler regression test verifies the non-ASCII reason reaches the service unchanged. Audit section 152. Code commits: `71aa0c5b`, `5ec13256` and `0ef7c663` (Unicode-escape fixture correction). Tests and `go vet` **NOT EXECUTED**. No DB/security/deployment wiring changed.


- 2026-12-16 publication reason consistency fix: the impact loader previously validated the normalized reason but kept the raw request string in the candidate plan. It now stores the normalized ASCII-space-trimmed reason, aligning preview plan, publication writer/V129 input and the future canonical assertion payload. Source commit `ed9d23cc`; audit section 153, documentation commit `65423a28`. Existing normalization unit coverage applies; tests and `go vet` **NOT EXECUTED**. No DB, migration, extension, role, grant, key or API startup wiring changed.


- 2026-12-16 publication append-plan contract fix: traced the reason through `PrepareTimetablePublicationAppend` and found a second legacy `strings.TrimSpace`/500-rune check that overrode the shared UTF-8 byte contract. The planner now uses `normalizeTimetablePublicationReason`; regression coverage checks 500-byte acceptance, 502-byte rejection and non-ASCII whitespace preservation. Source commits `8b60f9dc`, `447da90b`, `29cf647a`; audit section 154, documentation commit `a36fc0ac`. Tests, gofmt and `go vet` **NOT EXECUTED**. No DB, migration, extension, role, grant, key or API-startup wiring changed.


- 2026-12-16 publication append-plan date-domain parity: source review found Go accepts year-zero dates although PostgreSQL DATE cannot represent them; the append planner now rejects year-zero academic-year boundaries/effective dates and enforces canonical `YYYY-MM-DD` round-trip. Regression coverage added for all three boundaries. Source commits `ba8aaf1f`, `493751f2`; audit section 155, documentation commit `247f04aa`. Tests, gofmt, PostgreSQL integration and `go vet` **NOT EXECUTED**. No DB/security/deployment wiring changed.


- **2026-12-16 affected-date PostgreSQL DATE parity:** `TimetablePublicationAffectedDates` now rejects year-zero and non-canonical interval endpoints, matching PostgreSQL DATE and the append-plan/assertion date domain. Audit Section 156; commits `08db3b62` and `9e647612`. Tests, gofmt, PostgreSQL integration and `go vet` **NOT EXECUTED**. No database, migration, role, grant, key or API-startup changes.





- **2026-12-16 publication resolver ordering follow-up:** removed the remaining resolver sort/lineage reparses after confirming all ledger dates are validated before ordering. Canonical date strings now drive chronological comparisons directly, retaining publication-ID tie-breaks. Commit: `7ec543d0`. Exact-head CI has been triggered; results pending.
- **2026-12-16 publication date helper completion:** continued the Section 158 review and removed the last direct date parses from the publication resolver/append planner ordering and affected-interval expansion. Canonical ISO dates now sort lexicographically (chronologically) after validation, and interval endpoints use the shared PostgreSQL DATE parser. Commit: `e79e857b`. Tests, gofmt, PostgreSQL integration and `go vet` **NOT EXECUTED**.
- **2026-12-16 publication impact date-domain follow-up:** after Section 157, a deeper call-chain scan found two remaining publication-only parsers in the impact loader and schedule-conflict evaluator that still accepted Go year-zero dates. Both now use the shared PostgreSQL DATE parser; the impact evaluator also reuses the validated parsed date for weekday calculation. Added regressions for year-zero and non-canonical dates. Commits: `719a770d`, `4ee160d4`, `e3290864`, `7db41e00`, `6c561bbd`. Tests, gofmt, PostgreSQL integration and `go vet` **NOT EXECUTED**. No SQL, migration, DB, role, grant, key or startup wiring changed.
- **2026-12-16 canonical date parser consolidation:** resolver, append planner, selected/successor interval and ledger-row date paths now share PostgreSQL DATE year-domain and canonical `YYYY-MM-DD` validation. Regression tests added for year-zero/non-canonical resolver and interval inputs and invalid ledger rows. Audit Section 157; commits `483f914e` and `98cfca02`. Tests, gofmt, PostgreSQL integration and `go vet` **NOT EXECUTED**. No DB/migration/role/grant/key/API-startup changes.

## CURRENT STATUS — V135 substitution resolver CI correction (2026-12-17)

- **FAILURE DIAGNOSED:** Backend CI run `49984073635` on head `be0aac2` failed four repository integration tests. Two restricted-runtime candidate workflows failed because the Go resolver queried `public.sections` directly, outside `school_runtime`'s intentionally narrow SELECT surface. The candidate replacement test also showed that a nonexistent exclusion ID was silently ignored. The V127 lifecycle test still expected the pre-V135 error text after the database guard began rejecting any non-operational date target.
- **FIXED IN SOURCE:** Candidate eligibility now calls the existing owner-controlled `v135_timetable_entry_is_operational_on_date` SECURITY DEFINER helper, shared with the V127 database guard; no broad table grant or new migration is needed. Candidate replacement lookup now requires the excluded source cover to be active and match the same school, timetable entry and cover date. V127 integration assertions now expect the V135 non-operational-date rejection.
- **VALIDATION:** The four exact failing tests are covered by the corrected paths; validation is pending the automatic Backend CI run for the new commit. No manual CI rerun or duplicate dispatch.
- **SAFETY:** Source-only changes. No persistent/local database, migration execution, role/ACL, secret, publisher activation or deployment change.

- **2026-12-18 timetable DELETE timezone-context regression fixed:** traced the school-admin DELETE 409 to `TimetableHandler.DeleteEntry` forwarding the raw HTTP request context instead of `timetableOperationContext(c)`. This omitted the authenticated school calendar snapshot required by the repository's `attendanceCalendarSnapshot` / `lockAndVerifySchoolTimezone` path, despite school 1 having `Asia/Kolkata` configured. DELETE now forwards the same operation context used by other date-sensitive timetable writes. Added `TestTimetableDeleteEntryPassesAuthenticatedSchoolCalendar`, asserting the service receives `Asia/Kolkata`. Source commits: `21caf4fbf121f170fb35e9b17d0bc0b8c9975669`, `a29b62cbf3f35799dfe9fdd65efc524aee789d32`. Exact test-head Backend CI run `50075034974` and Frontend CI run `50075035118` both **PASSED**. Manual verification **PASSED (2026-12-18)**: after pulling the branch fix and retrying the same timetable-entry DELETE in the running application, the entry deleted successfully and the timezone 409 did not recur. Backend/Frontend CI also passed as recorded below. No SQL, migration, role/ACL, persistent database, or deployment changes.


- **2026-12-18 V138 clock-time overlap guard CI follow-up:** Backend push run `50307399088` applied all migrations and passed migration-owner separation, publisher/runtime privilege audits and protected-object ownership checks. Its PostgreSQL integration stage failed only in the new clock-overlap test fixture: the generated original-teacher username exceeded the database's 3–32 lowercase ASCII username contract (`staff_substitution_clock_overlap_integration_test.go:60`). Corrected the fixture prefix from `clock-overlap-original-` to `co-original-` (timestamp suffix remains unique and valid). Source commit: `5f1228d90992422cf4e9b5529fbce1d6ac096a43`. The automatic PR backend/frontend runs for prior head `c97f09d` were cancelled after the push run failed; frontend production build had passed. Exact-head CI for the username correction is pending. No local or live database was changed; V138 has not been applied to `school_management`.
