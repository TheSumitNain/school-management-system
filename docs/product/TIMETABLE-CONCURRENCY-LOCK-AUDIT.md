## 2026-12-17 — Operational timetable consumer cutover completed

- **DONE:** The visible timetable now uses `GET /school/timetable/operational-week` for published schedules; the legacy editing path remains available when no publication is selected. Section/week changes refresh only the operational-week response. A selected section displays empty timing slots; the all-sections view stays compact because operational period rows do not carry section identity.
- **DONE:** Staff profile Teaching Workload and the school-wide/My Workload report and CSV now use the date-effective operational workload APIs. These consumers share the publication resolver semantics: selected published versions are shown, draft/superseded versions are excluded, and legacy NULL-version rows are used only when no publication is selected.
- **VALIDATION PASS:** Exact code head `7bd40feb`; Backend CI `49999323731` passed V136 migration ownership/configuration, disposable PostgreSQL integration, publisher fingerprint/revocation checks and `go vet`. Frontend CI `49999323808` passed TypeScript/Vite production build and all four Playwright shards. No manual rerun was needed.
- **SUPERSEDES HISTORICAL NOTES:** Earlier entries in this audit correctly recorded that the visible grid and StaffWorkloadPanel were still on legacy endpoints at that time. They are historical snapshots, not the current state. The later V135 substitution/covers/uncovered implementation also resolves each operation by its own cover date; do not treat those flows as legacy-only.
- **SAFETY:** No persistent database, migration execution, backfill, role/ACL, secret, publisher activation or deployment was performed. Production publisher activation remains separately gated on deployment capacity evidence and explicit approval.

---

## 2026-12-16 — Publisher privilege audit CI correction

- **CI FAILURE DIAGNOSED:** Backend run [49830041629](https://github.com/TheSumitNain/school-management-system/actions/runs/49830041629) failed in the new publisher audit step. PostgreSQL 18 grants database TEMP to PUBLIC by default; the audit had incorrectly treated this default TEMP privilege as a publisher-specific CREATE privilege. The publisher identity was not shown to have schema CREATE or database CREATE.
- **FIX COMMITTED:** Removed TEMP from the prohibited privilege assertion while retaining explicit schema CREATE and database CREATE denial. Added an explanatory comment: the audit does not mutate the database-wide PUBLIC default; SECURITY DEFINER publication functions use a fixed search_path and qualified application objects. This preserves least privilege without broad unrelated ACL changes.
- **NEXT VALIDATION:** Commit `46b4bc1966e75ee68536efd1c52be0f6f2793822` is the corrected source. Wait for its Backend CI result; do not treat the previous failed run as passing.
- **SAFETY:** No production database, role, grant, secret, or deployment was changed.

---

## 2026-12-16 — Dedicated publisher least-privilege audit

- **DONE:** Added `backend/scripts/audit_timetable_publisher_db_privileges.sql`, a read-only, fail-closed deployment/CI audit that must run as the actual dedicated publisher login. It checks standalone LOGIN attributes, no role memberships or schema/database creation rights, no direct table-level DML, no access to signing-key/nonce ledger tables, no direct assertion-consumption or unverified-publication execution, and runtime denial of the signed publication wrapper. It also checks the intended narrow column-read boundary and excludes the password hash.
- **DONE:** Added a Backend CI step to execute that audit against the disposable PostgreSQL publisher role created by the existing CI provisioning step. This makes the publisher privilege contract executable on every backend workflow rather than relying only on migration-time assertions.
- **VALIDATION PENDING:** Source head `27b8c436498713e320b47c6f5d8b953702f90aac`. The latest backend workflow was queued behind earlier runs at the time of this update; no pass is claimed. Older runs were cancelled by newer commits and are not evidence.
- **SAFETY:** Audit is SELECT/catalog-only and does not grant/revoke privileges or alter data. Production role provisioning, pgcrypto installation, key fingerprint registration, and deployment remain separately approval-gated.
- **NEXT:** Let the exact-head Backend CI exercise this audit. If it fails, fix the least-privilege contract or audit assumptions before adding any more publisher capability. Then review whether the read-only audit should also verify publisher column privileges are limited to the explicit allowlist rather than only checking sensitive columns.

---

## 2026-12-16 — Publisher startup contract consistency

- **DONE:** Corrected the `ConnectTimetablePublisher` source comment to match actual API startup behavior: startup validates the complete dedicated publisher credential/key configuration and then opens the separate pool when provisioned; absent credentials keep it disabled and invalid/partial configuration fails closed.
- **SAFETY:** The code does not synthesize publisher credentials or fall back to runtime credentials. Provisioning and supplying the dedicated login remain deployment-controlled and separately approval-gated.
- **VALIDATION:** Source head `de7737dcda1beffb1d689672848232cdad28ea42`; Backend CI [49829745882](https://github.com/TheSumitNain/school-management-system/actions/runs/49829745882) is pending. Earlier Backend/Frontend runs on `3419115b` remain in progress; no exact-head pass is claimed.
- **POOL SIZING:** Still intentionally unresolved until the deployment replica count, PostgreSQL max_connections budget, and operational reserve are documented. Do not insert guessed per-process limits.
- **NEXT:** Review the dedicated publisher database privilege audit and ensure the publisher identity can perform only assertion consumption/publication writes while runtime remains unable to consume assertions or mutate key fingerprints. Extend PostgreSQL integration coverage only for any gap found.

---

## 2026-12-16 — API shutdown/resource ownership review

- **DONE:** Extracted HTTP listener/server lifecycle into `serveHTTPUntilShutdown`. The API now waits for the Serve goroutine on normal shutdown and also drains it after a shutdown timeout/forced close, so `run()` does not return to deferred database-pool cleanup while the HTTP serving goroutine is still outstanding.
- **DONE (tests added):** Added coverage that graceful shutdown waits for an active request and that an unexpected listener/Serve failure is surfaced. The test source is committed; exact-head CI remains the validation authority.
- **RESOURCE ORDER:** `run()` owns both pools. Runtime pool is opened first and deferred first; optional publisher pool is opened second and deferred second, so Go's LIFO defer order closes the publisher pool before the runtime pool after HTTP serving has stopped. The publisher pool is never substituted for the runtime pool.
- **POOL-SIZING FINDING / PENDING:** `ConnectAs` currently uses pgxpool defaults and does not set explicit per-pool `MaxConns`. Do not guess production connection budgets: final limits need deployment replica count, PostgreSQL connection budget, and reserved capacity for migrations/operations. Before publisher activation, define and validate a bounded publisher pool limit independently of the runtime pool.
- **CONFIG DOCUMENTATION FINDING:** `backend/.env.example` currently describes publisher credentials as validation-only, while `run()` connects the dedicated pool when the complete approved credential pair and keyring are present. Correct that operator-facing wording before any deployment handoff; do not add credentials or enable the pool in production as part of this work.
- **CI:** Current source head `6b18f9ab907823997dfb778bbe9c281811f89b6d`. Backend CI [49829185924](https://github.com/TheSumitNain/school-management-system/actions/runs/49829185924) is in progress; Backend CI [49829206042](https://github.com/TheSumitNain/school-management-system/actions/runs/49829206042) and Frontend CI [49829205936](https://github.com/TheSumitNain/school-management-system/actions/runs/49829205936) are pending. No exact-head pass is claimed; do not dispatch duplicate workflows.
- **SAFETY:** No database, role, grant, migration, extension, secret, persistent data, or deployment was changed. Publisher activation and production provisioning remain blocked pending separate deployment approval.

---

## 114. PostgreSQL HMAC verifier dependency and text parity review (2026-12-16)

- Reviewed V129 SQL and found a contract mismatch: PostgreSQL `length(text)` counts characters while the Go canonical contract counts UTF-8 octets. Corrected V129 to enforce `octet_length(convert_to(btrim(p_reason),'UTF8')) BETWEEN 1 AND 500`; the Go boundary rejects NUL, which PostgreSQL text cannot represent. The later independent DB HMAC verifier must retain the same byte-count rule and rebuild the exact normalized reason bytes; do not rely on character count.
- Centralized Go normalization in `normalizeTimetablePublicationReason`: trim ASCII spaces only (matching PostgreSQL `btrim(text)`), require 1–500 UTF-8 bytes, valid UTF-8, and reject NUL. Both `CanonicalBytes` and the read-only impact loader now use this exact helper, closing the earlier preview-versus-V129 mismatch where 500 Unicode code points could exceed 500 bytes. Unit source covers 250 × `é` accepted (500 bytes), 251 × `é` rejected (502 bytes), ASCII trimming, non-ASCII whitespace parity, empty reason and NUL. **NOT EXECUTED until current Backend CI completes.**
- Searched repository SQL/migration source for `CREATE EXTENSION`, `pgcrypto`, `digest(` and `hmac(`; no migration evidence provisions pgcrypto or another PostgreSQL HMAC primitive was found. V129 itself has no HMAC dependency. This does not prove the live server lacks an out-of-band extension, but there is no reproducible repository/deployment prerequisite yet.
- **Implementation gate:** do not write/activate the DB verifier migration until deployment confirms the supported PostgreSQL version, OpenSSL/pgcrypto availability, extension installation authority, trusted extension schema and owner/runtime ACL model. A migration must fail closed with a clear preflight if the required HMAC primitive is absent; do not silently fall back to plain SHA-256 or an application-supplied verification result. No extension, migration, role, grant, secret or database object was changed.
- Source commits: `d4863e8affc02a42cf1afef299498b5ec1ceeb88`, `66f75a739d89a1f3d5ec2d43e1fb904a920c420b`.

---

## 113. Go canonical assertion contract (2026-12-16)

- Added `TimetablePublicationAssertion`, deterministic `CanonicalBytes`, HMAC-SHA-256 signing and constant-time verification helpers, and a cryptographically random 256-bit nonce generator. These are currently standalone primitives: no API configuration, request path, repository writer or V129 SQL function invokes them yet.
- Canonical bytes are concatenated UTF-8 fields, each encoded as `decimal_octet_length + ":" + field_bytes`. The exact order is:
  1. `SMS-TIMETABLE-PUBLISH-AUTH-V1`
  2. key ID (1–64 ASCII alphanumeric, dot, underscore or hyphen)
  3. `publish_timetable_version`
  4. `timetable.manage`
  5. actor principal ID (canonical base-10)
  6. school ID (canonical base-10)
  7. academic-year ID (canonical base-10)
  8. timetable-version ID (canonical base-10)
  9. effective date (`YYYY-MM-DD`)
  10. reason after trimming ASCII spaces only, UTF-8 and at most 500 bytes
  11. expected predecessor ID as a normal length-prefixed positive base-10 value, or the exact `-1:` marker for SQL NULL
  12. issued-at Unix seconds in UTC (canonical base-10)
  13. nonce as 64 lowercase hexadecimal characters (32 random bytes)
- HMAC key minimum is 32 bytes; signature is 32 bytes. The verifier helper uses `hmac.Equal`. The DB verifier must independently rebuild these bytes from actual V129 arguments and transaction-local assertion fields, use the protected key ID lookup, enforce age/skew, and consume the nonce atomically. Go helper verification is not a substitute for PostgreSQL verification.
- Added unit-test source for exact canonical bytes, nullable/non-null predecessor, reason/date/key-ID validation, valid/altered payload signatures, wrong key, short key and nonce generation. The follow-up shared-normalizer byte-boundary test is recorded in Section 114. **Tests NOT EXECUTED until current Backend CI completes**; no local gofmt/compiler result is claimed.
- Source commits: `c62c6a92fee3f01baecea696306129c2a6b6a066`, `4a4a61c444eb04b4a1b0b8df92399915eb36f7fe`, `fc3a901772a645abdffd915891b85e938f381a1e`, `4bcc88ce6091c2a21f586906d16ba8fa584a2b82`, `0caa346673c68e7d0e54e4f97eea06bcf7bab789`, `d2d35d0611038f592c0ac0c49c8b3f520bfa5840`, `185486084a87e8fe97727ac4d45fd74647b1ef25`.

---

## 112. Publication call-chain review against the provenance proposal (2026-12-16)

- HTTP entry: `TimetableHandler.PublishVersion` obtains actor/school from `h.ready(c)`, validates the positive path version ID and request date/reason, then passes those values to the service. It does not accept an actor ID from the request body.
- Service boundary: `TimetableService.PublishVersion` type-asserts the configured repository to `timetablePublicationRepository` and forwards the context, actor, school, version and input without changing identity.
- Repository boundary: `AcademicRepository.PublishTimetableVersion` begins on the explicit publisher pool, runs live `timetableAuthorize(..., "timetable.manage")`, obtains/locks the school timezone, takes the shared school schedule mutex, loads the academic year, reloads the complete publication impact inside the same transaction, then calls V129 with actor/school/year/version/effective date/reason/predecessor and commits.
- The signed assertion belongs after the repository's live authorization and after the final predecessor/effective-date plan is known, immediately before the V129 SQL call. It must bind the exact seven V129 arguments and the operation/permission scope; do not sign the preview request or accept an assertion supplied by the HTTP client.
- The transaction-local assertion must be set on this same `tx`; a separate connection, pool-level setting or request context value would not establish a transaction-bound proof for V129.
- Direct repository publication tests and PostgreSQL integration fixtures also call the repository writer, so once assertion enforcement is implemented their fixture setup must explicitly provide a test signer and database verifier key. Tests must not silently bypass verification or use production key material.
- Source files reviewed: `backend/internal/handlers/timetable_handler.go` (PublicationImpact/PublishVersion), `backend/internal/services/timetable_service.go` (publication repository interface and PublishVersion forwarding), `backend/internal/repository/timetable_publication_writer.go` (transaction/auth/lock/impact/V129 sequence). This is source inspection, not runtime test evidence.
- No call-chain code, SQL function, grants, credentials or database objects changed in this review.

---

## 111. V129 authenticated-actor provenance — design proposal (2026-12-16)

### Threat statement

V129 currently accepts `p_actor_principal_id` as an ordinary function argument. Its SECURITY DEFINER body checks that the supplied principal is active in the supplied school and that the caller holds the school-schedule advisory mutex, but neither fact proves that the value came from the authenticated HTTP request or that the application completed the live `timetable.manage` authorization check. A caller holding a database role with EXECUTE can choose another active principal ID. The publisher login boundary by itself does not solve this: a stolen publisher credential can invoke the function with arbitrary arguments.

### Proposed trust bridge

Use a short-lived, operation-scoped application authorization assertion, cryptographically signed by the API only after its existing live authorization check succeeds in the same publication transaction.

1. The API continues to authenticate the request and run `timetableAuthorize(..., "timetable.manage")` before publication. It creates a cryptographically random request nonce and a canonical assertion payload containing at minimum: assertion format/key version, actor principal ID, school ID, permission key (`timetable.manage`), operation name (`publish_timetable_version`), timetable version ID, academic-year ID, effective date, normalized reason value, expected predecessor publication ID (including an explicit null marker), issued-at time and nonce.
2. The API signs the canonical payload with HMAC-SHA-256 using a dedicated high-entropy assertion key held in the application secret store. It sends the payload and signature to PostgreSQL only through transaction-local settings (`set_config(..., true)`) on the already-open publisher transaction. No key or unsigned actor identity is stored in a session/global setting.
3. A narrowly scoped SECURITY DEFINER verifier, owned by `school_owner`, reads the transaction-local assertion, reconstructs the canonical payload from the actual V129 arguments, checks the signature in constant time, checks key version and a strict short validity window, and verifies exact equality of every operation/argument field. It rejects missing, malformed, stale, mismatched or unsupported assertions before any publication write.
4. The HMAC verification key is stored in an owner-only secret table or equivalent protected database-side secret facility. The publisher/runtime login roles receive no SELECT access to it. Only the verifier function can read it. The database secret and API secret must be provisioned/rotated as one coordinated deployment operation; no key is committed to source or migration text.
5. Bind the nonce to the exact assertion and consume it atomically in a protected replay ledger inside the same publication transaction. Enforce uniqueness and bounded retention. A failed or rolled-back publication must not leave a consumed nonce; a committed publication cannot reuse it. The replay ledger and verifier must be inaccessible for direct DML by application roles.
6. Keep the existing Go live-authorization check, timezone lock, school-schedule mutex, complete impact reload, V129 append and audit write in one transaction. The assertion supplements the Go check; it does not replace it, bypass impact revalidation, or authorize any other operation.

### Canonical payload contract clarification

The Go contract is now specified in audit section 113. It binds the normalized reason text itself (ASCII-space `btrim` equivalent), not a reason digest. Section 113 is authoritative for the exact 13-field order and byte encoding; the database verifier must implement that exact format and must not independently choose JSON, delimiter-based or digest-only serialization.

### Required controls and validation before implementation

- Canonical serialization must be byte-for-byte specified and tested across Go and PostgreSQL; do not sign ambiguous delimiter concatenations or rely on incidental JSON formatting.
- Use a constant-time MAC comparison, strict maximum assertion age, explicit clock-skew policy, key IDs/rotation overlap and fail-closed behavior.
- Include every security-relevant V129 argument in the signed payload. Reject an assertion for a different school, actor, operation, version, date, reason or predecessor.
- Prove publisher/runtime roles cannot read signing material, insert/delete replay records, replace verifier functions, or bypass the verifier. Verify SECURITY DEFINER owner, fixed search_path, PUBLIC revocation and exact EXECUTE grants.
- Test missing/forged/tampered/stale/replayed assertions, wrong actor/school/permission/operation, every argument mismatch, key rotation, rollback/retry behavior, concurrent nonce reuse and unauthorized direct SQL calls using the real restricted roles in disposable PostgreSQL.
- Treat compromise of the API signing key as compromise of the application authorization boundary; protect it as a deployment secret, monitor key use, and document emergency rotation.
- Do not claim this makes a compromised API process safe: the API is the trusted signer. It specifically prevents a database-only caller with EXECUTE but without the signing key from inventing an authenticated actor assertion.

### Alternatives rejected

- Trusting `current_user`, `session_user`, `application_name`, custom GUC actor IDs or a caller-supplied principal ID is insufficient: these do not authenticate the HTTP actor, and user-settable GUCs are forgeable.
- Giving the publisher role a broad database-side role/permission evaluation path would duplicate the complex live authorization semantics (system roles, custom delegation, overrides, explicit DENY and School Admin allow-list) and risks drift.
- Removing EXECUTE without a separately designed owner-controlled API would simply disable publication; it would not supply an authenticated provenance mechanism.

### Decision status

This is a proposed design, not an implemented or approved security control. It requires review of the canonical payload, key custody, database secret storage, replay semantics, role grants and operational rotation before any migration, grant, secret, startup or production database change. V129 and all current grants remain unchanged.

---

## 115. Explicit bounded publisher pool configuration (2026-12-17)

- **DONE (code):** The dedicated publisher pool now requires `TIMETABLE_PUBLISHER_DB_MAX_CONNS` whenever publisher credentials are configured. The value must parse as a positive signed 32-bit integer; missing, zero, negative, fractional, malformed and overflow values fail startup before a publisher connection is opened.
- **DONE (pool behavior):** The publisher connector applies this explicit value to `pgxpool.Config.MaxConns`. The ordinary runtime pool retains its existing pgxpool behavior; the new setting does not change runtime pool sizing. There is no guessed publisher default.
- **SAFETY:** The numeric value is only a per-process ceiling, not a complete deployment budget. The deployment owner must still calculate replicas × per-process publisher limit alongside runtime pools, PostgreSQL `max_connections`, migration/operations reserve, and the publisher role connection limit. Do not populate the environment setting until that budget is reviewed and deployment activation is separately approved.
- **VALIDATION:** Focused configuration/connector regression tests added; CI is expected to validate the source change. No CLI run, migration, local/persistent database, role, grant, secret, or deployment setting was changed.
- **NEXT:** Reconcile the per-process value against real deployment topology and database capacity before setting it in any environment.

## 110. Opt-in publisher pool connector (2026-12-16)

- Added `database.ConnectTimetablePublisher(ctx, cfg)`. With both dedicated credentials absent it returns `(nil, nil)` and opens no pool. Partial or invalid credentials fail before connection. A configured pair connects through `ConnectAs` using only the dedicated publisher username/password and the shared validated endpoint/SSL policy; there is no runtime identity fallback.
- Added database unit tests for disabled, partial-credential and runtime-identity rejection paths. These tests are authored but **NOT EXECUTED**.
- The helper is deliberately not called from `cmd/api.run`; API startup and all services remain on the existing runtime pool until deployment provisions and approves the dedicated role. No role, grant, secret, migration, database or deployment configuration changed.
- V129 source review reconfirms that the SECURITY DEFINER function validates actor existence/status and requires the school schedule advisory mutex, but accepts `p_actor_principal_id` as caller-supplied data and does not independently prove live `timetable.manage` authorization. Go performs live authorization in the same transaction before calling it. A dedicated DB login alone does not cryptographically bind the SQL argument to the authenticated HTTP principal; do not broaden or revoke grants until a trusted provenance mechanism and its threat model are reviewed.
- Code commits: `4e70ff52c90fb759ef480472937911f402f1e20c` (connector), `b7bb0877f54387d2c3a7bccae633e810acab65d2` (tests).

---

## 109. Missing-publisher fail-closed regression coverage (2026-12-16)

- Added repository-level tests proving `NewAcademicRepository(runtimeDB)` does not implicitly configure a publisher and `PublishTimetableVersion` returns `ErrTimetablePublisherUnavailable` when the publisher dependency is absent.
- The fail-closed test uses a recording runtime DB stub and asserts its `Begin` method is never called, directly guarding against accidental runtime-identity fallback.
- Publication integration tests are the only fixtures that receive the explicit publication dependency. Assignment setup in the leave/concurrency fixture continues to use the runtime repository constructor; it does not borrow publisher identity for ordinary assignment writes.
- Source commit: `82b03507c7d18a29b15a29a91943f45cb32991f8`; fixture separation cleanup: `8c15dda17eba9f4c9c152062a9a895e0988636c0`. Tests have **NOT BEEN EXECUTED**; this is source-level regression coverage only.

---

## 108. Explicit timetable publisher connection boundary (2026-12-16)

- AcademicRepository now has separate runtime (db) and publication (publicationDB) dependencies. Existing NewAcademicRepository(db) configures runtime access only; it deliberately does not alias the runtime pool as the publisher.
- NewAcademicRepositoryWithPublicationDB(runtimeDB, publisherDB) is the explicit injection point. PublishTimetableVersion starts its complete authorization → timezone lock → school schedule mutex → impact reload → V129 publication → commit transaction on publicationDB. The transaction-scoped impact loader continues using the same transaction, so the locks and append remain atomic.
- If the publisher dependency is absent, publication returns ErrTimetablePublisherUnavailable before opening a transaction. There is no runtime-pool fallback. Preview and ordinary academic/guardian/attendance/staff-substitution operations remain on the runtime repository.
- Publication integration fixtures now use the explicit constructor. At this stage they pass the same disposable fixture pool for both arguments to preserve existing test coverage; this proves the injection seam, not restricted-role privilege separation. Deployment/CI role proof still requires the dedicated publisher identity.
- API startup intentionally continues to construct the runtime-only repository. Publisher credentials, role provisioning, grants, migrations, secrets and school_management were not changed. Do not enable publisher startup wiring until provisioning evidence and deployment review are approved.
- Code commits: 01810e25627e49fd215ca07b66fb19a54e2a4aa7 (repository dependency), 95e1cb4b3190ae744b66287d63d33430aba95613 (fail-closed writer), d1001b5a19ff9566e5003db4b7a16b829bfbfd8f, 814d3689f5fe1fb46290c4d772b3ae4b6396600b and 9fb150eaf68af8dfb10ad44f78ca8faeb59e8ce7 (integration fixture injection). Tests have NOT BEEN EXECUTED in this environment.

---


## 107. Affected-date allocation conflict expansion (2026-12-16)

- Added `FindTimetablePublicationScheduleConflicts` in `backend/internal/repository/timetable_publication_impact.go`. It groups the immutable candidate version's recurring entries by ISO weekday, evaluates only the exact school-local affected dates from section 106, and attaches each half-open interval/resource conflict to its date.
- Validation rejects malformed/non-canonical/duplicate affected dates, invalid ISO weekdays, and malformed/non-positive intervals. Results are deterministic by date and the existing conflict evaluator's stable entry ordering.
- Added focused unit tests for Monday/Wednesday/Sunday date selection, same-day resource collisions, adjacent non-overlapping periods, invalid/duplicate dates, invalid weekdays and invalid intervals.
- **Boundary:** this evaluates allocations inside the candidate version/scope only. It does not merge competing published scopes, load all sections/entries/periods from PostgreSQL, validate assignment eligibility, inspect active future substitutions/open uncovered decisions, or expose preview/publish. Those are the next impact-loader/transaction tasks; do not treat this helper as publication readiness.
- Code commits: `887b75904592e68fc0ba398a364b9eb8d5ba63f5` (helper) and `d0067057f5b8110c62d196787dafa15b0bf4104d` (tests). Backend CI run `49716389468` was queued/pending at documentation time; do not claim validation until it completes.
- No route, migration, persistent database, role, grant, production setting or operational consumer changed. `school_management` remains untouched.

# Timetable Versioning — Assignment/Substitution Concurrency Audit

**Date:** 2026-12-15  
**Status:** 33 repository writer-prefix paths and V116–V121 schema/guards passed exact-head CI. V119 restricted version metadata list/create functions and the Timetable page draft-version manager are validated; V121 now seeds the explicit seven-day review calendar. Timing-set/weekday editing APIs and UI, publication/resolution and cross-timing-set interval enforcement remain pending.  
**Scope:** Shared school schedule mutex, effective runtime DML trust boundary, timetable version/timing-set foundation, assignment/substitution/leave concurrency, and publication rollout prerequisites.

## 1. Source paths inspected

- `backend/internal/repository/academic_assignment_repository.go`
- `backend/migrations/000060_create_staff_substitutions.up.sql`
- `backend/migrations/000061_serialize_staff_substitution_slot_writes.up.sql`
- `backend/migrations/000072_serialize_leave_and_substitution_slot_locks.up.sql`

The source review does not modify runtime behavior or schema.

## 2. Assignment-end transaction

`EndTeacherSubjectAssignmentWithResolutions` performs this sequence inside one transaction:

1. Authorize the actor.
2. Lock the target `teacher_subject_assignments` row with `FOR UPDATE`.
3. Select all `timetable_entries` linked to that assignment, ordered by entry ID, and lock them `FOR UPDATE`.
4. Compare the locked live dependency IDs with the complete submitted resolution set.
5. For each entry, either delete it or lock the selected replacement teacher-assignment row `FOR UPDATE` and update the timetable entry.
6. Write entry and assignment audit events, update the ending assignment's effective date, and commit.

The replacement assignment is therefore a second assignment-row lock acquired after the old assignment and linked entry locks. Entry triggers run inside this transaction. A failure rolls back timetable changes and audit events together.

## 3. Substitution trigger transaction

For an INSERT into `staff_substitutions`, the relevant same-kind BEFORE triggers execute alphabetically:

1. `trg_lock_v61_staff_substitution_slot` runs before the V60 validator. It locks the referenced recurring timetable-entry row `FOR UPDATE`, reads its weekday/period, then takes the substitute-teacher/weekday/period transaction advisory lock.
2. `trg_validate_v60_staff_substitution` locks the entry row again, validates school/year/date/weekday and original-teacher identity, locks original staff, then locks substitute staff and its user row, then locks the substitute's matching teacher-subject assignment `FOR UPDATE`.
3. V60 snapshots the current class/section/subject/staff/period/room data and reacquires the same transaction advisory key.
4. The later V62 principal validation trigger locks the canonical `auth_principals` row to verify active staff-principal status.
5. V71/V72 leave checks participate in the same write path. V72 leave approval takes affected teacher/day/period advisory locks in deterministic weekday/period order before checking active coverage.

The trigger chain and assignment workflow are each transactionally atomic.

## 4. Important deadlock qualification

The two workflows have different lock prefixes:

- Assignment end: assignment row → linked timetable-entry rows → optional replacement assignment row → entry-trigger resources.
- Substitution creation: timetable-entry row → substitute slot advisory key → staff/user/assignment eligibility rows → canonical principal validation.

This ordering difference is a real coordination requirement, but **it does not alone prove a deadlock**.

For the most obvious proposed cycle, assignment-end transaction A holds assignment row X and waits for entry E, while substitution transaction S holds E and waits for X. If E is linked to X, its original teacher is the teacher on X. V60 requires the substitute to differ from the original teacher, and it locks the substitute's matching assignment. Therefore that specific matching-assignment lock cannot be X for the same school/year/section/subject/teacher identity. The simple two-row X↔E cycle is structurally excluded by the existing distinct-teacher rule.

That observation is not a global deadlock proof. Assignment-end may lock a replacement assignment after entry locks; multi-entry transactions and other lifecycle/trigger resources may create additional wait dependencies. The full trigger chain, including V62 and leave checks, must be exercised under forced interleavings before declaring the system deadlock-free.

Do not solve this by taking a new advisory resource lock and then waiting for an entry row. That would invert the established V61 entry-row-first prefix.

## 5. Required forced-concurrency tests

Implement deterministic PostgreSQL integration tests with explicit synchronization barriers and bounded `lock_timeout` / statement timeout. Do not rely on sleeps as the only ordering mechanism.

### A. Assignment end vs substitution creation on a linked entry

- Prepare an assignment with at least one linked timetable entry and a distinct eligible substitute teacher with the required matching subject assignment.
- Pause assignment-end after it has acquired the assignment row; pause substitution after it has acquired the entry row.
- Release both transactions in a controlled sequence.
- Assert bounded completion (no deadlock timeout), one valid terminal outcome, and no partial mutation.
- Verify assignment effective date, timetable entry, substitution row and all corresponding audit rows as a consistent committed set.

This test must document why the substitute assignment row is distinct from the assignment being ended; it validates the structural exclusion above and checks the remaining trigger resources.

### B. Assignment end with replacement vs substitution on another linked dependency

- Use multiple entries and a replacement assignment that is also used by another concurrent substitution eligibility check where valid.
- Force the assignment-end transaction to hold its original assignment and first entry before it requests the replacement assignment.
- Force the substitution transaction to hold its own entry before it requests the shared eligibility assignment.
- Assert no deadlock, no partial replacement/removal, no duplicate active cover, and consistent audit rows.

### C. Assignment end vs substitution creation on an unrelated entry using the ending teacher as substitute

- Create an unrelated recurring entry with a different original teacher and a valid matching assignment for the teacher whose assignment is being ended.
- Force substitution to acquire its entry lock before it requests the ending teacher's assignment row.
- Verify the assignment-end guard either rejects the end due to active future cover or the substitution fails eligibility after the end commits; exactly one serializable outcome must remain.
- Assert no active cover survives without a valid matching assignment.

### D. Adjacent recurring-entry mutations

Retain separate forced-interleaving tests for substitution creation versus:
- linked timetable-entry removal;
- linked timetable-entry teacher/period update;
- two concurrent assignment-end/replacement operations affecting overlapping dependency sets.

Each test must assert row-level final state and audit atomicity, not merely that one SQL statement returned an error.

## 6. Shared versioned conflict contract

The versioned timetable must replace period-ID-only slot identity with one canonical date-resolved interval model used by:

- recurring timetable-entry create/update/delete;
- dated substitution create/cancel;
- approved leave create/update/approval;
- teacher assignment end/replacement;
- timetable version publication.

For each school-local date, resolve the applicable published version and timing set, then compare actual half-open intervals `[starts_at, ends_at)`. Two intervals conflict iff each starts before the other ends. Adjacent intervals where one ends exactly as the other starts do not overlap.

The lock identity must cover the actual conflicting resource and date, not just a version-local period ID. A candidate resource family is school + date + resource type + teacher/section/normalized room, with a deterministic interval-conflict serialization strategy. The exact key encoding and whether it uses coarse resource locks or ordered interval-bucket locks must be proven against false negatives, excessive contention and lock-order cycles before implementation.

Leave approval must resolve every affected date against the applicable timetable versions and lock all affected resource keys in a globally stable order. It must not cross-product the leave range with a timeless legacy period catalogue after versioned timing sets are active.

## 7. Exit criteria before DDL

- Forced-concurrency tests A–D pass repeatedly against PostgreSQL with bounded timeouts.
- Tests assert no deadlocks, partial commits, orphaned active substitutions, duplicate active coverage or inconsistent audit rows.
- V61/V63/V72 period-ID guards are replaced only in a coordinated switch after the new date-resolved interval validator is active for every writer.
- Publication, assignment, entry, substitution and leave paths share one documented resource-lock ordering.
- Migration rollback and legacy trigger compatibility are demonstrated before contract-stage cleanup.

**Current conclusion:** the code confirms different lock prefixes and the V60/V61/V62/V72 trigger interactions. The simple assignment-row/entry-row cycle is excluded for a substitution on the very entry linked to that same assignment, but multi-entry and cross-dependency interleavings remain unproven. No global lock order is approved, no deadlock-freedom claim is made, and no DDL should be authored until the forced tests establish the safe contract.


## 8. First forced-concurrency regression test — passed once (2026-12-08)

Added `backend/internal/repository/academic_assignment_substitution_concurrency_integration_test.go` with a deterministic linked-entry interleaving:

1. A session-level advisory lock holds the replacement teacher's exact legacy weekday/period key.
2. The real `EndTeacherSubjectAssignmentWithResolutions` repository operation locks the ending assignment and linked entry, then is observed waiting inside the recurring-entry UPDATE trigger on that key.
3. The real `CreateStaffSubstitution` operation starts for the same entry. The test waits until its INSERT is observed blocked on the entry row held by assignment-end.
4. Releasing the advisory barrier lets assignment-end replace the entry and commit. The waiting substitution must then re-read the entry, reject the now-stale original-teacher identity, and leave no substitution row.
5. Final assertions check the replacement teacher/assignment, absence of partial substitution history, and exactly one assignment-end and entry-replacement audit event.

The barrier is a real PostgreSQL advisory lock and waiter observations establish the interleaving; short polling intervals are used only to observe database lock state, not to create ordering. The test uses the dedicated PostgreSQL integration fixture and must be run with `RUN_POSTGRES_INTEGRATION_TESTS=1` and `DB_NAME=school_management_test`.

**Validation status: passed once locally against PostgreSQL** using `DB_NAME=school_management_test` and `RUN_POSTGRES_INTEGRATION_TESTS=1` (0.69s). A single successful run confirms this forced interleaving and its persisted-state/audit assertions; repeat runs are still required to check stability. It is not proof of global deadlock freedom. The test covers the linked-entry replacement path only; unrelated-entry assignment eligibility and multi-entry replacement races remain separate cases.


## 9. Replacement-assignment/substitution eligibility interleaving added (pending execution)

Added `TestTeacherAssignmentReplacementSerializesWithSubstitutionEligibilityPostgresIntegration`. The test holds the replacement teacher-assignment row, starts assignment-end first, and observes it queued on that row after locking both linked recurring entries. It then starts a substitution on a separate weekday/entry that requires the same replacement assignment and observes the INSERT queued behind assignment-end. Releasing the row barrier must let assignment-end replace both linked entries and commit first; substitution must then validate against the still-active replacement assignment and commit its dated cover.

The test asserts both timetable replacements, unchanged identity of the independently covered recurring entry, one active substitution, and the complete assignment/entry/substitution audit set. The two operations use distinct weekdays so the substitution's teacher-slot key does not overlap either recurring-entry replacement key. **First execution exposed a real deadlock (SQLSTATE 40P01):** substitution validation took FOR UPDATE on the replacement teacher's users row, then waited for the matching teacher-subject assignment. Assignment-end held that assignment row and, while replacing the recurring entry's teacher, needed the KEY SHARE lock used by the timetable_entries_teacher_school_fkey to users. The two transactions therefore formed an assignment-row ↔ users-row cycle. This was not a test-fixture or timeout issue.

### 10. Assignment-end / substitution eligibility deadlock finding and lock-mode fix

The failed TestTeacherAssignmentReplacementSerializesWithSubstitutionEligibilityPostgresIntegration exposed a concrete lock cycle:

1. Substitution V60 validation locked the substitute's staff_profiles and users rows with FOR UPDATE, then waited for the matching teacher_subject_assignments row.
2. Assignment-end already held that replacement assignment row. Its recurring-entry UPDATE changed teacher_principal_id and the timetable_entries_teacher_school_fkey required a KEY SHARE lock on the replacement teacher's users row.
3. FOR UPDATE conflicts with that FK KEY SHARE; substitution waited for the assignment row while assignment-end waited for the users row. PostgreSQL correctly detected SQLSTATE 40P01.

Migration 000092_fix_substitution_eligibility_lock_order replaces the V60 validation function and changes the original/substitute staff-profile and substitute-user row locks from FOR UPDATE to FOR SHARE. PostgreSQL FOR SHARE remains incompatible with concurrent status/profile updates that need a stronger row lock, but is compatible with FK KEY SHARE, removing the identified cycle without dropping eligibility serialization. V61 entry-row/advisory ordering, V62 canonical-principal validation, and the matching assignment FOR UPDATE remain unchanged. The down migration restores the prior V60 lock modes.

**Validation status: fix authored, PostgreSQL execution pending.** Run the replacement-eligibility test and the linked-entry regression test against school_management_test; repeat both after the first successful run. Do not mark Scenario B verified until the real forced interleaving passes and its persisted-state/audit assertions complete. This addresses the demonstrated cycle only and is not a global deadlock-freedom proof.

### 11. Assignment end versus future substitution coverage — guard added, validation pending

Scenario C source inspection found that V88 rejects a new substitution when its matching teacher assignment is already outside its effective date range, but the assignment-end path did not symmetrically reject a future active substitution already committed against that assignment. Without a reverse guard, substitution-first ordering could leave a future active cover whose substitute assignment is ended afterwards.

Migration 000093_guard_assignment_future_substitutions adds a BEFORE UPDATE guard for effective_to/revoked_at. It finds active substitutions where the assignment's teacher is the substitute and the timetable entry matches the assignment's school/year/section/subject. Ending an assignment is rejected if a cover date is after the inclusive Effective To; revocation is rejected if a cover is today or later. Existing past coverage history is not a blocker.

The serialization relies on the same matching assignment row: V60 substitution validation takes FOR UPDATE on it, and assignment-end already holds it FOR UPDATE. If substitution commits first, V93 sees the active future cover and rejects the end. If assignment-end commits first, V88 rejects the later cover because the assignment is no longer effective on the cover date. This is a focused invariant, not a proof for all timetable mutation paths.

**Regression test added:** `TestTeacherAssignmentEndRejectsFutureSubstitutionOnEndingTeacherPostgresIntegration` holds the ending assignment row, queues a future substitution first on an unrelated entry, then queues assignment-end behind it. After release, substitution must commit and assignment-end must fail under V93; the test checks the assignment and linked entries remain unchanged and only substitution history/audit commits. **Validation pending:** execute this test against PostgreSQL repeatedly alongside Scenarios A and B. The opposite lock order is covered by the V88 effective-date guard and should be added as a separate forced interleaving if needed.

## 13. Verification update — V92/V93 concurrency scenarios (2026-12-08)

The restored integration-test file on `feature/academic-assignment-lifecycle` contains all three named regression tests. After V92 and V93 were applied to the dedicated PostgreSQL test database, the user ran the exact three-test selection with `go test -count=5`.

**Observed result: 15/15 executions passed** (each scenario passed five times):

- **A — linked-entry assignment end vs substitution creation:** `TestTeacherAssignmentEndAndSubstitutionCreationSerializeOnLinkedEntryPostgresIntegration` — 5/5.
- **B — replacement assignment vs substitution eligibility:** `TestTeacherAssignmentReplacementSerializesWithSubstitutionEligibilityPostgresIntegration` — 5/5. This validates the V92 `FOR SHARE` eligibility-lock correction for the previously observed SQLSTATE 40P01 cycle.
- **C — future active substitution vs assignment end:** `TestTeacherAssignmentEndRejectsFutureSubstitutionOnEndingTeacherPostgresIntegration` — 5/5. This validates the substitution-first ordering and V93 reverse-dependency guard.

The command ended with package `PASS`. Windows printed a temporary test-executable `unlinkat` cleanup warning because the executable was still in use; this occurred after the successful Go test result and is not a test assertion failure.

**Scope qualification:** A–C are now verified for their explicit interleavings and persisted-state/audit assertions. They do not establish global deadlock freedom and do not close the remaining mutation matrix below:

1. Substitution creation vs linked timetable-entry removal.
2. Substitution creation vs linked timetable-entry teacher/period update.
3. Concurrent assignment-end/replacement operations with overlapping dependency sets.
4. Version publication vs substitution creation for an entry in the published scope.
5. Concurrent publication attempts for the same scope.
6. Cross-timing-set interval overlap races, including period edits and teacher/section/room conflicts.
7. Multi-day approved leave vs substitution creation using date-resolved timing sets.

The V92/V93 migrations and tests remain legacy period-ID/IST consumers. They must be carried forward into the eventual versioned, school-local date and interval contract; they are not that contract.

**Next audit gate:** inspect the existing recurring-entry, substitution, leave-approval and publication write paths together, then define and test one date-resolved half-open interval conflict/lock contract before authoring versioning DDL.


## 14. Recurring-entry, period-edit and leave lock-path follow-up (2026-12-08)

Read-only inspection of the current repository paths:

### Recurring timetable-entry writes

- `SaveTimetableEntry` performs INSERT/UPDATE in a transaction. PostgreSQL obtains the target row lock for UPDATE before row-level triggers run; the V63 timetable guard then takes the teacher/weekday/period advisory key and checks active current/future substitute coverage.
- `DeleteTimetableEntry` deletes in a transaction. The V60 guard rejects deletion whenever any substitution history references the entry, including cancelled/past history. The row-level delete lock serializes with V61's explicit `FOR UPDATE` of the referenced entry during substitution creation.
- This is source-path evidence for entry-row-before-slot-key ordering on the write paths. It is not yet a forced-concurrency test for entry removal or teacher/period update versus substitution creation; those remain open test cases.

### Period timing and reorder writes

- `SaveTimetablePeriod` and `ReorderTimetablePeriod` first take a year-scoped `timetable-periods:{school}:{year}` transaction advisory lock.
- For an existing period edit, the repository then locks all linked timetable entries in ascending ID order, locks the period row, and checks for active current/future substitutions before changing period timing.
- Reorder locks entries for both affected periods in ascending entry ID order, then locks both period rows in ascending period ID order. The year-scoped period-set advisory key serializes period-set edits/reorders and protects the temporary period number used during swaps.
- Substitution creation takes the referenced entry row before its teacher/day/period slot advisory key. It does not request the period-set advisory key or lock the period row in the inspected V60/V61/V92 validator path. The observed lock families therefore do not form an obvious period-set ↔ entry-row cycle; forced period-edit/reorder vs substitution tests are still required before treating this as proven.

### Approved leave path

- Leave approval takes the per-school/staff leave-timeline advisory lock before locking the pending leave request row.
- The approval UPDATE invokes V72, which acquires all school period/day slot advisory keys for the request date range in deterministic `(weekday, period_id)` order, then checks for active current/future substitutions.
- After the UPDATE/trigger path, the repository locks the active staff profile, projects daily attendance rows and writes audit events in the same transaction.
- Substitution creation takes its entry row and shared substitute slot key before checking approved leave. It does not take the leave-timeline advisory key or lock the leave request row in the inspected trigger path. The shared slot key provides the intended serialization point for the leave-vs-substitution outcome.
- V72 currently cross-joins every period in the school with every date in the leave range, rather than resolving the timetable applicable to each school-local date. This is intentionally conservative legacy locking, but it over-locks unrelated academic-year periods and cannot represent distinct timing sets or overlapping intervals with different period IDs.

### Remaining verification

Add bounded PostgreSQL forced-interleaving tests for:
1. Substitution creation vs entry deletion (assert history protection and no orphaned substitution).
2. Substitution creation vs entry teacher/period update (assert one serial outcome and snapshot consistency).
3. Substitution creation vs period timing edit/reorder (assert active-cover guard or new timing snapshot, with atomic audit state).
4. Leave approval vs substitution on each applicable date/period, including multi-day ranges and partial-day leave semantics.

Do not change these legacy locks independently. The versioned implementation must replace the slot key, conflict predicate and leave lock expansion as one coordinated protocol.


## 15. Next forced interleaving added — substitution vs entry deletion (2026-12-08)

Added `TestSubstitutionCreationSerializesWithTimetableEntryDeletionPostgresIntegration` to `backend/internal/repository/academic_assignment_substitution_concurrency_integration_test.go`.

The test holds the exact V61 substitute/weekday/period advisory key, starts real substitution creation, and waits until PostgreSQL reports that INSERT waiting on the held key. Because V61 acquires the recurring timetable-entry row first, the test then starts the real repository DELETE and waits until PostgreSQL reports the DELETE blocked on that entry. Releasing the advisory barrier must let substitution commit first; the queued DELETE must then fail with the wrapped `ErrTimetableHistoryProtected` sentinel because V60 preserves all substitution history.

Final-state assertions require the recurring entry to remain, exactly one active dated substitution to exist, no timetable-entry-deleted audit event, and exactly one substitution-assigned audit event referencing the entry. The test uses a bounded 45-second context and 10-second waiter-observation deadlines.

**Validation status: added, not yet executed locally.** Run this test repeatedly against the dedicated PostgreSQL integration database before marking the deletion interleaving verified. The test does not yet cover substitution vs entry teacher/period update or period timing/reorder operations.


## 16. Next forced interleaving added — substitution vs recurring-entry update (2026-12-08)

Added `TestSubstitutionCreationSerializesWithTimetableEntryUpdatePostgresIntegration` to the PostgreSQL integration test file.

The test creates a second valid teacher assignment and a second period, then holds the V61 substitute/day/period advisory lock. It starts substitution creation and waits until the INSERT is blocked on that advisory key (after V61 has locked the recurring entry row). It then starts the real `SaveTimetableEntry` repository update, changing the recurring entry's teacher, teacher-assignment link, period and weekday, and waits until PostgreSQL reports the UPDATE blocked on the entry row. After releasing the barrier, substitution must commit first and the queued update must fail with `ErrTimetableSubstitutionConflict` from the V63 guard.

The final assertions require the original recurring teacher and period to remain unchanged, the active substitution and its audit event to exist, and no timetable-entry-updated audit event to be written. This covers the substitution-first ordering for a combined teacher/period/weekday update; the reverse ordering (update commits first, then substitution must validate against the new entry state and reject stale entry details) remains a separate useful assertion.

**Validation status: added, not yet executed locally.** Run this test repeatedly against the dedicated PostgreSQL integration database before marking it verified.

## 17. Leave-approval lock-scope reduction (V94, 2026-12-08)

V72 acquired the staff/day/period advisory key for every period in the school for every weekday represented in the leave interval. The key format and deterministic order correctly serialize approval with V61 substitution creation, but the scope included period IDs from academic years that could not contain any date in the leave interval. This increased lock contention between otherwise unrelated leave approvals and substitution writes.

V94 replaces only the lock-expansion query. It joins timetable periods to academic years for the same school whose date ranges overlap `NEW.start_date..NEW.end_date`, then retains the existing distinct `(weekday, period_id)` ordering and exact V72/V60/V61 advisory-key format. A leave interval crossing academic-year boundaries includes every overlapping year; non-overlapping historical/future years are excluded. The active-substitution conflict predicate, trigger event, error code/constraint and substitution-side lock path are unchanged. The down migration restores the V72 school-wide expansion.

This is a bounded contention reduction, **not** the final date-resolved timetable contract: it still locks every period in each overlapping academic year for each weekday in the leave range, including periods not scheduled for that staff member. It does not change half-day leave semantics or claim interval-level precision.

**Validation status:** migration and rollback authored; application against the dedicated PostgreSQL test database and leave-vs-substitution concurrency regression checks are pending. Do not mark V94 verified until both directions have been applied and the targeted integration coverage has passed.

V94 regression coverage: `staff_leave_substitution_v94_lock_scope_integration_test.go` holds the exact legacy-compatible advisory key for a period in a non-overlapping academic year and asserts that approval of a leave request in the target year completes without waiting for that unrelated lock. This is intended to fail against V72's school-wide period expansion and pass with V94. Database execution remains pending.

Period-edit race regression coverage: `timetable_period_substitution_concurrency_integration_test.go` forces substitution creation to acquire the timetable entry before the period editor, pauses substitution on the exact legacy slot advisory key, and confirms the period editor waits on the entry then rejects the timing change after the substitution commits. Database execution is pending.

## 18. Period reorder versus substitution creation — forced interleaving added (2026-12-08)

Added `TestTimetablePeriodReorderSerializesBehindSubstitutionCreationPostgresIntegration`. It creates two adjacent periods and a recurring entry in the target period, holds the substitute teacher's exact legacy weekday/period advisory key, then starts real substitution creation. Once PostgreSQL confirms substitution creation is waiting on that key (after it has locked the recurring entry), the test starts `ReorderTimetablePeriod` and observes its linked-entry `FOR UPDATE` query waiting on the same entry.

After releasing the advisory barrier, substitution must commit first and reorder must return `ErrTimetableSubstitutionConflict`. Final assertions require both period numbers to remain unchanged, no reorder audit event to be written, and exactly one active substitution to exist. This covers the substitution-first interleaving for a two-period adjacent swap; it does not establish global lock-order safety or cover the reverse ordering.

**Validation status: authored; PostgreSQL execution pending.** Run the targeted test against `school_management_test` before marking this interleaving verified.

## 20. Multi-day leave versus substitution — expanded regression scope (2026-12-08)

The shared-slot forced-interleaving regression now places the Monday substitution inside a five-calendar-day, full-day leave request rather than using a one-day request. This exercises V94's date-series lock expansion across weekdays and confirms that the Monday period key still serializes with V60/V61 substitution creation. The test continues to require exactly one successful write, one domain conflict, and no persisted state in which both the leave and cover are active.

**Partial-day semantics remain intentionally conservative and need an explicit product decision before changing the database predicate.** The current V72/V94 trigger locks slots for every date in the request interval and its overlap predicate checks only the inclusive date range; it does not inspect `duration_type` or `half_day_session`. Therefore a half-day approved leave currently blocks substitution for the whole cover date. That avoids an unsafe assumption about which timetable periods belong to first/second half when period timings and school-local date resolution are not yet modeled in this lock contract. Do not narrow the conflict predicate to half-day sessions until the canonical date-resolved interval model can map session boundaries to actual timetable intervals and apply the same rule to both leave approval and substitution creation.

**Validation:** the multi-day forced-interleaving test is authored; CI execution is pending. No production SQL or half-day behavior changed.

## 19. Reverse period reorder versus substitution ordering — forced interleaving added (2026-12-08)

Added `TestSubstitutionCreationSerializesBehindTimetablePeriodReorderPostgresIntegration` for the opposite ordering from section 18. The test holds the target period row in a separate transaction, starts the reorder, and waits until PostgreSQL confirms the reorder is blocked on that period row. Because reorder locks linked timetable entries before period rows, it already owns the recurring entry at this point. The test then starts substitution creation and waits until its insert is blocked by the entry lock. Releasing the period-row barrier lets reorder commit first; substitution creation must then complete successfully.

Final assertions require the adjacent period numbers to be swapped, exactly one reorder audit event to exist, and exactly one active substitution to exist. This establishes the reorder-first ordering for this adjacent-period case; it does not prove every period-set mutation or every leave/substitution ordering.

**Validation status: authored; PostgreSQL execution pending.**


## 21. Shared replacement-assignment dependency across concurrent assignment ends

A previously proposed overlapping assignment-end scenario is feasible and should be tested explicitly. V87's overlap guard is keyed by school/year/section/subject/teacher, so two different teachers can have active assignments for the same section and subject. Both source assignments can therefore be resolved to one third, ongoing replacement assignment for that same scope.

### Deterministic fixture

- One school, one academic year, one section and one subject.
- Source assignment A belongs to teacher A; source assignment B belongs to teacher B. Both are currently effective and ongoing.
- One replacement assignment belongs to teacher C, is currently effective and ongoing, and matches the same school/year/section/subject.
- Teacher A and teacher B each own at least one linked recurring entry. Use distinct weekday/period slots so the test isolates replacement-assignment row serialization rather than section/teacher/room slot conflict.
- Both assignment-end transactions request replacement with the same teacher-C assignment and end effective today (the current API rule while recurring entries exist).

### Forced interleaving and expected outcome

1. Start transaction A and transaction B together. Each locks its own source assignment and its own linked timetable-entry set.
2. Force both to reach the SELECT FOR UPDATE of the shared replacement assignment. Observe the PostgreSQL wait edge; do not rely on a sleep-only race.
3. Allow the lock winner to replace its entry set, write its audit events, end its source assignment, and commit.
4. The waiting transaction must then acquire the still-eligible replacement assignment, revalidate its own source/entry dependency set, replace its entries, end its source assignment, and commit.
5. Both operations should succeed serially. The shared replacement remains ongoing; all moved entries reference it; neither source remains ongoing; each entry has exactly one reassignment audit and each source has exactly one end audit.

### Negative controls and safety assertions

- A second attempt to end either already-ended source must fail without changing entries or adding audit rows.
- If the two source entries are deliberately put in the same section slot, the existing timetable conflict guard must reject the conflicting write atomically; do not misclassify that expected slot conflict as replacement-row serialization failure.
- Inject an audit failure in either transaction and assert that only that transaction rolls back; the other transaction's committed replacement remains intact.
- Assert bounded wait and no SQLSTATE 40P01 deadlock across repeated runs.

**Scope:** This tests two distinct source assignments sharing one replacement row. It does not establish safety for arbitrary overlapping lock sets, same-source duplicate requests, publication writes, or date-resolved interval conflicts.


### Validation — shared replacement assignment (2026-12-08)

Added `TestConcurrentTeacherAssignmentEndsSerializeOnSharedReplacementAssignmentPostgresIntegration` to `backend/internal/repository/academic_assignment_substitution_concurrency_integration_test.go`. The test uses two distinct source assignments and one shared ongoing replacement assignment, holds the replacement row in a barrier transaction, and observes both real assignment-end operations waiting on that row before releasing it. It asserts that both operations commit serially, both source assignments end, both linked entries move to the shared replacement, and the expected per-entry reassignment and per-assignment end audit events are present.

**CI validation: passed** on commit `bd4d0bd3f777ef2f2a0b14415f5617ac55e2dcf2` in Backend CI run `48047682586`: the complete backend test suite, PostgreSQL integration tests, and `go vet` all completed successfully. The new integration test was included in that run. This closes the execution-pending status for this exact shared-replacement interleaving; it does not establish safety for arbitrary overlapping dependency sets or global deadlock freedom. Repeated local `-count=5` execution remains useful additional stability evidence, but is not required to treat the CI run as a pass.


## 22. CI verification update — legacy mutation interleavings (2026-12-08)

Backend CI run `48047682586` completed successfully on commit `bd4d0bd3f777ef2f2a0b14415f5617ac55e2dcf2`. The workflow explicitly sets `RUN_POSTGRES_INTEGRATION_TESTS=1`, applies every migration to an ephemeral PostgreSQL 18 database, runs `go test -count=1 -p 1 ./...`, and then runs `go vet ./...`. Both the full backend test step and vet step passed.

Because the integration gate was enabled, this run also executes the repository's existing PostgreSQL interleaving tests, including:

- `TestSubstitutionCreationSerializesWithTimetableEntryDeletionPostgresIntegration`.
- `TestSubstitutionCreationSerializesWithTimetableEntryUpdatePostgresIntegration` and `TestTimetableEntryUpdateBeforeSubstitutionCreationRejectsStaleEntryPostgresIntegration`.
- `TestTimetablePeriodEditSerializesBehindSubstitutionCreationPostgresIntegration`.
- `TestTimetablePeriodReorderSerializesBehindSubstitutionCreationPostgresIntegration` and `TestSubstitutionCreationSerializesBehindTimetablePeriodReorderPostgresIntegration`.
- `TestStaffLeaveApprovalDoesNotLockPeriodsFromNonOverlappingAcademicYearsPostgresIntegration`.
- `TestConcurrentTeacherAssignmentEndsSerializeOnSharedReplacementAssignmentPostgresIntegration`.

**Result:** the listed test cases passed as part of the full backend CI run, each once (`-count=1`). This upgrades their earlier execution-pending entries in Sections 15–21 to CI-verified for the exact tested interleavings. It does not supply repeated-run stability evidence, prove arbitrary lock-set safety, or establish global deadlock freedom. The half-day leave rule remains conservative, and all version-publication/date-resolved interval scenarios remain design-stage gates.


## 15. Composite entry/period/year FK — migration preflight and rollout gates (2026-12-08)

The legacy schema inspection confirms that all four candidate columns are present and non-null on both sides:

- Parent: `timetable_entries(id, school_id, academic_year_id, period_id)`.
- Child: `staff_substitutions(timetable_entry_id, school_id, academic_year_id, period_id)`.

The existing V26/V60 constraints independently scope the entry by `(id, school_id)`, the academic year by `(academic_year_id, school_id)`, and the period by `(period_id, school_id, academic_year_id)`. The V60 trigger also verifies that the supplied period equals the referenced entry's period and then makes the entry/period/year identity immutable. The composite FK is therefore an additional declarative integrity layer, not a replacement for the trigger's runtime checks or the immutable-history guard.

### Required preflight

Before adding the parent candidate key or child FK, run this read-only check on a production-like copy and record that it returns zero rows:

```sql
SELECT ss.id,
       ss.timetable_entry_id,
       ss.school_id,
       ss.academic_year_id,
       ss.period_id,
       te.academic_year_id AS entry_academic_year_id,
       te.period_id AS entry_period_id
  FROM public.staff_substitutions ss
  LEFT JOIN public.timetable_entries te
    ON te.id = ss.timetable_entry_id
   AND te.school_id = ss.school_id
   AND te.academic_year_id = ss.academic_year_id
   AND te.period_id = ss.period_id
 WHERE te.id IS NULL
 ORDER BY ss.id;
```

Also inventory row counts and constraint/index definitions before and after the migration. Do not "repair" mismatches by rewriting substitution history or snapshots. A mismatch requires an explicit, reviewed data-repair decision before the constraint is introduced.

### Expand/validate/contract sequence

1. Add the exact parent unique key on `timetable_entries(id, school_id, academic_year_id, period_id)`. Although `id` is already globally unique, PostgreSQL requires a matching unique key for the referenced composite column list.
2. Add the child composite FK as `NOT VALID`, retaining the existing three scope FKs and all V60/V60-history triggers.
3. Validate the new FK in a separate migration/deployment step after preflight and operational lock-duration review.
4. Keep the old FKs until the new relationship has been validated in every supported environment and rollback has been rehearsed. Any later removal of redundant constraints is a separate contract decision, not part of the expand migration.
5. Test both valid writes and rejected cross-entry period/year combinations, plus cancellation/history immutability and delete-restrict behavior. Verify that no legacy ID or substitution snapshot changes.

The parent unique key is logically guaranteed by the primary key's uniqueness but still needs its exact declared column order for FK eligibility. The FK protects only the identity association; it does not solve date-resolved interval conflicts, publication concurrency, or tenant-timezone handling.

**Decision:** this is a viable additive legacy integrity improvement, subject to preflight, lock-duration review, and migration/rollback tests. It is not authorization to implement the versioned timetable schema or to remove existing guards. No runtime code or migration was changed in this section.

## 23. Source-level lock-order verification for substitution writes (2026-12-08)

A read-only pass over `staff_substitution_repository.go` and migrations V60, V61, V92 and V94 confirms the following concrete legacy write path:

1. `CreateStaffSubstitution` begins a transaction, authorizes the actor, reads the recurring entry's `period_id`, then inserts the substitution. The initial period lookup is not itself a row lock; the database BEFORE INSERT triggers provide the serialization/validation boundary.
2. V61's `trg_lock_v61_staff_substitution_slot` locks the referenced `timetable_entries` row with `FOR UPDATE`, reads weekday/period, then acquires the legacy advisory key `school:substitute:ISO-weekday:period`.
3. V60's validation trigger then locks the same entry, verifies school/year/date/weekday and teacher identity, checks original/substitute staff eligibility and the matching subject assignment, and snapshots the recurring entry/period data. It also acquires the same legacy substitute slot key before returning.
4. V92 changes substitute staff/user eligibility row locks to `FOR SHARE` to permit FK `KEY SHARE` while retaining serialization against status changes. The assignment row remains a separate eligibility serialization resource.
5. V72/V94 leave approval takes the compatible legacy advisory keys for each date/weekday/period in deterministic order. V94 limits periods to academic years overlapping the leave interval; it does not change the key identity.

### Implications for version publication

- The existing substitution writer does not acquire a school/year/scope/date publication lock, and its recurring-entry identity is still a legacy `timetable_entries.id` plus `period_id`. A publication implementation cannot claim serialization merely because it locks a version row, period row, or one of the V60/V61 advisory keys.
- The V61/V60 path owns the entry row before it waits on the substitute-slot advisory key. Any new publication or schedule mutation that waits on the entry after holding a new scope lock could create a lock-order inversion. The shared protocol must be designed around the actual trigger order and verified with forced PostgreSQL wait edges.
- V94's deterministic legacy key is period-ID based and leave approval expands it across overlapping academic years. It is not a date-resolved clock-interval identity and cannot prevent conflicts between different period IDs whose wall-clock intervals overlap in different timing sets.
- Substitution snapshots are written by the V60 trigger from the live recurring entry/period. The versioned resolver must preserve this historical snapshot contract and must not silently repoint existing substitution rows when a publication becomes effective.

**Gate remains unchanged:** no publication DDL, resolver write path, or weakening/replacement of V60–V94 guards is approved by this source review. Before implementation, define one shared date-resolved interval/resource identity and acquire its locks in a stable order across publication, substitution, leave approval, recurring-entry mutation and assignment replacement. Add forced tests for both transaction orders and assert actual PostgreSQL blocking edges, persisted snapshots, ledger state and audit atomicity.

## 24. Reusable PostgreSQL forced-interleaving test harness (2026-12-08)

A source review of the existing repository integration tests confirms that the project already has the primitives needed for deterministic publication races:

- `newPostgresIntegrationRepository(t)` provisions the isolated PostgreSQL-backed repository and authenticated school actor.
- Existing race tests create isolated academic years, sections, subjects, periods, staff principals, assignments and recurring entries with unique suffixes.
- A dedicated pooled connection can hold a transaction-scoped/advisory barrier while repository operations run concurrently.
- Tests observe actual lock waits via `pg_locks` (advisory waiters) or `pg_stat_activity.wait_event_type='Lock'`, with bounded deadlines; they do not rely on sleeps alone to create the race.
- Outcomes are asserted after both goroutines finish, including final timetable/assignment state, substitution history and audit rows.

### Proposed publication test decomposition

Keep each race independently diagnosable rather than combining all cases into one large test:

1. `TestTimetablePublicationWaitsForSubstitutionAndRejectsDependencyPostgresIntegration`: substitution transaction owns the date-resolved slot resource first; publication waits; after substitution commits, publication must reject or enter an explicit resolution workflow. Assert no new ledger row, draft remains editable, substitution snapshots remain byte-for-byte unchanged, and no publication audit is written.
2. `TestSubstitutionResolvesPublishedTimetableAfterPublicationCommitsPostgresIntegration`: publication owns the resource first; substitution waits; after publication commits, substitution resolves exactly one complete effective version and snapshots the selected entry/period. Assert one ledger successor and one substitution.
3. `TestConcurrentTimetablePublicationsAppendSingleSuccessorPostgresIntegration`: two publishers target the same school/year/scope/effective date lineage. Force the second to wait behind the first; exactly one successor commits, the loser returns a stable domain conflict, and the ledger remains linear with one audit.
4. `TestDefaultPublicationSerializesWithSectionOverrideResolutionPostgresIntegration`: race a school-default publication with a section-scoped publication/resolution. Assert the resolver chooses the section override when one is effective and otherwise the default; never merge the two allocation sets.
5. `TestTimetablePublicationRejectsExistingFutureSubstitutionDependencyPostgresIntegration`: seed a future substitution referencing the current effective schedule, then attempt a publication that would reinterpret its entry/period. Assert explicit conflict and immutable substitution snapshots.

### Test correctness constraints

- Each test must prove the waiting transaction's actual PostgreSQL lock edge before releasing its barrier, using backend PID/application_name where practical to avoid matching unrelated test queries.
- Assert both transaction orders, not merely a successful final state from one order.
- Assert publication ledger cardinality, predecessor/successor linkage, effective-date boundaries, immutable version content, draft state, substitution row/snapshots, and audit cardinality after commit/rollback.
- Include same-school/year/scope serialization and cross-school/year/section isolation controls.
- Use a single shared helper only for fixture creation and bounded lock-wait observation; keep each test's lock acquisition order and expected domain result explicit in the test body.

**Implementation gate:** these are test names and acceptance criteria, not claimed existing tests. The current test suite only proves the legacy assignment/substitution and period/substitution lock interactions. Do not add production publication code until the tests can target the proposed shared date-resolved lock primitive and the full writer lock order (including leave approval and recurring-entry/period edits) has been reviewed.


## 25. Reverse assignment-end/substitution interleaving and period-set lock order — source verification (2026-12-08)

A follow-up repository search found that the reverse assignment-end-first ordering is already covered by the existing PostgreSQL integration test `TestTeacherAssignmentReplacementSerializesWithSubstitutionEligibilityPostgresIntegration` in `backend/internal/repository/academic_assignment_substitution_concurrency_integration_test.go`. It holds the replacement assignment row, queues assignment-end until it is waiting on that row, then queues substitution creation behind the same eligibility row. After release, assignment-end commits first and substitution creation resolves successfully against the still-effective replacement assignment. The test asserts the two reassigned entries, independent substitution entry, active substitution row, and corresponding audit rows. This complements `TestTeacherAssignmentEndRejectsFutureSubstitutionOnEndingTeacherPostgresIntegration`, which covers the other assignment-row winner/dependency outcome.

**Correction to the previous continuation note:** the reverse-order test is not a missing test and should not be duplicated. The remaining validation gap is repeated-run stability and broader lock-set coverage, not the existence of this specific ordering test.

### Period mutation lock order

A source read of `lockTimetablePeriodSet`, `SaveTimetablePeriod`, and `ReorderTimetablePeriod` confirms:

1. Period-set mutation first acquires transaction advisory key `timetable-periods:<school_id>:<academic_year_id>`.
2. Existing period edit then locks linked `timetable_entries` in ascending entry ID, followed by its `timetable_periods` row.
3. Reorder locks the linked entries for both periods in ascending entry ID, then locks both period rows in ascending period ID.
4. Substitution creation does not acquire the period-set advisory key; its trigger locks the recurring entry before the teacher/day/period advisory key.

This is the intentional entry-before-period-row ordering documented by the existing forced-interleaving tests. The period-set advisory lock serializes period-set writers with each other, but it is not a date-resolved substitution/publication lock. A future publication lock must not be assumed compatible merely because it uses an advisory lock; its exact acquisition point relative to entry rows, assignment rows, leave approval, and substitution slot locks still requires a shared lock-order design and forced tests.

**Validation:** read-only source verification only. No test or production code was changed by this section. The existing CI run on `ebce3603b4cbdfbfca27ab085ccee933196443ce` remains the validation run for the current branch state; frontend Playwright status must be reported separately when complete.


## 26. Cross-writer lock-order matrix and publication protocol boundary (2026-12-08)

This matrix consolidates the verified acquisition order from the current repository. It is a source-audit artifact, **not** an approved global lock order. “Not acquired” means the reviewed path does not take that resource in the inspected transaction/trigger path; it must not be generalized to unrelated code paths.

| Writer/path | Verified acquisition order | Concurrency implication |
|---|---|---|
| Substitution create (repository + V61/V60/V62) | Insert transaction → recurring-entry row FOR UPDATE (V61) → legacy teacher/day/period advisory key → eligibility/assignment/profile checks (V60/V92) → canonical principal lock (V62) → substitution snapshots/history | Entry-first is an existing invariant. A new lock taken before the entry row can invert against another writer that owns the entry and then waits on that new lock. |
| Assignment end/replacement | Source assignment row FOR UPDATE → linked recurring-entry rows in ascending ID → replacement assignment row/eligibility checks → entry changes and assignment end → audit | Assignment-first is an existing invariant. Multi-assignment operations need a stable assignment ordering before entry ordering; publication must not introduce an opposing entry-first/assignment-second edge. |
| Period edit | School/year period-set advisory key → linked recurring-entry rows in ascending ID → period row → overlap/entry updates | Period-set key serializes period-set writers, but is not shared by substitution and does not identify a date-resolved clock interval. |
| Period reorder | School/year period-set advisory key → linked entries for both periods in ascending entry ID → period rows in ascending period ID → reorder writes | Preserve sorted row acquisition. Do not replace with caller/input order. |
| Leave approval (V72/V94) | Legacy teacher/day/period advisory keys acquired in deterministic (day_of_week, period_id) order → active-substitution conflict checks and approval work | The key is period-ID based and expanded over relevant academic years; it does not serialize different period IDs with overlapping wall-clock intervals. Its order must be reconciled with any new interval resource. |
| Timetable publication | Not implemented | No current runtime lock order exists to extend. The proposed scope lock must not be selected until all writer paths are covered by a common resource model and both-order PostgreSQL tests. |

### Protocol boundary — decisions deliberately not made

1. Do not declare “scope advisory lock first” or “entry row first” as the global protocol. The current writers have distinct leading resources (assignment row, period-set advisory key, entry row, leave slot keys); choosing one ordering without migrating every writer can create a cycle.
2. Do not use only period_id as the shared interval identity. Different periods/timing sets may overlap in wall-clock time, while existing leave/substitution keys compare period IDs.
3. Do not acquire a new date-resolved lock only in publication/substitution. Leave approval, assignment end/replacement, recurring-entry mutations and period edits must participate whenever they can change or consume the same date-resolved schedule/eligibility decision.
4. Before implementation, specify: canonical resource tuple; timezone/date expansion; half-open interval overlap predicate; resource-key sort order; which transaction owns each resource; lock mode; and retry/domain-conflict behavior. Then build a single reusable lock helper and migrate writers in a staged, compatibility-safe sequence.
5. Tests must prove both directions for every pair that shares a resource, including period edit/reorder vs substitution, leave approval vs substitution, assignment replacement/end vs substitution, and publication vs each of those writers. Observe the exact backend PID and PostgreSQL wait edge before releasing test barriers.

**Current decision:** keep the timetable versioning work at design/source-audit stage. This matrix does not authorize schema, migration, API or UI changes. The architecture decision in TIMETABLE-VERSIONING-MIGRATION-PROPOSAL.md remains approved at product/design level; the detailed shared-lock implementation contract remains open.

**Validation:** documentation-only change; no local tests claimed. CI for preceding commit 06d2d85d64cff18b2085769878d963cd6a8a079c is still running at the time of this update (backend PostgreSQL integration suite and frontend Playwright suite).


## 27. Current timezone-lock prefix and remaining V63 calendar gap (2026-12-15)

Read-only verification against branch `feature/academic-assignment-lifecycle` (source head before this documentation update: `99add3cc0c1d3140f39169b78e142e32ff86be1a`) corrects the earlier lock matrix. The timezone rollout has changed the transaction prefixes, but it has not replaced the legacy period-ID resource identity.

### Current repository transaction prefixes

| Writer | Verified application-level acquisition order | Trigger/resource behavior still relevant |
|---|---|---|
| Timetable period create/edit/reorder | transaction → school timezone row via `lockAndVerifySchoolTimezone` → school/year period-set advisory key → linked entries ordered by ID (edit/reorder) → period rows ordered by ID | Period overlap and substitution guards still operate on the V26 year-wide period catalogue. |
| Timetable entry create/update | transaction → school timezone row → insert/update entry | V63 entry trigger takes the legacy teacher/weekday/period advisory key and checks current/future substitution rows using a fixed IST date (see below). |
| Substitution create | transaction → school timezone row → read entry period → insert; V61 BEFORE trigger locks recurring entry FOR UPDATE → substitute/weekday/period advisory key → V60 eligibility locks/snapshots | The trigger key is period-ID based, not clock-interval based. |
| Assignment end/replacement | transaction → school timezone row → source assignment row / linked entries in the repository's established order → replacement eligibility/assignment work | V101 replaces the V93 fixed-IST assignment guard with school-local date evaluation; assignment/entry lock order remains a separate resource prefix after timezone. |
| Leave decision/approval | transaction → school timezone row → per-school/staff advisory key → leave request row FOR UPDATE → UPDATE; V111 reacquires/validates the school timezone and V94 slot locks are taken in sorted (weekday, period_id) order | V111 updates the leave guard to school-local date but deliberately retains V94's period-ID lock set. Trigger/tuple-lock ordering must still be tested, not inferred from SQL source alone. |
| Substitution cancellation/replacement | transaction → school timezone row → target substitution row lock/update | Historical snapshots remain immutable; cancellation/replacement writes preserve audit atomicity. |

The shared timezone-row prefix is a useful serialization boundary against Platform Admin timezone changes. It does **not** make the later assignment, entry, period-set, staff-timeline and slot-resource locks globally ordered, and it does not solve cross-timing-set clock overlap.

### Confirmed remaining fixed-IST timetable guard

V63's installed replacement function `public.guard_v60_timetable_substitution_history()` still declares:

- `v_today_ist := (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date`;
- current/future cover checks against that value on timetable-entry UPDATE;
- the same fixed-IST boundary for the active-substitution slot-reuse check on INSERT/UPDATE.

The current V101 migration replaces the V88 and V93 assignment guards, V111 replaces the V60 principal/staff and V71 leave guards, and V112 replaces the V60 login guard. None of those migrations replaces the V63 timetable-entry history/slot guard. Therefore, a non-Asia/Kolkata school can still receive a different current/future decision from this active timetable trigger around local midnight, despite the repository transaction already locking and validating the school's configured timezone.

This is a concrete remaining timezone-consumer gap. It must be fixed additively in a separately reviewed migration while preserving V63's exact semantics:
- DELETE remains blocked for every referenced substitution-history row;
- UPDATE remains blocked only for active covers on/after the school's local date;
- INSERT/UPDATE retains the same teacher/day/period advisory key and active-cover predicate until a separately tested interval-lock migration replaces it;
- no substitution FK, snapshot or historical row is rewritten.

### Required proof before changing the guard

1. Inspect the actual installed trigger names/order for `timetable_entries` and the V61 substitution trigger. Establish whether the BEFORE trigger can safely acquire/verify the school timezone row without inverting the established entry-row-first substitution path. Do not assume PostgreSQL tuple-lock timing from the SQL text.
2. Add PostgreSQL integration coverage for two configured timezones on opposite sides of local midnight, covering timetable-entry update, slot reuse, history-protected delete, and concurrent substitution creation. Assert the exact local-date boundary and both transaction orders with bounded lock-wait observation.
3. Preserve the existing V61/V63 advisory key format for this isolated timezone correction. Do not combine the fix with a new interval-resource protocol.
4. Only after this consumer is tenant-local should the versioning work proceed to the separate half-open interval/resource-key design across timing sets.

**Decision:** the timezone row lock is now a common prefix in the inspected repository write paths, but the global lock protocol remains unapproved. V63 is the next concrete migration/test batch. No DDL, runtime code or test was changed by this audit.

**Validation:** source-only GitHub inspection; no local or persistent database was accessed and no tests were run. The exact source head had successful backend/frontend CI before this documentation-only checkpoint; do not rerun unchanged application tests.


## 28. V113 tenant-calendar correction added; lock proof still open (2026-12-15)

### Implemented on the feature branch

- Added migration V113, `000113_use_school_timezone_for_timetable_substitution_history_guard`, replacing the active V63 function body without changing its trigger name or attachment.
- Current/future cover checks now use `school_local_date(NEW.school_id, statement_timestamp())` after the secured `lock_school_timezone_row(NEW.school_id)` helper. Fixed `Asia/Kolkata` comparison is removed from this guard.
- DELETE remains blocked whenever any substitution-history row references the timetable entry. UPDATE remains blocked only for active covers on/after the affected school's local date. INSERT/UPDATE retains the exact V63 teacher/weekday/period advisory key and active-cover predicate.
- No timetable/substitution rows, FKs, snapshots, audit history or existing period IDs are migrated. V113 is function-only and has a rollback migration restoring the V63 function body.
- Added a PostgreSQL integration test that checks the installed guard definition/trigger attachment and proves that the same fixed UTC instant resolves to different dates for `Pacific/Kiritimati` and `Pacific/Pago_Pago`.

### Trigger and lock-order interpretation

- `trg_guard_v60_timetable_substitution_update` and `trg_v88_timetable_assignment_effective_range` are both BEFORE ROW triggers on timetable entries. PostgreSQL executes same-kind triggers in name order; the V60 guard is called before the V88 assignment guard. V88 already acquired the secured school timezone row lock before evaluating its local date. V113 moves that same school-row lock/date resolution into the earlier V60 guard; it does not add a new lock resource or change the V61 entry-row-first then teacher/weekday/period advisory sequence.
- Supported repository writes acquire `lockAndVerifySchoolTimezone` before entry/substitution row work. Substitution create remains timezone row → entry row (V61) → slot advisory key. Timetable entry writes remain timezone row → entry DML → same slot advisory key. The shared prefix is preserved for application paths.
- This is **not** proof that arbitrary direct SQL writers have no lock inversion: the pre-existing V88 BEFORE ROW guard already takes the school-row lock while a timetable row update is being processed. V113 retains the same secured helper pattern. The forced PostgreSQL two-transaction tests remain required before broadening this pattern into the new versioned/interval lock protocol.

### Validation boundary

- Added `staff_substitution_v113_calendar_integration_test.go`; it checks source definition/trigger presence and explicit cross-timezone date resolution. It does not yet prove the full active-substitution UPDATE/slot-reuse behavior or both directions of a concurrent timezone-change race.
- Backend and Frontend CI were triggered for code head `297ac6e054264046564d3b552863f9e45a71f2a6`; both were still running at documentation time. Do not claim the migration/test passes until Backend CI completes. Frontend CI is unchanged application code but is reported for completeness.
- No local or persistent database was accessed. No migration was applied locally. No production role, credential or DB state changed.

**Next:** review exact-head Backend CI logs/results; fix only any reproduced issue. Then add the active-cover boundary/slot-reuse behavior test and a bounded lock-wait interleaving test before closing the V63 timezone gap. Timetable versioning DDL remains blocked until the separate cross-timing-set half-open interval resource protocol is proven.


## 29. V113 behavior test and exact-head CI closure (2026-12-15)

This section supersedes the earlier validation limitation in section 28.

### Expanded PostgreSQL integration coverage

The V113 integration test now exercises both directions of the tenant-local date boundary, not only the helper output:

- It chooses `Pacific/Pago_Pago` or `Pacific/Kiritimati` dynamically so the school's current date differs from IST regardless of the CI runner's UTC hour.
- When a cover is current for the school but already past by IST, recurring timetable UPDATE is rejected with the V63 current/future-cover error and substitute weekly-slot reuse is rejected with `ux_staff_substitutions_substitute_period_active`.
- When a cover is current by IST but already past for the school, both the recurring timetable UPDATE and substitute weekly-slot reuse are allowed. This confirms the guard follows the tenant's calendar rather than the legacy IST date.
- The test retains the static function/trigger checks and the fixed-instant date assertions for both IANA zones.

### Exact-head CI result

Code head: `88ccd5f934c54fcc1ddc2bb3cf3cf4d244b62b92`.

- Backend CI [49451332168](https://github.com/TheSumitNain/school-management-system/actions/runs/49451332168): **SUCCESS** — all migrations applied as the disposable migration owner; restricted-runtime privilege audit and protected-object ownership assertions passed; full Go suite including PostgreSQL integration passed; `go vet ./...` passed.
- Frontend CI [49451332019](https://github.com/TheSumitNain/school-management-system/actions/runs/49451332019): **SUCCESS** — TypeScript/Vite production build and all four Playwright shards passed.
- An earlier run failed only because the new test fixture exceeded the 32-character username limit. The fixture username and employee code were shortened; the final exact-head run above passed. The earlier failure is not being counted as a pass.

### Still open

- The V113 date-semantics correction is verified in CI. A forced two-transaction lock-wait test for direct SQL timetable entry mutation versus repository substitution creation has not yet been added. Supported repository paths acquire the school timezone row lock before entry/substitution work; the existing V88 trigger already uses the same secured helper. Keep the direct-SQL lock-order caveat explicit until the interleaving is tested.
- The shared half-open interval resource identity across separate timing sets remains unapproved. Version/timing-set/publication DDL must wait for that protocol and its two-order concurrency matrix.

No local/persistent database was accessed, no migration was applied to the user's machine, and no production role/credential changed. PR #8 remains OPEN + DRAFT.


## 30. Reconciliation with existing PostgreSQL concurrency coverage (2026-12-15)

A full inventory of `academic_assignment_substitution_concurrency_integration_test.go`, the V61/V72/V94 tests and both period-edit/reorder direction tests shows that several concurrency cases previously listed as pending are already implemented. Do not duplicate them.

### Existing forced interleavings

| Existing test | Proven ordering/outcome |
|---|---|
| `TestTeacherAssignmentEndAndSubstitutionCreationSerializeOnLinkedEntryPostgresIntegration` | Assignment-end locks assignment + linked entry first; substitution waits on entry, then revalidates the reassigned entry and fails without partial history. |
| `TestTeacherAssignmentEndRejectsFutureSubstitutionOnEndingTeacherPostgresIntegration` | Future substitution dependency is present first; assignment end rejects rather than orphaning active cover. |
| `TestTeacherAssignmentReplacementSerializesWithSubstitutionEligibilityPostgresIntegration` | Assignment-end queues on replacement assignment while substitution validates eligibility; both complete in the expected lock-queue order. |
| `TestSubstitutionCreationSerializesWithTimetableEntryDeletionPostgresIntegration` | Substitution owns entry first; delete waits, then is rejected by immutable history. |
| `TestSubstitutionCreationSerializesWithTimetableEntryUpdatePostgresIntegration` | Substitution owns entry first; concurrent recurring-entry update waits and is rejected after active cover commits. |
| `TestTimetableEntryUpdateBeforeSubstitutionCreationRejectsStaleEntryPostgresIntegration` | Entry update commits first; later substitution request using stale teacher identity is rejected without history/audit writes. |
| `TestTimetablePeriodEditSerializesBehindSubstitutionCreationPostgresIntegration` | Substitution owns entry first; period timing edit waits and then conflicts. |
| `TestTimetablePeriodReorderSerializesBehindSubstitutionCreationPostgresIntegration` | Substitution owns entry first; reorder waits and is rejected with no partial reorder/audit. |
| `TestSubstitutionCreationSerializesBehindTimetablePeriodReorderPostgresIntegration` | Reorder owns entry/period first; substitution waits and then succeeds against the committed reordered timetable. |
| `TestStaffLeaveApprovalAndSubstitutionAssignmentShareSlotLockPostgresIntegration` | Leave approval vs substitute assignment share the V72 slot lock; exactly one operation commits. |
| `TestStaffLeaveApprovalDoesNotLockPeriodsFromNonOverlappingAcademicYearsPostgresIntegration` | V94 does not take unrelated period locks from non-overlapping academic years. |

These tests use real PostgreSQL barriers/wait observations and bounded timeouts. The two entry-update tests cover both orders; assignment-end, period edit/reorder and leave paths also have meaningful opposing-order coverage.

### Timezone lock compatibility clarification

V103's `lock_school_timezone_row(bigint)` takes a `FOR SHARE` row lock. Concurrent date-sensitive repository/trigger writers taking the same school-row `FOR SHARE` lock are compatible with each other; the lock blocks a conflicting Platform Admin timezone UPDATE (`FOR UPDATE`). Therefore the shared timezone-row lock itself does not serialize ordinary writers against one another. The row/advisory locks after that prefix determine their actual ordering. V113 retains this helper pattern; the existing V88 timetable-entry guard already used the same helper on its selected UPDATE columns.

### Remaining gaps — narrowed, not erased

1. The existing tests establish legacy V61/V63/V72/V94 behavior. They do **not** prove the proposed resource/day lock protocol across different timing sets/period IDs because that schema does not yet exist.
2. No simultaneous publication/lineage append test or publication-vs-substitution test can exist until the publication ledger is implemented.
3. No test yet proves overlapping half-open intervals across distinct timing-set periods for teacher, section and room. This remains the key pre-publication acceptance gate.
4. The first versioned-lock migration must preserve the proven legacy interleavings above while replacing period-ID resource identity. Add corresponding tests to the new resource-key helper before switching any existing writer.

**Decision:** the legacy concurrency baseline is substantially covered; do not rewrite or duplicate those tests. The next new test batch should target the new resource/day key across different timing-set IDs, then publication-vs-substitution once versioning tables exist. No code or DB object changed in this audit.


## 31. Critical remaining assignment-row / entry-row cycle (2026-12-15)

A deeper review of the existing test bodies narrows the earlier concurrency conclusion: the legacy suite proves several serial outcomes, but it does **not** yet prove the assignment-end/substitution pair is deadlock-free under the exact crossed-lock interleaving.

### Source-confirmed opposing prefixes

- `EndTeacherSubjectAssignmentWithResolutions` begins by locking the teacher-subject assignment row `FOR UPDATE`, then locks linked timetable entries in ascending ID order `FOR UPDATE`.
- Substitution creation's V61 BEFORE trigger locks the referenced timetable entry `FOR UPDATE` first. V60 substitution validation later locks the matching `teacher_subject_assignments` row `FOR UPDATE`.
- Therefore the potential cycle is: assignment-end owns assignment and waits for entry; substitution owns entry and waits for assignment. The school timezone row lock is `FOR SHARE` and compatible between these writers; it does not resolve this assignment/entry row-lock inversion.

### What the existing tests actually prove

- `TestTeacherAssignmentEndAndSubstitutionCreationSerializeOnLinkedEntryPostgresIntegration` pauses assignment-end after it has already locked both assignment and linked entry; substitution then waits on the entry. It does not create the crossed state.
- `TestTeacherAssignmentEndRejectsFutureSubstitutionOnEndingTeacherPostgresIntegration` forces the substitution dependency to exist/acquire its assignment before assignment-end proceeds; assignment-end then rejects the end. It does not hold assignment in one transaction and entry in the other at the same time.
- The entry-update/delete, period edit/reorder and leave/substitution tests listed in section 30 remain valid for their documented orderings. Do not duplicate them.

### Required next proof and likely protocol direction

Before versioning DDL, add a bounded PostgreSQL test that demonstrates the crossed assignment/entry lock state with exact backend PIDs and wait edges. A safe implementation direction is a shared resource/day advisory lock acquired **before** either root row lock by every writer that can affect the same teacher/section/room/day. Assignment-end, substitution, entry edits, timing edits, leave, staff employment/login lifecycle and publication must all participate; otherwise the advisory lock only masks part of the cycle. Resource collection must be read optimistically, locks acquired in deterministic order, then the full resource/dependency set re-read and validated before mutation. If a stable complete resource set cannot be acquired, abort/retry with a bounded domain response rather than waiting in a second inconsistent order.

The resource/day identity in section 30 remains the proposal for cross-timing-set conflicts. The global order and staged migration sequence remain unapproved. No code, migration or DB object changed in this section.


## 32. Correction: assignment-end / substitution row-lock inversion is not a deadlock cycle (2026-12-15)

The warning in section 31 was too broad and is superseded by this source-level correction. The SQL lock prefixes are different, but the two operations do not wait on the same timetable-entry row while holding the same assignment row.

### Exact row identities

- Assignment-end locks assignment `A`, then locks only timetable entries whose `teacher_subject_assignment_id=A` (and whose teacher is A's teacher).
- Substitution creation locks its covered timetable entry `E`, then V60 locks the matching assignment for the **substitute teacher** in E's section/subject.
- The V60 table constraint `staff_substitutions_different_teacher` and trigger check require substitute teacher != E's original teacher. Therefore E cannot itself be one of the entries linked to assignment A when A is the substitute assignment being locked by V60.
- If assignment-end owns A first, substitution may wait on A while holding its independent covered entry E; assignment-end does not need E, so there is no cycle. If substitution owns A first, assignment-end waits on A before it begins locking A's linked entries. This is the serialization explicitly documented by V93.

### Existing database safeguards

- V92 changed V60 staff/user row locks to `FOR SHARE`, avoiding the separate assignment-row -> users-row FK `KEY SHARE` inversion during timetable teacher replacement.
- V93 adds `guard_v93_teacher_assignment_future_substitutions` on `effective_to, revoked_at`. It documents and enforces assignment-row serialization: a cover committed first blocks an incompatible assignment end; an end committed first is revalidated by the timetable/substitution guard.
- The existing test `TestTeacherAssignmentEndRejectsFutureSubstitutionOnEndingTeacherPostgresIntegration` exercises the substitution-first order using a distinct covered entry, then verifies assignment-end is rejected and persisted state remains consistent.
- The existing test `TestTeacherAssignmentEndAndSubstitutionCreationSerializeOnLinkedEntryPostgresIntegration` covers assignment-end first with substitution on the linked entry, but that substitution's matching assignment is not the assignment being ended. It proves entry-row serialization, not the reverse V93 assignment-row order.

### Revised conclusion

Do **not** add an expected-deadlock regression test for this pair; that would codify a false positive. The remaining test opportunity is to add the reverse V93 ordering explicitly: assignment-end obtains assignment A first; substitution for a different entry E using A as substitute queues on A; assignment-end completes its linked-entry work; substitution then revalidates and must fail if A is no longer effective on the cover date. Verify no partial substitution/audit writes. This is a serialization/eligibility test, not a deadlock test.

No runtime code or migration changed in this correction. The proposed cross-timing-set resource/day key remains a separate future design gate.


## 33. Reverse V93 assignment-row serialization test added (2026-12-15)

Added `TestTeacherAssignmentEndFirstRejectsQueuedSubstitutionPostgresIntegration` to exercise the reverse order not covered by the existing substitution-first test:

1. A barrier transaction locks the first linked timetable entry.
2. The real `EndTeacherSubjectAssignmentWithResolutions` repository operation acquires the substitute teacher's assignment row, then waits on that linked entry.
3. The real `CreateStaffSubstitution` operation creates its own independent covered-entry lock and queues on the same assignment row.
4. Releasing the linked-entry barrier lets assignment-end replace its linked entries, set the school-local `effective_to` date and commit.
5. The queued substitution must then fail the V88 effective-date guard as `ErrInvalidStaffSubstitution`, with no substitution row or assignment audit; the assignment-end and two entry-replacement audit events must persist exactly once.

The fixture uses the school-local date for `effective_to`, a future cover date inside the academic year, a separate covered timetable entry and an entry-scoped audit assertion to avoid contamination from other tests.

**Validation:** Backend CI run [49454272969](https://github.com/TheSumitNain/school-management-system/actions/runs/49454272969) is running at code head `4a64aebaadbecdb74e8023dc646cae5078e84cb9`. Do not count the test as passed until PostgreSQL integration and `go vet` complete. Frontend was not changed. No local/persistent/production database was accessed.


## 34. V60 stale-snapshot eligibility gap fixed by V114 (2026-12-15)

The reverse-order test initially failed in a useful way: substitution succeeded after assignment-end had committed an inclusive `effective_to` date earlier than the future `cover_date`.

### Root cause

- V60's `validate_v60_staff_substitution()` selected the substitute's assignment `FOR UPDATE`, but its predicate only required `revoked_at IS NULL`; it did not include the cover-date effective range.
- V88 had a later BEFORE INSERT trigger that checked `effective_from <= cover_date` and `effective_to >= cover_date`. However, after the V60 trigger waited for assignment-end, relying on a subsequent trigger query was unsafe: it could still use the outer INSERT statement snapshot and observe the pre-update assignment version.
- PostgreSQL's `SELECT ... FOR UPDATE` rechecks its WHERE predicate against the concurrently updated row after waiting. Therefore the date predicate belongs in the same locking SELECT, not only in a later trigger.

### V114 correction

Additive migration `000114_recheck_substitute_assignment_effective_date` replaces the V92 version of V60's validator while preserving its staff/user `FOR SHARE` locks. The assignment row lock now requires:

- `effective_from <= NEW.cover_date`
- `effective_to IS NULL OR effective_to >= NEW.cover_date`
- `revoked_at IS NULL`

If assignment-end commits first, the queued `SELECT FOR UPDATE` rechecks the updated row, returns no eligible assignment and V60 rejects the substitution before inserting history or audit. If substitution obtains the assignment lock first, V93 continues to make assignment-end observe the active future cover and reject an incompatible end.

The reverse-order integration test now asserts this V114 path and checks zero substitution rows/audits, one assignment-end audit and two timetable replacement audits. The first CI run's failure is retained as evidence of the defect; the fix is not considered verified until the new exact-head backend CI passes.

This is a targeted correctness fix, not a broad lock-order redesign. No timetable versioning DDL is started by this change.


## 35. V114 preserves V108 trigger security boundary (2026-12-15)

The first V114 CI attempt stopped at the protected-object ownership audit before Go tests. `CREATE OR REPLACE FUNCTION` resets function attributes unless they are restated; V114 had unintentionally changed `validate_v60_staff_substitution()` from the V108 `SECURITY DEFINER` trigger-only boundary to invoker security.

Corrected both V114 up/down migrations to declare `SECURITY DEFINER` and explicitly reassert:

- owner `school_owner`;
- `SECURITY DEFINER`;
- fixed `search_path = pg_catalog, public`.

This preserves the runtime's lack of direct UPDATE privileges while the trusted trigger function takes the required locks. The protected-object ownership/definer audit must pass before the PostgreSQL integration test is meaningful. A fresh exact-head CI is running; do not mark V114 complete until ownership, full integration and vet all pass.


## 36. Timetable writer-path audit: existing slot keys are period-ID based (2026-12-15)

### Verified current implementation

- `SaveTimetablePeriod` first takes the school timezone row lock, then the academic-year period-set advisory lock `timetable-periods:{school}:{year}`, then (for an existing period) locks every linked timetable entry in ascending ID order, then locks/updates the period row.
- `ReorderTimetablePeriod` uses the same period-set advisory lock and locks affected entries before period rows.
- `SaveTimetableEntry` takes the school timezone row lock but does not acquire a teacher/section/room resource advisory lock or explicitly lock the old/new entry rows before INSERT/UPDATE. Current exact-period uniqueness indexes are the final guard for teacher and section slots.
- `DeleteTimetableEntry` directly deletes the entry and audits it; it has no explicit timezone/resource lock prefix. FK and substitution trigger behavior supply the remaining serialization.
- V61 substitution locking is entry-row `FOR UPDATE` first, followed by advisory key `school:substitute_teacher:ISO_weekday:period_id`.
- V72/V94 leave approval acquires those same teacher/weekday/period-ID keys in deterministic weekday/period-ID order for all relevant dates and overlapping academic years.
- V26's unique indexes are keyed by `school + academic_year + resource + weekday + period_id`; they do not compare actual clock intervals. V26 period overlap guard is academic-year-wide and its lock key is `school + academic_year`.

### Consequence for versioned timing sets

These keys are valid for today's single period set per academic year, but cannot be reused as the final conflict identity once versions/timing sets can have different period IDs. The same teacher, section or room can then be scheduled in two distinct period IDs whose clock intervals overlap. Teacher and section unique indexes would not see that collision; V61/V94 advisory locks would also diverge because their keys contain period_id. Room has no matching exclusion/unique conflict guard in V26.

### Required writer inventory before DDL

The resource/day protocol must cover, as one atomic design, timetable entry insert/update/delete, period/timing-set edits and reorder, substitution create/replace/cancel, leave approval and date changes, teacher-subject assignment end/replacement, staff employment/login disable and end-date updates, and version publication/section override changes. Each writer must resolve the complete old+new affected resource set, acquire canonical keys in one deterministic order, re-read/revalidate after acquiring them, then mutate. If its dependency set changed, it must abort/retry rather than acquire newly discovered keys out of order.

**No resource/day advisory lock has been added yet.** Do not ship a partial lock migration for only entry or substitution writers. The next work item is a single writer matrix and transaction/trigger lock-order proof, followed by adversarial PostgreSQL tests for concurrent overlapping intervals across distinct timing-set period IDs. Existing V114 assignment-effective-date fix is independently CI-verified (backend run 49455207102 passed migration ownership/ACL audit, full PostgreSQL integration and `go vet`).


## 37. Writer matrix and transaction-boundary ordering (2026-12-15)

The source audit has now mapped the principal mutation entry points. This is a design inventory, not a claim that one global order is already satisfied.

| Writer | Current first relevant domain lock | Current additional lock(s) / enforcement | Gap for canonical interval locks |
|---|---|---|---|
| Timetable entry create/update | School timezone row `FOR SHARE` in repository | V26 trigger validates assignment; exact period-ID unique indexes | No explicit old/new teacher+section+room/day lock; UPDATE does not explicitly lock/read old resource set before changing it |
| Timetable entry delete | Repository DELETE (no explicit timezone/resource prefix) | FK and substitution constraints/triggers | No canonical resource/day lock; must lock old teacher+section+room/day before delete |
| Period save/reorder | Timezone row; period-set advisory key `school+AY` | Linked entries `FOR UPDATE` sorted by ID, then period rows; substitution history check | Needs all affected resource/day keys before timing interval changes; new and old intervals across timing sets must be revalidated |
| Substitution create/replace | V61 covered timetable entry `FOR UPDATE` | Teacher+weekday+period-ID advisory key; V60 locks eligibility assignment; V71 checks leave | Period-ID key must become canonical time-independent resource/day identity; old and new substitute keys both needed on replace |
| Substitution cancel | Substitution row mutation | Existing trigger/row constraints | Must release/revalidate affected resource/day state in same transaction; inspect exact cancel path before final order |
| Leave create/update/approve | Timezone row; per-school/staff advisory key; leave request row lock | V72/V94 trigger locks teacher+weekday+period-ID keys in weekday/period order and checks active covers | Trigger currently takes slot locks after target leave row is being updated; must redesign transaction boundary if resource locks must precede all root rows |
| Teacher assignment end/replace | Timezone row; assignment row `FOR UPDATE` | Linked timetable entries `FOR UPDATE` sorted by ID; replacement assignment `FOR UPDATE`; deletes/reassignments | Must acquire affected teacher+section+room/day keys before assignment root row and linked entries; replacement may change teacher key set |
| Staff employment/login lifecycle | Not yet fully mapped across all lifecycle triggers/repositories | V106–V112 enforce employment, leave, joining and login rules | Must enumerate every profile/user update path and prove how it coordinates with assignments, substitutions and resource keys before protocol sign-off |
| Version publication/section override | Not implemented in current versioned form | Proposed publication chain key by school/AY/scope | Must lock publication chain and complete resource/day set before switching effective snapshots |

### Ordering consequence

The proposed shared resource/day lock cannot simply be inserted into V61 or `SaveTimetableEntry` in isolation. Leave approval's trigger currently acquires period slot keys during a leave-row update; assignment-end owns its assignment row before locking linked entries; period save/reorder uses a separate year-level advisory lock before entry locks. A consistent implementation must move complete dependency discovery and canonical key acquisition to a transaction boundary that runs before the relevant root-row locks, or provide an equally strong, formally proven protocol with no reverse acquisition path.

For updates/replacements, the writer must include both old and new resources (teacher, section, normalized room, weekday) and all days affected by leave/date ranges. It must re-read the complete dependency set after obtaining locks. No code migration is safe until staff lifecycle and cancellation paths are also mapped and the full wait-for graph is acyclic.

**Decision:** continue design and adversarial test planning only. No lock key was added or partially rolled out in this batch.


## 38. Staff profile and login lifecycle lock paths mapped (2026-12-15)

A further source pass narrowed the previously open staff lifecycle row in section 37:

- Staff profile update in `UserRepository` takes the school timezone row lock, then `refresh-principal:{principal}` advisory lock, then `school_id:principal_id` leave-timeline advisory lock, then locks `users` and `auth_principals` `FOR UPDATE`; the staff profile upsert follows in the same transaction. Its code comment states the leave-timeline advisory key is shared with leave creation.
- Leave creation takes the school timezone lock, then the same `school_id:staff_principal_id` advisory key, then reads the staff profile `FOR SHARE`. Leave update/approval also takes that principal advisory key before locking the leave request row; V111's trigger later takes the school timezone lock and the V94 period-ID slot advisory keys.
- Staff account disable takes the timezone row lock, then `refresh-principal:{principal}`, then locks target user/principal rows `FOR UPDATE`; V112's login lifecycle trigger rechecks school-local current-date rules. This path does not itself acquire the leave-timeline advisory key in the inspected disable section.
- Substitution's V106 trigger locks both original and substitute `staff_profiles` rows `FOR SHARE` in principal-ID order; V109 blocks a later employment-period update that would put an active cover outside joining/end dates. V110 separately protects joining-date eligibility.
- Password change takes the refresh-principal advisory key before user/auth-principal updates; it does not change employment dates. Credential-only operations are not yet shown to need timetable resource locks, but any path that changes employment/active eligibility must be included.

### Implications

The profile update and leave creation share a stable per-staff advisory key, but leave approval's period-slot locks still occur from its trigger after the leave row mutation has begun. Account disable has a separate refresh-principal lock prefix. Substitution locks the covered timetable entry and assignment before its staff-profile `FOR SHARE` guard. These existing prefixes must be incorporated into the eventual wait-for graph; do not simply prepend a new advisory lock to one trigger and assume it solves cross-writer ordering.

Remaining inventory items: every profile update route (including import/admin flows), account disable/reenable, cancellation/replace paths, and any platform-admin operation that changes school timezone or staff lifecycle state. No DDL or application code changed in this source-audit batch.

## 39. Remaining staff lifecycle and substitution writer paths closed (2026-12-15)

A final pass over the current repository and handler paths closes the specific inventory items left open in sections 37–38.

### Staff profile/account paths

- UpdateStaffProfile performs a non-locking same-school/authorization preflight, then school-timezone FOR SHARE, refresh-principal:{principal} advisory lock, school_id:principal_id leave-timeline advisory lock, and finally users + auth_principals FOR UPDATE; its profile upsert and leave-date check occur in that transaction. It is the only inspected current endpoint that changes employment dates/status and staff type.
- CreateStaffAccountWithProfile is the current single-create path. It inserts the login identity and staff_profiles in one transaction; the profile-only identity/import model is not implemented. docs/backend/STAFF-BULK-IMPORT-DESIGN.md explicitly keeps bulk import proposal-only behind the independent staff-identity schema gate. No separate admin/import profile mutation path exists in the current tree.
- DisableStaffAccount takes the school-timezone lock before refresh-principal and account/principal row locks. V112's auth_principals status trigger independently takes the timezone row lock and rejects disable while a current/future active substitution exists.
- EnableStaffAccount takes refresh-principal before users/auth_principals FOR UPDATE, then reads staff_profiles and requires employment_status='active'. It changes login credentials/status only; it does not change employment dates/status or acquire timetable resource locks. V112's trigger is specifically the active-to-disabled guard, not an enable-time calendar check.
- UpdateStaffAccount changes only the username and credential versions under refresh-principal plus account/principal row locks. It does not change staff scheduling eligibility.
- Qualification, certification and experience repository operations mutate staff-record rows only; they do not mutate employment dates, staff type, login state or timetable eligibility. They are not timetable resource writers.

### Substitution lifecycle paths

- Create: timezone row FOR SHARE; pre-read covered entry/period; INSERT invokes V61/V60 and subsequent eligibility guards (entry row, period-ID slot key, assignment and staff profile checks).
- Cancel: timezone row FOR SHARE; staff_substitutions row FOR UPDATE; conditional status update and audit. It does not explicitly lock the timetable entry or acquire a canonical teacher/section/room/day key in the repository.
- Replace: timezone row FOR SHARE; existing substitution row FOR UPDATE; cancel/audit; INSERT replacement invokes the create-side triggers and their entry/period/assignment locks. Old and new substitute identities are not pre-locked under one canonical resource/day key.
- These paths are now mapped, but their current period-ID keys remain insufficient for different timing sets with overlapping clock intervals.

### Inventory conclusion

The open source-inventory items from section 38 are now resolved for the current code tree: no profile-only import writer exists; disable and enable are distinct login lifecycle paths; username-only account edits and staff-record edits do not change scheduling eligibility; substitution cancel and replace lock paths are known.

This is not proof of a global lock order. The remaining engineering gate is still the cross-writer acquisition protocol for timetable entries/periods, assignment end/replacement, approved leave, substitution create/cancel/replace, employment-profile changes and publication. In particular, cancellation/replacement and leave approval currently acquire some row/period-ID locks after their root rows. Do not introduce a partial resource/day lock. Decide whether the first safe rollout is a school-wide schedule serialization key or a proven sorted fine-grained key set, then force both transaction orders in PostgreSQL before changing triggers or adding versioning DDL.

No application code, migration, API/UI, or database object changed in this source-audit batch.

## 40. Coarse schedule-writer mutex decision and exact source coverage (2026-12-15)

The initial rollout strategy is now selected: one transaction-scoped advisory mutex per school, acquired after the secured timezone row `FOR SHARE` and before every schedule-affecting root-row lock. The rationale and trade-offs are specified in [Timetable Versioning Schema Design](TIMETABLE-VERSIONING-SCHEMA-DESIGN.md), section 37. This is a decision for implementation planning, not a claim that the mutex exists.

### Current repository prefixes and required insertion point

| Writer | Current observed prefix | Required mutex placement |
|---|---|---|
| SaveTimetablePeriod / ReorderTimetablePeriod | authorization → timezone `FOR SHARE` → school/year period advisory key → entry/period row locks | Immediately after timezone; before period-set key |
| SaveTimetableEntry | authorization → timezone `FOR SHARE` → INSERT/UPDATE; UPDATE tuple lock precedes row triggers | Immediately after timezone; before INSERT/UPDATE |
| DeleteTimetableEntry | authorization → DELETE (no explicit timezone prefix) | Add timezone snapshot/lock, then mutex, then DELETE |
| EndTeacherSubjectAssignmentWithResolutions | authorization → timezone `FOR SHARE` → assignment `FOR UPDATE` → linked entries | Immediately after timezone; before assignment row |
| CreateStaffSubstitution | authorization → timezone `FOR SHARE` → entry pre-read → INSERT; V61 trigger locks entry/legacy slot | After timezone and before entry pre-read/INSERT |
| CancelStaffSubstitution | authorization → timezone `FOR SHARE` → substitution `FOR UPDATE` | Immediately after timezone; before substitution row |
| ReplaceStaffSubstitution | authorization → timezone `FOR SHARE` → substitution `FOR UPDATE` → cancel + replacement INSERT | Immediately after timezone; before substitution row |
| Staff leave create/decision | authorization → timezone `FOR SHARE` → per-staff advisory key → leave/profile row locks; V72/V94 trigger slot locks | Immediately after timezone; before per-staff key |
| UpdateStaffProfile | timezone `FOR SHARE` → refresh-principal advisory → leave-timeline advisory → user/principal rows → profile upsert | Immediately after timezone; before principal/timeline keys |
| DisableStaffAccount | timezone `FOR SHARE` → refresh-principal advisory → user/principal rows; V112 guard | Immediately after timezone; before principal key |
| Publication / section override | not implemented | First lock after timezone, before publication-chain and version/entry rows |

Username/password-only edits and qualification/certification/experience-only writes do not change schedule allocation or employment eligibility and are outside this mutex's initial scope. Staff account re-enable is included: it restores active login eligibility for an otherwise active teaching employee, which can restore substitution eligibility. New staff-account creation creates no timetable assignment and is outside the initial scope; any future profile-only import or bulk assignment path must join the protocol before it is implemented.

### Locking and correctness implications

- The school mutex must be acquired before the first tuple lock, not from a row-level trigger. An UPDATE/DELETE may already own its target tuple before the trigger starts.
- Keep timezone `FOR SHARE` before the mutex so Platform Admin timezone changes cannot race school-local date checks; shared timezone locks remain compatible among writers.
- Keep existing period-set, per-staff, assignment, entry and legacy slot locks as inner locks during the first rollout. Remove/replace legacy keys only in a later separately tested migration.
- Do not add the mutex to just one path. It is safe only when the complete writer set participates and the runtime DML boundary excludes uncoordinated mutation.
- Read-only authorization/preflight queries must not take root-row locks before the mutex. If a future authorization implementation adds row locks, it must be reviewed against this order.
- Use bounded lock/statement timeouts and explicit wait-state assertions; do not use sleep-only tests.

### Next implementation batch

Implement the shared Go transaction helper and integrate it into the listed existing repository methods as one atomic code batch. Correct DeleteTimetableEntry's timezone prefix at the same time. Add tests for mutex wait-before-row-lock behavior and writer participation. Only after the repository writer matrix and runtime privilege boundary are proven should a DB helper/migration or versioning DDL be considered.

No code, SQL migration, API/UI or database object changed in this source/design batch.

## 41. Initial per-school mutex helper and repository call sites (2026-12-15)

Implementation commit chain on this branch added:
- `schedule_write_lock.go`: `lockSchoolScheduleWrite` uses a transaction-scoped advisory lock with the stable key namespace `school-schedule-write:{school_id}`.
- `schedule_write_lock_integration_test.go`: waits for the second backend PID to enter PostgreSQL's actual advisory wait state in `pg_stat_activity`, commits the first transaction, then verifies the second acquires and commits.
- Repository call sites (all after timezone `FOR SHARE`): timetable period save/reorder and entry create/update/delete; teacher-subject assignment create/revoke/end/end-with-resolutions; substitution create/cancel/replace; leave request create/decision/cancel; staff profile update; staff account disable and re-enable.
- DeleteTimetableEntry now follows the common timezone → schedule mutex → DELETE prefix.
- Re-enable is included after a second eligibility review: it transitions an active-employment staff principal back to active login status and therefore can restore substitution eligibility. Username/password-only edits remain excluded.

The helper-only PostgreSQL test proves mutex semantics, not full writer coverage. Exact-head CI is pending; existing concurrency tests may expose assertions that expected waits on legacy inner locks. No test result is claimed yet.

### Not yet proven / next gates

- Review all writer methods and direct SQL routes to confirm no schedule-affecting mutation bypasses the helper. In particular, verify runtime DML grants and any service paths not represented by these repositories.
- Add writer-level tests that prove each transaction acquires the school mutex before its first root-row lock. A row-level trigger cannot establish this prefix because UPDATE/DELETE can already hold the tuple lock before trigger execution.
- Reconcile any existing concurrency test whose observed wait edge changes from an entry/assignment/period slot to the outer school advisory mutex.
- Add interval conflict tests for distinct period IDs in separate timing sets: teacher overlap, section overlap, normalized room overlap, and adjacent intervals accepted.
- Do not add a database migration, trigger-only mutex, fine-grained keys or timetable versioning DDL until these gates pass.

This implementation is an in-progress first slice, not a completed global concurrency proof.

## 42. Representative repository-writer mutex prefix proof (2026-12-15)

Added `schedule_write_lock_writer_integration_test.go` with `TestScheduleMutexRepositoryWriterPrefixesPostgresIntegration`.

The test holds the per-school mutex in a barrier transaction, starts each real repository method on another pool connection, and requires an observed waiter on that exact school mutex before releasing it. The representative writer set is:
- timetable period save;
- timetable entry save and delete;
- teacher-subject assignment revoke;
- staff substitution create and cancel;
- staff leave decision.

Each operation uses a deliberately invalid or missing target so it exits after the mutex is released without a business mutation. This proves these selected repository paths reach the shared mutex before their first domain/root-row lock. It is not a complete method-by-method proof of every call site; remaining writers and the runtime direct-DML boundary still need coverage.

Exact-head CI is running for code head `3e1fa10f77eec2ea9fba2614378c64f3f1eb9d44`; do not treat the test as passed until Backend CI completes successfully.

### Verification result

- Backend CI [49461035470](https://github.com/TheSumitNain/school-management-system/actions/runs/49461035470) completed SUCCESS on exact code head `3e1fa10f77eec2ea9fba2614378c64f3f1eb9d44`, including this new writer-prefix test, the full PostgreSQL integration suite and `go vet`.
- A second workflow instance for the same code head was still running at last poll; the successful exact-head run already provides the required backend validation evidence.

### Expanded writer coverage (2026-12-15)

The same integration test was extended to cover eleven real repository entry points:
- timetable period save;
- timetable entry save/delete;
- teacher-subject assignment revoke;
- teacher assignment end with resolutions;
- substitution create/cancel;
- staff leave decision;
- staff profile update;
- staff account disable/re-enable.

Invalid-target probes must return an error after release; profile/account lifecycle probes are valid mutations against the disposable fixture and must succeed. Every case first proves an actual wait on the held school mutex. Exact-head CI is pending for code head `20545fff8278907fb5b2b23477c6c2e5ef209a81`.

## 43. Uncovered-decision writer and restricted-runtime direct-DML review (2026-12-15)

### Repository writer omission corrected

Source inspection found `MarkStaffSubstitutionUncovered` was not in the first mutex inventory. It directly inserts `staff_substitution_uncovered_periods`; V105 then locks the linked timetable entry. It now follows the same prefix: school calendar → secured timezone row `FOR SHARE` → school schedule mutex → V105 entry lock/insert/audit. Its restricted-runtime integration fixture now attaches the school calendar before calling the repository. The writer-prefix integration test includes this method with an invalid entry probe.

Exact-head CI for code head `9ff06de49cfe229bfc84284f05872ed9d1852f8c` is running; no pass is claimed yet.

### Direct-DML bypass evidence

The existing disposable runtime grant matrix (`STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99`) documents direct runtime privileges for substitution create/cancel/replace and uncovered Mark/List:
- `INSERT staff_substitutions` for create/replace;
- narrow `UPDATE` of cancellation lifecycle columns for cancel/replace;
- `INSERT staff_substitution_uncovered_periods` for Mark;
- SELECT on the associated read/authorization relations and INSERT `audit_events` for substitution lifecycle audit.

V60/V61 and V105 triggers validate and acquire their existing row/slot locks, but they do not currently assert that the outer `school-schedule-write:{school_id}` mutex is already held. Therefore a direct SQL INSERT/UPDATE using those disposable runtime privileges can bypass the repository helper while still passing existing trigger checks. The runtime matrix is disposable-fixture evidence only, not a production grant manifest.

### Decision / next gate

- Do not claim the outer mutex is database-enforced yet.
- Next implementation candidate: an owner-controlled BEFORE INSERT/UPDATE guard on `staff_substitutions` and `staff_substitution_uncovered_periods` that checks the current backend already holds the exact school advisory key and rejects otherwise. It must **check only**, never wait/acquire the mutex from the row trigger; this avoids creating a new row-lock → mutex wait edge. The repository remains responsible for acquiring the mutex before root-row locks.
- Add restricted-runtime negative direct-DML tests without the mutex and positive repository-path tests with it; assert the direct statement fails before changing business/audit rows.
- Reconcile trigger execution owner/search_path with V108; do not grant runtime direct EXECUTE on trigger-only functions.
- This guard would cover only the two tables with proven direct runtime DML in the disposable matrix. The production deployment role/provisioning artifact remains unavailable; verify all other effective DML grants before claiming complete coverage.
- No V115 migration has been created, no persistent role/grant changed, and no local database was touched.

### V115 implementation slice (2026-12-15)

Added additive migration V115:
- Creates `guard_v115_school_schedule_write_mutex()`, a fixed-search-path SECURITY DEFINER trigger assertion owned by `school_owner`.
- Adds BEFORE INSERT/UPDATE triggers to `staff_substitutions` and `staff_substitution_uncovered_periods`.
- For restricted sessions that are neither superusers nor members of `school_owner`, the trigger checks `pg_locks` for the exact transaction-level advisory key used by `lockSchoolScheduleWrite`. If absent, it raises SQLSTATE `55000`.
- The trigger **never waits for or acquires** the mutex. Repository code must acquire the mutex before any root-row lock. Trusted owner/migration sessions are exempt so privileged fixture seeding and maintenance continue to work.
- Added negative direct-runtime INSERT tests for both tables and a direct-runtime lifecycle UPDATE rejection test; successful repository create/cancel/replace/Mark paths are the positive cases and acquire the mutex through the Go helper.

Files:
- `backend/migrations/000115_require_schedule_mutex_for_runtime_substitution_writes.up.sql`
- `backend/migrations/000115_require_schedule_mutex_for_runtime_substitution_writes.down.sql`

Exact-head Backend CI is pending for code head `44e9b0002bbfe4164050b0fcb536f4c60e7ad944`. No local or persistent database was migrated. This closes only the proven disposable-runtime direct-DML surfaces; it does not certify production grants or other runtime identities.


## 44. V115 direct-runtime guard probe correction and source DML audit (2026-12-15)

- Backend CI [49464055393](https://github.com/TheSumitNain/school-management-system/actions/runs/49464055393) failed on code head `44e9b0002bbfe4164050b0fcb536f4c60e7ad944` in `TestStaffSubstitutionRuntimeRoleCanCreatePostgresIntegration`: the direct lifecycle UPDATE probe ran during the create-only privilege phase, where `school_runtime` intentionally had no UPDATE privilege. PostgreSQL correctly returned `42501` before the V115 trigger could run; the test incorrectly expected trigger SQLSTATE `55000`.
- The current branch correction keeps the create-only proof separate and performs the direct lifecycle UPDATE rejection in the Replace privilege phase, where the runtime has only the four approved lifecycle-column UPDATE grants. The V115 assertion can therefore reach the BEFORE UPDATE trigger and must return `55000` without the school mutex. This preserves least privilege while testing the intended guard.
- The same current-head test extends the disposable runtime audit to inspect both table-level and column-level INSERT/UPDATE/DELETE/TRUNCATE access on authoritative source relations (`schools`, timetable entries, staff profiles, users, assignments, principals and leave requests). Workflow tables with explicitly scoped writes remain audited separately.
- Current application/test head: `68df2ba8402586ef77a7774796a1b0a711464740`; docs-only status reconciliation is at the current branch head. Backend CI [49465598796](https://github.com/TheSumitNain/school-management-system/actions/runs/49465598796) is **RUNNING** at disposable container initialization; Frontend CI [49465598778](https://github.com/TheSumitNain/school-management-system/actions/runs/49465598778) is **RUNNING** at the production build step. These are the current exact-head workflows; earlier attempts were cancelled before backend tests / during frontend build. Do not start duplicates or claim validation until both finish.
- No local or persistent database was migrated or modified. No production grants or roles were changed.
- **Next:** inspect the existing exact-head workflow results. Repair only a reproduced failure; after green backend validation, continue the remaining writer-prefix/direct-DML coverage and then the distinct-period-ID half-open interval conflict matrix. Timetable versioning DDL remains blocked until those proofs pass.

 
## 45. Expanded schedule-writer prefix matrix (2026-12-15)

- **DONE (test code):** commit [ba008905](https://github.com/TheSumitNain/school-management-system/commit/ba008905df9139e80286195b069fb2055e702a6e) extends `TestScheduleMutexRepositoryWriterPrefixesPostgresIntegration` from 12 to 17 real repository writers. Added timetable period reorder, teacher-subject assignment create, teacher-subject assignment end, staff leave request create and staff leave cancellation.
- The full matrix now covers timetable period save/reorder; timetable entry save/delete; teacher assignment create/revoke/end/end-with-resolutions; substitution uncovered decision/create/cancel; leave create/decision/cancel; staff profile update; and staff account disable/re-enable.
- The barrier test still holds the school mutex, starts each real repository method, and requires an observed wait on that exact advisory mutex before releasing it. Invalid-target probes must fail after release; valid staff profile/account lifecycle probes must succeed against the disposable integration fixture.
- Exact-head Backend CI [49465788430](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788430): migrations, runtime ACL audit and protected-object ownership checks **PASS**; full Go/PostgreSQL integration test step is **RUNNING**, then `go vet` remains pending.
- Exact-head Frontend CI [49465788439](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788439): TypeScript/Vite production build **PASS**; all four Playwright shards are **RUNNING**.
- **PENDING:** accept the expanded writer matrix only after backend integration + vet pass and all Playwright shards pass. Then add adversarial distinct-period-ID half-open interval tests for teacher, section and normalized room conflicts across timing sets, including adjacent intervals accepted.
- **BLOCKED:** timetable versioning/publication DDL until full writer-prefix/runtime boundary and interval-conflict proofs pass. No persistent/local database, migration, role or grant was changed in this batch.

## 44. V115 guard and restricted-runtime DML boundary verified (2026-12-15)

- Backend CI [49465256278](https://github.com/TheSumitNain/school-management-system/actions/runs/49465256278) completed SUCCESS on code head `68df9c...` (runtime column-privilege audit extension); the subsequent expanded writer-prefix test code head `ba008905df9139e80286195b069fb2055e702a6e` also completed Backend CI SUCCESS [49465779024](https://github.com/TheSumitNain/school-management-system/actions/runs/49465779024).
- Migration chain, runtime login/owner separation, read-only runtime ACL audit, protected-object ownership, all PostgreSQL integration tests and `go vet` passed with V115 installed.
- Runtime negative tests prove:
  - direct `INSERT staff_substitutions` without the mutex is rejected with SQLSTATE `55000`;
  - direct lifecycle `UPDATE staff_substitutions` without the mutex is rejected after the narrow lifecycle UPDATE grant is present;
  - direct `INSERT staff_substitution_uncovered_periods` without the mutex is rejected with SQLSTATE `55000`;
  - repository create/replace/cancel/Mark paths succeed because they acquire the mutex before DML.
- Expanded runtime ACL test now checks both table-level and column-level INSERT/UPDATE grants. In the disposable `school_runtime` fixture there is no table- or column-level INSERT/UPDATE/DELETE/TRUNCATE on `schools`, `timetable_entries`, `staff_profiles`, `users`, `teacher_subject_assignments`, `auth_principals` or `staff_leave_requests`. The permitted direct DML surfaces are the two substitution workflow tables and append-only audit insert; V115 guards the two workflow tables.
- The repository writer-prefix integration test now covers 17 paths: timetable period save/reorder; timetable entry save/delete; teacher assignment create/revoke/end/end-with-resolutions; substitution create/cancel/uncovered; leave request create/decision/cancel; staff profile update; staff account disable/re-enable.
- Scope limitation: these are disposable CI role grants, not proof of production role provisioning. Production deployment artifact / exact login identity remains BLOCKED. The V115 guard is a check-only trigger; it never waits/acquires the mutex.
- Frontend CI [49464589367](https://github.com/TheSumitNain/school-management-system/actions/runs/49464589367) passed TypeScript/Vite and all Playwright shards on earlier code head `206aed97...`; subsequent changes were backend-only migrations/tests and did not change frontend source.
- No local/persistent DB or role was changed. No production grant or deployment setting was changed.

 
## 46. Expanded 17-writer matrix exact-head CI accepted (2026-12-15)

- Tested application/test head: `ba008905df9139e80286195b069fb2055e702a6e`.
- **Backend PASS:** [49465788430](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788430) completed SUCCESS. Disposable owner/runtime separation, full migration chain, read-only runtime privilege audit, protected-object ownership, complete Go/PostgreSQL integration suite and `go vet` all passed. This includes the 17-case `TestScheduleMutexRepositoryWriterPrefixesPostgresIntegration`.
- **Frontend PASS:** [49465788439](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788439) completed SUCCESS. TypeScript/Vite production build and Playwright browser acceptance shards 1–4 all passed.
- The three status-document commits after the tested code head changed documentation only; no backend/frontend application or test source changed after this validation.
- **NEXT PENDING:** perform a final source/schema inventory of the existing timetable conflict boundary before proposing interval tests. V26 currently has one period set per school/academic year and prevents period-time overlap within that set; separate timing-set/version schema does not yet exist. Therefore cross-timing-set distinct-period-ID overlap tests are **BLOCKED by the missing schema**, not implementable against the current model without inventing DDL.
- **NEXT ACTION:** inspect the remaining runtime effective DML routes and confirm every schedule-affecting writer is either in the 17-case matrix or intentionally read-only/maintenance-only. Then document the exact dependency and proceed with timing-set design only after the global writer/runtime proof is accepted.
- Timetable versioning/publication DDL remains blocked. No persistent/local DB, migration, role or grant was changed.

 
## 47. Schedule-source DML audit scope expanded (2026-12-15)

- **DONE (test code):** commit [e26c36ee](https://github.com/TheSumitNain/school-management-system/commit/e26c36ee75aa842e63184c6bc9f2cb595c93d80f) extends the restricted `school_runtime` DML audit beyond the original seven relations to include `academic_years`, `classes`, `sections`, `subjects` and `timetable_periods`. The audit now checks table-level INSERT/UPDATE/DELETE/TRUNCATE and column-level INSERT/UPDATE for the full school/academic/timetable source set.
- Existing workflow tables with explicitly scoped write paths (`staff_substitutions`, `staff_substitution_uncovered_periods`, `audit_events`) remain checked separately against their narrow operation grants.
- Prior writer-prefix evidence remains valid: Backend [49465788430](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788430) and Frontend [49465788439](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788439) passed on code head `ba008905`.
- **RUNNING:** exact-head Backend push CI [49466456639](https://github.com/TheSumitNain/school-management-system/actions/runs/49466456639) is initializing disposable containers. Exact-head PR Backend [49466465087](https://github.com/TheSumitNain/school-management-system/actions/runs/49466465087) and Frontend [49466465086](https://github.com/TheSumitNain/school-management-system/actions/runs/49466465086) are queued/pending. Do not duplicate workflows or claim this expanded audit passed yet.
- **NEXT:** inspect the remaining effective DML routes in the source and grant fixture; only add a new assertion when a concrete omitted schedule-affecting path is identified. Timing-set interval tests remain blocked because V26 has no separate timing-set/version table.
- No local/persistent database, role, grant or migration was changed.

 
## 48. Class in-charge lifecycle writers added to the shared mutex (2026-12-15)

- **DONE (code):** source inventory found four class in-charge mutations outside the existing shared mutex: create, revoke, replace and end. Each already took the secured school-timezone row lock but then proceeded to INSERT/UPDATE or `FOR UPDATE` without the school schedule mutex.
- **DONE (code):** commit [8ed1d2cc](https://github.com/TheSumitNain/school-management-system/commit/8ed1d2cc72112a719cd817ebab9bf0a73445d4b4) now acquires `lockSchoolScheduleWrite` immediately after the timezone lock in all four methods, before assignment row locks or mutation.
- **DONE (test code):** the 17-writer barrier matrix now includes class in-charge create/revoke/replace/end probes (21 total). Invalid/missing target probes must wait on the held mutex, then fail without a business mutation.
- Exact-head Backend CI [49467132827](https://github.com/TheSumitNain/school-management-system/actions/runs/49467132827): migration/owner-runtime checks and full Go/PostgreSQL integration tests **PASS**; `go vet` is **RUNNING**. Frontend CI [49467132945](https://github.com/TheSumitNain/school-management-system/actions/runs/49467132945): TypeScript/Vite build **PASS**; Playwright shards 1–4 are **RUNNING**. Do not duplicate these workflows.
- Previous expanded source DML audit on code head `e26c36ee` passed Backend push [49466456639](https://github.com/TheSumitNain/school-management-system/actions/runs/49466456639) and Backend PR [49466465087](https://github.com/TheSumitNain/school-management-system/actions/runs/49466465087); Frontend PR [49466465086](https://github.com/TheSumitNain/school-management-system/actions/runs/49466465086) passed build and all Playwright shards.
- **PENDING:** verify this exact-head lock addition with PostgreSQL integration and `go vet`; if successful, continue remaining writer inventory. Timing-set interval tests remain blocked until a separate timing-set/version schema exists.
- No local/persistent database, migration, role or grant was changed.


## 49. 24-writer repository barrier matrix — exact-head CI accepted

The shared writer-prefix integration matrix now covers 24 repository entry points. The previously validated 21 paths included timetable period/entry writes, teacher subject assignment lifecycle, class in-charge create/revoke/replace/end, substitution create/cancel/uncovered decision, staff leave create/decision/cancel, staff profile update, and staff account disable/re-enable.

The three additional paths are:
- Staff account onboarding with an employee profile, including default Teacher-role onboarding when applicable.
- Teacher system-role assignment.
- Teacher system-role revocation.

All three take the common school-timezone row lock before the school schedule mutex and before mutation/root-row locking. The matrix holds the mutex externally, observes each repository writer waiting at the prefix, then verifies the operation resumes after release. The staff onboarding probe is a valid disposable-fixture mutation; role probes use a valid Teacher system role and a missing target so they remain non-mutating after the barrier.

Exact-head Backend CI [49470516398](https://github.com/TheSumitNain/school-management-system/actions/runs/49470516398) passed PostgreSQL integration and `go vet`. The follow-up E2E test-only commit `21637f08` was also validated by Backend CI [49471322028](https://github.com/TheSumitNain/school-management-system/actions/runs/49471322028).

## 50. Teacher-role API calendar propagation

The first 24-writer validation attempt exposed an existing integration path that called Teacher-role assignment without an authenticated school calendar. The repository correctly failed closed because its timezone lock requires the validated school calendar snapshot.

The role handler now forwards the validated calendar from AuthMiddleware for Teacher-role assign/revoke operations. If no calendar is available, non-teacher role changes retain their prior behavior, while Teacher-role eligibility changes fail closed with a conflict response. The guardian repository integration fixture now attaches the actual timezone loaded from its school row.

The initial failure was in `TestGuardianRepositoryPostgresIntegration` due to missing test context, not a mutex barrier failure. Corrected-head Backend CI passed. No production timezone, DB role or grant was changed.

## 51. Debounced substitution staff lookup — flaky E2E corrected

Frontend run [49470516436](https://github.com/TheSumitNain/school-management-system/actions/runs/49470516436) passed all shards but recorded one retry-only flaky assertion in the 50-row substitution staff directory search. The failed attempt recorded both `Teacher 5` and `Teacher 57`: the test's 25 ms/key cadence could exceed the 300 ms debounce window under CI scheduling.

The test now types at 5 ms/key, keeping the rapid sequence well within the debounce interval while still exercising sequential input. Exact-head Frontend CI [49471322065](https://github.com/TheSumitNain/school-management-system/actions/runs/49471322065) passed all four shards with no flaky tests (63 + 62 + 62 + 62).

## 52. Remaining runtime DML trust-boundary check

The restricted-runtime source-DML audit currently covers school, academic, timetable, staff profile/account, assignment and leave relations, but omits `principal_roles`. The source inventory confirms that Teacher-role assign/revoke writes `principal_roles`, and those memberships affect timetable/substitution eligibility.

`principal_roles` was added to the table-level and column-level INSERT/UPDATE/DELETE/TRUNCATE privilege audit in code commit `92f26fa4`. Exact-head Backend CI [49472104823](https://github.com/TheSumitNain/school-management-system/actions/runs/49472104823) passed, confirming that the disposable `school_runtime` fixture has no direct DML on this relation. This fixture does not establish production effective grants. Continue the remaining schedule-writer source inventory and inspect the actual deployment-owner runtime grant artifact before claiming production protection.



## 53. Manual staff leave from the Attendance page — shared mutex coverage

A remaining repository source path was found in `staff_attendance_repository.go`: `MarkLeave` creates an approved canonical `staff_leave_requests` row plus a linked attendance record, and `UpdateLeave` updates or creates that canonical approved leave request. Both paths already acquired the secure school-timezone row lock and the staff leave-timeline advisory lock, but did not acquire the shared school schedule mutex.

Both now use the common prefix:
1. Secure school-timezone row lock.
2. School schedule-write mutex.
3. Leave-timeline advisory lock.
4. Attendance / leave root-row locks and writes.

The ordinary attendance-only `Mark` and `Update` methods do not change leave eligibility and deliberately remain outside the schedule mutex.

The writer-prefix matrix adds two valid disposable-fixture probes (manual leave mark, then update of the created record), bringing coverage from 24 to 26 repository writer paths. Exact-head Backend CI [49473149870](https://github.com/TheSumitNain/school-management-system/actions/runs/49473149870) passed PostgreSQL integration and `go vet`. Frontend CI [49473149774](https://github.com/TheSumitNain/school-management-system/actions/runs/49473149774) passed build and all four Playwright shards. One retry-only Staff Experience datepicker focus flake was observed in the same shard; it is unrelated to manual leave and deferred to the Staff Experience UI batch. No local or production database was changed.



## 54. Manual Attendance Leave writer matrix — exact-head validation

The two new valid probes, `manual staff leave mark` and `manual staff leave update`, passed in the 26-writer schedule mutex matrix. They exercise the canonical approved leave-request path and prove the writer waits on the held school schedule mutex before leave-timeline/attendance row locks.

Exact-head Backend CI [49473149870](https://github.com/TheSumitNain/school-management-system/actions/runs/49473149870) passed the full Go/PostgreSQL integration suite and `go vet`. Frontend CI [49473149774](https://github.com/TheSumitNain/school-management-system/actions/runs/49473149774) passed the build and all four Playwright shards. A retry-only focus flake occurred in the unrelated Staff Experience datepicker helper (`chooseDatePickerValue`, test near line 3175); no change was made to that separate page in this batch.



## 55. Academic structure mutations joined the shared schedule writer prefix

A source-level repository audit found seven academic structure mutation entry points in `academic_repository.go` that can alter the objects or availability referenced by timetable, teacher assignments and substitution:
- `SaveAcademicYear`
- `SaveClass` and `SaveClassWithDeactivationConfirmation`
- `SaveSectionWithMedium` and `SaveSectionWithDeactivationConfirmation`
- `SaveSubject` and `SaveSubjectWithDeactivationConfirmation`

They previously authorized and then changed academic catalog rows / locked dependency rows without participating in the common schedule mutex. This left an ordering gap: a catalog deactivation or structural update could race with timetable or assignment writes that validate the same rows.

A shared `lockAcademicScheduleWrite` helper now derives the authenticated school-calendar timezone snapshot and applies:
1. secured school-timezone row lock / stale-snapshot verification;
2. school schedule-write mutex;
3. existing academic target/dependency row locks and mutation.

The writer-prefix integration matrix adds one barrier probe for each of the seven entry points, bringing the matrix from 26 to 33 cases. Probes use invalid target IDs so that after the mutex is released they fail without changing fixture business data; the Academic Year update probe also rolls back its no-op current-year clear.

Exact-head validation:
- Backend PR [49475047299](https://github.com/TheSumitNain/school-management-system/actions/runs/49475047299) — **PASS**, including full Go/PostgreSQL integration and `go vet`.
- Backend push [49475041270](https://github.com/TheSumitNain/school-management-system/actions/runs/49475041270) — **PASS**, including full Go/PostgreSQL integration and `go vet`.
- Frontend PR [49475047312](https://github.com/TheSumitNain/school-management-system/actions/runs/49475047312) — **PASS**, TypeScript/Vite and all four Playwright shards. One retry-only flake occurred in unrelated Staff profile creation (`staff-management.spec.ts` around line 2819); all shards completed successfully.

No local or production database, role, grant or deployment setting was changed. Version CRUD/publication and cross-timing-set interval-conflict enforcement remain pending on the V116 schema foundation.


## 56. Remaining repository write classification after the 33-writer pass

A follow-up read-only scan of the other production repository files classified the adjacent write paths by whether they change timetable eligibility or a schedule conflict dimension:

- `school_onboarding_repository.CreateSchoolWithAdmin`: initial school/bootstrap creation only; no existing school schedule can be affected.
- `school_onboarding_repository.UpdateSchoolTimezone`: already serializes on the secured `schools` row lock; schedule writers acquire that same row lock first, so a second schedule mutex is not needed for the timezone change.
- `student_curriculum_repository` class-curriculum and student-subject-selection writes: affect curriculum/individual student choices, not the timetable's active teacher/section/subject/period assignment graph. No schedule mutex added.
- `academic_enrollment_repository` and student profile/admission writes: affect student enrollment or identity, not the section-level timetable slot graph. No schedule mutex added.
- `staff_records_repository` qualifications, certifications and experience: these fields are not consulted by timetable or substitute eligibility checks; active employment, teaching staff type and Teacher role are handled by the already-covered staff lifecycle writers.
- `role_repository` custom role permissions/delegations and staff permission overrides: do not add/remove the system Teacher role membership. Teacher-role assign/revoke remain the schedule-affecting role paths and are already in the 33-writer matrix.
- Login-attempt/session and Platform Admin lifecycle writes are outside school timetable eligibility.

These exclusions are source-based classifications, not claims that the tables are globally immutable. Revisit them if timetable eligibility starts consuming curriculum selections, student enrollment, staff qualifications or delegated permission state.

Current exact-head validation for the 33-writer code:
- Backend PR [49475047299](https://github.com/TheSumitNain/school-management-system/actions/runs/49475047299) — PASS.
- Backend push [49475041270](https://github.com/TheSumitNain/school-management-system/actions/runs/49475041270) — PASS.
- Frontend PR [49475047312](https://github.com/TheSumitNain/school-management-system/actions/runs/49475047312) — PASS across build and four shards, with one retry-only unrelated Staff profile creation flake.

Remaining work is the V116 timetable version lifecycle/resolution, legacy compatibility/backfill design, and teacher/section/normalized-room cross-timing-set interval conflict proof. Production runtime grant evidence remains blocked on the deployment owner.


## 58. V117 direct-runtime mutex proof expanded to all guarded relations

The first V117 runtime proof exercised only direct INSERT into `timetable_versions`. That proved the guard's core assertion but did not provide relation-by-relation evidence for the other five triggers.

Commit `29c357c3` expands the disposable integration test to temporarily grant INSERT on all six V117-guarded relations and assert SQLSTATE `55000` for direct runtime writes without the common mutex:
- `timetable_versions`
- `timetable_timing_sets`
- `timetable_version_weekdays`
- `timetable_publications`
- `timetable_periods`
- `timetable_entries`

The test seeds only disposable academic-year/version/timing-set rows through the setup connection, performs the negative writes through `school_runtime`, and retains a positive version draft insert after acquiring `lockSchoolScheduleWrite`. Temporary table/sequence grants are revoked in cleanup; fixture rows are deleted in FK-safe order.

Exact-head validation:
- Backend CI [49483311253](https://github.com/TheSumitNain/school-management-system/actions/runs/49483311253) — **PASS**, including full PostgreSQL integration and `go vet`.
- Frontend CI [49483311194](https://github.com/TheSumitNain/school-management-system/actions/runs/49483311194) — **PASS**, TypeScript/Vite production build and all four Playwright shards.

No persistent or production DB/role/grant was changed. Once this proof passes, next pending work is the version metadata CRUD/resolver workflow and the separate cross-timing-set interval conflict contract; production runtime grant evidence remains deployment-owner blocked.



## 59. V118 versioned-entry weekday/timing-set ownership guard

V116 added nullable links from recurring timetable entries to versions and from periods to timing sets. Those independent foreign keys did not prove that a versioned entry's selected period belonged to the timing set configured for that entry's weekday.

V118 adds an owner-controlled SECURITY DEFINER validation trigger on versioned timetable entry INSERT/UPDATE:
- Versioned entries must reference a version in the same school and academic year.
- Section-override versions may contain entries only for their own section.
- The entry weekday must be included in the version's weekday mask.
- The selected period must belong to a timing set owned by the same version.
- The version weekday row must be `working` and point to that exact timing set.
- Break periods cannot receive teaching allocations.
- A versioned entry cannot be detached back to the nullable legacy path. Legacy rows with a NULL version remain compatible.

The trigger is assertion/validation only; V117 remains responsible for asserting that the schedule mutex is already held. V118 down migration refuses rollback while versioned entries exist.

Added disposable PostgreSQL integration probes for an unconfigured weekday and a period from a different timing set. The first Backend run [49484390036](https://github.com/TheSumitNain/school-management-system/actions/runs/49484390036) exposed that a failed SQL statement aborted the outer test transaction before the second assertion; both negative probes are now isolated with nested savepoints in commit `5916ad6d`. Corrected Backend CI [49484718569](https://github.com/TheSumitNain/school-management-system/actions/runs/49484718569) passed migration, PostgreSQL integration and `go vet`. Frontend CI [49484718595](https://github.com/TheSumitNain/school-management-system/actions/runs/49484718595) passed TypeScript/Vite production build and all four Playwright shards. The initial failure was in test transaction handling, not a migration or guard assertion. This does not yet implement interval overlap validation across different timing sets.


## 60. V119 restricted timetable version metadata API and exact-head CI correction

V119 adds two narrow owner-controlled SECURITY DEFINER entry points: list timetable versions by school/academic year, and create draft version metadata. The runtime role receives EXECUTE only; direct timetable_versions DML and sequence access remain ungranted. The repository acquires the authenticated timezone lock and common schedule mutex before creating a draft. The Timetable page draft version manager and typed API client are present.

The first exact-head validation on 7e453b20 found two backend integration defects:
1. The composite-returning function includes generated scope_key. Scanning SELECT * into the 17-field application model failed with 18 columns vs 17 destinations. The repository now selects the explicit application column list, excluding generated scope_key.
2. The runtime positive-path SQL passed an INTEGER weekday mask to a function declared with SMALLINT. The integration probe now explicitly casts 127::SMALLINT.

Both corrections are in code commit 54b162c5a00c08ee64f7080087e9db0ef0c18d95. Exact-head CI:
- Backend push [49488987301](https://github.com/TheSumitNain/school-management-system/actions/runs/49488987301).
- Backend PR [49488994221](https://github.com/TheSumitNain/school-management-system/actions/runs/49488994221).
- Frontend PR [49488994185](https://github.com/TheSumitNain/school-management-system/actions/runs/49488994185).

All three were queued/running when recorded. The preceding Frontend PR failed only on the recurring Staff Experience datepicker focus assertion near staff-management.spec.ts:3175; Vite build and three other Playwright shards passed. Do not classify this as a Timetable regression or modify Staff Experience in this batch.

Next: validate the corrected exact-head workflows, then implement timing-set/weekday configuration before publication/resolution and interval conflict enforcement. Do not start publication DDL until the global conflict contract is proven. No persistent/local/production database, role, grant, secret or deployment setting was changed.

## 61. V120 period catalogue and clock-overlap scope follows timing sets

V26 originally enforced one period-number catalogue and no overlapping clock periods across an entire school/academic year. That prevents independent Summer/Winter timing sets from reusing period numbers or clock ranges even though V116 introduced version-owned timing sets.

V120 changes only the period-definition scope:
- Legacy periods with NULL timing_set_id retain one academic-year-wide number catalogue and overlap rule.
- Version-owned periods may reuse period numbers in different timing sets; numbering is unique within one timing set.
- Half-open clock intervals may overlap across different timing sets; overlap within one timing set remains rejected.
- Adjacent periods (end == next start) remain accepted.
- The existing school/year advisory serialization key is preserved. The overlap trigger now fires when timing_set_id changes as well as when school/year/time changes.
- The trigger checks the NEW timing-set scope on UPDATE, so moving a period into another set cannot bypass the same-set overlap predicate.
- The down migration refuses rollback if period numbers or clock intervals are reused/overlapping across timing sets; it does not silently invalidate the restored V26 global constraint.

Added PostgreSQL integration coverage for cross-set same-number/same-time acceptance, same-set overlap rejection, adjacent-period acceptance, same-set duplicate-number rejection, UPDATE timing-set validation, and preservation of legacy NULL-set behavior.

Code commit: e9269b21df186f1131944ef9f33d68542d35d97e. Exact-head validation passed: Backend PR [49489711079](https://github.com/TheSumitNain/school-management-system/actions/runs/49489711079) passed migration, full Go/PostgreSQL integration and `go vet`; Frontend PR [49489711437](https://github.com/TheSumitNain/school-management-system/actions/runs/49489711437) passed TypeScript/Vite build and all four Playwright shards. V119 exact-head CI also passed before this migration: Backend push [49488987301](https://github.com/TheSumitNain/school-management-system/actions/runs/49488987301), Backend PR [49488994221](https://github.com/TheSumitNain/school-management-system/actions/runs/49488994221), Frontend PR [49488994185](https://github.com/TheSumitNain/school-management-system/actions/runs/49488994185). No persistent/local/production database, role, grant or deployment setting was changed.

## 62. V120 prevents period timing-set moves from invalidating versioned entries

Post-pass review of V118 found an ownership hole on the opposite side of the relationship: V118 validated that a versioned entry's period belonged to the configured weekday timing set when the entry was inserted/updated, but a later draft-period UPDATE could move that period to another timing set without touching the entry.

V120's period trigger now rejects a timing_set_id change while any versioned timetable entry references that period. Legacy NULL-version entries remain eligible for the staged backfill path. The new integration probe creates a valid class, section, subject, active Teaching employee with Teacher role, assignment, configured weekday and versioned entry; it then proves the period move is rejected even when the destination timing set's period number and clock range would otherwise permit the update.

Follow-up code commit: 8ddd89e36325a5d059a072fb54490889dac91f87. Its backend run failed only because the valid entry test used the helper's future-dated planned AY; the existing weekly assignment guard correctly rejected that entry. Frontend PR [49490522544](https://github.com/TheSumitNain/school-management-system/actions/runs/49490522544) passed build and all four shards. The test now creates an active AY spanning CURRENT_DATE in commit `27330146`; exact-head Backend push [49491134783](https://github.com/TheSumitNain/school-management-system/actions/runs/49491134783) is queued. This is a fixture correction, not a production guard change.

## 63. V120 valid-entry ownership probe uses an active Academic Year

The first V120 period-ownership follow-up test reached the real V101/V115 assignment lifecycle guard but failed because the shared staff-leave fixture creates a future-dated planned Academic Year. The guard correctly rejected the test's versioned timetable entry as not having a currently effective ongoing teacher assignment.

The test now creates its own disposable active Academic Year with starts_on = CURRENT_DATE - 30 and ends_on = CURRENT_DATE + 335, then uses that year consistently for the two versions, timing sets, periods, assignment and versioned entry. Production code and the assignment guard are unchanged.

Correction commit: 27330146073e3d0b73a6f27f7e695a8f4c90f175. Backend push CI [49491134783](https://github.com/TheSumitNain/school-management-system/actions/runs/49491134783) is queued. The preceding Frontend CI [49490522544](https://github.com/TheSumitNain/school-management-system/actions/runs/49490522544) passed build and all four Playwright shards; this correction changes only a backend integration test.
## 64. V120 exact-head validation and next configuration slice

The V120 period timing-set scope and the valid versioned-entry ownership probe are now validated on exact-head CI:

- Backend [49508249103](https://github.com/TheSumitNain/school-management-system/actions/runs/49508249103): disposable migrations, owner/runtime separation, runtime ACL and protected-object ownership checks, full Go/PostgreSQL integration tests, and `go vet` passed.
- Frontend [49508249093](https://github.com/TheSumitNain/school-management-system/actions/runs/49508249093): TypeScript/Vite production build and Playwright shards 1–4 passed. Shards 2 and 4 passed on their successful retry attempts; no successful shard/build was rerun.

The V120 fixture correction supplies both `created_by_principal_id` and `updated_by_principal_id` from the same authenticated fixture principal. The active academic-year fixture ensures V101/V115 assignment lifecycle guards are exercised with a currently effective assignment. These are test-fixture corrections; production guard behavior is unchanged.

**Next implementation slice — timing-set and weekday configuration:**

1. Add narrowly scoped owner-controlled SECURITY DEFINER operations for creating/updating timing sets and setting the seven explicit weekday states.
2. Keep the existing authenticated timezone-row lock followed by the common school schedule mutex before any version/timing-set/weekday write. Runtime receives EXECUTE only; no direct table DML or sequence grants.
3. Enforce same-school/same-academic-year/same-version ownership, exactly one weekday row per ISO weekday, and the distinction among `working`, `non_working`, `out_of_scope`, and `needs_review`. A version must not become publishable while any in-scope day remains `needs_review`.
4. Expose typed repository/handler/API operations and compact Timetable UI editing. Preserve immutable published versions and the existing legacy NULL-version path.
5. Add disposable PostgreSQL positive/negative/runtime-role tests and focused browser acceptance.

Publication/effective-date resolution follows only after this configuration lifecycle is complete. Cross-timing-set teacher/section/normalized-room conflict checks must use the date-resolved effective timetable (section override replaces the default); never compare every draft or every publication as though simultaneously active. Use half-open intervals so adjacent periods remain valid.

No persistent/local `school_management` database, role, grant, migration or production setting was changed in this validation batch.

---


## 65. V121 seven-day calendar initialization

V121 updates the restricted `create_timetable_version_draft` SECURITY DEFINER function so the new draft and its seven ISO weekday rows are inserted in the same transaction. The weekday state is derived from the version's weekday mask:

- In-scope days are initialized as `needs_review`; the system does not assume the school is closed on any weekday.
- Excluded days are initialized as `out_of_scope`.
- The primary key on (version, ISO weekday) plus the single INSERT from `generate_series(1,7)` yields exactly seven rows.
- The runtime role retains EXECUTE on the narrow function and receives no direct weekday table DML or sequence access. The function continues to require the common schedule mutex, and the published-version immutability trigger remains in force.

The selected-weekday integration probe asserts one `needs_review` day and six `out_of_scope` days; the all-week probe asserts seven `needs_review` days and no out-of-scope days. V121 up/down migration chain, owner/runtime separation, runtime ACL and protected-object ownership checks, full Go/PostgreSQL integration suite, and `go vet` passed exact-head Backend CI [49511501577](https://github.com/TheSumitNain/school-management-system/actions/runs/49511501577).

**Next:** implement narrowly scoped timing-set create/list and weekday-state update operations, followed by repository/service/handler/API and compact UI support. Validate that a `working` weekday references a timing set from the same draft version, and that other states clear timing_set_id. A version with any in-scope `needs_review` weekday must remain unpublishable. Keep all writes behind the timezone-row lock then shared schedule mutex. Publication and effective-date resolution remain later work; cross-timing-set conflicts must use the date-resolved timetable.

No persistent/local `school_management` database, role, grant or production setting was changed.

---



## 66. V122 configuration endpoints and Timetable draft editor

V122's database functions are now wired through the application boundary. The repository exposes timing-set and weekday reads plus timing-set creation and weekday updates. Mutations use the established school timezone lock followed by the shared school schedule mutex; the repository does not write the protected tables directly. The service delegates to these typed repository operations, and authenticated routes require timetable.read for reads and timetable.manage for mutations.

The Timetable version manager now selects a draft version, lists its timing sets and explicit seven-day calendar, creates timing sets, and maps each in-scope weekday to needs_review, working, or non_working. A working weekday must choose a timing set from that same version. Out-of-scope weekdays are displayed but cannot be edited. Published versions remain read-only.

V122 migration-level positive/negative SQL integration coverage and security/ACL assertions passed Backend CI [49512377466](https://github.com/TheSumitNain/school-management-system/actions/runs/49512377466). The new repository/service/handler/API/UI integration is under exact-head validation: Backend [49513945939](https://github.com/TheSumitNain/school-management-system/actions/runs/49513945939) is running. Frontend run [49513923703](https://github.com/TheSumitNain/school-management-system/actions/runs/49513923703) was created for the UI commit; its result must be checked before marking the UI validated.

Remaining configuration lifecycle: update/rename/reorder timing sets, enforce publish-readiness from weekday state, and expose the selected timing-set period catalogue and versioned timetable allocations. Publication/effective-date resolution and date-resolved cross-timing-set teacher/section/normalized-room conflict enforcement remain later work. No persistent/local school_management database, role, grant, migration or production setting was changed.


## 67. V123 draft timing-set rename and display-order update

V123 adds one restricted write operation for updating an existing timing set. It verifies the requested version is a draft owned by the same school and academic year, locks that version and timing-set row, and updates only the name and positive display order. The existing case-insensitive version/name unique index continues to reject duplicate names. The operation writes an audit event and is SECURITY DEFINER, owned by `school_owner`, uses a fixed search path, revokes PUBLIC, and grants runtime EXECUTE only. It does not grant direct runtime UPDATE on `timetable_timing_sets`.

The repository starts a transaction and preserves the required school timezone row lock followed by the common schedule mutex before calling the V123 function. The handler exposes a timetable.manage-protected PATCH endpoint; the editor supports editing the name and order for draft timing sets and sorts the saved list by order then ID. Published versions remain immutable through the existing V117 trigger.

The V123 integration test exercises successful rename/reorder and rejects blank names/non-positive order. Exact-head Backend CI [49519595044](https://github.com/TheSumitNain/school-management-system/actions/runs/49519595044) passed Go tests, PostgreSQL integration and `go vet`; Frontend CI [49519595020](https://github.com/TheSumitNain/school-management-system/actions/runs/49519595020) passed the TypeScript/Vite production build and Playwright shards 1–4. Publish-readiness and period allocation remain pending; no publication behavior is implied by this update operation.

## 68. V124 publication prerequisite readiness gate

V124 introduces a read-only database evaluator for timetable-version configuration prerequisites. It checks that exactly seven weekday rows exist, all weekday states match the version mask, no in-scope day remains needs_review, each working day maps to a timing set owned by the same version, and every timing set used by a working day contains at least one non-break period. The result includes explicit blocker messages and counts and is exposed through the authenticated timetable.read API.

The evaluator is SECURITY DEFINER, owned by school_owner, uses a fixed pg_catalog/public search path, revokes PUBLIC, and grants school_runtime EXECUTE only. It does not change data, publish, or imply timetable-entry completeness. The editor explicitly states that publication remains disabled until version-owned allocations and publication/effective-date behavior exist.

The disposable PostgreSQL integration test covers the initial needs_review blocker, the blocked state when a working day has no non-break period, and the ready state after a version-owned period is added. Exact-head Backend push [49534931845](https://github.com/TheSumitNain/school-management-system/actions/runs/49534931845), Backend PR [49534945045](https://github.com/TheSumitNain/school-management-system/actions/runs/49534945045), and Frontend [49534945009](https://github.com/TheSumitNain/school-management-system/actions/runs/49534945009) passed Go/PostgreSQL integration, vet, TypeScript/Vite and Playwright shards 1–4. No persistent/local database, role, grant, or migration was changed.

## 69. V125 version-owned period catalogue

V125 application changes use the existing V116/V120 schema; no new migration or grant is required. The version-period list joins only the requested version's timing sets. Create/update operations accept a timing-set ID and verify that it belongs to the same school, academic year and draft version. The repository acquires the school timezone row lock, shared school schedule mutex, then the existing academic-year period-set lock. Editing preserves entry-first row locks and blocks active current/future substitution changes; V120 enforces half-open overlap only within the same timing set, so adjacent periods and identical clocks in distinct timing sets remain valid.

The Timetable version editor now shows periods nested under their owning timing set, with draft-only create/edit controls. Period numbers are ordered and unique within the timing set. PostgreSQL integration coverage checks adjacency, same-set overlap rejection, cross-set clock-time independence and cross-set edit rejection. Exact-head V125 Backend push [49536435583](https://github.com/TheSumitNain/school-management-system/actions/runs/49536435583), Backend PR [49536443914](https://github.com/TheSumitNain/school-management-system/actions/runs/49536443914), and Frontend [49536443985](https://github.com/TheSumitNain/school-management-system/actions/runs/49536443985) passed Go/PostgreSQL integration, vet, TypeScript/Vite and Playwright shards 1–4. V126 version-owned entry APIs and repository tests are now implemented; CI is pending.

## 70. V126 version-owned timetable entry allocation API

V126 adds a version-scoped list/create/update/delete path for timetable entries without changing the legacy schedule endpoints. The repository resolves subject and teacher from the selected same-section active teacher-subject assignment rather than trusting client-supplied identities. Every write locks the school timezone row and shared school schedule mutex, then locks the draft version; updates and deletes are restricted to that exact version and cannot detach an entry into the legacy schedule.

Database guards remain the final boundary: V26 verifies the active teacher-subject assignment, active section/subject/teacher, year and non-break period; V117 protects published versions; V118 checks the version weekday mask, working-day state, and same-version timing set. PostgreSQL integration tests cover versioned entry create/list/update/delete. The version editor now lists version allocations and supports draft-only create/edit/remove. Assignment identities are resolved server-side; the UI offers only active assignments for the chosen section and periods belonging to the selected working weekday timing set. Publication/effective-date and date-resolved cross-timing-set conflicts remain pending.

## 71. V127 draft-version operational isolation

Version-owned timetable rows must not leak into the currently operational legacy timetable while publication/effective-date resolution is unfinished. Legacy period lists, period edits/reorder, entry options/lists/updates/deletes and teacher workload calculations now restrict themselves to periods with no timing set and entries with no timetable_version_id. Version-specific APIs remain the only route to draft-version content.

Staff Substitution candidate selection, create lookup and uncovered-period repository writes now accept only legacy timetable entries. V127 adds a database trigger guard before both staff_substitutions and staff_substitution_uncovered_periods triggers, so direct writes cannot bypass this boundary: any non-null timetable_version_id is rejected until the publication effective-date resolver defines which version is operational. The function is school_owner-owned SECURITY DEFINER with fixed search path, PUBLIC revoked and school_runtime EXECUTE only. PostgreSQL integration coverage verifies that a substitution insert against a draft-version entry is rejected. Exact-head CI pending.


## 72. V127 compile correction and next interval-lock design gate

The first V127 application integration exposed a Go interface mismatch: `timetableVersionConfigurationRepository.SaveTimetableVersionEntry` declared the optional room parameter as `int64`, while the repository implementation and service method correctly use `*string`. The mismatch prevented backend package compilation before the integration suite could validate V127. The service interface is corrected to match the repository contract. The initial Backend runs [49540196190](https://github.com/TheSumitNain/school-management-system/actions/runs/49540196190) and [49540204937](https://github.com/TheSumitNain/school-management-system/actions/runs/49540204937) are not accepted as validation; follow-up exact-head CI is required. The Frontend pre-fix run [49540204780](https://github.com/TheSumitNain/school-management-system/actions/runs/49540204780) passed build and all four Playwright shards, but follow-up exact-head validation is still required.

The next production step is not publication DDL yet. Reconcile the date-resolved interval conflict model with the proven school-timezone → shared school-schedule mutex prefix. The 33 repository-writer barrier matrix, V115 assertions for direct runtime writes to substitutions/uncovered decisions, and V117 assertions for timetable/version relations are relevant evidence. Verify that all effective runtime DML surfaces affecting teacher, section, room, leave and publication decisions are covered before treating the coarse school mutex as the complete serialization boundary. Do not add a second resource lock or publication writer until both-order PostgreSQL tests and the writer matrix support the exact protocol. Section override must replace, not merge with, school-default entries; comparisons use half-open clock intervals.


## 73. V127 exact-head validation and candidate interval serialization boundary

### Exact-head CI checkpoint

The service interface mismatch found by the first V127 Backend attempt is corrected in commit `ffa63ca5906094b53a5ee82d3ee6481879c231af`: `SaveTimetableVersionEntry` now declares its optional room parameter as `*string`, matching the repository implementation. Backend push [49541215798](https://github.com/TheSumitNain/school-management-system/actions/runs/49541215798) and PR [49541227379](https://github.com/TheSumitNain/school-management-system/actions/runs/49541227379) passed disposable migration application, restricted-runtime ACL audit and protected-object ownership checks; Go/PostgreSQL integration remains running and `go vet` has not started. Frontend [49541227420](https://github.com/TheSumitNain/school-management-system/actions/runs/49541227420) passed TypeScript/Vite and Playwright shards 1–3. Shard 4 failed and reproduced on retry in the unrelated `staff-monthly-report.spec.ts`: the exact `Staff` button locator matches both the sidebar navigation and the dashboard workspace shortcut. The test-only correction is to scope the first click to the `Main navigation` landmark.

### Candidate serialization boundary — not yet approved

Existing evidence makes the already-established school-level schedule mutex a candidate coarse serialization primitive for the date-resolved interval model:

- The 33-case repository-writer matrix documents the school timezone row lock followed by `lockSchoolScheduleWrite` before each schedule-affecting root-row lock; exact-head acceptance is recorded in sections 48–56.
- V115 checks (without waiting or acquiring) that restricted direct writes to `staff_substitutions` and `staff_substitution_uncovered_periods` already hold the school mutex.
- V117 applies the same check to timetable versions, timing sets, weekdays, publications, periods and entries.
- The restricted-runtime source DML audit denies direct DML on the authoritative source relations; the deployment-owner's effective runtime grant artifact is still not available and must not be inferred from the disposable CI fixture.

If the complete effective DML inventory confirms these boundaries, reusing the coarse school mutex for interval validation avoids introducing a second resource/day lock family and a new lock-order inversion. All writers would continue to serialize at school scope; the new validator would compare actual half-open intervals `[starts_at, ends_at)` after resolving the published version for each school-local date. A section override replaces the school default for that section/date; its entries are never merged with default entries. This remains a candidate, not an accepted global protocol, until tests prove both transaction orders for publication vs substitution, leave approval, period/entry mutation and assignment lifecycle, with exact PostgreSQL wait edges and final audit/snapshot assertions.

No publication DDL or runtime behavior was added by this source/design checkpoint. No persistent/local database, role, grant or migration was changed.


## 74. V127 mutex-prefix evidence extension — 41 writers

The school-level schedule-write advisory transaction mutex remains the only candidate serialization primitive; no resource/day lock or publication writer is added in this slice. The existing 33-case repository-writer barrier matrix is extended with eight versioned timetable write paths: draft version create, timing-set create/update, weekday update, timing-set period create/update, and version entry create/delete. These use the established school timezone row lock → shared school schedule mutex prefix before their first root-row write.

V127 direct substitution and uncovered-period guard tests now acquire that exact mutex before attempting the insert and assert the V127-specific rejection message. This distinguishes the version-scope guard from V115's earlier rejection of direct writes that omit the mutex. The version-entry fixture also uses a valid staff username and defers rollback to prevent pool cleanup from hanging after setup errors. The unrelated Staff Monthly Report E2E navigation locator is scoped to Main navigation; application navigation is unchanged.

This evidence extension is not the final acceptance of the coarse mutex as a complete serialization boundary. Both transaction orders still need PostgreSQL coverage for publication candidate vs substitution, leave approval, period/entry mutation and assignment lifecycle, with exact wait edges and final state/audit assertions. Section override replaces school default; conflict intervals remain half-open. No second lock family or publication writer should be introduced until these tests pass.


## 75. Date-resolved conflict contract and school-mutex acceptance gate (2026-12-15)

### Resolution contract — design accepted for implementation, not yet runtime behavior

Conflict validation is performed against the timetable that would actually be effective for each school-local calendar date, never against all draft/published versions as if they were simultaneous.

1. Resolve using the school's secured timezone and ISO weekday for the candidate date. A publication is eligible only on/after its `effective_from`, within its own append-only supersession chain, and when its weekday scope includes that day. The end of a publication's effective interval is derived from its successor in that same scope chain; do not update or delete historical publication rows.
2. Resolve the school-default schedule for each section/date. If an applicable section-override publication exists for that section/date, it replaces the school-default schedule for that section in full. Never merge default entries into an active override. Other sections continue to use the school-default schedule unless they have their own applicable override.
3. Where multiple weekday scopes within the same applicable scope compete (for example all-week and selected-weekday versions), apply the stored priority ordering first, then the latest eligible effective date, then publication ID as a deterministic final tie-breaker. Section override scope is selected before school-default scope; priority must not allow a school-default schedule to leak into an overridden section.
4. Expand only the selected version's working-day entries and join their version-owned timing-set periods. Ignore non-working/out-of-scope days and break periods. Draft versions never participate in operational conflict checks. Legacy NULL-version rows remain the operational source until a publication resolver explicitly selects a version for that date.
5. Compare clock intervals as half-open `[starts_at, ends_at)`. Two allocations conflict when intervals intersect and they share (a) teacher principal, (b) section, or (c) a non-empty normalized room. Adjacent intervals are valid. Room normalization for comparison is trim + collapse internal whitespace + case-insensitive comparison; NULL/blank room means no room resource claim. This normalization is comparison-only and must not rewrite the room label stored for display.
6. Check the candidate publication's entire affected effective-date interval, not just its first date. The interval ends at the next publication in the same supersession chain, or the academic-year boundary if no successor exists. Include every school-local date in that interval whose ISO weekday is in scope; a selected-weekday version is checked only on its selected weekdays.

### Serialization decision — conditional reuse of the existing coarse mutex

The existing school-level transaction advisory mutex remains the sole proposed serialization primitive. Do not add teacher/day, section/day, or room/day advisory locks: a second lock family would add lock-order complexity without evidence that it is needed. The accepted writer prefix remains secured school-timezone row lock -> `lockSchoolScheduleWrite` -> resource/root-row locks -> writes.

The mutex is sufficient only if every writer that can change the resolved schedule or a conflict dimension participates before its first relevant row lock/write, and the publication validator holds it continuously from effective-date resolution through conflict checks, append-only publication insert, version status transition, audit insert and commit. This includes version/timing/weekday/period/entry writers; legacy period/entry writers; subject and class-in-charge assignment lifecycle; Teacher-role and staff employment lifecycle; approved leave/manual attendance leave; substitution and uncovered-period decisions; and school timezone changes (which serialize on the same secured school row before the mutex-taking writers).

Use READ COMMITTED semantics for the publication transaction and perform all resolver/conflict reads after acquiring the mutex. Do not enter with a repeatable-read snapshot established before waiting on the mutex: that could validate against stale pre-wait state. Keep the timezone-row lock before the mutex to preserve the existing global lock order. Trigger guards remain assertions only; they must not acquire or wait on the mutex themselves.

### Required proof before publication DDL or activation

The 41-writer repository prefix matrix (section 74), V115 substitution/uncovered direct-DML assertions, V117 timetable/version direct-DML assertions and the restricted-runtime source DML audit are necessary evidence, but do not yet prove both transaction orders or production effective grants. Add disposable PostgreSQL two-transaction barrier tests for each pair below, in both lock-acquisition orders:

- candidate publication vs substitution create/replace/cancel and uncovered resolution;
- candidate publication vs staff leave approval/cancellation and manual attendance leave;
- candidate publication vs legacy and version-owned period/entry create/update/delete;
- candidate publication vs teacher-subject and class-in-charge end/revoke/replace, plus Teacher-role/employment disable;
- candidate publication vs a competing publication for the same default/override chain.

Each test must observe the actual advisory-lock wait edge in `pg_locks`, release the holder, and assert the serialized outcome: either the writer commits first and the publication validator sees its final state and rejects/accepts accordingly, or publication commits first and the writer revalidates against the now-effective version and rejects/accepts accordingly. Assert final publication lineage, version status, substitution/leave state, affected timetable rows and audit-event count; a timeout or merely observing a blocked goroutine is not sufficient.

Before implementation, complete a source + effective-grant inventory for every relation read by the resolver/validator and every DML route affecting its inputs. The deployment owner's actual runtime grant artifact remains BLOCKED; disposable CI role grants are not production proof. V127 keeps substitutions on legacy entries until the resolver is implemented, so no version-owned entry may become operational in this batch.

**Status:** resolution/conflict semantics documented; operational-record policy is decided in section 81. The existing timezone-row-lock → school-mutex prefix is verified in repository source and the 41-writer matrix, but its sufficiency for publication remains CONDITIONAL until publication-specific two-order PostgreSQL proof and deployment-grant evidence pass. Publication DDL, resolver API and activation remain PENDING. No new resource-lock family is proposed.


## 76. V127 exact-head CI fixture correction (2026-12-15)

Backend CI [49544308431](https://github.com/TheSumitNain/school-management-system/actions/runs/49544308431) applied the complete disposable migration chain and passed migration-owner/runtime separation, restricted-runtime ACL and protected-object ownership checks. The Go/PostgreSQL integration step then failed only in `TestTimetableVersionEntryRepositoryLifecyclePostgresIntegration` at the first versioned-entry create: `invalid timetable input`. `go vet` was skipped because the test step failed. Frontend CI [49544308305](https://github.com/TheSumitNain/school-management-system/actions/runs/49544308305) passed the TypeScript/Vite build but was cancelled while Playwright shards were running after the branch advanced; it is not accepted as exact-head frontend validation.

Root cause confirmed from the fixture source: the test reused `newStaffLeaveIntegrationFixture`, whose Academic Year is intentionally `2027-01-01` through `2027-12-31` with status `planned`. The real V101/V115 assignment lifecycle guard correctly requires a currently effective teacher assignment, so a versioned timetable entry cannot be created against that future AY on 2026-12-15.

**Correction:** commit `de60ec9cae679cdddcb7ebb6ad8e5d660e872dc3` changes only this integration test. It creates a separate disposable active Academic Year spanning `CURRENT_DATE - 30` through `CURRENT_DATE + 335` and consistently uses that year for the test's section, assignment, version, period and entries. Production repository behavior, migration source, fixture shared by other leave tests and persistent databases are unchanged.

**RUNNING / PENDING:** exact-head Backend and Frontend CI for `de60ec9c` must complete before V127 is marked validated. Do not rerun the prior unchanged V120/V125 passes. No local/persistent `school_management` database, role, grant or production setting was touched.


## 77. V127 exact-head CI acceptance (2026-12-15)

The corrected V127 fixture at exact PR head `ad89b60e3124b6666ba33ec3d5f7fb5005ad5b2f` is now validated:

- Backend CI [49545326948](https://github.com/TheSumitNain/school-management-system/actions/runs/49545326948) completed successfully. Its single job, Go tests + PostgreSQL integration + `go vet`, passed.
- Frontend CI [49545326979](https://github.com/TheSumitNain/school-management-system/actions/runs/49545326979) completed successfully. TypeScript/Vite production build and Playwright shards 1–4 all passed.
- This closes the exact-head validation item from section 76. The earlier failing/cancelled runs remain historical evidence only; they are not the acceptance basis.

**Next PENDING gate:** implement disposable PostgreSQL two-transaction tests for the prospective publication validator against the listed conflict-dimension writers, in both transaction orders, with actual `pg_locks` wait edges and persisted state/audit assertions. Existing leave-vs-substitution slot-lock tests and the 41-writer mutex-prefix matrix are inputs, not substitutes for publication interleavings. No publication DDL/API, production grant approval, or local/persistent database change is implied by this CI pass. PR #8 remains OPEN + DRAFT.


## 78. Publication resolver source and runtime-DML inventory (2026-12-15)

This pass records the source relations and the controls that can be verified from the current branch. It distinguishes the existing V116 append-only ledger schema from the not-yet-implemented publication transaction/resolver. No claim is made that a publication endpoint or date-effective resolver exists.

### Resolver and validation read set

| Concern | Source relations / objects | Verified source/control | Remaining check |
|---|---|---|---|
| School-local date and academic-year boundary | `schools`, `academic_years` | V103 secured timezone-row helper is the required first lock; academic-year ownership is enforced by composite FKs in V116 | Publication transaction must acquire timezone row before the mutex and re-read date/range after it; actual deployment grants unavailable |
| Publication lineage and scope | `timetable_publications`, `timetable_versions` | V116 creates append-only supersession ledger, scoped FKs, unique successor/root/effective-date indexes; mutation trigger rejects UPDATE/DELETE | No append/publish repository operation or resolver exists; test both competing append orders |
| Selected weekday and schedule configuration | `timetable_version_weekdays`, `timetable_timing_sets` | V116 ownership FKs; V117 mutex + published-content guards; V121 seven-day initialization; V122/V123 restricted configuration functions; V124 read-only readiness | Resolver must select only effective published version and its configured working weekday; readiness is not allocation completeness |
| Clock intervals and allocations | `timetable_periods`, `timetable_entries` | V120 scopes period number/overlap to timing set; V117 asserts mutex and immutable published content; V118 enforces entry/version/weekday/timing-set ownership; V127 isolates drafts from legacy operations | Cross-timing-set teacher/section/normalized-room overlap is not yet enforced; legacy + selected version effective view still needs implementation |
| Allocation eligibility | `teacher_subject_assignments`, `staff_profiles`, `users`, `principal_roles`, `subjects`, `sections`, `classes` | V26/V88/V101/V115 and subsequent guards validate current assignment, staff/employment and academic structure; repository writer-prefix matrix includes these lifecycle writers | Resolver/validator must revalidate eligibility against the same serialized state; verify all joins and exact runtime read grants in deployment artifact |
| Existing operational commitments | `staff_substitutions`, `staff_substitution_uncovered_periods`, `staff_leave_requests` (and canonical manual leave path) | V115 check-only mutex assertions protect direct substitution/uncovered writes; repository matrix includes create/replace/cancel/mark, leave create/decision/cancel and manual leave mark/update | Define whether each existing cover/leave blocks publication or is preserved/reconciled; test both orders with persisted row and audit assertions |
| Audit and publication result | `audit_events`, `timetable_publications`, `timetable_versions` | Existing repository writes audit in same transaction; V116 append-only publication trigger; V117 publication table mutex assertion | Publication append, version status transition and audit must commit/rollback atomically; exact event/resource contract remains to be authored |

### Direct-write boundary established by source/tests

- V115 asserts the common mutex for restricted direct INSERT/UPDATE on `staff_substitutions` and INSERT on `staff_substitution_uncovered_periods`; the trigger checks but never waits/acquires.
- V117 asserts the common mutex for `timetable_versions`, `timetable_timing_sets`, `timetable_version_weekdays`, `timetable_publications`, `timetable_periods` and `timetable_entries`. It also protects published version content. V118 and V120 add ownership/period-scope assertions, not publication resolution.
- The branch's disposable `school_runtime` privilege audit covers table- and column-level DML on the authoritative school/academic/timetable/staff/assignment/leave sources, including `principal_roles`; its tested runtime fixture denies direct DML on these source relations. Workflow relations and append-only audit writes are separately checked against narrow grants.
- The 41-writer matrix covers the repository mutation paths currently classified as schedule-affecting, including legacy/versioned timetable writes, teacher/class-in-charge assignment lifecycle, Teacher-role lifecycle, employment/account eligibility, substitution/uncovered, approved leave and manual attendance leave.

### Explicit unresolved evidence (do not infer)

1. The deployment-owner's actual provisioned runtime login identity and effective grants (including inherited role memberships, table grants, column grants, sequences, SECURITY DEFINER EXECUTE and default privileges) have not been supplied. Disposable CI grants are not production evidence.
2. The resolver's final SQL read set and publication validation semantics do not exist in application code yet; the table list above is the required candidate dependency inventory, not proof that all joins/reads are complete.
3. Both-order publication-vs-writer tests cannot honestly assert a publication outcome until the transaction that appends `timetable_publications`, transitions `timetable_versions.status` and audits is implemented. V116's ledger schema alone is not that workflow.
4. Existing V117 trigger assertion proves the mutex is held at protected timetable DML; it does not prove the publication caller took the timezone lock first, used READ COMMITTED, acquired the mutex before any row lock, or retained it through resolver reads and commit.

**Decision:** source inventory is mapped at the current code boundary; production effective-grant evidence remains BLOCKED and resolver-specific read-set sign-off remains PENDING. Do not add publication API/activation or claim the coarse mutex accepted until deployment grants are evidenced and the publication transaction exists with two-order PostgreSQL tests that inspect `pg_locks` and final business/lineage/audit state. No code, migration, database, role or grant changed in this audit batch.


## 79. V116 publication-ledger invariants for the future publish transaction (2026-12-15)

A focused schema review of V116 identifies invariants that are not fully represented by its original table constraints and therefore must be enforced by the owner-controlled publish operation under the school mutex. V128 now adds a database-level unique index for the one-publication-per-version invariant; the remaining transaction invariants still require the publish operation.

1. **Append only the current chain tip.** For the exact school/year/scope key/day-scope/weekday-mask chain, resolve and lock the current tip after acquiring the school mutex. A new row must supersede that tip (or be the unique root when none exists). Reject a predecessor that already has a successor, a predecessor from another chain, and an effective date not strictly later than the predecessor's date. The unique successor index prevents branching but does not by itself enforce chronological order or current-tip selection.
2. **Keep the scope snapshot exact.** The V116 composite FK ties the publication to the version's school/year/scope/section/day mask/priority snapshot. The transaction must still verify the request's school, academic year, scope and section against the authenticated route and ensure the version remains a draft; do not trust client scope fields.
3. **One immutable publication per version — DONE at schema layer (V128).** `ux_timetable_publications_version_once` uniquely indexes `timetable_publications.timetable_version_id`, so a version cannot be published into a second effective date or chain even if an application check races or is omitted. The publish transaction must still return a stable conflict and roll back ledger/version/audit effects. Any deliberate multi-chain reuse requires an explicit product decision and schema/test changes first.
4. **Validate academic-year dates.** V116's FK ties the publication to the academic year but does not constrain `effective_from` to `academic_years.starts_on..ends_on`. Reject dates outside the owning academic year and use school-local date semantics at the API boundary.
5. **Atomic state and audit.** Insert the append-only publication row first (V117 requires it to exist before the version transition), transition exactly that draft version to `published`, and insert the publication audit event in the same transaction. Any conflict, readiness failure, unique violation, or audit failure must roll back all three effects.
6. **No silent historical rewrite.** A replacement appends a successor; it does not update predecessor effective dates or delete prior rows. Resolver end dates are derived from the immediate successor in the same chain. Validate the full candidate interval and all later affected dates if the new publication changes which version is selected due to overlapping all-week/selected-weekday scopes or priority.
7. **Serialize before reading.** Transaction order remains authenticated school timezone row lock -> school mutex -> chain-tip/version locks -> readiness/resolver/conflict reads -> append/version/audit writes -> commit. Use READ COMMITTED and take no root-row lock before the mutex. Trigger guards assert the prefix; they do not supply it.

### Required ledger-specific adversarial cases

- two publishers starting from the same chain tip: exactly one appends; the second re-reads after mutex wait and either appends as successor with a later date or returns a stable conflict; no fork and one audit per successful append;
- same version submitted twice: one publication only; second request cannot create a second ledger row or audit;
- predecessor already has a successor, wrong-chain predecessor, non-increasing effective date, and date outside AY: each rejected with no ledger/version/audit mutation;
- failure between ledger insert and version/audit completion: entire transaction rolls back;
- all-week and selected-weekday chains with overlapping date scopes: deterministic priority/effective-date resolver, section override full replacement, and complete affected-date interval checks;
- publication vs each writer family in section 75, both orders, with real `pg_locks` wait edge and final persisted state assertions.

**Status:** V128 implements and self-verifies the one-publication-per-version unique index; its down migration removes only that index. The remaining chain-tip, date, actor/school, readiness, impact, atomic audit and concurrency invariants remain pending in the owner-controlled publish operation. The V116 ledger remains unavailable as an operational feature until that transaction/service/API implements and proves them. Actual target-runtime effective grants remain a future production-release gate. Development implementation and disposable-CI proof may proceed; no persistent database, production role or grant changed.


## 80. Concrete publish-transaction implementation boundary (2026-12-15)

This section converts the source review into an implementation sequence without prematurely adding a publish endpoint. It is deliberately specific enough to review against the repository helpers and V117 trigger contract.

### Transaction prefix (must not be reordered)

1. Authenticate and authorize `timetable.manage` for the actor/school before opening the write transaction, following the existing timetable repository authorization convention. Treat route school/year/version IDs as untrusted scope inputs.
2. Begin one PostgreSQL transaction at **READ COMMITTED**. Do not execute any version, academic-year, assignment, publication-chain, timetable, leave, staff or substitution SELECT FOR UPDATE before the timezone lock and mutex.
3. Call `lockAndVerifySchoolTimezone(ctx, tx, schoolID, expectedTimezone)` as the first row-locking operation. This invokes the secured `lock_school_timezone_row` helper, validates the actual zone and rejects a stale authenticated timezone snapshot.
4. Immediately call `lockSchoolScheduleWrite(ctx, tx, schoolID)`. It obtains the transaction-scoped `pg_advisory_xact_lock(hashtextextended('school-schedule-write:' || schoolID, 0))`. No second publication/resource lock is introduced.
5. Only after the mutex is held, read and validate the academic-year date range, draft version/scope snapshot, selected chain tip, existing publication lineage, weekday/timing/period/entry content, assignment/staff eligibility, and affected operational commitments. READ COMMITTED ensures statements issued after waiting on the mutex see the preceding writer's commit.
6. Evaluate readiness and the date-resolved candidate schedule for every affected school-local date in the candidate interval. Re-check teacher, section and normalized-room conflicts across all applicable selected scopes; section override is a complete replacement. Use half-open period intervals.
7. If valid, append exactly one publication row (root or current-tip successor), transition only that draft version to `published`, and insert the audit event in the same transaction. V117 requires publication row existence before the version status update. Commit only after all three succeed; every error rolls back.

### V117 trigger/role implication

The V117 mutex trigger is a **check-only assertion** and explicitly bypasses the assertion for a superuser session or a session that is a member of `school_owner`. Therefore a successful migration-owner test or a connection that inherits `school_owner` is not proof of the production runtime path. The publish repository integration test must connect as the disposable `school_runtime` login (not the setup/migration pool), invoke the same application transaction sequence, and verify the V117 assertion is active for that login. Deployment must separately provide its actual login identity and effective grants. Never solve a permission failure by adding the runtime login to `school_owner`.

### Test fixture and proof shape

- Reuse the existing disposable PostgreSQL fixture pattern (`newStaffLeaveIntegrationFixture`) for tenant, admin principal, active academic year and currently effective teacher assignments. Setup/cleanup uses the owner pool; the tested publish operation uses the runtime pool.
- To prove a wait edge, hold the school mutex in transaction A, start the real competing writer in transaction B, and poll `pg_locks` joined to `pg_stat_activity` until B is visibly waiting on the matching advisory lock (bounded context; fail if it merely times out). Release A, await B, and inspect committed rows through a fresh connection.
- Repeat with publication first and writer first. Assert exact publication lineage and version status, writer/leave/substitution row state, and audit count. A blocked goroutine or successful advisory-lock probe alone is insufficient.
- For publication-vs-publication, both callers start from the same observed tip. The second caller must re-read after acquiring the mutex; assert one linear chain, no duplicate root/successor, and exactly one audit per committed publication.
- Inject failure after ledger insert and after version transition in separate cases; assert publication row, version status and audit all roll back together.

### Still not authorized / unresolved

- Operational policy is decided in section 81: preserve leave and historical records; hard-block only affected active future substitutions/open uncovered decisions that would detach from their exact lesson/date; never reconcile inside publish. The validator must expose those blockers in impact preview.
- Actual target-runtime identity/effective-grant evidence remains a future production-release gate; no deployed target runtime is currently identified. This does not block development implementation or disposable PostgreSQL CI.
- The publish repository method, service interface, handler/route, request/response, audit event schema and effective-date resolver remain unimplemented. Implement them in development with the section 80 transaction order and disposable runtime-role tests. Do not deploy/activate them against production or provision production grants until section 82 evidence is reviewed and the publication-specific integration proof passes.

**Status:** implementation sequence is review-ready; operational policy is decided in section 81. Development implementation is authorized; production activation remains gated. No code, migration, local/persistent database, role, grant or production setting changed in this section.

## 81. Operational-record policy for timetable publication — DECIDED (2026-12-15)

**Decision: hard-block publication when an affected active future substitution or open uncovered-period decision would be detached from the exact recurring lesson/date it documents.** Do not reconcile these records inside the publish transaction. This follows the separation used by comparable timetable products: a substitution is a dated override/cover record, not a rewrite of the recurring timetable. Some products expose affected confirmed covers in the publish impact summary and require the school to arrange replacement cover.

### Treatment by record type

| Existing record | Publication behavior | Required validation |
|---|---|---|
| Approved leave request | Preserve unchanged; not by itself a publication blocker. | Leave remains authoritative for absence and substitute eligibility on its effective dates. |
| Cancelled/expired leave | Preserve history; do not treat the original requested end date as active absence. | Use the canonical effective leave interval. |
| Active future substitution (assigned/replaced cover) | Hard-block only if candidate publication changes the exact recurring lesson identity/scope/date resolution used by that cover. | Show the affected cover in impact preview. No auto-cancel, retarget, or substitute replacement. |
| Cancelled/completed historical substitution | Preserve unchanged; does not block a future-only publication. | Historical operational evidence is immutable. |
| Open uncovered-period decision | Hard-block if its date is in the affected interval and its recurring lesson would resolve differently. Otherwise preserve unchanged. | Show the affected open decision in impact preview. Do not silently resolve or relink. |
| Resolved uncovered-period decision | Preserve unchanged; never relink it to a new timetable entry. | Resolution and audit events are historical facts. |

### Shared guardrails

- Publication effective dates are school-local and cannot rewrite dates before the effective boundary. Historical resolution is immutable.
- Compare exact affected date + recurring lesson identity after date-effective scope resolution. Unrelated leave/cover records do not block publication.
- Teacher/section/room hard conflicts remain publication blockers. Soft workload warnings are shown with their impact; any authorized override requires a recorded reason.
- Impact preview enumerates affected dates, sections, teachers, rooms, and each operational record causing a block.
- A later audited reconciliation capability may be designed as a separate, explicitly authorized operation with its own transaction and audit event. It is **not** part of publish and is not required for the initial publish implementation.
- Publish must never silently cancel/replace a substitution, resolve/relink an uncovered decision, or mutate attendance.

**Implementation status:** policy decided; implementation remains pending the independent deployment-runtime evidence gate in section 82 and the concurrency proof gates. No code, migration, database, role, grant, or API changed by this decision.

## 82. Deployment runtime identity evidence inventory (2026-12-15)

A repository-tree review was performed at the current branch head. The tracked root contains application source, docs, backend migrations/scripts, frontend, and the two CI workflows. The `docs/project` directory contains only the project status ledger; `backend` contains `.env.example`, application source, migrations and scripts. No tracked deployment/IaC directory, production database provisioning manifest, runtime secret mapping, or environment-specific role/grant provisioning artifact is present in the inspected tree.

The only checked-in workflow files are `.github/workflows/backend-ci.yml` and `.github/workflows/frontend-ci.yml`. Backend CI provisions a disposable PostgreSQL environment and exercises a deliberately scoped `school_runtime` login. That is strong CI evidence for the tested disposable fixture, but it cannot establish the actual deployed service's `session_user`, `current_user`, inherited role memberships, effective table/column/sequence privileges, default privileges, or SECURITY DEFINER ownership/search-path in a production database.

### Evidence request / exact acceptance artifact

Deployment owner must provide a redacted, environment-identified capture generated by the deployed application connection (not an administrator or migration connection), containing:

- Run `backend/scripts/audit_runtime_db_privileges.sql` through the actual application runtime connection with `-v runtime_role=<the exact session_user>`; verify the newly emitted session identity block shows that same `session_user`. Do not point this at a developer/local DB or connect as an administrator and merely pass the runtime role name.
- The script records `current_database()`, `session_user`, `current_user`, active `role` setting, `search_path`, current schema, application name and capture timestamp; retain the raw redacted output.
- `pg_roles` flags and `pg_auth_members` membership closure for the effective login;
- effective privileges for every relation/column/sequence touched by the publish transaction and resolver, including inherited grants and default privileges;
- owner, security-definer flag, and configured search path for `lock_school_timezone_row`, `school_local_date`, and every trigger/helper reached by the publication write path;
- proof that the actual application runtime login is not a superuser and is not a member of `school_owner`; reconcile `session_user` vs `current_user` and any active `SET ROLE` state explicitly;
- deployment/environment identifier and capture timestamp, with passwords, tokens, connection strings and personal data redacted.

Do not request or store secret values. Do not run this audit against the persistent developer `school_management` database as a substitute for deployment evidence. No deployment artifact or target-runtime connection is available in this repository review; production identity/grant evidence therefore remains **BLOCKED** and must be collected when a real staging/production runtime exists. This is not a blocker to development implementation.

### Consequence

The operational-record product decision is now recorded in section 81. The remaining release gate is evidence for the actual target-runtime identity/effective grants once a staging/production deployment exists. CI remains development proof and cannot clear that future release gate.

**Status:** repository evidence inventory complete; deployment evidence not supplied. No code, migration, local/persistent database, role, grant, secret, or production setting changed.

## 83. Timetable version lifecycle and V116 ledger source audit (2026-12-15)

### Verified implementation boundary

Reviewed the current branch's timetable handler, service, repository and frontend API/page contracts:

- The registered routes in `backend/cmd/api/main.go` expose version list/create, timing-set/weekday/period/entry configuration and readiness. `TimetableHandler`/`TimetableManagementService` and `TimetableService` have no publish or publication-preview methods; the frontend `features/school-admin/api.ts` exposes the same configuration/readiness operations only.
- The backend `TimetableVersion` model and frontend `TimetableVersion` type describe the draft/published version container; effective dates belong to the publication ledger, not these version models.
- `TimetableManagementPage.tsx` manages draft configuration/readiness; no publish/preview API is wired in the inspected page/API contract.

### Exact V116 publication-ledger shape

The V116 `timetable_publications` table stores `effective_from`, `supersedes_publication_id`, immutable publisher/time/reason metadata and a composite version/scope snapshot. It does **not** store `effective_to`. The effective interval is therefore derived as:

- start: inclusive `effective_from`;
- end: exclusive effective date of the immediate successor in the same chain;
- final successor-free row: academic-year end boundary (exclusive day after the academic year's inclusive `ends_on`).

This is consistent with the resolver contract in section 75 and the append-only replacement rules in section 79. Do not add an `effective_to` column merely to duplicate a value derivable from the successor chain.

Schema constraints already provide a unique successor, one root per school/academic-year/scope/day-mask chain, unique effective dates per chain key, and same-school/year/scope foreign keys. They do **not** fully enforce publish semantics: the transaction must still lock/re-read the current chain tip, require strictly increasing effective dates, reject wrong-chain/predecessor forks and duplicate publication of a version, validate the effective date within the academic year, and atomically insert ledger → transition draft to published → audit. The detailed cases remain in section 79.

V117 requires a matching ledger row before a draft can transition to `published`, rejects mutation of published content, and asserts the existing schedule mutex; it does not acquire that mutex. V124 readiness is read-only and validates the seven-day calendar/timing-set prerequisites; it explicitly does not establish allocation completeness or cross-version conflict freedom.

### Next implementation slices and gates

1. Product policy is decided in section 81; no further confirmation is pending for the hard-block rule.
2. Obtain deployment-owner runtime identity/effective-grant evidence defined in section 82.
3. Once deployment evidence is reviewed and publication-specific concurrency/source gates pass, implement the READ COMMITTED publication transaction using section 80's timezone-row-lock → school-mutex → chain-tip/read-set/write order.
4. Add a shared date-effective resolver and non-mutating impact preview using sections 75 and 79; section overrides replace school defaults in full, and gaps remain explicit.
5. Add both-order PostgreSQL interleavings, real `pg_locks` wait-edge assertions, concurrent publisher/rollback tests, and actual disposable `school_runtime` execution.
6. Wire the publish/preview UI and all date-resolved timetable views to the same backend resolver.

**Status:** schema/source audit complete; no redundant date-end migration proposed. Publish transaction, resolver, preview, API/UI activation and concurrency proof remain pending/gated. No application code, migration, database, role, grant or production setting changed.

## 84. Publication concurrency proof plan — existing infrastructure cross-check (2026-12-15)

### Existing lock prefix verified in current source

- `backend/internal/repository/academic_repository.go` defines `lockAcademicScheduleWrite`. It obtains the authenticated calendar timezone snapshot, calls `lockAndVerifySchoolTimezone`, then calls `lockSchoolScheduleWrite`. The secured timezone-row lock therefore precedes the shared per-school transaction advisory mutex.
- `timetable_version_repository.go` uses `lockAcademicScheduleWrite` before reading the academic year or invoking guarded draft/timing-set/weekday write functions.
- `timetable_repository.go` uses the explicit same prefix for legacy and version-owned period/entry writes, then takes narrower period/version/entry locks.
- `schedule_write_lock_writer_integration_test.go` holds the outer school mutex and observes the real advisory waiter through `pg_locks`; its 41 repository-writer cases include legacy timetable operations, assignment lifecycle, Teacher-role/employment/account changes, leave/manual attendance leave, substitution/uncovered operations, and version/timing/weekday/period/entry writers.
- Existing real two-order coverage includes leave approval vs substitution assignment (`staff_leave_substitution_concurrency_v72_integration_test.go`) and substitution vs period reorder in both lock orders (`timetable_period_substitution_concurrency_integration_test.go` and its reverse-order companion). These are reusable patterns, not publication proof.

### Publication-specific gaps that remain

1. No publish repository transaction exists to act as one participant in the races. No publish endpoint or date resolver exists. Do not add a speculative concurrency test against a fake transaction.
2. The existing 41-writer matrix proves each covered repository writer queues behind the mutex; it does not prove the publication read-set is complete, that the publish caller keeps the mutex through validation/ledger/version/audit commit, or that resolver decisions reflect the winning writer's committed state.
3. Existing V117 direct-write guard probes prove a restricted runtime write is rejected without the mutex and accepted with it, but do not prove the new publish path's complete transaction prefix or production runtime grants.
4. Existing leave/substitution and period/substitution race tests use their own domain/slot-lock interleavings. Publication tests must explicitly prove the new coarse-mutex wait edge and final publication/operational/audit state; do not count the existing tests as a substitute.

### Required publication integration suite after the transaction exists

| Race family | Required order A | Required order B | Final-state assertions |
|---|---|---|---|
| Substitution create/replace/cancel | writer owns mutex; publish waits, then sees committed cover and hard-blocks only if detached | publish owns mutex and commits; writer re-reads effective lesson and is rejected or proceeds only if still valid | one immutable cover snapshot; no orphan; no unintended audit |
| Open uncovered decision resolution | resolution commits first; publish sees resolved historical decision and preserves it | publish commits first; resolution revalidates exact lesson/date and rejects if stale | uncovered lifecycle and audit event remain consistent |
| Leave approval/cancellation/manual leave | leave writer commits first; publish reads canonical effective interval | publish commits first; leave writer revalidates against the new effective timetable | leave state unchanged except requested leave action; no detached cover |
| Legacy + version-owned period/entry edits | edit commits first; publish validates latest periods/entries | publish commits first; edit revalidates published/draft immutability and conflicts | no partial period swap/entry write; correct audit count |
| Teacher assignment / Teacher-role / employment lifecycle | lifecycle writer commits first; publish rejects newly ineligible allocation | publish commits first; lifecycle operation applies existing dependency guards | no published ineligible teacher allocation; exact audit count |
| Competing publication on same chain | publisher A commits; B re-reads chain tip after mutex and appends only a later valid successor or rejects | publisher B wins symmetrically | one linear chain, no fork, one audit per successful publication |

Every case must use independent transactions/connections, assert the matching advisory lock wait edge in `pg_locks`, release the holder, and query committed state on a fresh connection. Add failure injection after ledger insert and after version transition; ledger row, version status and audit must roll back together. Use the disposable `school_runtime` login for the application transaction; owner/setup pool is fixture-only. Keep READ COMMITTED and the timezone-row-lock → mutex prefix.

### Execution order / no duplicate work

- Reuse the existing 41-writer matrix and passing leave/substitution/period race tests; do not expand or rerun them without a source change.
- First obtain/review deployment-owner identity and effective-grant evidence (section 82). If unavailable, publication runtime implementation remains blocked; do not substitute the developer's persistent database or migration-owner connection.
- Once the gate is cleared, implement the publication repository transaction and resolver as one coherent backend slice, then add the publication-specific races using the existing fixture/barrier patterns. Only after those pass should handler/service/API and UI be wired.
- Product policy is already decided in section 81: affected future covers/open uncovered decisions hard-block publish; reconciliation is separate and out of scope for initial publish.

**Status:** source-prefix and existing-test inventory complete; publication-specific concurrency proof remains PENDING because the publication transaction does not yet exist. Deployment runtime evidence remains BLOCKED. No code, migration, database, role, grant or production setting changed in this audit batch.

## 85. Proposed publication preview/publish API contract (2026-12-15)

This is a backend contract decision for the first publication slice, not an implementation claim. It follows the existing `/school/timetable/versions` route family, school-scoped `timetable.manage` authorization, and the section 80 transaction boundary.

### Routes and request

- `POST /school/timetable/versions/:versionID/publication-preview` — read-only preview. Requires `timetable.manage`, the same permission as publish, because the preview discloses affected staff and operational-cover records. Request JSON: `{ "effective_from": "YYYY-MM-DD" }`. Resolve the academic year from the target version; do not accept a redundant year ID from the client.
- `POST /school/timetable/versions/:versionID/publish` — commits publication. Requires `timetable.manage`. Request JSON: `{ "effective_from": "YYYY-MM-DD", "reason": string }`; resolve the academic year from the target version. Reason is required, trimmed, and bounded (maximum 500 Unicode characters).
- The client must not submit `scope_type`, `section_id`, `day_scope_type`, `weekday_mask`, `priority`, predecessor publication ID, or school ID as authoritative data. Load those from the locked draft version and authenticated school context. The predecessor is always selected by the server after the mutex.
- Preview and publish use the same validator/resolver. Publish always recomputes under the transaction; it never trusts a preview response, client-supplied blocker list, preview token, or stale chain-tip ID.

### Preview response

Return `{ status: "success", preview: { version, effective_from, effective_until_exclusive, affected_dates, affected_sections, affected_teachers, affected_rooms, blockers, warnings, can_publish } }`.

- `effective_until_exclusive` is the immediate successor date in the relevant chain, or the academic-year exclusive end boundary. It is derived, not persisted.
- `affected_dates` contains the exact school-local dates checked; selected-weekday scopes include only matching weekdays.
- `blockers` is a structured array with stable `code`, `date`, optional `section_id`, `timetable_entry_id`, `operational_record_type`, `operational_record_id`, and a concise display `message`. Include teacher/section/normalized-room timetable conflicts, invalid/ineligible allocations, affected future substitution detachments and affected open uncovered decisions.
- `warnings` contains non-blocking workload warnings with affected teacher/date/impact and the rule that produced each warning. Do not convert a soft warning into a hard blocker unless a separately approved rule requires it.
- `can_publish` is true only when there are no blockers. Preview performs no insert/update, no audit write, and no operational-record mutation.

### Publish response and error semantics

- Success: `{ status: "success", publication: { id, timetable_version_id, effective_from, effective_until_exclusive, supersedes_publication_id, published_at }, message }`.
- A validation race or newly introduced blocker returns HTTP 409 with a stable code and a fresh blocker summary; clients must refresh preview. Never partially publish.
- Invalid date/reason/request returns HTTP 400; missing school/year/version returns HTTP 404; unauthorized scope returns HTTP 403; stale authenticated timezone returns the existing timezone conflict response.
- Chain-tip races, duplicate publication of a version, non-increasing dates, wrong predecessor/scope, and an already-published version return deterministic 409 codes. The unique constraints remain the final database backstop.
- Publish audit action is `school.timetable.version.published`, resource type is `timetable_publication`, and resource ID is the new ledger row ID. Audit insert is in the same transaction as ledger append and version status transition; failure rolls back all three.
- A preview is informational, not a reservation. The publish operation must rerun all validations after taking timezone-row lock and schedule mutex, in READ COMMITTED.

### Scope and safety

- Initial publish supports one immutable version per publication, with append-only successor lineage; no same-version republish or cross-chain reuse.
- Initial preview/publish handles exactly one candidate scope chain and computes the full effective interval affected by its append. It must also resolve competing weekday scopes and section override precedence for every affected section/date.
- Section overrides replace school defaults in full. Affected active future substitutions/open uncovered decisions hard-block only when the exact recurring lesson/date mapping changes (section 81).
- Do not add an `effective_to` column, a second advisory-lock family, an automatic reconciliation path, or a preview-token persistence table for this slice.
- The deployment-runtime evidence gate in section 82 remains independent. This contract does not authorize implementation against an unverified production login/grant set.

**Status:** API contract selected for implementation planning; not wired in handler/service/repository/routes/frontend. Development implementation is authorized; production deployment/activation remains gated on target-runtime evidence and publication-specific concurrency proof.

## 86. API contract consistency review — version is the academic-year authority (2026-12-15)

- The selected preview/publish routes are nested under `/school/timetable/versions/:versionID`; the existing version model already carries `academic_year_id`, and repository methods verify the version against school + academic year before configuration.
- Therefore the client must not send a second `academic_year_id` in preview or publish JSON. That would create an unnecessary mismatch vector (path version belongs to one year, body names another) and duplicate a server-owned relation.
- Corrected section 85 request bodies to contain only `effective_from` for preview and `effective_from` + required `reason` for publish. Handler/repository must load and lock the version and derive its year from that row; all year-boundary validation uses that authoritative year.
- Existing route middleware already uses `timetable.manage` for mutations. Preview also uses `timetable.manage` because it reveals affected staff/operational records and is part of the publish workflow.
- This is a documentation contract correction only; no route, handler, repository, model, migration, database or permission code changed.

**Status:** contract consistency review DONE; development implementation may proceed with section 84 publication-specific concurrency proof. Production deployment/activation remains gated by section 82 target-runtime evidence.



## 87. Runtime evidence capture script strengthened (2026-12-15)

- Reviewed the existing read-only `backend/scripts/audit_runtime_db_privileges.sql` against section 82. It already reports role attributes, direct/transitive memberships, effective schema/table/column/sequence/function privileges, trigger-function owner/SECURITY DEFINER/search-path, RLS policies, default ACLs and runtime-owned objects.
- Gap found: it did not print the actual connected session identity, active role setting, or capture timestamp. Added a read-only first result block for database, `session_user`, `current_user`, `current_setting('role')`, `search_path`, current schema, application name and capture timestamp.
- Deployment evidence instructions now require running the script through the actual application runtime connection, setting `runtime_role` to the exact displayed `session_user`, and reconciling any difference between session/current user. An administrator connection with a role name supplied as a variable is not acceptable evidence.
- This is a read-only audit-script enhancement; it contains no DDL/DML/grants and has not been run against any local/persistent or production database. No role, grant, secret or production setting changed.

**Status:** evidence collection mechanism improved; actual deployment-owner output remains BLOCKED/unprovided.


## 88. Readiness is configuration-only — source, route and integration-test boundary (2026-12-15)

### Source behavior verified

- V124 `get_timetable_version_readiness` computes exactly seven weekday rows, in-scope `needs_review` rows, weekday-mask/state mismatches, invalid/missing same-version timing-set references, and working timing sets with no non-break period.
- Its `is_ready` expression is the conjunction of those configuration checks. It does not count timetable entries, validate teacher/section/normalized-room allocation conflicts, check operational substitutions/uncovered records, or publish/transition a version.
- `backend/internal/repository/timetable_version_repository_integration_test.go`, `TestTimetableVersionConfigurationFunctionsPostgresIntegration`, first proves readiness false for the unresolved weekday and missing-period cases, then proves readiness true after the one working weekday has a non-break period. The fixture has not inserted any timetable entries at that point. This is consistent with the deliberate configuration-only contract, not evidence of allocation completeness.
- The registered `GET /school/timetable/version-readiness` route requires `timetable.read`; the handler/service/repository return a readiness summary only. Publication preview remains a separate, not-yet-registered `timetable.manage` operation under section 85 because it exposes affected staff and operational records.

### Consumer contract

- UI wording and future publish validation must not present `is_ready=true` as “timetable complete”, “conflict-free”, “publishable”, or equivalent.
- Publication preview/publish must independently validate every date-resolved entry, assignment eligibility, teacher/section/normalized-room overlaps, and affected future substitution/open uncovered records under the shared timezone-row-lock → schedule-mutex transaction boundary.
- Do not expand V124 readiness to perform publication validation: it is a read-only draft-configuration prerequisite and intentionally has a narrower responsibility.

**Status:** readiness source/route/test boundary cross-check DONE. No defect or code change identified; no tests rerun because the existing PostgreSQL integration test already covers this configuration-only contract. Publication implementation remains gated by section 82 deployment-runtime evidence and section 84 publication-specific concurrency proof.

## 89. Publication write-path privilege boundary — restricted-runtime source review (2026-12-15)

### Evidence from the existing versioning migrations

- V116 creates `timetable_publications` as a `school_owner`-owned table with an identity sequence and append-only UPDATE/DELETE trigger. It does not grant `school_runtime` direct table or sequence privileges.
- V117 adds trigger-only SECURITY DEFINER guards for schedule-mutex assertion and published-content protection; those trigger functions are not application write APIs and are explicitly revoked from PUBLIC.
- V119 establishes the current restricted-runtime pattern for version metadata: narrow `school_owner`-owned SECURITY DEFINER functions, fixed `search_path`, PUBLIC execution revoked, and explicit EXECUTE granted to `school_runtime`. Its migration asserts runtime cannot directly INSERT/UPDATE/DELETE the version table.
- V122 and V124 continue this pattern for timing/weekday configuration and read-only readiness. The application runtime is not intended to bypass owner-controlled write boundaries with broad direct table grants.

### Consequence for the pending publication slice

- The publication repository must not assume `school_runtime` can directly INSERT into `timetable_publications` or consume its identity sequence. The current migrations provide no such grant, and adding broad table/sequence DML grants would weaken the established restricted-runtime boundary.
- Before publication implementation, design a narrowly scoped `school_owner`-owned SECURITY DEFINER publication transaction entry point (or an equally constrained reviewed mechanism) that owns the atomic ledger append + draft-to-published transition + audit write. It must use a fixed safe `search_path`, revoke PUBLIC execution, grant only the required function EXECUTE to `school_runtime`, validate authenticated school/version/principal inputs, and enforce the timezone-row-lock → school-mutex prefix inside the same transaction. It must not expose generic table mutation capability.
- Keep the existing trigger guards as defense in depth. Do not grant runtime UPDATE/DELETE on the append-only publication ledger, and do not grant runtime direct UPDATE on published version metadata.
- This source review is not production grant evidence and does not clear section 82. It is a design constraint to include in the publication transaction implementation and disposable-runtime integration tests.

**Status:** restricted-runtime write-path constraint identified and documented. No code, migration, database, role, grant or production setting changed; no tests run because implementation has not changed.

## 90. SECURITY DEFINER actor and tenant binding — V119 precedent review (2026-12-15)

### Exact source finding

- V119's `create_timetable_version_draft` is a `school_owner`-owned SECURITY DEFINER function granted to `school_runtime`. It accepts `p_actor_principal_id`, `p_school_id`, and `p_academic_year_id`, validates that the numeric IDs are positive, checks the school mutex, and verifies the academic year belongs to the supplied school.
- The function does not independently verify that `p_actor_principal_id` is an active staff principal belonging to `p_school_id`, nor does it verify the actor's `timetable.manage` permission. It uses the supplied actor ID in the new version metadata and audit event.
- This means the SECURITY DEFINER boundary is a narrow table-write boundary, not a substitute for application authentication/authorization or proof that arbitrary function arguments are trustworthy. The handler/service must authorize the authenticated principal and derive school/principal IDs from trusted request context, never request JSON.

### Additional requirement for publication

- The publication entry point must bind actor, school and target version together: verify the version and academic year are in the authenticated school; verify the actor is an active staff principal with a same-school staff account; and ensure the caller's service path has already enforced `timetable.manage`. Do not accept actor or school identifiers from client payloads.
- The owner-controlled function must receive the actor ID only from the trusted service call and still reject missing, inactive, non-staff, or cross-school actor/version combinations before writing publisher metadata or audit events. The application layer remains responsible for live permission resolution and authorization; the database check is defense in depth and prevents inconsistent/cross-school audit attribution.
- Apply equivalent tenant binding to the preview/read resolver path: derive school from authenticated context, and ensure the version's school/year/scope match before returning affected staff or operational records. A SECURITY DEFINER read function must never treat caller-supplied school ID as authorization.
- Add negative integration cases for inactive actor, parent/platform principal, actor from another school, version from another school/year, and an actor lacking the application permission. The last case must be rejected by the authenticated handler/service before the database function is called. Assert no ledger/version/audit changes for every rejected publish call.

**Status:** actor/tenant binding requirement identified from the V119 precedent and documented for the publication slice. No code, migration, database, role, grant or production setting changed; no tests run because implementation remains gated.

## 91. Existing timetable authorization path — handler/service/repository evidence (2026-12-15)

- `TimetableHandler.ready` obtains actor principal ID and school ID only from middleware context (`ContextPrincipalIDKey`, `ContextSchoolIDKey`); missing/invalid context is rejected as unauthenticated. The version handlers do not take actor or school IDs from request JSON.
- `TimetableService` forwards these trusted context values to repository methods. `AcademicRepository.CreateTimetableVersion` calls `timetableAuthorize(..., "timetable.manage")` before opening the write transaction and invoking V119's SECURITY DEFINER function. List/read methods use `timetable.read`; configuration writes use `timetable.manage`.
- `timetableAuthorize` delegates to the shared `authorizeAcademic` live permission check. Therefore the V119 function's missing independent actor validation is not evidence that the current HTTP draft-create path skips authorization; the trusted handler/service/repository path supplies that protection.
- For the new preview/publish operations, retain this exact trust flow: actor/school from middleware context, `timetable.manage` live authorization in repository/service, target version loaded and school/year-bound before any result is exposed, and actor/school IDs never accepted from client JSON. The narrow SECURITY DEFINER function should still enforce active same-school staff binding as defense in depth, as specified in section 90.

**Status:** current authentication/authorization flow traced end-to-end; no route or permission defect identified in the existing draft lifecycle. Publication requirements clarified; no code, migration, DB, role, grant or production setting changed.

## 92. Publication actor FK versus active-staff invariant; lock-prefix reuse (2026-12-15)

### Database actor relationship

- V116's `timetable_publications_publisher_fkey` references `users(principal_id, school_id)`. This guarantees the publisher is a user row in the same school as the publication, but it does **not** prove that the user is active or that the linked `auth_principals` row is an active `staff` principal.
- The existing `authorizeAcademic` implementation provides the exact active-actor predicate: join `auth_principals` to `users` by principal ID and `schools` by school ID; require `principal_type='staff'`, principal status active, user school equal to authenticated school, user status active, and school status active. It then resolves effective permissions through `loadEffectivePermissions`, preserving delegation identity, revocation, and user ALLOW/DENY overrides.
- The publication SECURITY DEFINER function must repeat the identity/tenant subset (active staff principal + active same-school user/school) before inserting the publisher FK. It must not try to reimplement the full RBAC evaluator or trust a permission string passed by the caller; live `timetable.manage` remains an application repository authorization check.

### Lock-prefix reuse

- `lockAcademicScheduleWrite` is the existing shared entry point: it obtains the authenticated calendar snapshot, calls `lockAndVerifySchoolTimezone`, then calls `lockSchoolScheduleWrite`. `CreateTimetableVersion` authorizes first, begins one transaction, and calls this helper before its first year/section reads or SECURITY DEFINER draft creation.
- The new publish repository method should use this same helper rather than reproducing timezone or advisory-lock SQL. After the helper returns, it can read and lock the version/chain tip and run the full validation set. Keep the transaction at READ COMMITTED so statements after waiting on the mutex see the prior holder's commit.
- V103's `lock_school_timezone_row` is itself a narrow SECURITY DEFINER function with PUBLIC execution revoked and runtime execution granted; it exists specifically because runtime lacks direct school-row UPDATE privilege needed for `SELECT FOR SHARE`. Do not bypass it with a broader runtime table grant.

**Status:** exact actor predicate and reusable transaction-prefix helper confirmed from source. Sections 80/90/91 remain consistent; no new migration or schema field is needed for these invariants. No code, database, role, grant, or production setting changed; no tests run.

## 93. Existing timetable read-path is not a date-effective publication resolver (2026-12-15)

- `AcademicRepository.ListTimetableEntries` explicitly filters `te.timetable_version_id IS NULL`. It is the legacy recurring timetable read path and does not read `timetable_publications`, select a published version, derive an effective interval, or apply school-default/section-override precedence.
- `ListTimetableVersionEntries` is an administrative draft/version-content reader: it requires an explicit version ID and returns that version's entries. It is not a date resolver either.
- The existing version list/readiness/configuration functions also do not resolve a timetable for a requested school-local date. No current backend repository method or route can safely be reused as the published timetable resolver.
- Consequence: the planned date resolver must be a separate read-only repository capability that takes authenticated school context plus a school-local date and optional section/teacher filters; it must choose publication rows and resolve their exact version snapshots, then return entries/periods with the existing timetable response shape where possible. It must not fall back to the legacy `timetable_version_id IS NULL` rows when a publication is missing or ambiguous; missing coverage needs an explicit deterministic result/error and an agreed legacy-transition policy.
- Keep the preview/publish validator separate from ordinary timetable display resolution: preview evaluates every affected date and operational dependency under the write transaction; ordinary display resolves one requested date without writes. Both should share one pure selection/precedence rule to avoid drift.

**Status:** legacy/version read paths traced; no reusable date-effective resolver exists. Resolver remains PENDING, and no existing timetable read route was silently changed. No code, migration, database, role or grant changed; no tests run.

## 94. Legacy cutover and V127 substitution guard ordering (2026-12-15)

- V116 is additive: it creates version/publication tables and nullable version links, but explicitly does not backfill or rewrite existing legacy timetable rows. `legacy_compatibility` defaults false; no legacy publication rows are synthesized by this migration.
- V127 rejects INSERT/UPDATE of substitutions and uncovered-period decisions whenever the referenced timetable entry has a non-null version ID. The current trigger does not inspect publication rows or effective dates, so it blocks version-owned entries unconditionally, including entries whose version might later be published. This is an intentional pre-publication isolation boundary today, but it must be revised as part of activation; it is not already date-aware.
- Trigger order was checked against V115: its `trg_aa_v115_...` mutex assertion sorts before V127's `trg_guard_000_v127_...` row-check trigger on both operational tables. Thus a restricted runtime write without the shared mutex is rejected by V115 before V127 can take the entry `FOR SHARE` lock. With the mutex held, V127 then rejects draft/versioned entries. The uncovered guard is also ordered before V105's snapshot trigger, as intended.
- Therefore cutover cannot be implemented by simply displaying draft version entries or falling back to a legacy weekly timetable query. Until a publication resolver is deployed, legacy NULL-version entries remain the operational source and V127 continues to prevent version-owned entries from becoming substitution/uncovered targets. The resolver rollout must define how each existing legacy timetable is represented or retired, and must not create a gap where neither legacy nor published schedule is operational.

**Status:** additive legacy behavior and V115/V127 trigger order verified from migration source. No lock-order defect found. Legacy-to-publication cutover policy remains an explicit implementation/release decision; no migration, code, database, role or grant changed.
## 95. Substitution repositories and V127 are legacy-only today (2026-12-15)

### Confirmed write-path restrictions

- `staff_substitution_repository.go` validates a selected lesson with `timetable_version_id IS NULL` before creating a cover.
- `staff_substitution_uncovered_repository.go` considers an entry operational only when its version ID is NULL.
- `staff_substitution_candidates.go` resolves the selected lesson and candidate availability against legacy NULL-version entries only.
- `timetable_substitution_covers.go` joins covers back to recurring timetable entries with `te.timetable_version_id IS NULL`, so version-owned lessons are omitted from the cover-list result even if a cover row exists.
- V127's trigger is stricter still: it rejects all substitution/uncovered INSERT/UPDATE rows whose lesson has any non-NULL version ID; it does not query `timetable_publications` or the requested `cover_date`.

### Required activation work

- The date-effective resolver must be the shared source of truth for substitution eligibility, candidate availability, uncovered-period creation, cover-list lesson expansion, and V127's database guard. Each path must resolve the recurring lesson on the operational date and verify that the exact entry belongs to the selected published version for that date.
- Preserve the existing school-timezone row lock → schedule mutex prefix before operational writes. For date reads, use the secured school timezone/calendar helper; do not use UTC weekday or client-local timezone.
- Replace the legacy-only SQL predicates with date-resolved selection, not a permissive `timetable_version_id IS NOT NULL` condition. Keep historical substitution and uncovered rows readable and tied to their original entry IDs; do not retarget them during cutover.
- Update the SECURITY DEFINER trigger only through a reviewed migration that checks publication effective-date/scope selection without introducing a second lock family or a lock-order inversion. If a trigger cannot safely call the resolver under the current lock model, retain the hard rejection until the write repository has resolved and bound the effective version in the same serialized transaction; the trigger must still prevent bypass via direct runtime DML.
- Add integration coverage for legacy and published recurring lessons across dates before/on/after `effective_from`, school-default and section-override precedence, inactive weekdays, and rejected draft/future publications. Assert both repository behavior and direct-runtime trigger behavior.

**Status (2026-12-17):** substitution and uncovered workflows remain legacy-only, beyond the V127 guard itself. A shared exact-entry/date resolver helper now exists in `timetable_operational_resolver.go`, but it has not yet been wired into candidate/create, cover-list, uncovered paths or V127. Publication rollout must include this integration slice; otherwise the new timetable could display correctly while substitutions, candidate lists, uncovered decisions and cover lists silently fail or omit published lessons. No V127 migration or operational write-path cutover has occurred.
## 96. Legacy baseline backfill contract from V26/V116/V118/V121 (2026-12-15)

### What the schema supports

- V116 defines `legacy_compatibility` specifically for an unpublished version container linked to existing V26 timetable rows during a later backfill. The column defaults false; V116 itself creates no such container and rewrites no rows.
- The V26 model has one academic-year period catalogue and recurring entries keyed by school/year/section/weekday/period. V118 permits a school-default version to contain entries for multiple sections; only a `section_override` version is restricted to its one section. This allows the legacy timetable to be represented by one school-default compatibility version per school/year without inventing one override per section.
- V121 creates seven explicit weekday rows and initializes every in-scope weekday as `needs_review`. V124 deliberately reports unresolved weekdays as not ready. An absence of legacy entries on a weekday is not proof that the school is closed that day.
- V118 validates every versioned entry against a `working` weekday and a period whose timing set belongs to that same version. V120 prevents moving a period to another timing set once versioned entries reference it. Therefore the reviewed weekday calendar and timing-set mapping must be prepared before version-linking entries.

### Safe backfill sequence required

1. Inventory each school/year's legacy period catalogue and recurring entries, including all seven weekdays, section/teacher allocations, room labels and existing operational references. Report incomplete or invalid teacher-assignment references as blockers; do not silently drop rows.
2. Create one `legacy_compatibility=true`, school-default, all-week compatibility version for that school/year, retaining it as draft/unpublished. Create its timing set and seven-day calendar.
3. Have the school explicitly review every weekday as working or non-working. For each working day, assign the reviewed timing set; unresolved `needs_review` is never auto-converted to closed or working. Validate that every existing entry day is marked working.
4. Associate the legacy period catalogue with the compatibility version's timing set before linking entries. Preserve period IDs and clock values; do not clone periods unless a separately justified multiple-timing-set conversion is approved.
5. Update existing timetable entries in place to set the compatibility version ID, preserving their entry IDs and all teacher/section/subject/room/period references. This preserves historical substitution/uncovered foreign-key identity, but those workflows must be switched to date-effective resolution in the same controlled rollout because current repository filters and V127 reject/omit version-owned lessons.
6. Validate exact row counts and IDs before/after, version/weekday/timing-set scope, all existing recurring allocations, teacher/section/room conflicts, and historical substitution/uncovered references. Publish a baseline effective date only after readiness, full conflict/operational validation, and the same atomic ledger/version/audit transaction used by normal publication.

### Rollout constraint

- This is a design contract, not an approved migration script. No existing migration after V116 currently performs the backfill. Do not backfill during ordinary schema migration or auto-publish a baseline merely because legacy rows exist.
- The cutover must coordinate backfill, resolver activation, substitution/uncovered repository changes, V127 trigger behavior, and rollback/forward recovery. A mixed state where rows are versioned but substitution paths still require NULL-version rows is not acceptable.
- Preserve entry primary keys; replacing entries with newly inserted copies would break historical operational references and audit traceability. If a source row cannot be represented faithfully, stop and report the exact school/year/row rather than discarding it.

**Status:** schema-supported baseline strategy and required ordering identified; still requires product/deployment approval and an implementation-specific dry-run. No code, migration, database, role or grant changed; no tests run.
## 97. Legacy backfill publication gate reconciled with migration proposal (2026-12-15)

### Contradiction found and corrected

- The original migration proposal Stage B said to create a *published* legacy version immediately, while V121/V124 initialize legacy weekdays as `needs_review` and require explicit weekday review before readiness. Publishing before that review would bypass the approved weekday policy or require an unsafe exception to published-content immutability.
- The migration proposal Stage B is now aligned with the approved policy and section 96: prepare an unpublished `legacy_compatibility=true` draft, explicitly review all seven weekdays, attach the existing period catalogue, and perform the entry-link + initial publication + version transition + audit as one bounded cutover transaction only after read-only reconciliation succeeds.
- The cutover transaction must retain the timezone-row-lock → school schedule mutex prefix and keep existing entry IDs, period IDs, substitution FKs and immutable snapshots. Any validation or audit failure must roll back all row links and publication changes so the legacy NULL-version timetable remains operational.
- The compatibility cutover is not an ordinary V116/V121 schema migration and must not be run automatically for every tenant. Schools with no timetable rows receive no fabricated publication; unresolved timezone, invalid academic-year bounds, unreviewed weekdays or unrepresentable rows remain explicit blockers.

### Existing test coverage gap

- `timetable_versioning_v116_schema_integration_test.go` proves the additive schema leaves legacy linkage columns nullable and that a period can receive a timing-set ID while preserving its period ID. It does not create a legacy `timetable_entries` row and prove an in-place entry-ID-preserving backfill with existing substitution/uncovered references.
- The current version-scope integration tests exercise version-owned entry validation, not a full legacy-to-compatibility conversion. No dedicated backfill/reconciliation integration test or backfill implementation was found in the current tree.
- Before implementation, add a disposable PostgreSQL fixture with legacy periods, multiple recurring entries, historical and future substitution/uncovered references, and immutable snapshots. Prove successful atomic conversion, unchanged IDs/counts/references/snapshots, rollback after injected failure at each cutover stage, retry/idempotency, and preservation of legacy NULL-version operation after any rejected attempt.

**Status:** the contradictory Stage B instruction is corrected in `TIMETABLE-VERSIONING-MIGRATION-PROPOSAL.md`. Backfill implementation and its PostgreSQL proof remain PENDING. No application code, migration, local/persistent database, role, grant or production setting changed; no tests run.
## 98. Timetable display, periods, workload and assignment-dependency consumers are legacy-only (2026-12-15)

### Confirmed consumer paths

- `TimetableManagementPage.tsx` loads its visible weekly grid through `getTimetablePeriods(year)` and `getTimetableEntries(year, section)`. It loads version entries only inside the separate version-configuration manager. The visible weekly grid does not select a publication by school-local date, and it will continue showing legacy rows after a compatibility cutover unless the page is migrated to the resolver.
- `ListTimetablePeriods` returns only periods with `timing_set_id IS NULL`; `ListTimetableEntries` returns only entries with `timetable_version_id IS NULL`. The legacy period/entry write and delete paths likewise target NULL-version rows. A version-aware display cannot be achieved by changing only the page component; it needs date-aware API/repository support and a deliberate policy for which date the weekly grid represents.
- `StaffWorkloadPanel.tsx` loads the same legacy period and entry endpoints. `ListTeacherWorkloadReport` explicitly joins only NULL-version entries. Both per-staff visual workload and aggregate workload report will omit published version-owned lessons after cutover unless migrated to a defined reporting date/range and publication resolver.
- `PreviewTeacherSubjectAssignmentDependencies` currently reads all timetable entries for an assignment without filtering by version or resolving publication dates. This can include draft-version rows as if they were operational dependencies. The assignment-end transaction also acts on linked timetable entry IDs, so its replacement/removal semantics must be reviewed against published and draft versions before activation.
- Version management routes (`ListTimetableVersionEntries`, timing sets, weekdays and readiness) are configuration reads by explicit version ID; they do not supply the operational display or workload contracts.

### Required migration contract

- Define the operational date explicitly for every consumer. The weekly timetable page should request a school-local date (or an explicitly defined effective week anchor) and render the resolved publication for that date; never infer the publication from `current academic year` alone.
- Decide workload semantics before implementation: current-week/date-effective operational load versus draft planning load are different reports. Label and filter them separately; never silently combine all draft versions with the effective publication.
- Make assignment dependency preview/end operations distinguish published operational entries from draft planning entries. Published entries that are operational on or after the assignment end date must block or require explicit replacement/removal; future publication-effective dates and section overrides must be evaluated by date. Draft entries must be surfaced as draft dependencies and must not be represented as current operational lessons.
- Version-aware period rendering must use the timing set selected by the resolved publication weekday. Legacy period endpoints must not silently return an empty catalogue after a compatibility backfill.
- Add API/repository/UI integration tests for timetable display, staff workload, workload report, assignment dependency preview/end, and teacher-scoped authorization across legacy baseline, published default, section override, future-effective publication, and draft-only version cases.

**Status (2026-12-17):** the read-only date-effective operational-week repository path and `GET /school/timetable/operational-week` route are implemented. They resolve every section/day independently, return only the selected publication's timing-set periods/entries, preserve the legacy NULL-version baseline only when no publication is selected, and suppress draft/superseded rows. Period/entry payloads carry weekday/effective-date context. The `GET /school/timetable/operational-workload-report` route now aggregates the same selected weekly schedule by teacher/day, including distinct sections/subjects and first/last period; zero-load staff remain represented. Disposable-PostgreSQL coverage verifies default publication, section override, legacy fallback, draft suppression and matching workload aggregates. Backend CI `49982505474` and Frontend CI `49982511375` both passed on exact head `3fd8faf51fbfe3a3fcf835102dbe47f6cb07c024`. The existing visible weekly grid and StaffWorkloadPanel still use legacy endpoints; substitution/covers/uncovered remain legacy-only. These are additive read paths, not operational cutover. No persistent DB, migration execution, backfill, role, grant, publisher activation or deployment changed.
## 99. Assignment-end and period mutation paths are not publication-aware (2026-12-15)

### Assignment end transaction

- `EndTeacherSubjectAssignmentWithResolutions` locks every `timetable_entries` row linked to the assignment for the academic year without distinguishing legacy, draft-version or published-version rows. It requires `effective_to` to equal the school-local current date whenever any linked entry exists, then requires one resolution for every linked entry.
- The resolution loop deletes or reassigns the selected entry by ID without an explicit draft/published/effective-date predicate. Published-content guards are expected to reject mutation of published entries, causing the enclosing assignment-end transaction to roll back; this is a fail-closed database boundary, but the API preview and UI do not explain or classify the published dependency. Draft planning entries are also included in the same mandatory operational resolution set.
- `PreviewTeacherSubjectAssignmentDependencies` similarly selects linked rows without version status/publication date filtering and counts active substitutions by entry ID. Consequently it can present draft rows as operational dependencies and cannot distinguish a published lesson that is effective today from a future-effective publication.
- Required contract: classify each linked entry by version and school-local operational date. Keep draft dependencies separate from operational blockers; for published entries, evaluate whether they are effective on/after the assignment end boundary and require an explicit safe transition/replacement policy. Preserve historical entry IDs and substitution references. Do not broaden the current today-only restriction or mutate published rows to make the operation pass. Preview and commit must compare the same date-resolved dependency set under the existing timezone-row-lock → schedule-mutex order.

### Period edit and reorder

- Legacy `ReorderTimetablePeriod` selects both target and neighbour only where `timing_set_id IS NULL`, locks only legacy timetable entries, and returns the legacy period catalogue. There is no equivalent timing-set/version-scoped reorder operation in the inspected repository/API surface. Version period CRUD can assign `period_number`, but a safe adjacent swap contract for one timing set is not exposed.
- `SaveTimetablePeriod` edits only NULL-timing-set periods; `SaveTimetableTimingSetPeriod` edits only a period belonging to the requested draft version/timing set. The latter locks entries by period ID before locking the period, checks existing allocations before converting a period to a break, and blocks edits when active substitution rows reference those entries. This is a draft-only write path; published-content immutability remains the guardrail.
- The period write paths reuse the school timezone row lock, schedule mutex and period-set advisory lock. Do not add a second lock family. Any future version reorder must scope both adjacent periods to the same draft timing set, preserve its numbering/uniqueness invariant, lock dependent entries in the established order, audit the operation, and never allow edits to a published version.

### Required tests and rollout boundary

- Add disposable PostgreSQL integration cases for assignment-end preview/commit with legacy, draft and published-linked entries; future-effective and section-override publications; published mutation rejection with complete rollback; stale preview detection; and preservation of substitution history/entry IDs.
- Add version timing-set period reorder tests for first/last boundaries, adjacent swaps, uniqueness/overlap constraints, concurrent period edits and substitution writer lock order. Verify legacy reorder remains isolated to NULL-timing-set periods.
- These are publication rollout gaps, not authorization to implement/activate publication. Existing legacy behavior remains unchanged until resolver, migration and runtime-evidence gates pass.

**Status (2026-12-17):** V134 and the assignment-end repository/API/UI flow now implement the date-aware classification described above; see the current project status section for exact behavior and PostgreSQL coverage. The V120 timing-set period reorder is also implemented and validated. The remaining period/display and workload consumers still use legacy paths; no compatibility backfill or operational cutover has occurred.


## 100. Publication implementation boundary and dependency order revalidated (2026-12-15)

### Current API/repository boundary

- Rechecked `backend/cmd/api/main.go`: the version route family currently exposes list/create, timing-set and weekday configuration, readiness, and version-entry/period CRUD. There is no publication-preview, publish, or date-resolved operational-read route. The version routes use `timetable.read` for configuration reads and `timetable.manage` for draft writes.
- Rechecked `timetable_handler.go` and `timetable_service.go`: the handler/service interfaces contain version management and configuration methods only. They do not define a publication command, preview operation, or database-backed date resolver. A pure repository-level date selection primitive is now present (section 103), but no ledger query or operational route calls it. The frontend therefore has no backend publication operation to invoke.
- V116 already creates the append-only `timetable_publications` ledger, version scope/snapshot foreign keys, unique successor/root/effective-date indexes, and a trigger rejecting publication UPDATE/DELETE. This is storage/invariant groundwork, not a publish workflow.
- V119 exposes only list and create-draft SECURITY DEFINER functions. Its draft function validates positive actor/school/year IDs, scope, open year and the pre-acquired school mutex, then inserts the draft and audit event. It does not establish the authenticated actor's active same-school staff identity itself; the existing service authorization boundary must remain authoritative. V124 readiness is read-only configuration readiness and explicitly does not prove entry completeness/conflict freedom or publishability.

### Safe implementation dependency order

1. **Development implementation may proceed now:** there is no separate deployment owner or deployed target runtime in the current project setup. Build publication functions/repository/service/handler/API and date resolver behind development-only rollout boundaries; validate the restricted owner/runtime design using disposable PostgreSQL CI. Do not grant broad table/sequence privileges. Keep production grants, production deployment/activation, operational consumer cutover and legacy compatibility cutover disabled. When a real staging/production runtime exists, capture the section 82 evidence through its actual application connection and review it before production provisioning/activation.
2. **Backend transaction and database proof:** after gate 1, implement a narrow owner-controlled atomic publication operation that revalidates actor/school/version scope, live `timetable.manage` authorization, version draft status/readiness, publication chain tip and effective-date/scope constraints after the established timezone-row-lock → school schedule mutex. Insert the immutable ledger row, transition the version, and write the audit event in one transaction. Add both-order publication concurrency tests and negative cross-school/inactive/non-staff actor tests before exposing the route.
3. **Read-only resolver and preview:** implement a school-local date resolver over the append-only ledger, applying default/section-override precedence and half-open effective intervals. Preview is informational only; publish must recompute under locks and must not trust a client predecessor or preview token. Preserve explicit distinction between configuration readiness and operational publish blockers.
4. **Migrate operational consumers as one coordinated rollout:** timetable grid and period catalogue; staff workload and workload report; assignment dependency preview/end; substitution candidate/cover/uncovered paths. Use the decisions and test contracts in sections 95, 98 and 99. Do not activate a partial resolver while any consumer still silently filters to legacy NULL-version rows.
5. **Legacy compatibility cutover:** only after the reviewed seven-day calendar, timing-set/period mapping, exact row/ID/reference reconciliation and resolver/consumer rollout are ready. Prepare an unpublished compatibility draft; perform entry linking, initial publication and audit atomically. Preserve entry/period IDs and substitution/uncovered references; rollback the whole cutover on any mismatch. This requires explicit product/deployment approval and implementation-specific dry-run evidence.
6. **Frontend and acceptance last:** add preview/publish UI only after backend routes, resolver and all operational consumers are proven. Then run changed-input CI and authenticated School Admin/manual desktop/mobile Light/Dark acceptance; automated CI alone is not live acceptance.

### Explicit stop conditions

- Development publication implementation and disposable PostgreSQL CI are authorized; this is not authorization to apply migrations to persistent `school_management` or any production database.
- Do not provision production grants, deploy/activate publication routes, switch operational consumers to date resolution, or perform legacy compatibility cutover until section 82 target-runtime evidence is captured/reviewed and the publication-specific source/concurrency gates pass.
- No deployed target runtime is currently identified. Treat its evidence as a future production-release gate, not a blocker to development implementation.

**Status:** source/contract audit only. Development implementation is now authorized by the revised project boundary; no application code, migration, database, role, grant, secret or production setting changed in this documentation batch; no tests run. The next development batch is the atomic publication repository/owner-controlled database operation plus both-order PostgreSQL concurrency and negative actor/tenant tests.


## 101. Version-owned timetable slot uniqueness review — V129 withdrawn (2026-12-15)

### Corrected source analysis

- V26's section and teacher unique indexes include `period_id` in their keys.
- V120 scopes every non-legacy period to a timing set and makes period numbers unique within that timing set. V116 binds each timing set to exactly one timetable version.
- V118's `guard_v118_timetable_entry_version_scope` requires a version-owned entry's period timing set to belong to the same `timetable_version_id` as the entry. Therefore, a period ID cannot be shared by two different timetable versions.
- Because the existing V26 unique-index keys include `period_id`, entries in separate versions necessarily use different period IDs. The old global indexes therefore do **not** block two versions from staging the same section/teacher weekly slot using their own version-owned periods. The previous section's claim that they blocked parallel drafts was incorrect.

### Disposition

- Withdrawn and deleted the unneeded V129 up/down migrations and their catalog integration test. No database migration was applied anywhere.
- Keep V26's existing global unique indexes unchanged; their `period_id` component already separates version-owned timing-set namespaces while preserving same-period duplicate protection.
- Do not add a migration merely to include a redundant `timetable_version_id` key. Revisit only if a future schema change permits period IDs to be shared across versions or a concrete failing test demonstrates a real collision.
- This correction does not change publication requirements: actor/tenant authorization, live `timetable.manage`, draft/readiness, chain-tip/effective-date validation, impact validation, atomic ledger/version/audit and both-order concurrency tests remain pending.

**Status:** V129 proposal withdrawn after tracing V120 period ownership and V118 entry-scope enforcement. No persistent database changed.

## 102. Pure timetable allocation conflict evaluator (2026-12-15)

- Added `backend/internal/repository/timetable_publication_conflicts.go` as a pure, side-effect-free evaluator for allocations already selected for one school-local date and one effective timetable version.
- It validates `HH:MM` intervals, rejects zero/negative or malformed intervals, uses half-open `[start,end)` overlap semantics, and detects shared teacher, section and non-empty room resources.
- Room comparison trims and collapses whitespace and compares case-insensitively without rewriting the stored room label. Blank/NULL rooms do not claim a shared room resource.
- Added unit tests for adjacent periods, overlapping shared resources, normalized room equality, blank rooms and invalid intervals.
- This helper is not yet connected to publication preview/publish or the date resolver, and does not check staff/assignment eligibility, substitutions, uncovered decisions, leave, or workload warnings. Callers must supply only the selected version's non-break allocations for a single date; those higher-level validators remain pending.

**Status:** pure allocation-conflict primitive and focused unit tests added. Exact-head backend CI passed on code/test head `3bff767a69e07a057f85b4b8e40b8cb52e4e592d` (run `49587405168`). No route, migration, database, role, grant, or operational consumer changed.

## 103. Pure date-effective publication resolver (2026-12-15)

- Added `backend/internal/repository/timetable_publication_resolver.go` with a side-effect-free resolver over the complete append-only publication ledger for one school and academic year.
- Enforces the academic-year half-open boundary `[start, end)`, ISO weekday masks, scope snapshot shape, and per-chain append-only lineage: one root, strictly increasing effective dates, and each successor referencing the immediately preceding publication in that same scope/day chain.
- For a requested section/date, selects the latest eligible publication in each applicable chain, then applies the accepted precedence: any applicable section override replaces the school default in full; among competing weekday chains in the chosen scope, higher priority wins, then later effective date, then publication ID.
- Returns no publication when no applicable chain has begun; malformed scope/date/lineage and out-of-year dates fail closed. `TimetablePublicationEffectiveUntilExclusive` derives the half-open end from the immediate same-chain successor, or the academic-year exclusive end when no successor exists, and rejects forks or mismatched scope. The helper accepts date-only strings and does not consult server timezone or infer a timezone; callers must derive the school-local date using the secured school timezone.
- Added unit tests for chain successor selection, override precedence independent of default priority, weekday fallback to default, priority/date/publication-ID tie-break ordering, academic-year boundaries, duplicate effective dates, broken predecessor links, derived effective interval ends, year-end fallback, forks and wrong-scope successors.

**Boundary:** these are pure ledger-selection/interval primitives only. They do not query PostgreSQL, load version entries/periods, run conflict or operational-impact validation, or expose a route. Publication preview/publish and operational consumer integration remain pending. No migration, persistent database, role, grant or route changed. Backend CI passed on code/test head `3bff767a69e07a057f85b4b8e40b8cb52e4e592d` (run `49587405168`); the additional deterministic tie-break test is being validated in run `49588070821`.

## 104. Database-backed date resolver read path (2026-12-15)

- Added `AcademicRepository.ResolvePublishedTimetableForDate` in `backend/internal/repository/timetable_version_repository.go`. It applies the existing live `timetable.read` authorization, scopes the academic-year and publication-ledger reads to the authenticated school, loads the year start and exclusive end (`ends_on + 1`), verifies the requested section belongs to the same school/year and every ledger row references a `published` version (failing closed otherwise), reads the complete immutable ledger in deterministic order, then delegates selection and lineage validation to the pure resolver in section 103.
- Added `backend/internal/repository/timetable_publication_resolver_integration_test.go`, which creates a draft version, inserts a publication fixture under the existing timezone-row-lock → school-mutex prefix, transitions the version to published in the same fixture transaction, and verifies the repository resolves the expected publication, rejects an out-of-scope section, and fails closed when a ledger row points to a still-draft version.
- The repository method accepts a school-local `YYYY-MM-DD` date; it does not derive the date from a timestamp or silently fall back to a server timezone. The future handler/consumer must use the secured school timezone context to produce this date.

**Boundary:** this is an authorized database read path only. It does not expose an HTTP route, derive effective date from current time, load entries/periods, run conflict/operational impact validation, or implement preview/publish. No migration, persistent database, role or grant changed; exact-head backend CI passed on code/test head `3bff767a69e07a057f85b4b8e40b8cb52e4e592d` (run `49587405168`). The first integration attempt exposed that the shared staff/leave fixture creates no academic section; the test now creates its own class and section after acquiring the established timezone-row-lock → school-mutex prefix. The first follow-up run `49586324004` was superseded/cancelled by subsequent code commits; the latest backend validation run for the corrected resolver and test suite is `49587405168`, which passed Go tests, PostgreSQL integration and `go vet` on code/test head `3bff767a69e07a057f85b4b8e40b8cb52e4e592d`.

## 105. Pure publication append-plan validation (2026-12-15)

- Added `PrepareTimetablePublicationAppend` and explicit candidate/plan types in `timetable_publication_resolver.go`. The helper validates draft status, readiness, immutable scope/day snapshot, priority range, effective date within the academic-year half-open boundary, and a non-empty trimmed reason bounded to 500 Unicode characters.
- It rejects a version already present in the publication ledger, validates the existing same-scope/day chain as a single root-to-tip increasing lineage, requires the candidate effective date to be strictly after the current tip, and returns the predecessor ID plus the initial academic-year exclusive end. The candidate reason is normalized in the returned plan.
- Added unit tests for root and successor plans, predecessor selection, non-draft/not-ready candidates, blank and over-limit Unicode reasons, duplicate version publication, non-increasing dates, broken lineage, out-of-year effective dates and defensive copying of section scope snapshots.

**Boundary:** this is a pure preflight/plan only. It does not replace live actor/school authorization, a locked re-read after timezone-row-lock → school mutex, database constraints, impact validation, or atomic publication/audit persistence. Preview/publish routes remain absent; exact-head backend CI passed on code/test head `3bff767a69e07a057f85b4b8e40b8cb52e4e592d` (run `49587405168`).

## 106. Publication affected-date expansion (2026-12-15)

- Added `TimetablePublicationAffectedDates` to expand `[effective_from, effective_until_exclusive)` into school-local dates selected by the immutable weekday mask.
- Uses ISO weekday numbering (Monday=1 through Sunday=7), validates all-week versus selected-weekday mask shape, and excludes the exclusive end date. The helper does not apply server timezone conversion; callers supply school-local date boundaries.
- Added unit coverage for selected Monday/Wednesday dates, all-week expansion, half-open end exclusion, empty/reversed intervals and invalid day-scope masks.

**Boundary:** this supplies the date list primitive for preview/impact analysis only. It does not load section schedules, resolve all sections for each date, validate conflicts/eligibility or inspect operational cover records. Exact-head backend CI is pending.


### Section 107 follow-up — singleton interval validation

- Review found the date evaluator skipped the interval parser when a weekday contained exactly one allocation. Changed it to validate every non-empty day's allocations, not only days with a pair to compare, and added a regression proving a malformed singleton interval fails closed.
- Follow-up code/test commits: `87e356f53885922ad16ffcb3de70ea9e9c0bfe05` and `76e42da22100adec0a2eb9cab8f71d579f491c3d`. The earlier run `49716389468` was cancelled after this correction; exact-head Backend CI `49716509619` is running migrations, PostgreSQL integration tests and vet. Do not count the cancelled run as validation.


### Section 107 exact-head CI acceptance (2026-12-16)

- Backend CI run [49716509619](https://github.com/TheSumitNain/school-management-system/actions/runs/49716509619) **SUCCESS** on exact code/test head `76e42da22100adec0a2eb9cab8f71d579f491c3d`: disposable migration-owner/runtime-role separation, full migration chain, restricted-runtime privilege audit, protected-object ownership checks, Go tests including PostgreSQL integration, and `go vet` all passed.
- The later commits `c18d5083c7f1e8e1e5b5fcd7f5c5bdee5454d288` and `c303ab73ae4944b16b0896a9d7c05e5db15330f9` update only this audit and the project status ledger; no application/test inputs changed. Do not rerun unchanged CI.
- This validates only the new pure candidate-scope affected-date evaluator and its tests. Cross-scope schedule resolution, DB impact loading, eligibility and operational-record blockers, atomic publication, publication-specific concurrency, and API wiring remain pending.


## 108. Read-only publication impact loader (2026-12-16)

- Added `LoadTimetablePublicationImpact` in `backend/internal/repository/timetable_publication_impact_loader.go`. It authorizes `timetable.manage`, loads the candidate version and readiness, rejects a publication ledger whose referenced versions are not published, loads the full school/year append-only publication ledger, and validates a hypothetical append using the same pure chain planner.
- Expands the candidate's half-open effective interval to school-local dates selected by its immutable weekday mask; resolves the hypothetical candidate together with all existing school-default and section-override chains for every section/date; and loads the distinct selected version entry sets plus the candidate's entries.
- Applies the resolver's selected version per section/date before evaluating the merged effective allocations. This avoids incorrectly retaining default-version entries in a section where a section override wins, while still detecting teacher, section, and room overlaps across the effective timetable.
- Added unit coverage for section-specific selected-version filtering, weekday filtering and invalid date rejection.
- **Boundary:** this is a read-only impact snapshot and allocation-conflict evaluation only. Assignment eligibility, active future substitutions, open uncovered periods, transaction revalidation/atomic append, PostgreSQL publication races, and API wiring remain pending. Preview output must never be treated as a publish token.
- Code commits: `bb4bd45c`, `43be6495`, `afacd365`, `04ca8519`, `6d1d7e69`, `e7f9e015`. CI status for the latest code head had not yet appeared at documentation time; do not claim validation.
- No migration, route, persistent database, role, grant, production setting or operational consumer changed. `school_management` remains untouched.


### Section 108 follow-up — operational hard blockers (2026-12-16)

- Extended the read-only loader to validate every effective entry/date pair against its exact teacher-subject assignment (school/year/section/subject/teacher identity, non-revoked state, effective-from/effective-to coverage), active staff employment including employment end date, and active user login.
- The loader now also reports hard blockers for active dated substitutions and open uncovered-period decisions on the exact effective lesson/date pairs. Blockers are deterministic and include date, timetable entry ID and blocker kind.
- The previous CI run `49717267240` was cancelled during backend tests after these changes. Exact latest code head `8879959277d34939591dba9c537fb26c74d269b2` has Backend CI `49717548691` queued; do not count the cancelled run as validation.


- Follow-up boundary correction: active substitution and open-uncovered blockers are limited to affected lesson/date pairs on or after the school's current local date, obtained from the school calendar context. Historical dates are not incorrectly treated as future coverage blockers. Teacher-assignment eligibility remains checked against each affected date.
- Exact code head `4b4baec4afbe0e7ca4243361cff0a09ad4824bdb` has Backend CI `49717702141` queued; the preceding run was superseded by this correction.


### Section 108 integration coverage follow-up

- Added `TestLoadTimetablePublicationImpactPostgresIntegration`: provisions an isolated active academic year, class/section, active teacher profile/login/role, dated subject assignment, ready Monday-only draft version, timing set, period and versioned entry. It calls the real loader against disposable PostgreSQL and asserts affected-date/section resolution, zero conflicts/blockers, correct hypothetical append, and that the publication ledger remains unchanged (read-only).
- Exact code/test head `8f775e2633e5fa9d6cf0af0801a83af15f37d3f1` has Backend CI `49717911811` queued and PR Backend CI `49717918656` pending. Prior exact-head runs were cancelled/superseded; do not count them as validation.


### Section 108 exact-head validation accepted

- Backend CI run [49717911811](https://github.com/TheSumitNain/school-management-system/actions/runs/49717911811) **SUCCESS** on exact application/test head `8f775e2633e5fa9d6cf0af0801a83af15f37d3f1`: disposable migration-owner/runtime-role setup, complete migration chain, restricted-runtime privilege audit, protected-object ownership checks, Go tests including the new publication-impact PostgreSQL integration test, and `go vet` all passed.
- Documentation-only commits after the tested code/test head do not require rerunning unchanged CI. This pass validates the read-only loader and its one-section/default-scope integration case only; mixed-scope/operational-blocker scenarios and the atomic publisher remain pending.


## 109. Atomic timetable publication writer (2026-12-16)

- Added migration V129 with `public.publish_timetable_version`, a narrowly granted `school_owner` SECURITY DEFINER function. It requires the shared school-schedule mutex, validates active actor/school, open academic year, draft/non-legacy version, readiness, effective-date bounds and the exact current chain tip, then appends the publication row, transitions the version to `published`, and writes the publication audit event in one transaction.
- The function rechecks the expected predecessor under the mutex and returns serialization SQLSTATE `40001` when the chain tip changed. Database unique constraints remain the final guard for duplicate version publication and chain forks. Runtime receives EXECUTE only; no direct publication INSERT or version UPDATE grant is added.
- Added `PublishTimetableVersion` repository workflow. It authorizes within the transaction, acquires the school timezone row lock then shared schedule mutex, runs the full impact loader through the same transaction, refuses conflicts/assignment/coverage blockers, and invokes V129 only after successful revalidation. Preview is not trusted as a token.
- Candidate planning and impact loading now explicitly reject legacy-compatibility versions pending conversion/review.
- Extended the PostgreSQL integration test to call the real atomic writer and verify returned ledger identity/effective date, published version status and exactly one audit row after the prior read-only preview assertion.
- Exact code/test head `c672ab601446b1b20d3307141d57b41026237db7` has Backend CI `49718512176` in progress and PR Backend CI `49718521063` queued. Do not count this batch validated until the exact-head run completes.
- Still pending after this batch: publication failure/rollback proof, concurrent same-chain publisher race, schedule-writer-first and publisher-first transaction order tests, mixed default/override integration and API/preview wiring. No live database or production activation.


### Section 109 exact-head validation accepted

- Backend CI run [49718512176](https://github.com/TheSumitNain/school-management-system/actions/runs/49718512176) **SUCCESS** on exact code/test head `c672ab601446b1b20d3307141d57b41026237db7`: disposable migration-owner/runtime-role setup, V129 migration application, restricted-runtime privilege audit, protected-object ownership checks, Go tests including the read-only impact + atomic publication PostgreSQL integration, and `go vet` all passed.
- This proves the first atomic happy path and its ledger/version/audit commit. It does not yet prove failure rollback, same-chain concurrent publishers, both writer/publisher transaction orders, mixed default/override scope, or negative operational blockers.
- Documentation-only commits after this tested head do not require a CI rerun.


### Section 109 concurrency follow-up

- Publication planner now returns the stable `ErrTimetablePublicationConflict` for already-published versions and stale/non-increasing chain dates; V129 classifies a changed chain tip as serialization conflict.
- Extended the PostgreSQL publication integration test to start two concurrent publish calls for the same draft/version/date. Required outcome is exactly one committed publication and one stable conflict, followed by one published status and one audit row.
- Exact code/test head `d910242d3ea2cbf1b10abae3d08b673a345c440e` has Backend CI `49718913766` in progress and PR Backend CI `49718918575` in progress. Do not count the prior happy-path-only run as validation of this concurrency follow-up.


### Section 109 rollback proof added

- Extended the PostgreSQL publication integration test with a disposable trigger that deliberately rejects the publication audit insert after the function has attempted its ledger append and version status transition. The test asserts the transaction leaves zero publication rows and the version remains `draft`, removes the trigger, and then continues into the two-publisher race.
- Exact code/test head `20391a57f8f697508f0c75a35f75b6f4cff3f084` Backend CI run `49719403371` is queued/in progress. Rollback and prior concurrency coverage are not accepted until this exact head passes.
- Schedule-writer-first/publisher-first lock-order races remain the next concurrency proof; this rollback test does not replace them.


### Section 110 API wiring and rollback-test correction

- The first rollback-test attempt failed because the trigger function and trigger were sent as one multi-statement command and the dollar-quote delimiter was malformed in the generated Go test source. This was a test setup failure, not a production migration/runtime failure.
- Corrected the test to create the trigger function and trigger in separate SQL statements using an explicit `$fn$` delimiter, and to drop them separately. It still asserts failed audit insertion rolls back both the ledger append and version status.
- Added service and handler support for read-only publication impact preview and atomic publish; added authenticated routes:
  - `POST /school/timetable/versions/:versionID/publication-impact`
  - `POST /school/timetable/versions/:versionID/publish`
- Added handler tests for authenticated scope/input forwarding, response payloads and invalid payload rejection.
- Exact code/test head `9520bd7c76c6946d00ac3c34f6d815666977503b` Backend CI `49719905491` is in progress. The failed earlier run `49719403371` is superseded and not accepted.
- Not yet wired to frontend or operational timetable reads; transaction-order races and mixed-scope/blocker integration tests remain pending.


### Section 110 assignment-blocker negative case

- Added an integration negative case: the teacher-subject assignment is temporarily ended on school-local today using the same timezone-row-lock → schedule-mutex order as production writers. The candidate's later effective date must yield exactly one `teacher_assignment_ineligible` blocker, and the publish workflow must return `ErrTimetablePublicationBlocked` without appending a ledger row. The fixture restores the assignment under the same locks before continuing rollback and concurrency checks.
- Exact code/test head `1b287ea4d344f6ef8a54a71b84b6101fec0bdea1`: Backend CI push `49720048641`, PR Backend CI `49720054847`, and PR Frontend CI `49720054875` pending/queued. The earlier `9520bd7` run does not validate these latest changes.


### Section 110 shared-mutex writer-prefix coverage

- Extended the existing PostgreSQL schedule-mutex writer matrix with the real `PublishTimetableVersion` repository operation. While the test holds the school schedule mutex, the publisher must wait on that same advisory key; after release it resumes and returns the expected missing-version result. This confirms publication uses the shared lock prefix used by timetable, assignment, leave and substitution writers.
- Exact code/test head `a6c02df8dee7944753f4d429a7adef305b9613ff` Backend CI `49720193813` is pending. This proves the publisher's mutex prefix, but the dedicated two-order end-to-end publisher-versus-real-schedule-write races remain pending.


### Section 111 mixed default/override impact integration

- Expanded the PostgreSQL impact fixture to include two sections. It first publishes an independent section-override version for section B, then previews the school-default candidate for section A.
- Assertions require the candidate default version to be selected for section A while section B continues resolving to its higher-precedence section override for every affected date; both selected versions' entries are loaded and no false conflict is introduced.
- Read-only preview now asserts the ledger remains at exactly the one pre-existing override row. Forced audit failure asserts rollback leaves that same baseline row and the candidate version remains draft.
- Exact code/test head `bc8d87b53c0f0a2615feb6d1e3dc689acb250798` Backend CI `49720326256`, PR Backend CI `49720331893`, and PR Frontend CI `49720331808` pending.


### Section 112 API contract alignment correction

- Re-read the approved section 85 API contract and corrected the first handler draft to match it: preview route is now `POST /school/timetable/versions/:versionID/publication-preview`, with only `effective_from` in its request and a `preview` response envelope. Publish request contains only `effective_from` and `reason`.
- Removed client-supplied `academic_year_id` from both requests. The preview wrapper derives year from the school-scoped target version; the publish transaction derives year from the version after taking timezone-row-lock → shared schedule mutex, then revalidates the same version/chain inside the transaction.
- The authenticated school context remains authoritative. Client cannot supply scope, priority, weekday mask, predecessor or school ID.
- Updated repository integration call sites and handler tests to the server-resolved year contract. Exact latest code/test head `ddd729b4b0f11d3b73beb0c834b88b119d7d1875` CI status is being checked; earlier runs are not evidence for these contract-alignment changes.


### Section 112 preview response enrichment

- Added the server-resolved version metadata to the preview and exposed effective-from/effective-until-exclusive, affected dates, affected section IDs, candidate teachers, candidate room labels, conflict/blocker arrays, warnings (currently empty), and `can_publish`.
- Candidate assignment eligibility is now limited to entries introduced by the candidate; unchanged override scopes are still included in combined schedule conflict evaluation but are not revalidated as a side effect.
- Extended the mixed-scope PostgreSQL integration assertion: the candidate default affects section A only, preserves section B's override, reports the expected teacher, and returns `can_publish=true` with the effective interval.
- Exact code/test head `18d840d113ad07d94a7339a2d4c609bd845ccb3e` Backend CI `49721009474` is in progress. Do not accept previous runs for this enriched preview shape.


### Section 113 legacy detachment blockers

- Impact resolution now computes both the existing ledger schedule and the hypothetical post-append schedule for every affected date/section. Where no prior publication exists, the legacy timetable is treated as the before-state.
- Legacy entries are loaded read-only and compared with the post-publication effective entry IDs. Active substitutions and open uncovered decisions on removed future legacy lesson/date pairs are hard blockers; unchanged section overrides are not treated as detached.
- Candidate assignment checks remain limited to candidate-introduced entries, while the combined post-publication schedule is still checked for cross-section teacher/section/room conflicts.
- Added PostgreSQL integration `TestTimetablePublicationBlocksDetachedLegacyUncoveredDecisionPostgresIntegration`: creates an operational legacy Monday lesson and an open uncovered decision, previews a first school-default publication, asserts the exact old entry/date is blocked, and verifies publish writes no ledger row.
- Exact code/test head `dc7af3c0eafc2238787c6e2d5a0942bb7764cdf5` Backend CI `49721464898` is pending. Do not count earlier runs as validation of legacy detachment behavior.


### Section 113 integration corrections after CI feedback

- Backend CI `49721464898` exposed three test/contract issues; migration application and restricted-runtime privilege audit passed:
  1. Publication response struct lacked JSON tags, so API returned Go field names. Added the documented snake_case JSON tags.
  2. The legacy detachment fixture's assignment began after the current school date, so the existing legacy-entry writer correctly rejected it. The fixture now spans 2026–2027 and makes the assignment effective before the current school date.
  3. Publishing a section override before any school-default publication left other sections on the legacy timetable; the resolver incorrectly treated those sections as an error. It now models a section with no publication in both states as legacy (version sentinel 0), while still resolving candidate/override publications where present.
- Exact latest code/test head `2f6b15ad54c3c8361c95e4859f3a32c1e66929b1` Backend CI `49721996603` pending; do not accept `49721464898` (failed) or its predecessors.


### Section 114 both transaction-order race tests added

- Extended the publication PostgreSQL integration to cover writer-first order with a real `SaveTimetablePeriod` repository transaction: the writer owns the timezone row + school mutex and waits on a held period row; two publishers are observed waiting on the timezone lock. After releasing the row barrier, the writer commits, then exactly one publisher wins and the second returns a stable conflict.
- Added publisher-first order: a publisher owns timezone row + mutex and is held at the draft version row; a real period writer is observed waiting on the timezone lock. After releasing the version-row barrier, publication commits and the schedule writer resumes.
- Both tests use independent pool transactions and inspect `pg_stat_activity` lock-wait edges for the actual blocked SQL; they verify both operations complete in the required serial order.
- Exact code/test head `c741bb07b4453290195e885f348d4cca26347fe7` Backend CI status is pending; previous code-head run `49721996603` does not validate these race tests.


### Section 114 validation and race follow-up

- Added server-side preview input validation for canonical ISO date, academic-year bounds and 1–500 Unicode-character reason; invalid preview input now maps to the established HTTP 400 domain error. Added PostgreSQL integration assertion for invalid preview date.
- Both transaction-order race tests are in the publication integration suite. They use separate pool transactions and explicit PostgreSQL activity lock-wait observations; exact test behavior remains unverified until CI completes.
- Exact latest code/test head `fad6d4ec664963a325bf9b07ef3d26dfa2faeb2f` Backend CI `49722553370` pending. Earlier runs were superseded/cancelled before full validation.


### Section 115 structured blocker response

- Publication preview blockers now expose stable `code`, date, timetable entry ID, section ID where applicable, operational record type/ID, related entry ID for allocation conflicts, and a concise message. The original `kind` is retained for compatibility.
- Teacher-assignment ineligibility, detached active substitution, detached open uncovered decision and schedule-allocation conflict are represented in the structured blocker array; `can_publish` is false whenever any blocker/conflict exists.
- Extended the detached-record integration to assert exact operational record IDs/types and the handler preview test to assert affected sections and `can_publish`.
- Exact code/test head `34941e6aed7367afa65fa0fd7f213eb38dde2f4f` Backend CI `49722800842` is in progress.


### Section 116 publication response completion and assignment-test correction

- Publish response now includes the immutable ledger row's `published_at` timestamp and the derived `effective_until_exclusive` boundary, plus a success message. Integration asserts both fields are populated.
- Backend CI `49722800842` found that the assignment blocker test attempted to end an assignment already referenced by a recurring timetable entry; the production dependency guard correctly rejected that mutation. The test now seeds a separate candidate teacher assignment that is effective through school-local today but ends today, uses it only on the new draft entry, and verifies the future publication date is blocked. Legacy lesson owners/assignments remain unchanged for substitution/uncovered detach checks.
- Exact code/test head `9818d5a4ca3dfd784dbc3b2ec4c949b4652bbe42` Backend CI `49723425127` pending. The previous run failed at the invalid test mutation; migration/runtime privilege checks passed.


### Section 117 frontend publication workflow wired

- Added typed frontend API clients for publication preview and publish using the approved server-scoped routes and payloads.
- Timetable version manager now collects effective date, requests an impact preview, shows affected dates/sections/teachers/rooms, conflicts, structured blockers, warnings and publishability, then requires a reason before the explicit Confirm publish action.
- Publish disables draft configuration controls while in flight. A failed publish invalidates the old preview and requires a fresh preview; backend revalidates under locks regardless.
- Added E2E coverage for preview request shape, returned impact summary, reason-gated confirmation, publish request shape and transition of the version list to published.
- Exact frontend/backend CI for current code head `0bb488aff41bf6f954c0c7b58b675d5a72f14c22`: PR Frontend CI `49724447969` in progress; Backend CI `49724441534` queued and PR Backend CI `49724447925` pending.
- Operational timetable reads still do not resolve through the publication ledger; this UI only publishes versions and does not activate runtime timetable consumption.


### Section 118 exact-head CI failure correction (2026-12-16)

- Frontend CI [49724576551](https://github.com/TheSumitNain/school-management-system/actions/runs/49724576551) **SUCCESS** on application head `468ce306a05905153a16349ffab14405285dde2f`: TypeScript/Vite build and all four Playwright shards passed.
- Backend CI [49724576578](https://github.com/TheSumitNain/school-management-system/actions/runs/49724576578) applied the full migration chain and passed disposable owner/runtime separation, restricted-runtime privilege audit and protected-object ownership checks, but Go/PostgreSQL integration failed for two test-harness reasons:
  1. Detached legacy blocker fixture generated a username longer than the DB's 32-character normalized username limit. The timestamp suffix is now bounded to nine digits.
  2. Writer-first race waited for a SQL substring that did not match the actual timezone-row lock query. Both race-order observers now match the concrete `public.schools` query issued by `lockAndVerifySchoolTimezone`.
- Corrective code/test head: `b526611b8156675bef2244ce0418c1644766271e`. Backend CI `49728865959` is running. Do not count the previous backend run as a pass.
- No production/persistent DB changes; no operational timetable consumer is switched.


### Section 119 PostgreSQL lock observer deadlock correction (2026-12-16)

- The next backend attempt was superseded/cancelled while the race integration remained in progress. Review found the lock-wait observer itself borrowed a fifth connection from the fixture pool while the writer, held-row barrier, and two publishers could already occupy the pool's default four connections. This made the observer wait for a pool connection rather than observe PostgreSQL and could leave held row barriers open during test cleanup.
- Changed the observer to query `pg_stat_activity` through the already-held barrier transaction connection. It excludes its own backend PID and can observe the writer/publisher sessions without consuming another pool connection.
- The long publication integration now derives a cancellable two-minute context without inheriting the fixture's 60-second deadline; it cancels blocked operations on failure and defers rollback of both row-barrier transactions using a background cleanup context.
- Exact corrective code/test head `aa580989651d2f6e4af021643918a09594408e3d`; Backend CI `49729305109` pending. Do not accept the earlier cancelled run `49728865959`.


### Section 120 schedule-mutex wait observation correction (2026-12-16)

- Backend CI [49729964106](https://github.com/TheSumitNain/school-management-system/actions/runs/49729964106) validated migration/owner/runtime setup and the detached legacy blocker fixture after the fixture correction, but the race test still did not observe publishers waiting on `public.schools`.
- Backend CI [49730453800](https://github.com/TheSumitNain/school-management-system/actions/runs/49730453800) confirmed the writer-first period-row wait was observed, while publisher wait observation returned no `public.schools` query. This is consistent with the secured timezone-row lock being compatible among tenant writers; actual write serialization occurs at the exclusive `school-schedule-write:` advisory mutex.
- Corrected both transaction-order observers to watch `school-schedule-write:` (two publishers waiting behind the writer; schedule writer waiting behind publisher). The first writer wait now captures the actual blocked SQL and asserts the held `timetable_periods` row is the wait target. The test reports the observed SQL if the expected wait edge is absent.
- Exact corrective code/test head `eb3392c9e9d97dadeb05295726101c7b176dc1c4`; Backend CI `49731105314` is running. Do not count runs `49729964106` or `49730453800` as race-proof acceptance.
- The earlier pool-observer correction remains: `pg_stat_activity` is queried through the held barrier transaction, not an additional pool connection; test context and rollback cleanup are bounded.


### Section 121 parameterized advisory-lock observer correction (2026-12-16)

- Review of `lockSchoolScheduleWrite` confirmed it executes `SELECT pg_advisory_xact_lock(hashtextextended($1,0))` with the schedule mutex key supplied as a bind parameter. PostgreSQL's `pg_stat_activity.query` therefore reports the generic statement, not the bound `school-schedule-write:<school-id>` value.
- The writer-first test observer was corrected to match `%pg_advisory_xact_lock%` and require two publisher waiters. A follow-up inspection found the publisher-first observer still filtered for the bound key literal; it is now corrected to the same generic statement and requires the schedule writer waiter.
- Code/test commits: `622e5691a79f7f2fca8e31212345992153dbbb88` and `d8e030f212ca0d52ad511816b4328d60264c3cf7`. The first CI run was on an intermediate test state and cannot validate the final publisher-first correction.
- **Validation pending:** exact-head Backend CI must pass both writer-first and publisher-first interleavings before any operational timetable consumer is migrated. This is a test-observer correction only; no runtime SQL, schema, migration or production behavior was changed.



### Section 122 exact-head validation tracking (2026-12-16)

- Both writer-first and publisher-first observers now match the parameterized advisory-lock statement, with expected waiter counts preserved. Application/test correction head: `d8e030f212ca0d52ad511816b4328d60264c3cf7`.
- Exact PR-head Backend CI [49732905667](https://github.com/TheSumitNain/school-management-system/actions/runs/49732905667) reached the Go/PostgreSQL integration step; Frontend CI [49732905625](https://github.com/TheSumitNain/school-management-system/actions/runs/49732905625) completed TypeScript/Vite build and is running all four Playwright shards. PR head at dispatch: `1223f53e4e7b9ab3e18552cee8e755ba91ef9cdd`.
- These workflows are the current RUNNING validation; do not start duplicates or call the race proof accepted until both interleavings and full backend CI pass.
- Operational timetable consumers remain on legacy reads. Production runtime identity/effective privileges and authenticated live acceptance remain release gates. No persistent database, role/grant, secret or deployment setting changed.



## 123. Empty candidate schedule must still scan detached future covers (2026-12-16)

- Found a guard-placement defect in `LoadTimetablePublicationImpact`: the future active-substitution/open-uncovered scan was nested under `len(impactEntryIDs) > 0`. A valid empty candidate schedule can have zero candidate entry IDs but still detach legacy lessons with future operational records.
- Changed the guard to execute when either candidate entry IDs or detached future entry IDs are present. Assignment-eligibility validation receives empty arrays when there are no candidate entries; detached operational-record validation remains independent.
- Added PostgreSQL regression coverage to `timetable_publication_detachment_integration_test.go`: create a valid empty Monday replacement (working weekday and non-break period, no entries) while the legacy Monday schedule has a future active substitution and open uncovered decision. Preview must return both exact record identities and publish must be blocked.
- Code/test commits: `d87c21944761bc9686ac3adbb920f91133d3779a`, `420ae4ba98e47b30e85fd025f2cec6d1babacc73`, and `baaa9c501e7983711f6a93c3752f8dae16459abc`. Exact-head PostgreSQL integration + `go vet` remain pending; do not switch operational timetable reads.
- No migration, database, role, grant, or production setting changed.


## 124. Distinct draft versions racing to append one chain successor (2026-12-16)

- Extended the atomic publication PostgreSQL integration with two different, fully configured draft versions in the same school-default scope, both requesting the same next effective date concurrently.
- The test requires one successful append, one stable publication conflict, exactly one successor from the previous chain tip, exactly one winner ledger row, winner status `published`, and loser status `draft`. This is distinct from two requests racing to publish the same draft version.
- Code/test commits: `49752b0f96f96c1b574eea2a0b2788c25aa906f4`, `4e4a36c36708937891e91ce48589a41fa000295a`, and `baaa9c501e7983711f6a93c3752f8dae16459abc`. Exact-head PostgreSQL integration + `go vet` are pending; no pass is claimed.
- Operational timetable reads remain on legacy resolution until exact-head concurrency proof and remaining release gates are accepted.


## 125. V129 SECURITY DEFINER direct-call boundary review (2026-12-16)

- Reviewed `backend/migrations/000129_publish_timetable_version.up.sql` alongside `AcademicRepository.PublishTimetableVersion`. The Go transaction authorizes `timetable.manage`, obtains the secured school-timezone row lock, then takes the school schedule mutex before invoking the owner-controlled function. The SQL function independently verifies an active in-school actor and that the schedule advisory mutex is held, but it does not independently prove the actor's `timetable.manage` permission or the timezone-row lock.
- Because V129 grants EXECUTE to `school_runtime`, direct invocation by another runtime code path would not inherit the Go repository's authorization/timezone-lock preconditions automatically. This is recorded as a security-boundary review item, not yet classified as an exploitable vulnerability: current supported application path enforces both preconditions, and V129's function comment explicitly assigns the lock protocol to its caller.
- Next review must trace all call sites and the database permission model, then decide whether to harden the SECURITY DEFINER function with an owner-controlled permission check and an enforceable timezone-lock token/protocol, or explicitly constrain invocation through a narrower database API. Do not add a migration or change grants until the permission schema and lock semantics are verified.
- No code, migration, database, role, grant, or deployment setting changed in this review. Existing exact-head PostgreSQL race proof remains pending; operational timetable reads remain on legacy resolution.


## 126. V129 permission evaluator and lock-token feasibility (2026-12-16)

- Traced `authorizeAcademic` to `loadEffectivePermissions` and the V4 RBAC schema. Effective `timetable.manage` is not a simple role-permission join: system-role grants require active principal-role membership and active permission catalogue rows; custom-role grants additionally require the exact active `role_permission_delegations` row; ALLOW overrides require their exact active override delegation; DENY overrides remove the permission; the School Admin role is constrained by the application allow-list. A database-side mirror must preserve all of these semantics or it can authorize a revoked/denied principal incorrectly.
- V129 accepts `p_actor_principal_id` as a normal function argument. The function can validate that this principal is active in the named school, but it cannot infer that the argument is the authenticated HTTP actor from the current function signature. Therefore adding only a SQL permission lookup would still let a caller with direct EXECUTE name another active privileged principal. Do not describe a permission lookup alone as complete caller authentication.
- The required timezone precondition is a row lock acquired by `lockAndVerifySchoolTimezone`, followed by the schedule advisory mutex. V129 can observe the advisory mutex through `pg_locks`; a normal row lock is not exposed as an equivalent simple per-row token. A safe DB-level proof needs an explicit protocol/token whose provenance cannot be forged by arbitrary runtime SQL, or the database execution boundary must be narrowed so untrusted/direct callers cannot invoke the function.
- Current application call-site review found the supported writer in `AcademicRepository.PublishTimetableVersion`; that path performs live RBAC authorization and timezone-row-lock → schedule-mutex ordering in one transaction before the function call. The SQL function remains callable by `school_runtime` independently of that Go path, so the boundary remains open for design review.
- **Disposition:** no migration/grant change yet. Next design work must decide whether to (a) introduce a trusted database identity/provenance mechanism that the runtime cannot self-assert, or (b) remove direct runtime EXECUTE and redesign the narrow write boundary without granting broad table DML. A simple duplicate permission SQL predicate is insufficient. Persistent DB, roles, grants, and operational reads remain untouched.


## 127. Publication resolver scope/fallback review (2026-12-16)

- Reviewed `ResolveTimetablePublicationForDate`, `PrepareTimetablePublicationAppend`, `TimetablePublicationEffectiveUntilExclusive`, the ledger-loading repository method, and their unit/PostgreSQL integration coverage.
- Confirmed resolver precedence: an applicable section override replaces (does not merge with) school default; if no override publication applies to the requested weekday/date, resolution falls back to the school-default candidate. Within overlapping eligible chains, priority is primary, then effective date, then publication ID. Each scope/day-mask chain must be a single increasing predecessor lineage; duplicate dates, broken roots/successors, invalid masks and out-of-year effective dates fail closed.
- Confirmed effective intervals are half-open and terminate at the immediate successor in the same scope/day chain, otherwise at academic-year end. The DB loader rejects a ledger row whose referenced version is not published before resolving; it loads the complete school/year ledger, while the pure resolver filters section overrides to the requested section.
- Existing unit tests already cover override precedence, weekday fallback, priority/date/ID tie-breaks, invalid lineage, duplicate dates, interval successor/fork validation, and half-open weekday expansion. Existing PostgreSQL resolver integration covers a valid default publication, out-of-scope section, and unpublished-ledger rejection.
- No reproducible resolver defect was found in this pass; no duplicate tests or speculative code changes added. Exact-head PostgreSQL integration + `go vet` remain pending and no pass is claimed. This source review does not authorize switching operational timetable reads from legacy resolution.



## 128. Publication impact/API boundary follow-up (2026-12-16)

- Reviewed impact-loader date-wise candidate/previous schedule selection, legacy fallback, assignment eligibility checks, and future active-substitution/open-uncovered detachment checks. No additional reproducible loader defect was identified after the empty-candidate regression fix.
- Reviewed the HTTP preview/publish handlers: actor and school are taken from authenticated middleware context; version IDs are parsed as positive path IDs; effective date/reason payloads are validated before the service is invoked; the repository remains responsible for live RBAC and tenant-scoped version lookup.
- Added focused handler regression cases for nonnumeric, zero and negative publication version path IDs across preview and publish endpoints. Each case asserts HTTP 400 and verifies the publication service is not called.
- Test commit: `4ba7daccda7964aefb8e92802865b8d5db9b215e`. Tests have not been run in this checkpoint; exact-head PostgreSQL integration + `go vet` remain pending. No migration, persistent database, role/grant, or operational timetable read path changed.

- Follow-up compile-readiness review added the standard `net/http` import required by the new HTTP status assertions; correction commit `9d3e64462c757e5ae408dc72a7988e98a6e7bcfe`. Still not executed.

- Added explicit unauthenticated-scope regression cases for both publication preview and publish handlers. They clear the authenticated principal/school middleware context and assert HTTP 401 with no publication service invocation. Commit: `f4c4d768940c52e80c790e7f36e24460cb791ee4`.


## 129. Publication versus leave/assignment/substitution write-lock review (2026-12-16)

- Compared the publication writer lock prefix with all relevant supported schedule-mutating repository paths.
- `PublishTimetableVersion` obtains the school timezone row lock, then `lockSchoolScheduleWrite`, before version lookup, impact reload, and append.
- Teacher-subject assignment create/revoke/end/resolve, class-incharge create/revoke/replace/end, substitution create/cancel/replace, and staff-leave create/decide/cancel use the same timezone-row-lock → school-schedule-mutex prefix before mutating schedule eligibility or operational cover state.
- Leave approval then takes the per-staff leave timeline advisory lock, updates the request, and lets the V72 trigger acquire affected substitution-slot locks; substitution writes use the same school mutex before slot-level validation. Assignment end uses the school mutex before assignment/entry row locks. The inspected supported paths therefore share a consistent outer serialization boundary; no lock-order inversion or missing mutex was demonstrated in this source pass.
- The publication impact loader currently validates candidate teacher assignment/employment eligibility and checks active substitutions/open uncovered records only when future old entries would be detached. It does not query leave attendance rows; this review does not classify approved leave as a publication blocker because leave is date-specific operational absence, not an assignment revocation, and no current product invariant was found requiring publication to reject it.
- **DONE / source coverage added:** deterministic PostgreSQL barrier tests now cover publication against leave approval, teacher-assignment revocation and end, and linked assignment-end replacement resolution in both lock-queue orders. Each test observes the shared school-schedule mutex wait before releasing the barrier and checks the resulting persisted state. **PENDING / NOT EXECUTED:** exact-head PostgreSQL integration and `go vet`; source coverage is not runtime acceptance.
- No runtime code defect was established in this pass. No test was run. Exact-head PostgreSQL integration + `go vet` remain pending; no DB, migration, role/grant, or operational read-path change.


## 130. Publication versus leave approval mutex interleaving (2026-12-16)

- Added `backend/internal/repository/timetable_publication_leave_concurrency_integration_test.go`.
- The PostgreSQL integration test creates a future full-day leave request and an empty Monday school-default timetable candidate in the fixture's 2027 Academic Year.
- A separate barrier connection holds the exact `school-schedule-write:<school_id>` advisory mutex. Publication and leave approval are started independently; the test waits until both transactions are observed waiting on that same mutex before releasing it.
- Both operations must then commit, with the leave request `approved` and timetable version `published`. This proves deterministic mutual exclusion without inventing a conflict rule between dated staff absence and timetable publication.
- The test has been added but **not run** in this environment. Exact-head PostgreSQL integration and `go vet` remain pending.
- No runtime code, migrations, persistent DB, role/grant, or operational timetable read path changed.


## 131. Publication versus teacher-assignment revocation mutex interleaving (2026-12-16)

- Extended `backend/internal/repository/timetable_publication_leave_concurrency_integration_test.go` with a second PostgreSQL integration case.
- The test creates a valid future-dated teacher-subject assignment with no linked timetable entry, then races its revocation against publication of an empty Monday school-default candidate.
- A barrier connection holds the exact school schedule mutex; both supported repository writes must be observed waiting on that mutex before release. Both operations must commit, the assignment must have a non-null `revoked_at`, and the timetable version must be `published`.
- This covers the independent lifecycle interleaving without bypassing assignment's own linked-entry/future-cover constraints.
- **Not run:** source coverage added, but PostgreSQL execution and `go vet` remain pending.
- No runtime code, migrations, persistent DB, role/grant, or operational timetable read path changed.

## 2026-12-16 — Publication/assignment end interleaving coverage added

- Extended `timetable_publication_leave_concurrency_integration_test.go` with a deterministic PostgreSQL barrier test for `EndTeacherSubjectAssignment` racing timetable publication. Both transactions must be observed waiting on the exact shared school schedule mutex before release; afterward the assignment must retain history with the expected inclusive `effective_to` date and the independent empty candidate must be published.
- This complements the leave-approval and assignment-revocation races. It covers the non-resolution end path with no linked timetable entries; linked-entry removal/reassignment remains a separate transactional path guarded by the same mutex and requires its own focused scenario if later risk review warrants it.
- Test source commits: `69fa875876a114f57c97f1723b3cd5b93ba3d9ac` and assertion correction `1338454e148e5df66b8658a027a4b70b41670d0e`. **NOT YET EXECUTED**; no test pass is claimed. Exact-head PostgreSQL integration and `go vet` remain pending.
- No migration, persistent database, role, grant, deployment setting, or operational timetable read path changed.

## 2026-12-16 — Linked assignment-end resolution vs publication

- Added `TestTimetablePublicationAndTeacherAssignmentEndResolutionShareSchoolScheduleMutexPostgresIntegration` in `timetable_publication_leave_concurrency_integration_test.go`. It seeds a legacy operational timetable entry linked to a teacher assignment, races publication of an empty school-default candidate against `EndTeacherSubjectAssignmentWithResolutions` removing that entry, and waits until both transactions are queued on the same school schedule mutex before release.
- The final assertions require the recurring entry to be removed, the assignment to retain its inclusive school-local end date, and the candidate version to be published. This extends the no-linked-entry end race with a linked-entry transactional resolution scenario.
- **Source added, NOT EXECUTED.** PostgreSQL integration and `go vet` remain pending; no test pass is claimed. No migration, persistent DB, role/grant, deployment setting, or operational read path changed.

- Follow-up fixture review found the first linked-resolution test draft reused the leave fixture's planned 2027 academic year while requiring an assignment end date of school-local today. Corrected the test to create its own active academic year spanning today and the future publication date; all section, period, assignment, entry and candidate rows now reference that dedicated year. This was a test-fixture validity correction, not a product-code change. Still **NOT EXECUTED**.


## 132. Linked assignment-end resolution fixture and legacy-before-state review (2026-12-16)

- Confirmed the impact loader represents a section with no prior publication as legacy before-state (`version_id=0`) and separately loads legacy `timetable_entries`; the empty school-default candidate therefore identifies the linked weekly entry as detached on the next Monday. The impact loader rechecks that entry's assignment eligibility and future operational cover blockers.
- The race test's assignment end-with-resolution path reassigns the linked legacy entry to a separate eligible teacher/assignment and ends the original assignment in one transaction. Publication and resolution both queue on the exact school-schedule mutex. Either serialized order is expected to succeed: publication first sees an eligible legacy assignment and no open cover blocker; replacement resolution first changes the linked entry's assignment before publication reloads its impact.
- Corrected the fixture to create an active academic year spanning school-local today and the next Monday, satisfying both the inclusive assignment-end rule and publication's academic-year bounds.
- Reviewed `waitForSchoolScheduleMutexWaiters`: it matches the exact two-key advisory-lock identity derived from `school-schedule-write:<school_id>` and counts only ungranted advisory locks. No helper change was indicated.
- **NOT EXECUTED:** this is source/fixture review, not runtime validation. Exact-head PostgreSQL integration and `go vet` remain pending.
- No runtime code, migration, persistent DB, role/grant, or operational timetable read-path change.


## 133. Publication versus linked assignment replacement resolution (2026-12-16)

- Extended `TestTimetablePublicationAndTeacherAssignmentEndResolutionShareSchoolScheduleMutexPostgresIntegration` to exercise the replacement branch of `EndTeacherSubjectAssignmentWithResolutions`, not only removal. The fixture creates a second active teaching principal with the system Teacher role and a matching active subject assignment.
- The linked legacy weekly entry is reassigned to that exact replacement teacher/assignment while the original assignment is ended. Publication of the empty school-default Monday candidate races on the same school-schedule mutex.
- The test requires both operations to queue before barrier release, then verifies the entry remains present and points to the replacement principal/assignment, the original assignment's inclusive end date is school-local today, and the candidate version is published.
- Existing assignment/substitution concurrency coverage separately exercises replacement-row locking and substitution creation ordering. This added scenario ties replacement resolution directly to publication's impact reload.
- Source commits `bab93f44` and `9a768da9`. **NOT EXECUTED:** PostgreSQL integration and `go vet` remain pending; no pass is claimed.
- No runtime product code, migration, persistent DB, role/grant, or operational timetable read-path change.


## 133. Linked assignment replacement resolution vs publication queue ordering (2026-12-16)

- The linked-entry assignment-end resolution race now waits until the assignment-resolution transaction is observably queued on the exact school schedule mutex before starting the publisher. The test then waits for both transactions before releasing the barrier.
- This establishes the intended assignment-resolution-first queue order. Previously, starting both goroutines and observing two waiters proved mutual exclusion but did not establish which writer was first in the lock queue.
- The assertions still require the linked legacy entry to be replaced, the ending assignment to retain its inclusive school-local end date, and the empty candidate publication to commit.
- **Validation pending:** source change only; PostgreSQL integration execution and go vet have not been run. The opposite publisher-first order remains a separate test gap; do not describe this single ordered interleaving as proof of both orders.
- No runtime code, migration, persistent DB, role/grant, or operational timetable read path changed.


## 134. Both linked assignment-resolution/publication lock orders (2026-12-16)

- The integration scenario is now parameterized and exposed as two independently executed PostgreSQL tests: assignment-resolution-first and publication-first.
- Each test holds the same school schedule mutex, starts the designated first writer, waits until exactly that writer is queued, starts the competing writer, then waits for both before releasing the barrier.
- Both orders assert the same committed final state: linked timetable entry points to the replacement teacher and assignment, the original assignment has the inclusive school-local end date, and the candidate version is published.
- This tests serialization under both queue orders; it does not establish that PostgreSQL integration execution has passed. Tests and go vet remain pending.
- No runtime code, migration, persistent DB, role/grant, or operational timetable read path changed.


## 2026-12-16 — Publication/assignment race fixture and cleanup review

- Reviewed both linked teacher-assignment-resolution/publication lock-order tests, their shared setup helper, the PostgreSQL lock-wait observer, and the underlying staff-leave/PostgreSQL integration fixtures.
- The first-writer observation is deterministic: only the designated operation is started before the one-waiter barrier; its competitor starts only after the shared school-schedule advisory lock is observed waiting. The second barrier observes both waiters before the session-level test barrier is released. The two test wrappers exercise both queue orders independently.
- The barrier connection is dedicated and session-scoped; normal completion explicitly unlocks it, while test-failure cleanup attempts the unlock before releasing the connection. The test context is bounded to 60 seconds and deliberately uses `context.WithoutCancel(fixture.ctx)` so fixture calendar values survive while the race gets its own timeout/cancellation lifecycle.
- Fixture creation is guarded by `newPostgresIntegrationRepository` requiring `DBName=school_management_test`. The helper intentionally retains minimal school/user/principal fixtures in that isolated database because system roles are immutable and audit rows can retain actor references; this is not a write to the user's `school_management` database. The race-specific academic, timetable, assignment and replacement-principal rows are unique test fixtures in that same dedicated database.
- Final-state assertions verify the linked entry remains present with the exact replacement teacher and assignment, the original assignment ends on school-local today, and the candidate version is published. No concrete cleanup, ordering or assertion defect was found in this source review.
- **NOT EXECUTED:** PostgreSQL integration tests and `go vet` remain pending; this checkpoint is source inspection only. No persistent database, migration, role, grant, runtime code or operational timetable read path changed.


## 2026-12-16 — Publication versus approved leave cancellation interleaving

- Added `TestTimetablePublicationAndApprovedStaffLeaveCancellationShareSchoolScheduleMutexPostgresIntegration` to `backend/internal/repository/timetable_publication_leave_concurrency_integration_test.go`.
- The test first approves a future-dated leave request, then holds the exact school-schedule advisory mutex while approved-leave cancellation and publication of an empty Monday school-default candidate start concurrently.
- Two independently executed cases now cover cancellation-first and publication-first queue order. Each starts the designated first writer, observes it waiting on the shared mutex, starts the competitor, and observes both waiters before barrier release. Both transactions must commit. Final-state checks require the leave request to be cancelled from its future start date, all linked leave-attendance projections to be removed, and the timetable candidate to be published.
- This closes the source-coverage gap for cancellation separately from the existing leave-approval interleaving; it does not introduce a publication blocker for date-specific leave.
- Source commits: `831fbbc9c0a0a23d244836b5d43af78529a862e4` and `138d9211f0e02341e7746006c7475460f03f3dd4`. **NOT EXECUTED:** PostgreSQL integration and `go vet` remain pending. No runtime code, migration, persistent database, role, grant or operational timetable read path changed.


## 2026-12-16 — Publication handler invalid-ID matrix completion

- Expanded `TestTimetablePublicationEndpointsRejectInvalidVersionPathBeforeService` so both preview and publish endpoints independently cover all three invalid path-ID classes: nonnumeric, zero and negative.
- Every case asserts HTTP 400 and verifies the publication service is not invoked. This complements the authenticated-middleware-scope and invalid-payload handler regressions; no handler production behavior changed.
- Source commit: `82bb0626ee6b37e2d5c924e7bbe23e84c3cf8fe6`. **NOT EXECUTED:** focused handler tests remain pending; do not infer a test pass from source changes.


## 2026-12-16 — Leave-cancellation race assertions made non-vacuous

- Strengthened the shared cancellation/publication race helper with a precondition that approval created exactly one attendance projection for the future one-day leave before the mutex race begins.
- After both writers commit, the test now verifies the projection is gone and checks the corresponding leave-cancellation and projection-removal audit events. This prevents the zero-projection assertion from passing if the setup had never created a projection.
- Source commit: `c6171df974b9e7f726b68ae9ee111414173d960d`. **NOT EXECUTED:** PostgreSQL integration tests remain pending; this is source-level assertion strengthening, not runtime validation. No production code, migration, persistent DB, role, grant or operational timetable read path changed.


## 2026-12-16 — Publication race dates follow the school-local calendar

- Replaced the publication-vs-leave approval, assignment revocation/end, and approved-leave cancellation tests' fixed `2027-01-04` date with a shared helper that reads the fixture academic-year bounds and chooses the next strictly future Monday in `Asia/Kolkata`.
- Assignment start/end dates and leave/publication effective dates now derive from the same calendar date, avoiding a mismatch and preventing these cases from becoming backdated after the first Monday of the year.
- The shared leave integration fixture and its broader workflow/holiday tests still intentionally use the 2027 academic-year/date dataset. That separate fixture-wide expiry remains a known future maintenance item; this change does not claim to make the entire leave integration suite year-agnostic.
- Source commits: `f7439852`, `5cd0d9b2`, `c3f7ce49`, `dc41f7af`. **NOT EXECUTED:** PostgreSQL integration, focused Go tests and `go vet` remain pending; no runtime pass is claimed.
- No production code, migration, persistent database, role, grant or operational timetable read path changed.


## 2026-12-16 — Shared staff-leave integration fixture is year-independent

- Changed `newStaffLeaveIntegrationFixture` to create its academic year from January 1 through December 31 of the next school-local calendar year (`Asia/Kolkata`), rather than the fixed 2027 dates.
- Converted workflow validation, reporting, holiday CRUD/range, and audit-rollback test dates to shared fixture-year helpers. Relative leave-request dates are now anchored inside that fixture academic year instead of using the wall-clock year. Invalid-date cases remain deliberately invalid; the separate academic-year identity/range test creates its second year relative to the fixture year.
- The publication/leave/assignment race tests already derive the next future Monday from the fixture academic-year bounds, so their effective dates now remain aligned with this dynamic fixture.
- Source commits: `510edca8`, `0cee73a0`, `f6a69373`, `93c62936`, `dd7d64ab`. Source inspection confirms no hard-coded ISO calendar year or wall-clock-relative request offset remains in this workflow test file.
- **NOT EXECUTED:** focused Go tests, PostgreSQL integration, and `go vet` remain pending. This is source-level maintenance only; no runtime test pass is claimed.
- No production code, migration, persistent database, role, grant, or operational timetable read path changed.


## 2026-12-16 — Publication detachment integration fixture uses school-local dates

- Removed the isolated 2026–2027 academic-year fixture and the fixed Monday `2027-01-04` from `timetable_publication_detachment_integration_test.go`.
- The test now resolves school-local today through the attendance calendar snapshot, chooses the next Monday as the effective date, and creates an active academic year spanning 30 days before today through 335 days after today. The original teacher assignment starts today; the substitute assignment starts on the selected Monday.
- Source commit: `63a87172a2b7e6e81b5edb739d81354eaa7a2e05`. Source inspection confirms no hard-coded ISO calendar dates remain in this test.
- **NOT EXECUTED:** the detachment PostgreSQL integration test, broader publication integration suite and `go vet` remain pending. No runtime code, migration, persistent database, role/grant or operational timetable read path changed.


## 2026-12-16 — Staff-leave fixture year is pinned per fixture instance

- Stored the computed school-local fixture year and its timezone location on `staffLeaveIntegrationFixture`; all workflow/holiday date helpers now derive from that immutable fixture instance rather than recalculating `time.Now()` on each call.
- This removes a New-Year-midnight race where a long-running test could create its academic year in one calendar year and later generate request/holiday dates in the next. Relative offsets and deliberately invalid date cases retain their prior semantics.
- Source commit: `9d2c6ae7a8b5b0564e6725fcec083bcd7ddadce1`. Source scan shows no old global date helper references, hard-coded ISO calendar dates, or wall-clock-relative request offsets in the workflow test file.
- **NOT EXECUTED:** focused Go/PostgreSQL integration and `go vet` remain pending; no test pass is claimed.


## 2026-12-16 — V129 direct-call authorization: execution-principal design

### Confirmed source boundary

- `AcademicRepository.PublishTimetableVersion` performs live `timetable.manage` authorization, locks the school timezone row, acquires the school schedule mutex, reloads impact, and calls V129 inside one transaction.
- `backend/cmd/api/main.go` currently creates one database pool via `database.Connect` and injects it into the academic repository and all other repositories. `backend/internal/config.Config` currently has only the shared `DB_USER` / `DB_PASSWORD` credentials.
- V129 is SECURITY DEFINER and checks that the supplied actor is an active user in the supplied school. It checks the schedule advisory mutex, but it cannot bind `p_actor_principal_id` to the authenticated middleware principal or independently reproduce the complete live RBAC evaluator.
- `school_runtime` currently has EXECUTE on V129. Therefore a caller holding only the shared runtime database credential can invoke the function with another active same-school principal ID if it can satisfy the remaining publication inputs and lock precondition. This is an actor-attribution / authorization boundary gap, not evidence that the supported HTTP handler currently skips RBAC.

### Preferred remediation for implementation planning

Use a dedicated database login for the publication transaction, separate from the general `school_runtime` login:

1. Create a non-shared login role such as `school_timetable_publisher` with its own secret. Grant it membership in `school_runtime` with privilege inheritance enabled and role switching disabled, so it can perform the existing runtime reads/writes needed by the complete publication transaction while retaining its own `current_user`.
2. Revoke V129 EXECUTE from `school_runtime` and grant it only to `school_timetable_publisher`; keep PUBLIC EXECUTE revoked and retain `school_owner` as function owner.
3. Add a separately configured publisher pool. Route the entire `PublishTimetableVersion` transaction—live authorization, timezone row lock, school mutex, impact reload, V129 call and commit—through that pool. Do not split impact validation and append across pools/connections.
4. Keep every other repository on the ordinary runtime pool. Fail closed when publisher credentials are absent; do not silently fall back to `school_runtime`.
5. Add role-membership/ACL integration assertions proving runtime cannot execute V129 or assume the publisher role, publisher can execute V129, and ordinary application paths still use the runtime pool. Add a direct-call negative regression using the runtime login and an authenticated publisher-path positive regression.

This design narrows the database credential that can cross the V129 boundary without attempting to duplicate the application's full dynamic RBAC semantics in SQL. It does not protect against compromise of the application process or theft of the dedicated publisher credential; that remains an explicit operational threat boundary.

### Safety / approval gate

- **DESIGN ONLY — NOT IMPLEMENTED.** Adding a login role, changing role membership/ACLs, adding a new secret, and changing pool routing are persistent security/operational changes. They require the database-role safety preflight and explicit approval before any migration, role/grant change, or deployment configuration change.
- Before approval, the next safe work is to prepare code/test changes behind an explicit publisher-pool dependency with fail-closed behavior and isolated test-role fixtures, without altering live role state. Do not grant V129 back to `school_runtime` as a compatibility fallback.
- No migration, role, grant, secret, runtime pool, or production database changed during this review.


## 2026-12-16 — V129 publisher-pool implementation seams

A second source pass identified the narrowest application wiring boundary; this remains planning only.

### Exact code seams

- `backend/internal/database/connection.go`: `database.Connect(ctx, cfg)` validates the ordinary DB config, creates a pgx pool, and pings it. A future publisher connector should reuse this connection construction while accepting a distinct, fully validated credential set; avoid duplicating divergent SSL/host/database handling.
- `backend/internal/config/config.go`: `Config` currently exposes only `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`, and `DB_SSLMODE`. Publisher login settings must be a complete separate set or a clearly defined inheritance model. For a security boundary, explicit publisher username/password should be mandatory; host/port/database/SSL may inherit the already validated common endpoint. Partial credential configuration must be rejected.
- `backend/cmd/api/main.go`: the ordinary pool is opened once and closed with `defer db.Close()`; `NewAcademicRepository(db)` is constructed at line 645 and shared by academic, guardian, attendance, timetable, and staff-substitution services. The future publisher pool should be opened once, closed on every startup/error/shutdown path, and injected only into the publication writer dependency. Do not move all academic reads/writes to the elevated publisher identity.
- `backend/internal/repository/timetable_publication_writer.go`: `PublishTimetableVersion` currently begins its transaction from `r.db`; the same transaction then performs live authorization, timezone lock, schedule mutex, version lookup, impact reload, V129 call and commit. This is the single transaction boundary that must begin on the dedicated publisher pool. The nested `NewAcademicRepository(tx)` used for impact loading must continue to use that exact transaction, not open a second pool/connection.

### Constructor and fail-closed requirements

- Preserve the ordinary repository DB for all non-publication methods.
- Add an explicit publication DB dependency; do not default it to the ordinary DB in production or tests. A nil publication dependency must make publication fail closed before beginning a transaction.
- Avoid a variadic constructor or a silent fallback, because either makes it too easy for an old call site to keep publication running through the runtime credential after the ACL is tightened.
- Update publication integration fixtures to pass their explicitly provisioned test publisher connection. Unit tests that do not exercise publication should not need publisher credentials.
- API startup should fail clearly if the dedicated publisher credentials are missing/partial or the publisher connection cannot be established. This is intentionally a deployment prerequisite once V129 EXECUTE is revoked from runtime; no compatibility fallback is safe.

### Additional acceptance tests

1. Config tests: missing both publisher credentials, username-only, password-only, whitespace-only, valid explicit pair; common endpoint inheritance and SSL validation.
2. Connector tests: publisher pool receives the publisher login and same endpoint/SSL settings; connection ping failure closes the pool.
3. Main wiring tests/review: both pools close on shutdown; all existing repositories remain on runtime pool; only publication repository dependency receives publisher pool.
4. Repository test: publication dependency absent returns a stable configuration error and does not call Begin on the runtime DB.
5. Transaction identity test: authorization, timezone row lock, school mutex, impact reload and V129 execute all run through one publisher transaction/connection.
6. Database ACL integration: assert `has_function_privilege('school_runtime', ...)` is false and the dedicated publisher login is true; assert publisher cannot `SET ROLE school_runtime` if membership is deliberately configured NOSET; assert publisher inherits only the runtime object privileges required for publication.
7. Runtime direct-call regression: connect as runtime, acquire the documented schedule lock and attempt V129; expect permission denied regardless of caller-supplied active principal ID.

### Important role-membership detail

The proposed publisher login must inherit the runtime object's ordinary table/schema privileges without being able to `SET ROLE school_runtime`. Use explicit PostgreSQL role-membership options and verify them on the project's PostgreSQL 18 target; do not assume defaults. Confirm the role's inherited privilege behavior and `SET ROLE` denial in an integration test before any production grant change.

**No code/config/migration/role changes made in this pass.** The next implementation batch is blocked on the explicit database-role/credential change approval already recorded above; safe source work can continue by designing isolated role fixtures and reviewing every publication test constructor.


## 2026-12-16 — Publisher dependency call-site inventory

A focused source pass enumerated the publication transaction and every publication integration-test caller on the current branch head.

- Production transaction boundary: `AcademicRepository.PublishTimetableVersion` in `backend/internal/repository/timetable_publication_writer.go` begins from `r.db`. Its live RBAC check, timezone-row lock, school-schedule mutex, version lookup, impact reload, V129 call and commit all use that one transaction. The impact loader is constructed as `NewAcademicRepository(tx)`; retain this same-transaction behavior when separating the publisher connection.
- Production wiring: `backend/cmd/api/main.go` currently constructs one `AcademicRepository(db)` shared by Academic, Guardian, Attendance, Timetable and Staff Substitution services. Only the publication writer should receive the dedicated connection; all other repository operations must continue using the ordinary runtime pool.
- Direct publication integration callers are in `timetable_publication_detachment_integration_test.go` (2 calls), `timetable_publication_impact_loader_integration_test.go` (6 calls), and `timetable_publication_leave_concurrency_integration_test.go` (5 calls). Each currently constructs its repository with `fixture.pool`; each publication-capable fixture must explicitly provide a separate publisher connection once the role boundary is implemented.
- `timetable_publication_resolver_integration_test.go` and `timetable_publication_uniqueness_integration_test.go` construct ordinary academic repositories but do not call the publication writer; they should remain runtime-only. `timetable_publication_race_integration_test.go` contains shared PostgreSQL lock-wait observers, not publication repository construction.
- The shared fixture is `newStaffLeaveIntegrationFixture` in `staff_leave_workflow_v59_integration_test.go`; it currently exposes one `*pgxpool.Pool` and creates it through the isolated `newPostgresIntegrationRepository` guard. A publisher-capable extension must provision/connect the second login only in the disposable integration database and must not reuse the user's `school_management` database.

**Implementation remains gated.** No config, pool, constructor, test fixture, role, ACL, migration or production code was changed. Publisher credentials and runtime V129 EXECUTE revocation remain an explicit deployment/security approval prerequisite. The next safe step is to specify the disposable PostgreSQL role fixture and the exact transaction-identity/ACL assertions before any implementation or execution.


### Disposable publisher-role integration fixture — safety refinement (2026-12-16)

PostgreSQL roles are cluster-wide objects, not database-scoped objects. A test that connects to school_management_test can still create or drop login roles that affect every database in the same PostgreSQL cluster. Therefore the integration suite must not automatically CREATE ROLE, ALTER ROLE, GRANT membership, or DROP ROLE merely because its target database name is school_management_test. This would not be safely isolated from school_management when both databases share a cluster.

Use a dedicated disposable PostgreSQL instance/cluster for role-provisioning and ACL integration. Provision the two login identities before test execution using an explicit operator-controlled setup step; the tests themselves only connect and assert. Do not have test cleanup drop cluster-wide roles. The privileged fixture/setup login must be distinct from both application logins.

Suggested opt-in environment contract, following the existing restricted-runtime test pattern:
- RUN_POSTGRES_INTEGRATION_TESTS=1 and DB_NAME=school_management_test remain mandatory.
- STAFF_SUBSTITUTION_RUNTIME_DB_USER / STAFF_SUBSTITUTION_RUNTIME_DB_PASSWORD identify the runtime login.
- TIMETABLE_PUBLISHER_DB_USER / TIMETABLE_PUBLISHER_DB_PASSWORD identify the publisher login.
- Require both usernames to be exactly the intended role identities (school_runtime and school_timetable_publisher) and reject empty/whitespace credentials. Do not print passwords or connection URLs.
- The runtime and publisher connections must use the same host, port, database and SSL mode as the privileged setup pool, but distinct login credentials. Verify session_user and current_user on both connections before assertions.

Role/ACL assertions should be read-only: runtime has no EXECUTE on the exact V129 function signature; publisher has EXECUTE; publisher is a member of school_runtime with INHERIT=true and SET=false; publisher is not a member of school_owner; runtime cannot SET ROLE school_timetable_publisher; publisher cannot SET ROLE school_runtime; neither application login owns application objects or has elevated cluster attributes. Also verify publisher inherits the ordinary table/schema privileges needed by the V129 transaction. Use pg_has_role membership options / pg_auth_members inspection on the PostgreSQL 18 target rather than assuming defaults.

Behavioral proofs: (1) as runtime, attempt the direct V129 call with a valid active fixture actor and expect SQLSTATE 42501; (2) as publisher, run the repository publication path with a valid fixture and prove it commits; (3) on the publication transaction, record session_user/current_user and backend PID at authorization/lock/impact/function stages through a test seam or transaction-local instrumentation, proving all stages share the publisher connection and no nested pool checkout occurred. All fixture row writes remain on the privileged setup connection; test-created rows use the existing disposable test database and cleanup/retention rules.

This is a test-environment safety refinement only. No role provisioning, ACL mutation, migration, application code, or production database operation was performed. A disposable database name alone is insufficient isolation for cluster-wide role DDL.


### 2026-12-16 — Concrete repository and API startup wiring design (source review)

A further focused read of `TimetableService`, `AcademicRepository` and `run()` resolves the least-disruptive injection seam:

1. Keep `TimetableService` and its publication interface unchanged. It currently receives the same `AcademicRepository` used by Academic, Guardian, Attendance and Staff Substitution services; publication is dispatched through the repository interface at `timetable_service.go`.
2. Extend `AcademicRepository` with a distinct publication-writer DB dependency while retaining `db` as the ordinary runtime dependency. Preserve `NewAcademicRepository(db)` for runtime-only callers and existing tests; add an explicit constructor such as `NewAcademicRepositoryWithPublicationDB(runtimeDB, publisherDB)` for production and publication-capable fixtures. The new constructor must reject nil dependencies or produce a repository whose publication method fails closed; never fall back to `db` when the publisher dependency is absent.
3. `PublishTimetableVersion` must begin its transaction from the publication DB dependency. Authorization, timezone lock, school schedule mutex, version lookup, impact reload, V129 function call and commit all stay on that transaction. The nested `NewAcademicRepository(tx)` is correct because its transaction is the publication transaction; do not acquire another pool connection for impact reload. Preview (`LoadTimetablePublicationImpactForVersion`) remains on ordinary runtime DB because it is read-only and does not call V129.
4. In `cmd/api/main.go`, keep all existing repositories and the shared Academic/Guardian/Attendance/Staff Substitution paths on the runtime pool. Construct only the AcademicRepository used by TimetableService with both dependencies, or provide a narrowly scoped publication writer to that repository. This avoids moving ordinary timetable editing, reads or unrelated services to the publisher identity.
5. Startup order: validate complete runtime DB config and complete publisher user/password pair before opening either pool; connect runtime; register its close immediately; connect publisher using the same host/port/database/SSL endpoint but its dedicated username/password; register publisher close immediately. If publisher connect fails, return a clear startup error and runtime closes via defer. If later service/router/listener initialization fails, both pools close. Do not log DSNs or passwords. No runtime-pool fallback is permitted.
6. Config contract: publisher credentials are an all-or-nothing pair (`TIMETABLE_PUBLISHER_DB_USER`, `TIMETABLE_PUBLISHER_DB_PASSWORD`); no implicit default to DB_USER/DB_PASSWORD. Validate exact expected login identity `school_timetable_publisher` at startup, so a typo cannot silently connect with a broad role. Endpoint/database/SSL settings are inherited from the validated common DB config, not independently overrideable. The dedicated publisher connector should reuse `database.Connect` connection mechanics with only credentials replaced; do not duplicate SSL/URL policy.
7. Lifecycle test seam: factor a small constructor/wiring function that accepts already-connected runtime and publisher pools and returns the service repositories. Unit tests can prove identity assignment without opening sockets. Add startup tests with injectable connector to assert validation occurs before connection, runtime is closed when publisher connect fails, both pools close on later startup failure, and the ordinary repositories never receive publisher DB.

**Implementation boundary remains unchanged:** this is a source-level design only. No publisher config, connector, repository field/constructor, API wiring, role, ACL, migration, secret or DB change has been made. Do not enable this wiring until deployment has provisioned the dedicated login and the runtime V129 EXECUTE revocation / publisher EXECUTE ACL are reviewed and approved; otherwise production startup would intentionally fail closed.


### 2026-12-16 — Publisher credential validation and explicit-identity connector groundwork

Implemented limited, inactive groundwork:

- `Config` now loads `TIMETABLE_PUBLISHER_DB_USER` and `TIMETABLE_PUBLISHER_DB_PASSWORD` without defaults.
- `ValidateTimetablePublisherDatabase` accepts both unset (pre-rollout), rejects partial pairs and blank passwords, and accepts only the exact login name `school_timetable_publisher` when configured.
- `database.Connect` now delegates to `ConnectAs`; `ConnectAs` validates the common database endpoint and requires explicit nonblank credentials. It never substitutes runtime credentials when the supplied identity is empty. Both paths preserve the existing SSL and endpoint construction and pool ping/cleanup behavior.
- Config tests cover unset pre-rollout state, valid pair, missing partner, wrong identity, blank password and environment loading.

**Important rollout boundary:** `ConnectAs` is not wired into API startup; `ValidateTimetablePublisherDatabase` is not yet called by `run()`. No second pool is opened, no production behavior or credentials are changed, and no role/ACL/migration/DB operation occurs. This is intentionally groundwork only until deployment provisioning and V129 ACL review are approved. Tests have been authored but NOT EXECUTED in this environment.

## 115. Canonical assertion delimiter and predecessor distinction regression coverage (2026-12-16)

- Added focused Go test source proving the length-prefixed UTF-8 reason field preserves embedded colon, newline and non-ASCII text without changing field boundaries.
- The same regression asserts that a NULL expected predecessor and a positive predecessor produce different canonical payload bytes.
- This is contract-level source coverage only. It does not establish Go/PostgreSQL byte parity until an independent SQL reconstruction test exists, and it does not enable the assertion in the publication writer.
- Tests NOT EXECUTED; no formatting, compiler or PostgreSQL result is claimed. No SQL, migration, extension, role, grant, secret, API startup or production database changed.
- Source commit: `bb455adbc034b741b0f7aab4f8510ff40a99a11f`.

## 116. PostgreSQL DATE year-zero parity hardening (2026-12-16)

- Source review found that Go's date parser can accept `0000-01-01`, while PostgreSQL `DATE` has no year zero. The assertion canonicalizer now rejects year-zero dates before signing so the Go accepted domain cannot contain a date PostgreSQL cannot represent identically.
- Added focused regression-test source for this boundary.
- Tests NOT EXECUTED; no compiler, formatter or database result is claimed. No SQL, migration, extension, role, grant, secret, API wiring or production database changed.
- Source commits: `11ed06a8bd342d4cd9034a9a609053e9461980b3`, `97855fbb69a909202df3bee59d733e3ff66aafe9`.

## 117. Transactional assertion nonce replay contract (2026-12-16)

- The assertion nonce is 32 cryptographically random bytes. The verifier must decode the canonical 64-character lowercase hex nonce into exactly 32 bytes before replay handling; reject uppercase, malformed hex, wrong length and all-zero values. The Go generator never emits all-zero by design, and the canonicalizer rejects it.
- Replay identity must be the raw nonce bytes in a database-wide protected unique key, not a caller-chosen actor/school tuple and not merely a hash of the signature. Do not scope uniqueness by key ID: key rotation must not make an already-used nonce reusable.
- The SECURITY DEFINER verifier must first validate key ID, MAC, exact reconstructed arguments and the strict issued-at window; only then attempt one INSERT into the protected replay ledger. A unique violation is a replay rejection. No application role receives direct SELECT/INSERT/UPDATE/DELETE or TRUNCATE on this ledger.
- The nonce INSERT and V129 publication append/status/audit writes must be in the same PostgreSQL transaction. If any later operation fails or the transaction rolls back, the nonce insert rolls back too; a retry must use a newly generated nonce. If publication commits, the nonce remains consumed.
- Concurrent reuse is serialized by the unique index: at most one transaction can consume a given nonce. The losing transaction must fail closed and must not continue to V129 writes. Do not implement a separate check-then-insert query; it is racy.
- Retention must exceed the maximum accepted assertion lifetime plus maximum permitted clock skew and deployment/replication safety margin. Because an expired assertion is rejected before ledger insertion, rows older than that horizon can be purged in bounded batches by an owner-controlled maintenance path. Never delete a nonce while its assertion could still pass the verifier's age policy.
- Key rotation does not reset replay state. Old key IDs may remain verify-only during a bounded overlap, but nonce uniqueness remains global. Revoked key IDs are rejected before nonce insertion.
- Required PostgreSQL tests: same nonce/same payload concurrent race (one succeeds); same nonce/different payload (both cannot authorize; at most one consumes); committed assertion replay rejected; publication failure/rollback leaves no committed nonce; retry with fresh nonce succeeds; expired assertion rejected even after ledger cleanup; key rotation does not permit reuse; application roles cannot inspect or mutate ledger.
- This is a design contract only. No replay table, verifier, key store, SQL, migration, grants or deployment secret has been created or changed. It remains blocked on deployment confirmation of a supported DB-side HMAC primitive and trusted extension schema/ACL model.

## 118. Assertion key lifecycle, rotation and verifier policy (2026-12-16)

### Key registry contract

- Treat key ID as an immutable identifier for one 256-bit-or-stronger random HMAC secret. Never reuse an ID for different key bytes, even after revocation; never update secret bytes in place under an existing ID.
- The protected database key registry should contain only the minimum verifier metadata: key ID, secret bytes, lifecycle state, activation timestamp and optional verification-expiry timestamp. Secret bytes must be readable only by the owner-controlled verifier; ordinary application roles receive no table privileges. No key bytes in migration literals, source, logs, error text, telemetry or audit payloads.
- Lifecycle states are exactly: `staged` (not accepted), `active` (the only state the API may use to sign and the verifier may accept), `verify_only` (API must not sign; verifier may accept until its explicit expiry), and `revoked` (never accepted). Enforce at most one active key in the registry. Unknown states and duplicate IDs fail closed.
- The API secret store must expose the active key ID and bytes as one atomic versioned secret. API startup/readiness must fail closed if the configured key ID is absent, malformed, revoked, mismatched with the DB registry, or key bytes are shorter than 32 bytes. Do not silently fall back to an older key.

### Planned rotation sequence

1. Generate a new independent 256-bit-or-stronger random secret and a never-before-used key ID in the approved secret-management system.
2. Provision the matching DB registry entry as `staged` through an owner-controlled deployment operation. Verify exact ID and secret fingerprint out of band without displaying or logging the secret.
3. Atomically activate the new DB key and move the former active key to `verify_only`; then publish the matching API secret version and reload/restart API instances. This order ensures the verifier knows the new key before any API signs with it. The deployment controller must prevent a mixed API fleet from signing with a key not yet active in DB.
4. Confirm all API instances report the new key ID (never the secret), then retain the former key as verify-only for the approved in-flight request and rollback window. Proposed initial verifier policy for review: maximum assertion age 60 seconds, future clock skew 5 seconds, and a 10-minute verify-only overlap. These are policy proposals, not current enforced settings; deployment must validate clock synchronization, transaction duration, rollout and rollback bounds before approval.
5. After the overlap and maximum in-flight transaction duration have elapsed, mark the former key `revoked`, then remove its secret bytes only under the approved retention/incident policy. Keep the immutable key ID and non-secret lifecycle audit record so it cannot be accidentally reused.
6. If compromise is suspected, revoke the affected key in the DB verifier registry immediately, stop API signing with it, deploy a fresh key using the staged/active sequence, and investigate. Emergency revocation intentionally invalidates in-flight assertions under that key; do not preserve a compromised key merely to avoid transient publication failures.

### Verifier time and failure policy

- Evaluate assertion age using database time, not an API-provided comparison result. Reject issue times more than the configured future-skew allowance ahead of DB time, and reject assertions older than the configured maximum age. Use UTC Unix seconds as already specified in the canonical payload.
- Require database and API hosts to have monitored clock synchronization. The API timestamp is signed, but a signature does not make a bad clock trustworthy. Alert on clock drift and fail closed when the deployment cannot meet the approved skew budget.
- The verifier accepts only `active` or unexpired `verify_only` keys; `staged`, `revoked`, expired verify-only and unknown IDs fail closed before nonce insertion.
- Key registry changes, activation, rotation, revocation and verifier failures need owner-controlled audit records containing key ID and outcome only—never key bytes, MAC, or complete assertion payload.
- Rotation must not truncate or partition away replay protection. Nonce uniqueness remains global across all key IDs and lifecycle states.

### Rollback and acceptance gates

- A normal rollout rollback may restore the previous API version only while its signing key remains verify-only and the DB verifier still accepts it. Never reactivate an old key ID with changed bytes. If a key was revoked for compromise, rollback must use a newly provisioned key, not the compromised one.
- Acceptance tests must cover staged-key rejection, active-key acceptance, verify-only acceptance before expiry, verify-only rejection after expiry, revoked/unknown-key rejection, single-active-key enforcement, key-ID immutability, mismatched API/DB secret detection, clock-boundary cases, rolling-deployment overlap, emergency revocation, and retry after a fresh-key re-sign.
- Proposed 60-second age / 5-second skew / 10-minute overlap values require deployment-owner approval. No key registry, secret, verifier, rotation automation, SQL, migration, grant or database object was created or changed in this design review.

## 119. Transaction-local assertion transport and verifier boundary (2026-12-16)

- Use a fixed, versioned set of transaction-local custom settings on the exact publisher transaction; do not pass a caller-provided JSON document as the authority and do not put the signing key in any setting. Proposed names: `sms.timetable_publish.key_id`, `sms.timetable_publish.actor_id`, `sms.timetable_publish.school_id`, `sms.timetable_publish.issued_at`, `sms.timetable_publish.nonce_hex`, and `sms.timetable_publish.mac_hex`.
- Set each value with parameterized `SELECT set_config($1,$2,true)` (or fixed literal setting names with bound values) on the already-open transaction. The third argument must be `true` (transaction-local). Never use session-level settings, pool-level configuration, a second connection, or SQL string interpolation. The API supplies only metadata and MAC; V129's actual function arguments remain the source of truth for academic year, timetable version, effective date, reason and expected predecessor.
- The verifier must read each setting with `current_setting(name,true)`, reject missing/empty/oversized/malformed values, and parse IDs/timestamp as canonical positive/base-10 values with no signs, whitespace or leading zeroes (issued_at may be zero only if the approved clock policy permits it; otherwise reject). Parse nonce as exactly 64 lowercase hex chars and MAC as exactly 64 lowercase hex chars. Never include setting values or MAC in error messages.
- The verifier reconstructs the exact 13-field canonical byte stream from the authenticated metadata settings plus the actual V129 arguments, including the fixed operation/permission constants and explicit NULL predecessor marker. It must compare actor/school settings with the actor/school V129 arguments, and bind academic-year/version/date/reason/predecessor directly from the function call. The database must independently enforce reason normalization and UTF-8 octet length before constructing the bytes.
- The database verifier, not Go, is responsible for cryptographic verification. Hex-decode the MAC to exactly 32 bytes, retrieve the key by immutable key ID from the protected registry, and use the approved DB-side HMAC primitive. Compare MAC bytes with a constant-time primitive provided by that trusted implementation; do not implement comparison with ordinary SQL equality or early-exit byte loops. If the chosen PostgreSQL extension does not document a constant-time compare, the design is not accepted until a trusted constant-time verifier is provided.
- A custom GUC is untrusted transport, not proof: any SQL caller may set it. Security comes only from the protected key, exact reconstruction, freshness policy, one-time nonce insert and the fact that V129 invokes the verifier before writes. The verifier must not trust a payload or signature merely because it came from the publisher connection.
- Bound all setting sizes before decoding to prevent memory/CPU abuse. Reject unknown assertion format/version, unknown settings, malformed encodings, invalid actor/school IDs, missing key, invalid lifecycle state, clock-window violation, payload mismatch, duplicate nonce and all crypto errors with a single safe authorization failure class; preserve detailed diagnostics only in protected server-side audit metadata without secrets.
- Do not grant application roles direct EXECUTE on a general-purpose verifier that accepts arbitrary payload/key/operation parameters. Prefer a private helper callable only by the V129 owner-controlled function; V129 must perform verification using its own actual arguments. Revoke PUBLIC execute and pin a trusted search_path on every SECURITY DEFINER function.
- This transport layout is a proposed interface contract, not implementation. It still depends on an approved DB HMAC primitive and deployment-owned key provisioning. No custom GUC, verifier function, SQL, migration, grants, secret or database object was changed.

## 120. Verifier failure semantics, error mapping and observability (2026-12-16)

### Database failure contract

- The verifier must fail closed before V129's first INSERT/UPDATE/DELETE. A verifier error must abort the statement and leave publication rows, timetable-version status, audit rows and replay ledger unchanged.
- Return one stable, non-secret authorization-failure SQLSTATE for all assertion validation failures (missing/malformed settings, unknown/revoked key, MAC mismatch, argument mismatch, invalid time window and replay). Do not expose which check failed, key existence, expected values, MAC bytes, nonce, canonical payload or secret metadata in SQL error text/detail/hint.
- Keep infrastructure failures distinguishable from invalid assertions only in protected server diagnostics: unavailable HMAC primitive, inaccessible key registry, unexpected extension error or replay-ledger storage failure must abort publication too. Never downgrade any such failure to "verification skipped" or a weaker digest.
- Do not use a generic unique-violation path for replay if the application currently translates SQLSTATE 23505 into timetable slot/publication conflicts. Catch only the replay ledger's exact unique constraint inside the verifier and re-raise the stable authorization-failure SQLSTATE; do not catch unrelated unique violations from V129.
- The Go publication writer currently maps known publication-chain unique constraints and serialization failures to `ErrTimetablePublicationConflict`, while other database errors pass through `timetableWriteError`. Before verifier activation, define and test one explicit mapping from the verifier-only SQLSTATE to a non-retryable authorization/security error; do not map it to a timetable conflict, invalid user input or a retryable error. The HTTP layer must not return internal verifier diagnostics.
- A replay rejection must not trigger an automatic retry with the same assertion. If a higher layer retries an otherwise safe transaction after a transient database failure, it must obtain a fresh nonce and sign a fresh assertion after rechecking live permission and rebuilding the publication plan.

### Transaction and failure invariants

- The verifier runs exactly once per V129 invocation and before all publication writes. It must not commit, open a second transaction, change isolation level, or swallow exceptions.
- Any verifier or ledger failure aborts the entire caller transaction. The API must treat an uncertain commit outcome as indeterminate and resolve it by reading the publication ledger; it must not blindly replay the same assertion.
- The replay ledger must not emit notifications, external messages or non-transactional side effects on insert. Its only effect is the transactional unique claim.
- Never log raw custom-GUC values, assertion payload, MAC, nonce or key bytes. Protected diagnostics may record a fixed reason code, key ID (non-secret), database transaction ID and outcome. Application telemetry may record only coarse outcome classes and latency; avoid actor/school IDs and nonce/key values as metric labels.
- Tests must assert no publication/status/audit side effects for every verifier rejection, no committed replay row after rollback, one committed replay row after successful publication, and no leakage of secret-bearing values in SQL errors, API responses or logs.

### Application error mapping acceptance

- Add a dedicated repository sentinel for verifier authorization failure and map only the verifier's dedicated SQLSTATE to it. Handler tests must prove the HTTP response is a generic authorization failure with no database detail; do not convert the failure into a 500 conflict or expose SQL text.
- Test that unrelated SQLSTATE 42501 permission errors, known publication unique constraints, serialization failures and ordinary validation errors retain their existing mappings. The verifier-specific code must not broaden existing error handling.

This is a design contract only. No SQLSTATE, sentinel, verifier, logging, metrics, migration or database object was added or changed.

## 121. Dedicated verifier SQLSTATE and application boundary (2026-12-16)

- Reserved PostgreSQL user-defined SQLSTATE `PZ001` exclusively for a rejected timetable-publication authorization assertion. Keep it distinct from serialization (`40001`), uniqueness (`23505`), permission (`42501`) and validation errors. The eventual verifier must use this code only for invalid/missing/replayed assertions; unexpected HMAC/key-registry/replay-storage infrastructure failures must remain fail-closed and operationally diagnosable without exposing secret data.
- Added repository sentinel `ErrTimetablePublicationAuthorization` and a narrow `PZ001` mapping in `timetablePublicationWriteError`. Existing serialization and known publication-chain unique-constraint mappings remain unchanged; generic `23514` still follows the existing invalid-input mapping.
- Added handler mapping to HTTP 403 with a fixed generic code/message. The handler does not accept or render the underlying database error. Added repository test source for dedicated SQLSTATE mapping and preservation of existing conflict/validation mappings, plus handler test source asserting the generic response contains no verifier detail.
- These are source changes only; tests NOT EXECUTED and gofmt/compiler not run. No verifier emits `PZ001` yet, no SQL/migration/key/ledger change was made, and publication remains on the existing path. Do not interpret the reserved code as evidence that assertion verification is active.

## 122. SECURITY DEFINER verifier ownership, namespace and ACL contract (2026-12-16)

### Source facts confirmed against V129

- `backend/migrations/000129_publish_timetable_version.up.sql` creates `public.publish_timetable_version(...)` as `SECURITY DEFINER`, sets owner to `school_owner`, pins `search_path` to `pg_catalog, public`, revokes PUBLIC EXECUTE, and conditionally grants EXECUTE to `school_runtime`.
- V129's table and readiness-function references are schema-qualified with `public.`; built-in functions/operators resolve from `pg_catalog`. Therefore the `public` entry in V129's search path is not needed by the reviewed function body. This is a source-level observation, not proof of live schema ACLs.
- V129 checks `current_user = 'school_owner'` during migration execution, then the deployed SECURITY DEFINER function runs with its owner identity. That check is a deployment/DDL ownership assertion only; it is not actor provenance and must not be reused as proof of authenticated HTTP identity.
- The migration itself does not prove that PUBLIC/application roles lack CREATE on schema `public`, that `school_owner` is NOLOGIN/NOSUPERUSER/NOCREATEROLE, or that no application role can `SET ROLE school_owner`. Those must be checked on a disposable cluster and in deployment preflight.

### Required namespace design

- Do not put the private verifier, key registry or replay ledger in `public`. Provision a dedicated owner-controlled schema (proposed name: `sms_security`) owned by `school_owner`, with no CREATE/USAGE for PUBLIC, `school_runtime`, publisher login, or other application logins. Grant only the minimum schema USAGE required to the SECURITY DEFINER owner; do not grant application roles schema access.
- The verifier helper should be a private, schema-qualified function called only by V129. Prefer SECURITY INVOKER under V129's already-established `school_owner` execution context, avoiding another definer boundary. If implementation requires SECURITY DEFINER, its owner, fixed path and EXECUTE ACL need a separate review.
- The helper, key registry and replay ledger must be owned by `school_owner` (or a dedicated NOLOGIN owner with an explicitly reviewed membership model); application roles receive no direct SELECT/INSERT/UPDATE/DELETE/TRUNCATE/REFERENCES/TRIGGER privileges. No application login may be a member of the owner role or able to SET ROLE to it.
- Keep V129's path to `pg_catalog` only after the exact function body and dependency resolution are checked. Fully qualify every application object and every extension function. The private verifier is invoked as `sms_security.verify_timetable_publication_assertion(...)`; do not add an application-writable schema to any SECURITY DEFINER path.
- The HMAC extension must live in a deployment-approved, non-application-writable schema. Its function owner/schema and EXECUTE privileges must be checked explicitly. Do not assume `CREATE EXTENSION` in `public`, trust an extension merely because it is installed, or grant broad extension/schema privileges to runtime or publisher logins.
- Revoke PUBLIC EXECUTE on the verifier and all private helper functions. Do not grant verifier EXECUTE to runtime or publisher logins; the only caller should be the owner-controlled V129 function. Revoke PUBLIC and application schema CREATE, and assert no unexpected inherited grants or role memberships.

### Migration and verification gates

1. Fail migration closed unless `school_owner` exists with the reviewed NOLOGIN/non-superuser attributes, no runtime/publisher login can assume it, and schema `sms_security` is absent or already has the exact expected owner/ACL. Never silently repair production role memberships or schema ACLs from the migration.
2. Assert PUBLIC and application roles have no CREATE on the trusted schema and no direct privileges on key/replay tables or private functions. Inspect effective privileges and inherited role memberships, not only direct ACL text.
3. Assert V129 owner is `school_owner`, `prosecdef=true`, and `proconfig` contains exactly the approved fixed path; assert the verifier/helper owner and path, PUBLIC EXECUTE absence, no runtime/publisher direct EXECUTE, and only the intended owner-to-helper call path.
4. Pin extension functions by schema qualification and test their availability/privileges under the actual SECURITY DEFINER owner. If constant-time MAC comparison cannot be demonstrated for the selected primitive, stop; do not substitute ordinary SQL byte equality.
5. Run adversarial disposable-cluster tests as runtime, publisher and unrelated logins: forged GUCs, direct helper call, key-table reads, replay-ledger DML, schema object shadowing, temporary-object shadowing, role assumption and search-path manipulation must all fail without changing publication state.
6. Do not weaken or alter existing V129 grants as part of this design note. Any later grant/path/schema migration requires explicit deployment approval, a rollback plan and exact restricted-role tests on a disposable PostgreSQL cluster. Never use `school_management` for role/ACL experiments.

**Current decision:** V129's existing `pg_catalog, public` path is broader than needed by its reviewed, fully qualified body. The next implementation should tighten it to `pg_catalog` and call a private owner-controlled verifier by qualified name, but only in a separately reviewed migration after ACL/extension prerequisites are proven. No migration, schema, role, grant, extension, key, ledger or live database was changed in this batch.

## 123. SECURITY DEFINER dependency closure and namespace hardening scope (2026-12-16)

Review of the publication call graph found that hardening V129 alone would be incomplete:

- V129 calls `public.get_timetable_version_readiness(bigint,bigint,bigint)` before its first publication write. The V124 migration defines this helper as `SECURITY DEFINER`, owner `school_owner`, with `search_path=pg_catalog, public`; its SQL body uses schema-qualified application tables.
- V122 defines four more SECURITY DEFINER functions owned by `school_owner`, each pinned to `pg_catalog, public`: `list_timetable_timing_sets`, `list_timetable_version_weekdays`, `create_timetable_timing_set`, and `set_timetable_version_weekday`. The reviewed bodies use `public.`-qualified tables.
- These functions form a broader timetable-version security surface even though the V122 functions are not called by V129 publication. Tightening only V129 and V124 would leave the four V122 SECURITY DEFINER entry points with the same writable-`public` search-path exposure if the live schema ACLs are permissive.
- V129 and V124 each grant EXECUTE to `school_runtime` and revoke PUBLIC EXECUTE. V122 also grants runtime EXECUTE to its four functions. This is intentional API entry-point access; it does not make the runtime role a trusted owner and does not establish that schema `public` is non-writable.
- The migration source confirms function bodies qualify application objects, but does not establish effective schema CREATE ACLs, role memberships, extension placement, or absence of attacker-controlled temporary objects on the live server.

### Correct hardening scope

1. Treat V122's four functions, V124 readiness, and V129 publication as one reviewed SECURITY DEFINER namespace-hardening set. Do not tighten only the terminal writer while leaving its related entry points with a broader path.
2. For every reviewed function, verify all relations, types, operators, collations, functions and casts resolve safely when the path is only `pg_catalog`; explicitly schema-qualify every non-catalog dependency. Do not assume that qualifying table names alone proves all dependencies safe.
3. Set each function's fixed path to `pg_catalog` only, retaining its existing owner, SECURITY DEFINER property, runtime EXECUTE grants and PUBLIC revocation unless a separate authorization review approves a change.
4. Add a migration assertion over the exact six function OIDs that checks owner, `prosecdef`, exact `proconfig`, PUBLIC EXECUTE absence and expected runtime EXECUTE state. Assert no unexpected grantees rather than checking only that PUBLIC is absent.
5. Exercise all six functions as runtime and publisher identities on a disposable PostgreSQL cluster with hostile `public` shadow objects, temporary objects and manipulated session search paths. Verify expected behavior and no privilege escalation.
6. Keep the private assertion verifier/key/replay objects in a separate owner-controlled schema; this does not justify adding that schema to the SECURITY DEFINER search path. V129 can call the verifier by fully qualified name while retaining `pg_catalog` as its only path.

### Additional application mapping regression coverage

- Added test source proving ordinary SQLSTATE `42501` is not classified as the assertion-specific `PZ001` failure.
- Added test source proving an unrelated `23505` unique constraint retains the existing generic timetable conflict mapping and is not classified as assertion rejection.
- These tests are source-only and have not been executed. No V122/V124/V129 SQL, grants, role membership, schema ACL or production database was changed.

**Decision:** any future search-path hardening migration must cover the full six-function SECURITY DEFINER set, preserve intended runtime entry points, and fail closed on unexpected ACL/owner state. HMAC availability and deployment-owner approval remain separate prerequisites for assertion-verifier implementation.

## 124. Migration preflight and rollback contract for namespace hardening (2026-12-16)

### Repository/migration facts

- The migration directory currently contains V122, V124, V127, V128 and V129 timetable-related migrations; V125/V126 are not present in the returned directory listing. Do not infer the next migration number from the largest file name alone: before authoring an executable migration, inspect the migration runner's applied-version rules and the complete sorted directory.
- V122 down requires `current_user='school_owner'` and drops its four functions. V124 down requires the same owner and drops the readiness function. V129 down currently drops the publication function but has no explicit owner preflight. These existing downs are destructive rollback operations, not templates for a safe in-place function-definition replacement.
- No current down migration preserves a previous function definition/search_path. A new hardening migration must not use `CREATE OR REPLACE` without a deliberate rollback definition for each of the six exact function signatures.
- V129 publication calls V124 readiness. V122 functions are separate runtime configuration entry points. Their namespace hardening can share one reviewed migration, but the V129 assertion verifier/key/replay implementation remains gated separately on the approved HMAC primitive and secret provisioning.

### Read-only deployment preflight (run by deployment owner on disposable PostgreSQL first)

The following checks are a specification, not an instruction to mutate the live database. Run with a sufficiently privileged inspection identity and preserve the output as deployment evidence.

1. Confirm PostgreSQL major version and role attributes. Require `school_owner` to exist with `rolcanlogin=false`, `rolsuper=false`, `rolcreatedb=false`, `rolcreaterole=false`, and `rolreplication=false`. Record the exact publisher login name from approved deployment configuration; do not guess it from the repository.
2. Check direct and transitive membership/role assumption. On supported PostgreSQL versions use `pg_catalog.pg_has_role(member, 'school_owner', 'MEMBER')` and `pg_catalog.pg_has_role(member, 'school_owner', 'SET')` for PUBLIC-equivalent and every runtime/publisher/login role. Require both false for every application login. Inspect `pg_auth_members` including `inherit_option` and `set_option`; checking only direct membership is insufficient.
3. Inspect schema `public` owner and ACL. Require no PUBLIC or application login effective CREATE privilege. Check `has_schema_privilege(role, 'public', 'CREATE')` for each runtime/publisher/other application login and `has_schema_privilege('public','public','CREATE')`; require false. Do not revoke or repair privileges from this migration—stop and request an owner-controlled remediation.
4. Inspect `sms_security`. If absent, the migration may create it only after the preflight gates and deployment approval. If present, require exact owner, namespace ACL and absence of unexpected objects/grants. Never adopt, change owner of, or clean up an existing schema automatically.
5. Inspect all six function identities by exact `regprocedure` signatures, owner, `prosecdef`, `proconfig`, function ACL and effective EXECUTE grants. Require owner `school_owner`, SECURITY DEFINER, current expected runtime entry-point grants for V122/V124/V129, no PUBLIC EXECUTE and no unexpected grantee. The assertion verifier is not an application entry point and must not be executable by runtime/publisher logins.
6. Inspect the full dependency set, including referenced relations, types, functions, operators, collations, casts and extension objects. Prove that each non-catalog dependency is explicitly schema-qualified and resolves when the function path is `pg_catalog` only. A textual search for unqualified table names is not sufficient.
7. Inspect HMAC extension availability separately: exact extension version, namespace, owner, function signatures, volatility/strictness where relevant, and effective EXECUTE privilege for the owner-context verifier. A package being installed is not proof that its schema or function is trusted. If no approved constant-time verification primitive is available, stop.
8. Record current function definitions using `pg_get_functiondef(oid)`, owners, ACLs and configuration before any change. This is rollback evidence, not a secret; never export key material.

### Required fail-closed migration assertions

- Migration must abort unless it runs as `school_owner`, the role attributes and role-assumption preconditions are satisfied, and the approved namespace/extension prerequisites match exactly.
- Migration must not create or alter login roles, role memberships, database/schema grants, extension installation, key material or production credentials. It must not issue broad `GRANT`/`REVOKE` repairs as a convenience.
- For each of the six exact signatures, assert owner = `school_owner`, `prosecdef=true`, and exact fixed `proconfig` equivalent to `search_path=pg_catalog`. Compare normalized config entries, not a loose substring match.
- Assert PUBLIC has no EXECUTE, expected runtime EXECUTE is preserved for the six existing public API entry points, no unexpected function grantees exist, and application logins have no direct DML on protected verifier/key/replay objects.
- Assert `sms_security` is owned by `school_owner`, with no PUBLIC/runtime/publisher CREATE or USAGE; private objects are owner-controlled. V129 calls the verifier by fully qualified name and does not add `sms_security` to its search path.
- Assert HMAC function schema and signature are explicitly qualified and immutable to application roles. Missing or changed extension objects must fail the migration rather than trigger fallback behavior.
- Avoid a brittle blanket `pg_depend` assumption: PostgreSQL dependency catalogs do not represent every PL/pgSQL body reference. Combine catalog inspection, source-level dependency review, function-definition inspection and adversarial execution tests.

### Rollback design

- Before changing a function's fixed path, capture its exact prior `pg_get_functiondef` and security configuration in reviewed migration source or provide an explicit inverse `ALTER FUNCTION ... SET search_path=pg_catalog, public` for each of the six signatures. Do not depend on an ephemeral operator backup as the only rollback artifact.
- If the same migration creates private verifier/key/replay objects, its down migration must first prove no publication transaction can still be using the new verifier and must remove only objects created by that migration in dependency order. It must never drop a pre-existing `sms_security` schema or unrelated objects.
- Do not delete committed replay records or signing keys as a side effect of rollback. If verifier enforcement has been activated, rollback must be a coordinated application/database release decision with key rotation and publication-ledger reconciliation; a blind migration down is unsafe.
- If preflight fails after partial transactional DDL, the migration transaction must roll back as a unit. No non-transactional extension install or role/ACL repair is permitted in this migration.

### Current decision

This batch adds no executable migration. The exact next version remains unassigned until the full migration directory and runner are inspected. The deployment owner must confirm PostgreSQL version, publisher login identity, effective role/schema ACLs, and approved HMAC implementation before any verifier migration is authored or activated. No database, role, grant, schema, extension, key, or migration state was changed.

### Migration runner and executable preflight query details

- Inspected `backend/cmd/migrate/main.go`: the project uses `golang-migrate/migrate/v4` with the file source pointed at `backend/migrations`; `-steps` applies a bounded number of pending migrations and default `Up()` applies all pending migrations. Startup role is passed separately as PostgreSQL `options=-c role=...`; the authenticated login remains the configured migrator. The migration files therefore must be correctly numbered and paired `.up.sql`/`.down.sql`; do not assume a custom contiguous-version scanner.
- The complete directory listing contains 127 `.up.sql` files: versions 000001–000124 and 000127–000129. V125 and V126 are absent. The next unused numeric version is 000130, subject to rechecking the live branch and database migration version immediately before authoring. The exact files at 127–129 are present in both up/down pairs.
- The runner integration test creates temporary probe migrations and verifies that the startup role becomes `current_user`, while `session_user` remains the configured migrator. This is useful evidence for the migration execution model; it is not proof of production role ACLs.

Use this read-only query pattern on a disposable clone, substituting the actual publisher login name from deployment configuration. It does not change roles or ACLs:

```sql
WITH application_roles(role_name) AS (
  VALUES ('school_runtime'::name), ('school_timetable_publisher'::name)
)
SELECT r.rolname,
       r.rolcanlogin,
       r.rolsuper,
       r.rolcreatedb,
       r.rolcreaterole,
       r.rolreplication,
       pg_catalog.pg_has_role(r.oid, owner_role.oid, 'MEMBER') AS owner_member,
       pg_catalog.pg_has_role(r.oid, owner_role.oid, 'SET') AS can_set_owner,
       pg_catalog.has_schema_privilege(r.oid, 'public', 'CREATE') AS can_create_public
FROM pg_catalog.pg_roles r
CROSS JOIN pg_catalog.pg_roles owner_role
WHERE owner_role.rolname = 'school_owner'
  AND (r.rolname = 'school_owner'
       OR r.rolname IN (SELECT role_name FROM application_roles));
```

Require the owner row to have all login/superuser/create-db/create-role/replication flags false. Require both owner membership columns and public CREATE to be false for each application login. Also inspect all other login roles and every membership edge; this small query is a focused first-pass, not a replacement for a complete role graph review. PostgreSQL role membership options are version-dependent, so confirm the target server exposes the expected catalog columns before using them.

Exact function identity inventory for the six-function check:

```sql
SELECT p.oid::regprocedure AS function_identity,
       pg_catalog.pg_get_userbyid(p.proowner) AS function_owner,
       p.prosecdef,
       p.proconfig,
       p.proacl
FROM pg_catalog.pg_proc p
WHERE p.oid IN (
  'public.list_timetable_timing_sets(bigint,bigint,bigint)'::regprocedure,
  'public.list_timetable_version_weekdays(bigint,bigint,bigint)'::regprocedure,
  'public.create_timetable_timing_set(bigint,bigint,bigint,bigint,text,integer)'::regprocedure,
  'public.set_timetable_version_weekday(bigint,bigint,bigint,bigint,smallint,text,bigint)'::regprocedure,
  'public.get_timetable_version_readiness(bigint,bigint,bigint)'::regprocedure,
  'public.publish_timetable_version(bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure
)
ORDER BY function_identity::text;
```

This query inventories definitions only. Effective EXECUTE must additionally be checked for PUBLIC, runtime, publisher and unexpected grantees using ACL expansion plus `has_function_privilege`; compare the exact expected grantee set. Do not copy the sample publisher role name into production if deployment uses a different login.



## 125. Exact six-function dependency closure for pg_catalog-only execution (2026-12-16)

This section records a source-level dependency review of the exact V122, V124 and V129 function bodies. It is not a substitute for execution on the supported PostgreSQL major version.

### Function inventory and body dependencies

| Function | Language / behavior | Application objects | Non-catalog built-ins and operators |
|---|---|---|---|
| `public.list_timetable_timing_sets(bigint,bigint,bigint)` | SQL, read-only | `public.timetable_timing_sets` | Comparison, ordering and parameter operators resolve in `pg_catalog` |
| `public.list_timetable_version_weekdays(bigint,bigint,bigint)` | SQL, read-only | `public.timetable_version_weekdays` | Comparison and ordering operators resolve in `pg_catalog` |
| `public.create_timetable_timing_set(bigint,bigint,bigint,bigint,text,integer)` | PL/pgSQL, insert + audit | `public.timetable_versions`, `public.timetable_timing_sets`, `public.audit_events`, `pg_catalog.pg_database`, `pg_catalog.pg_locks` | `length`, `btrim`, `hashtextextended`, `current_database`, `pg_backend_pid`, `statement_timestamp`, `jsonb_build_object`, `format` only in migration DO block; arithmetic, bitwise and comparison operators |
| `public.set_timetable_version_weekday(bigint,bigint,bigint,bigint,smallint,text,bigint)` | PL/pgSQL, update + audit | `public.timetable_versions`, `public.timetable_timing_sets`, `public.timetable_version_weekdays`, `public.audit_events`, `pg_catalog.pg_database`, `pg_catalog.pg_locks` | `hashtextextended`, `current_database`, `pg_backend_pid`, `statement_timestamp`, `jsonb_build_object`, arithmetic, bitwise, comparison and boolean operators |
| `public.get_timetable_version_readiness(bigint,bigint,bigint)` | SQL STABLE, read-only | `public.timetable_versions`, `public.timetable_version_weekdays`, `public.timetable_timing_sets`, `public.timetable_periods` | `count`, aggregate FILTER, `array_remove`, array construction, casts, CASE and comparison operators |
| `public.publish_timetable_version(bigint,bigint,bigint,bigint,date,text,bigint)` | PL/pgSQL, publish + audit | `public.users`, `public.academic_years`, `public.timetable_versions`, V124 readiness function, `public.timetable_publications`, `public.audit_events`, `pg_catalog.pg_database`, `pg_catalog.pg_locks` | `length`, `btrim`, `hashtextextended`, `current_database`, `pg_backend_pid`, `statement_timestamp`, `jsonb_build_object`, arithmetic, casts, comparisons and boolean operators |

### Findings

1. All application relations and the V124 helper call in the reviewed bodies are explicitly schema-qualified. The V122 migration's dynamic `format` is in its migration-time DO block, not inside a SECURITY DEFINER function body.
2. Unqualified built-in names in function bodies—such as `length`, `btrim`, `count`, `array_remove`, `statement_timestamp`, `current_database` and `pg_backend_pid`—are expected to resolve from implicit `pg_catalog`. The target path must retain `pg_catalog`.
3. Operators and casts need runtime confirmation on the supported PostgreSQL major version. A textual scan cannot prove operator-family resolution, implicit cast selection, SQL-function parse behavior or PL/pgSQL statement preparation under the altered function configuration.
4. The six functions' return row types are explicitly schema-qualified where applicable. This source review found no explicit reference to an application object that requires `public` in the function search path.
5. This review does not establish effective schema ACLs, trusted ownership, role assumption, temporary-object behavior, extension availability, or actual runtime resolution on the deployment server.

### Required proof before path change

- Execute all six functions on a disposable database cloned from the target migration state after applying the proposed fixed path, using the actual supported PostgreSQL major version.
- Include representative successful and expected-failure paths for all six functions; the two write functions must run with the required schedule mutex and inside rollback-only test transactions.
- Create hostile same-named objects in `public` and temporary schemas for every relevant built-in/helper name that a non-owner can create; verify that function behavior remains unchanged and no shadow object is invoked.
- Execute with caller-controlled `search_path` variations and with restricted runtime/publisher identities. Confirm SECURITY DEFINER execution sees only `pg_catalog` as its explicit path and all public objects remain schema-qualified.
- Capture `pg_get_functiondef`, `proconfig`, owner and ACL before/after. Compare function semantics and row shapes, not merely that the call returned without an error.

**Decision:** source inspection supports `pg_catalog` as the candidate sole path for these six bodies, but does not yet authorize a migration. The migration remains blocked on deployment-owner evidence, effective ACL preflight and disposable PostgreSQL execution. No SQL, migration, grant, role, schema or database was changed.

## 126. Exact ACL-set assertions and safe path-only rollback (2026-12-16)

### ACL assertions must compare the complete effective grant set

The existing V122/V124/V129 migrations revoke PUBLIC EXECUTE and grant `school_runtime` EXECUTE, but their assertions do not consistently reject every unexpected named grantee. A path-hardening migration must preserve the existing API surface while detecting unexpected grants.

For each of the six public functions, the approved direct ACL intent is:

- Function owner: `school_owner` with owner privileges.
- `school_runtime`: EXECUTE only, as already provisioned by the existing migrations.
- PUBLIC: no EXECUTE.
- `school_timetable_publisher`: the dedicated Go publisher pool directly invokes V129, so this login (or a specifically approved role it can SET/INHERIT) must have effective EXECUTE on V129. The current V129 migration grants only `school_runtime`; therefore publisher EXECUTE is an explicit deployment-provisioning gap until a reviewed grant/membership is evidenced. Do not silently assume the publisher inherits runtime privileges.
- Every other role: no direct EXECUTE grant unless individually enumerated and approved.

Do not infer that direct ACL intent equals effective privileges. Before migration, inspect PUBLIC, direct ACL entries, inherited role memberships and `has_function_privilege` for every login role. A role may receive EXECUTE through a group membership even when its name is absent from `proacl`.

The assertion implementation should resolve exact function OIDs by the six `regprocedure` signatures and fail if any function is missing, duplicated by an overload ambiguity, has a changed owner/language/security flag, or has a non-exact `proconfig`. Normalize ACL entries by grantee OID and privilege type; do not compare formatted ACL strings because grantor names and ordering can vary. Preserve owner privileges while rejecting unexpected non-owner EXECUTE grantees.

### Path-only migration rollback contract

For a migration that changes only the six functions' search paths (no verifier, key, replay table, role, schema, extension or grant changes):

- Up migration: after all read-only preflight assertions, issue only six exact `ALTER FUNCTION ... SET search_path = pg_catalog` statements, then assert exact owner, `prosecdef`, exact path and unchanged ACL intent.
- Down migration: issue the inverse six exact `ALTER FUNCTION ... SET search_path = pg_catalog, public` statements, then assert the old path and unchanged owner/security/ACL state.
- Both directions must run as `school_owner`, resolve signatures explicitly, and fail closed if the current state is not exactly the expected source state. Never use `CREATE OR REPLACE FUNCTION` for a path-only change.
- Do not silently create `sms_security`, install pgcrypto, modify `public` ACLs, grant/revoke runtime or publisher access, change role memberships, or create secrets/replay data in this path-only migration.
- Keep verifier activation in a later separately approved migration after HMAC implementation, deployment key custody and replay/rollback behavior are independently proven.

### Rollback safety boundary

Changing only a function-local path is reversible at the catalog configuration level, but rollback still needs a release decision: reverting to `pg_catalog, public` restores the broader namespace exposure. Down migration availability is not a recommendation to downgrade production automatically. If the path change is found to break an application dependency, stop publication writes through the affected release, diagnose on the disposable clone, and choose a coordinated forward fix or explicitly approved rollback.

**Decision:** this creates a separable, reviewable path-hardening candidate that does not depend on the HMAC verifier. It is still a proposed migration, not an executable migration file, and must not be applied to `school_management` without the deployment-owner preflight and explicit approval.


## 127. Dedicated publisher function EXECUTE prerequisite (2026-12-16)

A focused call-site review exposed a privilege requirement that must be explicit in the publisher provisioning contract:

- `database.ConnectTimetablePublisher` opens a separate PostgreSQL pool using the configured dedicated publisher identity. Its source comment names the intended role `school_timetable_publisher`; the helper is opt-in and is not wired into API startup.
- `AcademicRepository.PublishTimetableVersion` executes `SELECT ... FROM public.publish_timetable_version(...)` through that publisher transaction. PostgreSQL checks EXECUTE privilege for the connected publisher identity (or an effective inherited/assumed role) before entering the SECURITY DEFINER function.
- V129 currently revokes PUBLIC EXECUTE and conditionally grants EXECUTE only to `school_runtime`. The V129 function body then invokes V124 readiness under its `school_owner` SECURITY DEFINER context; the publisher does not need a direct V124 grant for that nested call.
- Consequently, a separately provisioned publisher login with no approved runtime-role membership cannot call V129 under the current migration ACL. The current source tree does not prove that the dedicated publisher login has any membership or inherited EXECUTE path. Do not infer that it does.
- The correct eventual deployment contract must explicitly choose and document one narrow path: direct EXECUTE on V129 for `school_timetable_publisher`, or membership in a dedicated NOLOGIN capability role holding only the required V129 EXECUTE (and other separately inventoried publication-query privileges). Do not grant the publisher broad runtime membership merely to make the call work.
- The six-function ACL matrix therefore has distinct expectations: `school_runtime` retains its existing EXECUTE entry points; the dedicated publisher needs only the specifically approved V129 call capability; it does not automatically need direct V122/V124 EXECUTE. Effective privilege checks must include inherited paths and reject unexpected access to V122 mutation entry points.
- This is a deployment provisioning prerequisite, not a reason to modify V129 now. The publisher pool is currently opt-in/offline, no role/grant change was made, and API startup remains runtime-only.

**Required next check:** inspect the complete publisher query footprint (`timetableAuthorize`, timezone lock, schedule mutex, publication-impact loader and V129 call) and derive the minimum table/function ACL set for the dedicated publisher identity. Then add a deployment-owner-approved provisioning artifact and restricted-role integration test before enabling the pool. Until then, publisher-backed publication remains unavailable by design; do not fall back to runtime credentials.


## 128. Publisher transaction read footprint and tenant-isolation boundary (2026-12-16)

The publisher EXECUTE grant is only one part of provisioning. The current Go transaction performs live authorization and a complete publication-impact reload through the same publisher connection before calling V129.

### Confirmed read footprint from the current call chain

- Actor/school validation in `authorizeAcademic`: `auth_principals`, `users`, `schools`.
- Effective permission evaluation: `principal_roles`, `roles`, `role_permissions`, `permissions`, `role_permission_delegations`, `staff_profiles`, `user_permission_overrides`.
- Publication plan and readiness: `academic_years`, `timetable_versions`, `get_timetable_version_readiness`, `timetable_publications`, `sections`.
- Impact resolution: `timetable_entries`, `classes`, `subjects`, `users`, `timetable_periods`, `teacher_subject_assignments`, `staff_profiles`; the loader also checks substitution/leave-related impact records through additional queries.
- Publication writer: re-reads the target version and calls `publish_timetable_version`; it also acquires the shared advisory schedule mutex and verifies the school timezone through separate helpers.

This is a source-derived inventory of the inspected functions, not yet a complete SQL privilege manifest. The full loader contains additional branches and dynamically selected relation names; the final grant matrix must be generated from every executed query path, not this summary alone.

### Security consequence

- Granting table-level SELECT on these shared `public` tables to a dedicated publisher login may permit reading rows across all schools unless row-level security, restricted views, column grants or another database boundary demonstrably constrains it.
- The Go predicates include `school_id` and tenant joins, but application predicates are not a database privilege boundary against a compromised publisher credential issuing its own SQL.
- Do not treat a dedicated username by itself as tenant isolation. Inspect each relation's RLS state/policies, owner bypass behavior, column-level grants, view security mode and effective privileges for the actual publisher login.
- The existing runtime ACL audit script is parameterized for one runtime role; it is useful inventory evidence but is not yet a publisher-specific approved policy or tenant-isolation proof.

### Required design decision before publisher activation

1. Produce a query-by-query relation/column inventory for every authorization, impact, timezone, lock and publication statement, including dynamic branches and nested helper calls.
2. Determine which reads can be moved behind owner-controlled SECURITY DEFINER functions or safe security-barrier views so the publisher role does not need broad base-table SELECT.
3. If any broad cross-school SELECT remains, record the explicit accepted threat boundary, protect credentials as a high-trust API secret, prevent interactive login where deployment permits, and prove network/connection restrictions. Do not claim database-enforced tenant isolation.
4. Add a dedicated publisher audit script that checks role attributes, membership/SET ROLE paths, function EXECUTE, relation/column SELECT, RLS policies and object ownership. It must fail on unexpected grants and must never repair them.
5. Exercise a restricted publisher identity against a second school's rows and direct SQL probes. If the intended design is tenant isolation, those probes must fail at the database layer, not merely return no rows because application code added a school predicate.

**Decision:** publisher provisioning remains blocked. The current implementation needs a much larger read footprint than V129 EXECUTE alone, and broad table grants may expose cross-school data. Do not enable `TIMETABLE_PUBLISHER_DB_USER` / password until this read boundary is designed and verified. No runtime code, SQL grants, role, RLS policy or database was changed.


## 129. Publisher SQL relation footprint and least-privilege alternatives (2026-12-16)

This section narrows the publisher's database read footprint from the actual source call chain. It is a source-derived relation inventory; it is not yet a column-level grant manifest or proof of database tenant isolation.

### Query-by-query relation inventory

| Call-chain stage | Relations / functions read | Purpose |
|---|---|---|
| Actor and tenant validation (`authorizeAcademic`) | `auth_principals`, `users`, `schools` | Active staff principal, user and school status; school binding |
| Effective system/custom roles | `principal_roles`, `roles`, `role_permissions`, `permissions`, `role_permission_delegations`, `staff_profiles` | Role grants, exact active delegation, teaching staff eligibility |
| Per-user overrides | `user_permission_overrides`, `permissions`, `role_permission_delegations` | Active ALLOW tied to exact delegation and explicit DENY |
| School timezone lock | `schools`, `public.lock_school_timezone_row(bigint)`, `pg_catalog.pg_timezone_names` | Lock and verify the authenticated timezone snapshot |
| Publication target and readiness | `academic_years`, `timetable_versions`, `get_timetable_version_readiness` | Academic-year bounds, draft identity, readiness |
| Publication ledger and scope resolution | `timetable_publications`, `sections` | Existing chain, scope/date impact, affected sections |
| Candidate and legacy allocations | `timetable_entries`, `sections`, `classes`, `subjects`, `users`, `timetable_periods` | Load candidate/current effective entries and allocation metadata |
| Assignment eligibility | `teacher_subject_assignments`, `staff_profiles`, `users` | Effective assignment, employment and user status on impacted dates |
| Future operational detachment | `staff_substitutions` and `staff_substitution_uncovered_periods` (dynamic table identifier from a two-entry source whitelist) | Block publication when future cover records would be detached |
| Publication append | `publish_timetable_version` | SECURITY DEFINER publication, version status and audit writes |

The loader uses `unnest` over bound arrays for impact date/entry pairs. It dynamically interpolates only the internal fixed table names `staff_substitutions` and `staff_substitution_uncovered_periods`; no user-supplied identifier is interpolated. The publisher writer calls V129 after this complete impact reload. The timezone helper is a separate function dependency and must be included in the function ACL inventory even though it is not one of the six V122/V124/V129 functions.

### Minimum privilege conclusion

The inventory proves that a direct publisher pool cannot be provisioned with only V129 EXECUTE under the current Go call path: it also performs direct SELECTs across the relations above and EXECUTE on the timezone/readiness helper functions. Granting broad table SELECT to make those statements work is not an acceptable default because these are shared multi-tenant base tables.

Column-level grants alone do not provide row-level tenant isolation. A publisher credential with SELECT on a base table can generally issue its own cross-school SELECT unless RLS or a different database boundary prevents it. Application WHERE clauses are not a protection against a compromised database credential.

### Architecture options requiring a decision

1. **Signed API authorization assertion plus narrow DB publication surface.** Move the read-only impact snapshot and live RBAC check to the trusted API/runtime connection; sign a short-lived assertion binding actor, school, permission, version, academic year, effective date, reason and predecessor. The publisher transaction then verifies the assertion and independently rechecks only the publication invariants it must trust. This sharply reduces publisher reads but changes the current same-transaction live-RBAC model: permission revocation between API authorization and commit must be addressed by assertion age, lock/version checks and an explicit accepted race policy.
2. **Owner-controlled database query boundary.** Keep authorization/impact reads in PostgreSQL but expose a small set of owner-controlled functions or security-barrier views that enforce tenant scope and return only the exact required columns. This requires careful SECURITY DEFINER review, strict fixed search paths, immutable owner-only helper schemas, no caller-controlled object names, and tests proving cross-school probes are denied.
3. **RLS-backed publisher access.** Only consider if the deployment can set a non-forgeable tenant identity for the transaction and policies cannot be bypassed by the publisher role. A plain custom GUC set by the publisher itself is forgeable and is not sufficient. Validate FORCE ROW LEVEL SECURITY, table ownership, BYPASSRLS, SECURITY DEFINER interactions and connection-pool reset semantics.

Do not combine these options casually. In particular, do not retain the full direct-read call chain and then add broad table SELECT grants while claiming the publisher is tenant-isolated.

### Next implementation gate

- Decide which architecture preserves the required live authorization semantics and tenant boundary.
- Produce a column-level SQL manifest from each exact query, including all branches and helper functions, then compare it with `has_column_privilege`, `has_table_privilege`, `has_function_privilege`, RLS and membership results on a disposable database.
- Inventory `public.lock_school_timezone_row(bigint)` and every function called by V129/V124, including effective owner, SECURITY DEFINER flag, path and ACL.
- Add a second-school adversarial test using the actual restricted publisher login. Direct SQL probes must fail at the database boundary where tenant isolation is claimed.
- Keep `ConnectTimetablePublisher` opt-in and API startup runtime-only until these gates pass.

**Decision:** the publisher's current direct-read footprint is too broad to provision safely by simply granting base-table SELECT. The next task is architecture selection and helper-function/column manifest completion, not a GRANT migration. No runtime code, migration, role, ACL, RLS policy, secret or database was changed.


## 130. V103 timezone-lock helper owner, tenant scope and publisher privilege (2026-12-16)

The exact V103 migration and Go call site were inspected. This helper is a separate SECURITY DEFINER boundary and must not be treated as an ordinary lock utility.

### Source facts

- V103 creates public.lock_school_timezone_row(bigint), returns the matching school row ID after SELECT ... FOR SHARE, and declares SECURITY DEFINER SET search_path = pg_catalog, public.
- It revokes PUBLIC privileges and grants EXECUTE to school_runtime when that role exists.
- Unlike V122/V124/V129, V103 does not issue ALTER FUNCTION ... OWNER TO school_owner, nor does it assert the resulting owner, SECURITY DEFINER flag, or exact path. The migration runner can start with DB_MIGRATION_ROLE (the documented deployment configuration uses school_owner), but the migration itself does not fail closed if the startup role is omitted or differs. The owner is therefore deployment-dependent, not guaranteed by V103 SQL.
- The function body schema-qualifies public.schools; it does not call school_local_date.
- lockAndVerifySchoolTimezone invokes this function with the authenticated schoolID and separately validates the returned timezone. The function itself only checks that the ID exists; it does not bind the caller to active membership in that school.
- V103 grants EXECUTE to the general school_runtime login. The dedicated publisher login currently has no evidenced direct EXECUTE or approved inherited path, so its current transaction would fail at the timezone lock unless a narrow grant is provisioned.

### Security implications

1. Owner drift: a SECURITY DEFINER helper created under an unexpected migration role runs with that role's privileges. Deployment startup convention is not a substitute for an in-migration owner assertion and explicit owner assignment.
2. Cross-tenant lock denial of service: any principal with EXECUTE can request a lock on any known school ID, even if it is not a member. The helper reveals only the matching ID, but a caller can hold the transaction open and block Platform Admin timezone updates or other operations needing a conflicting school-row lock. This is a cross-tenant availability boundary, not direct row disclosure.
3. Publisher ACL gap: the dedicated publisher needs this helper to preserve the current same-transaction timezone-lock ordering. Adding it to publisher ACL without narrowing or independently justifying tenant scope would also grant cross-school lock capability.
4. Search-path exposure: public is in the SECURITY DEFINER path. The body currently schema-qualifies its only application relation, so pg_catalog-only is plausible, but the change must be tested against actual trigger/function invocation paths.

### Required remediation design (not applied)

- Prefer a narrowly scoped helper accepting expected school and authenticated actor principal, validating active same-school membership before taking the row lock, or a publisher-only capability with a non-forgeable tenant assertion. Do not trust a caller-supplied school ID alone.
- Preserve trigger use cases separately: triggers do not have an authenticated API actor parameter. They should use a distinct trigger-only helper or a carefully designed database-owned tenant boundary, not a weakened shared helper.
- If retaining the existing helper for triggers, remove general-purpose runtime EXECUTE only after every runtime caller/trigger dependency has a replacement and compatibility test; do not revoke prematurely.
- The dedicated publisher must not receive the broad current helper merely to make its transaction pass. Its eventual helper call must be bound to the assertion's school and checked in the same transaction.
- A future migration must assert current owner/path/ACL before changing them, explicitly set owner to school_owner, use a fixed path, revoke PUBLIC, and compare the complete effective EXECUTE grant set. It must not silently repair role membership or schema grants.
- Adversarial tests must prove: school A runtime cannot lock school B; a publisher assertion for school A cannot lock school B; unknown actor fails; trigger invocation remains functional; locks are released on rollback; and no secret or tenant detail is exposed in error text.

### Deployment gate

The V103 owner, actual runtime/publisher memberships, and effective ACLs require read-only verification on the disposable deployment-equivalent PostgreSQL cluster. Do not infer live ownership from migration runner configuration. Do not change helper, grants, roles or production database until all trigger callers and API callers are inventoried and the replacement contract is approved.

**Decision:** V103 is a material cross-tenant availability capability and a missing publisher dependency. It is not safe to grant it to the publisher as-is. This finding supersedes any earlier suggestion that publisher EXECUTE on V129 alone was the only function ACL concern. No SQL, role, grant, migration, or database was changed.


## 131. Timezone row-lock caller inventory and safe split boundary (2026-12-16)

This section follows the V103 finding with the concrete SQL-trigger dependency set. It prevents an unsafe blanket revoke of school_runtime EXECUTE or a publisher-only grant that accidentally preserves the cross-school lock capability.

### Confirmed SQL trigger-function callers

The following migration definitions contain direct calls to public.lock_school_timezone_row and then resolve the tenant-local date through public.school_local_date:

| Migration | Trigger function definitions | Confirmed lock call sites |
|---|---|---:|
| V103 | validate_staff_attendance_date; validate_v20_attendance_record; validate_student_birth_date_school_timezone; validate_student_physical_date_school_timezone; guard_v88_timetable_assignment_effective_range; guard_v93_teacher_assignment_future_substitutions; validate_v87_teacher_subject_assignment_dates; validate_v89_class_incharge_effective_dates | 8+ |
| V111 | guard_v60_substitution_principal_lifecycle; guard_v60_substitution_staff_lifecycle; guard_v71_leave_approval_against_substitution | 3 |
| V112 | guard_v60_substitution_login_lifecycle | 1 |
| V113 | guard_v60_timetable_substitution_history | 1 |

V103 contains additional call sites within the same function definitions (for example, a date-sensitive guard may lock once before evaluating a set of rows); the count above is the function-level inventory, not a claim that there are exactly eight SQL statements. V111–V113 are direct evidence that the dependency continues well after V103. These functions cover attendance, student profile dates, teacher assignment effective ranges/revocation, class in-charge dates, substitution principal/staff lifecycle, leave approval, login disablement and timetable substitution history.

### Confirmed Go caller and lock-order behavior

- backend/internal/repository/school_timezone_lock.go defines lockAndVerifySchoolTimezone. It selects public.schools.timezone and CROSS JOIN LATERAL invokes public.lock_school_timezone_row(school.id), then rejects a missing school, NULL/invalid timezone, or a stale authenticated timezone snapshot.
- The helper comment requires the school-row lock to be the first row lock in a date-sensitive tenant write, before staff-profile, attendance, leave or advisory locks. Trigger functions acquire the same school row lock, preserving serialization with Platform Admin timezone updates.
- Timetable write paths call the helper before the school schedule advisory lock; the publication writer does the same before publication impact reads. The current publisher path therefore depends on the existing helper's EXECUTE capability as well as V129.
- The integration test explicitly proves that a concurrent Platform Admin FOR UPDATE cannot pass an in-flight date-sensitive operation holding the shared lock, and that stale/unconfigured/invalid timezone snapshots fail.

### Design consequence: do not split by simply revoking runtime EXECUTE

The existing function is shared by two distinct trust domains: application transactions with an authenticated actor and SQL triggers that derive the tenant from NEW/OLD rows. A replacement API function can validate actor membership/assertion, but trigger invocations do not carry an authenticated HTTP actor. Conversely, a trigger-only function must not become a public arbitrary-school lock primitive.

The safe migration sequence must therefore be staged:

1. Inventory every trigger attachment (table, event, timing, trigger function), all direct Go call sites, all other roles that write affected tables, and all callers of school_local_date. The function-name list above is a source-definition inventory; it is not yet a complete pg_trigger catalog inventory.
2. Specify a distinct authenticated-transaction lock capability and a trigger capability. The authenticated capability must bind actor + school + permission/assertion. The trigger capability must be callable only through trusted trigger execution; do not rely solely on a caller-set GUC, a guessed school ID, or pg_trigger_depth as proof of authorization.
3. Keep the row-lock operation semantically identical: SELECT ... FOR SHARE on the same public.schools row, before any later row/advisory locks, held until the caller's transaction ends. Preserve timezone snapshot comparison in the Go path and database-local date resolution in trigger paths.
4. Prove the trigger capability cannot be invoked by an ordinary runtime SQL session with an arbitrary school ID. This likely requires carefully owned SECURITY DEFINER trigger wrappers (or an equally strong database-enforced boundary), fixed search_path, schema-qualified objects, no PUBLIC execute, and explicit owner/ACL assertions. The wrapper inventory and impact must be reviewed before changing trigger security modes.
5. Only after all callers have moved and adversarial tests pass may the broad runtime EXECUTE grant be removed and a dedicated publisher capability introduced. Do not add the publisher to school_runtime or grant it the existing unrestricted helper.

### Required catalog and integration evidence still pending

- pg_trigger attachment inventory and pg_get_triggerdef output for all 13 named functions.
- pg_proc owner, prosecdef, proconfig and full ACL for lock_school_timezone_row, each trigger function, and school_local_date; effective has_function_privilege checks for runtime, publisher and relevant migration/owner roles.
- Role membership/inheritance and schema CREATE/USAGE checks; RLS is not assumed to protect a SECURITY DEFINER owner.
- Multi-school tests: ordinary runtime cannot lock another tenant; authenticated publisher cannot cross its assertion's school; each trigger still locks its own school; timezone updates serialize; rollback releases locks; no unrelated trigger regression.

**Decision:** retain the current helper/grant until a fully tested replacement is ready; do not grant it to the dedicated publisher and do not revoke runtime EXECUTE prematurely. This is a security hold, not a request to apply a partial ACL migration. No source SQL, trigger, function, role, grant, migration or database was changed.


## 132. Source-level trigger attachment and execution-mode inventory (2026-12-16)

This section closes the migration-source portion of Section 131's trigger-attachment inventory. It is a reconstruction from the checked-in migration chain, not a claim about the live database catalog.

### Exact trigger attachments found in migration source

| Timezone-lock trigger function | Trigger / table | Event and timing |
|---|---|---|
| `validate_staff_attendance_date()` | `trg_validate_staff_attendance_date` / `public.staff_attendance_records` (V058) | BEFORE INSERT OR UPDATE OF attendance_date |
| `validate_v20_attendance_record()` | `trg_validate_v20_attendance_record` / `attendance_records` (V020) | BEFORE INSERT OR UPDATE |
| `validate_student_birth_date_school_timezone()` | `student_basic_details_school_timezone_date_guard` / `public.student_basic_details` (V099) | BEFORE INSERT OR UPDATE OF school_id, date_of_birth |
| `validate_student_physical_date_school_timezone()` | `student_physical_details_school_timezone_date_guard` / `public.student_physical_details` (V099) | BEFORE INSERT OR UPDATE OF school_id, measured_on |
| `guard_v88_timetable_assignment_effective_range()` | `trg_v88_timetable_assignment_effective_range` / `public.timetable_entries` (V088) | BEFORE INSERT OR UPDATE OF teacher_subject_assignment_id, school_id, academic_year_id, section_id, subject_id, teacher_principal_id |
| `guard_v93_teacher_assignment_future_substitutions()` | `trg_guard_v93_teacher_assignment_future_substitutions` / `public.teacher_subject_assignments` (V093) | BEFORE UPDATE OF effective_to, revoked_at |
| `validate_v87_teacher_subject_assignment_dates()` | `trg_validate_v87_teacher_subject_assignment_dates` / `public.teacher_subject_assignments` (V087) | BEFORE INSERT |
| `validate_v89_class_incharge_effective_dates()` | `trg_validate_v89_class_incharge_effective_dates` / `public.class_incharge_assignments` (V089) | BEFORE INSERT OR UPDATE OF school_id, academic_year_id, section_id, effective_from, effective_to, revoked_at |
| `guard_v60_substitution_principal_lifecycle()` | `trg_guard_v60_substitution_principal_lifecycle` / `public.auth_principals` (V060) | BEFORE UPDATE OF status |
| `guard_v60_substitution_staff_lifecycle()` | `trg_guard_v60_substitution_staff_lifecycle` / `public.staff_profiles` (V060) | BEFORE UPDATE OF employment_status |
| `guard_v71_leave_approval_against_substitution()` | `trg_guard_v71_leave_approval_against_substitution` / `public.staff_leave_requests` (V071) | BEFORE INSERT OR UPDATE OF status, start_date, end_date, staff_principal_id, school_id |
| `guard_v60_substitution_login_lifecycle()` | `trg_guard_v60_substitution_login_lifecycle` / `public.users` (V060) | BEFORE UPDATE OF status |
| `guard_v60_timetable_substitution_history()` | `trg_guard_v60_timetable_substitution_update` / `public.timetable_entries` (V060) | BEFORE INSERT OR UPDATE OR DELETE |

V103/V111/V112/V113 replace the bodies of these already-attached trigger functions; they do not create replacement triggers. V020, V058, V060, V071, V087–V089, V093 and V099 contain the source attachment statements above. The 13-function set is therefore tied to concrete migration-created triggers, rather than merely inferred from function names.

### Source-level execution mode and helper facts

- The 13 trigger functions are declared as ordinary PL/pgSQL trigger functions without `SECURITY DEFINER`; PostgreSQL's default is SECURITY INVOKER. The V103 replacement for `validate_staff_attendance_date()` also has no explicit function-level `SET search_path`; the other inspected definitions generally pin `pg_catalog, public` (with spacing varying by migration).
- `public.lock_school_timezone_row(bigint)` is explicitly SECURITY DEFINER with `SET search_path = pg_catalog, public`; V103 revokes PUBLIC and conditionally grants EXECUTE to `school_runtime`. V103 does not explicitly assign/assert its owner.
- V096 creates `public.school_local_date(bigint,timestamptz)` as an ordinary STABLE PL/pgSQL function, with no explicit SECURITY DEFINER, owner assignment, function-level search_path, REVOKE or GRANT in that migration. Effective owner and ACL can still be affected by deployment role/default privileges; do not infer live PUBLIC EXECUTE from source alone.
- The migration source proves the trigger functions call the timezone lock and local-date helper. It does not prove current database owners, effective ACLs, trigger enablement, constraint-trigger state, extra out-of-band triggers, or live `pg_get_triggerdef` output.

### Remaining live-catalog and caller gates

1. On a disposable deployment-equivalent PostgreSQL cluster, compare the source map against `pg_trigger` / `pg_get_triggerdef`, including trigger enabled state, relation OID, function OID and any extra attachments.
2. Query `pg_proc` for owner, `prosecdef`, `proconfig` and complete ACL for the lock helper, all 13 trigger functions and `school_local_date`; calculate effective `has_function_privilege` for runtime, publisher, owner and migration roles.
3. Verify schema USAGE/CREATE, role membership options and default privileges. Trigger-function attachment permission and nested helper EXECUTE must be evaluated separately.
4. Complete the direct Go call-site inventory and all other writer-role paths before designing a trigger-only capability. Preserve the shared school-row lock and transaction lock order.
5. Obtain actual `pg_get_triggerdef` and ACL evidence before treating this source map as the deployed state.

**Decision:** source-level attachment inventory is now mapped for all 13 functions. The database catalog, effective ACL, owner and role evidence remain pending; no trigger, function, migration, role, grant or database change is authorized by this audit. Keep the Section 131 security hold in force.


## 133. Go-side timezone-lock caller map — verified subset (2026-12-16)

The following production repository files were fetched from the current feature branch and inspected for direct `lockAndVerifySchoolTimezone` calls. Counts below exclude the helper definition itself. This is a confirmed subset, not yet a repository-wide exhaustive result.

| Production Go file | Direct calls | Additional wrapper / use |
|---|---:|---|
| `internal/repository/timetable_publication_writer.go` | 1 | Publication transaction; after live `timetable.manage` authorization and timezone snapshot, before schedule-write lock and publication work. |
| `internal/repository/academic_assignment_repository.go` | 9 | Teacher-subject create/revoke/end/resolve, class-in-charge create/revoke/replace/end, plus dependency preview. |
| `internal/repository/staff_substitution_repository.go` | 3 | Create/cancel/replace substitution; after operation authorization and calendar snapshot, before school schedule lock. |
| `internal/repository/staff_leave_repository.go` | 3 | Leave create/decide/cancel; after operation authorization and calendar snapshot, before school schedule lock. |
| `internal/repository/staff_attendance_repository.go` | 1 | Staff-attendance timezone-lock wrapper delegates to the shared helper. |
| `internal/repository/attendance_repository.go` | 1 | Attendance timezone-lock wrapper delegates to the shared helper; that wrapper has two additional references in this file. |
| `internal/repository/school_timezone_lock.go` | 0 | Defines the shared helper and executes `SELECT ... FROM public.schools ... CROSS JOIN LATERAL public.lock_school_timezone_row(school.id)`; not itself a caller. |

The seven inspected files therefore contain 19 direct call/delegation sites outside the helper definition, across six repository domains. The attendance wrapper has two in-file references in addition to its definition. The source establishes that this capability is shared infrastructure, not timetable-only: any privilege redesign must account for attendance, staff attendance, leave, substitutions, academic assignments and publication.

### Lock-order consequence

The inspected write paths generally acquire the timezone row lock before the school schedule advisory lock and before domain row work. The shared helper also verifies the authenticated timezone snapshot against the locked school row. Do not move this lock later in a transaction, replace it with a caller-supplied school ID-only SQL shortcut, or grant a publisher identity broad runtime access as a workaround.

### Explicit completeness boundary

This pass did not fetch and inspect all 294 Go files in the backend tree. The GitHub code-search endpoint did not return indexed matches for the symbol, so absence of other callers cannot be inferred. Before any ACL change, finish an exhaustive source scan for:
- direct `lockAndVerifySchoolTimezone(` references in every non-test Go file;
- wrapper functions that delegate indirectly and every use of those wrappers;
- raw SQL references to `lock_school_timezone_row` and `school_local_date`;
- migration-defined triggers and any non-repository writers.

**Decision:** confirmed callers now span six domain repositories and 19 direct call/delegation sites in the inspected subset. The inventory is not yet exhaustive. No Go code, SQL, migration, role, grant or database was changed; no tests were run.


## 134. Attendance wrapper fan-out — verified transitive uses (2026-12-16)

This pass followed the two attendance-side wrapper functions into their concrete production callers. It improves the call graph for the already inspected repository files; it does **not** close the repository-wide scan.

| Wrapper | Definition / delegation | Production invocations confirmed |
|---|---|---|
| `lockAttendanceSchoolTimezone(ctx, tx, schoolID, timezone)` | `internal/repository/attendance_repository.go`; delegates directly to `lockAndVerifySchoolTimezone`. | 2 calls in the same file, in the attendance-record write/correction transactions (around source lines 211 and 260 at this revision). |
| `lockStaffAttendanceSchoolTimezone(ctx, tx, schoolID)` | `internal/repository/staff_attendance_repository.go`; obtains the validated school calendar from context, resolves its timezone, then delegates to `lockAndVerifySchoolTimezone`. | 6 calls in the same file, across single-record marking, leave-linked attendance operations, update, and bulk marking (around source lines 477, 529, 570, 651, 751 and 799 at this revision). |

The transitive graph therefore adds 8 confirmed wrapper invocations to the 19 direct helper call/delegation sites recorded in Section 133. These are not 8 additional direct calls to the helper: the two wrapper definitions are the delegation points. The staff-attendance wrapper's six invocations all execute after the transaction begins and before the later staff timeline/profile/attendance/leave locks visible in the inspected paths. The student-attendance wrapper's two invocations likewise precede the subsequent attendance identity/row work in those transactions.

### What this establishes — and what it does not

- The helper's capability is reached transitively from both student-attendance and staff-attendance write paths; the staff wrapper also depends on a validated calendar in request context.
- A privilege redesign must preserve wrapper behavior, the context-derived timezone snapshot, and the current first-lock ordering—not merely update the six repository files listed in Section 133.
- This is still a partial source scan. No complete backend tree was available through the inspected GitHub search interface (symbol searches returned no indexed matches), and no claim is made that all wrapper definitions, indirect callers, raw SQL references, or non-Go writers have been found.
- The exact call counts are revision-specific and should be regenerated from a full checkout/tree before any ACL or capability migration.

**Decision:** retain the Section 131 security hold. Do not change helper EXECUTE ACLs, trigger security modes, roles, schemas, migrations, or database state on the strength of this partial call graph. No application code or SQL changed; no tests were run.


## 135. Expanded repository caller scan — additional domains found (2026-12-16)

A recursive Git tree was successfully retrieved for the exact feature-branch head, and it contains 294 backend Go files (tree response not truncated). This pass then fetched and inspected additional production repository files by blob SHA. It is a real expansion beyond the seven-file subset in Section 133, but is not yet a completed scan of all 294 files.

### Additional direct helper sites confirmed

| File | Direct helper site(s) | Operation / consequence |
|---|---:|---|
| `internal/repository/academic_enrollment_repository.go` | 1 | `ListStudentEnrollments` takes the school-row timezone lock because current-day class-in-charge visibility is evaluated inside the read transaction. This is a read-path caller, not only a write-path capability. |
| `internal/repository/academic_repository.go` | 1 helper delegation | Defines `lockAcademicScheduleWrite`, which obtains the validated calendar snapshot, calls the shared timezone lock, then acquires the schedule advisory lock. |
| `internal/repository/student_basic_details_repository.go` | 1 | Student date-of-birth update locks the timezone before date validation and the student row lock. |
| `internal/repository/staff_substitution_uncovered_repository.go` | 1 | Records an uncovered timetable period; timezone row lock precedes the schedule advisory lock and domain reads/writes. |
| `internal/repository/student_health_repository.go` | 1 | Student physical-measurement save locks timezone before date validation and student row lock. |
| `internal/repository/student_profile_repository.go` | 1 | Student archive path locks timezone before the student update. |
| `internal/repository/timetable_repository.go` | 7 | Period create/edit/reorder, timing-set period edit, operational timetable entry create/edit/delete, and version-entry create/delete paths. All inspected paths acquire timezone before the schedule advisory lock. |

### Academic schedule wrapper fan-out

The `lockAcademicScheduleWrite` wrapper in `academic_repository.go` has six production call sites (source lines 350, 462, 487, 611, 642, 760 and 786 include seven call sites (plus the wrapper definition)). Its six callers therefore inherit the same timezone-row lock before the schedule advisory lock. This wrapper must be included in any future call-graph and privilege review, even though its callers do not spell the helper name.

### Scope and security implications

- The caller set is broader than timetable publication and substitution. It includes student enrollment history reads, student sensitive-date/profile operations, academic structure writes, timetable version/period/entry operations, and uncovered-period recording.
- In particular, `ListStudentEnrollments` shows the helper is not exclusively a mutation guard. A replacement design that assumes only authenticated writes use the helper would be incomplete.
- The recursive tree provides a reliable 294-file inventory at this exact head. Only the additional repository files listed in this pass (plus the prior confirmed subset) were inspected for the relevant symbols; the remaining Go files and raw SQL/migration references still need systematic coverage.
- No source SQL, Go code, role, grant, schema, migration, or database state was changed. No tests were run.

**Decision:** keep the Section 131 security hold. Do not alter helper ACLs or introduce a publisher-only capability until the full direct/wrapper/raw-SQL inventory and disposable-cluster catalog/adversarial evidence are complete.


## 136. Handler/service boundary scan and staff-profile wrapper fan-out (2026-12-16)

This pass inspected all 15 production Go handler files, all 31 production Go service files, and the remaining 18 production Go files outside the repository/handler/service directories (command entrypoints, config, database, middleware, models, and schooltime). The recursive backend tree contains 115 production Go files and 294 Go files including tests at the inspected head; the tree response was not truncated.

### Handler and service findings

- No handler or service file in the inspected 46-file set directly calls `lockAndVerifySchoolTimezone`, either attendance wrapper, `lockAcademicScheduleWrite`, or `lockSchoolScheduleWrite`.
- Handlers do contain the expected mapping of timezone-unavailable/changed errors to HTTP 409 and expose the Platform Admin timezone-update endpoint. This is error/HTTP boundary handling, not another database lock caller.
- Services validate/delegate school timezone changes through `SchoolOnboardingService`; no direct lock helper call was found in the 31 production service files.
- Middleware attaches the school timezone/configured flag to authenticated request context. The school-calendar middleware explicitly avoids accepting a client/JWT timezone override. The `schooltime` package builds calendar objects from validated IANA identifiers and does not infer a timezone.
- The command/config/database/model files outside those domains contained no direct lock helper call. The API route registers the Platform Admin timezone metadata endpoint.

### Additional repository wrapper discovered

The additional repository pass found another transitive path in `internal/repository/user_repository.go`:

- `lockStaffProfileSchoolTimezone(ctx, tx, schoolID)` reads the validated calendar from context, obtains its timezone, and delegates to `lockAndVerifySchoolTimezone`.
- Four production callers use this wrapper: staff account/profile onboarding, staff profile update, staff account disable, and staff account re-enable. Each inspected lifecycle path takes the timezone row lock before `lockSchoolScheduleWrite`, then before principal advisory/profile/account row locks.
- This is a staff eligibility/lifecycle dependency: adding, updating, disabling, or re-enabling a staff account can affect timetable assignment and substitution eligibility. The wrapper is therefore part of the security and lock-order call graph.

The earlier academic wrapper fan-out also extends into `timetable_version_repository.go`: four callers use `lockAcademicScheduleWrite` for timetable version creation, timing-set creation/update, and weekday-state updates. Together with the seven calls in `academic_repository.go`, the currently confirmed academic wrapper call sites are eleven across the two files (wrapper definition excluded).

### Coverage boundary

The non-repository production Go files are now covered for these symbols. The repository directory still needs a final exact file-by-file reconciliation against its 51 production Go files, and all test Go files still need targeted inspection for helper mocks/lock-order assumptions. This is not yet a repository-wide source-complete or database-effective-privilege audit. Raw SQL in migrations and other non-Go deployment artifacts also remain a separate inventory.

**Decision:** no ACL or capability changes. Preserve the shared timezone-row lock before schedule/principal advisory locks. No Go/SQL/migration/role/grant/database changes were made and no tests were run.


## 137. Production Go reconciliation, targeted test review, and migration ownership dependency (2026-12-16)

### Production Go source reconciliation

The recursive backend tree at this audit head contains 115 production Go files (294 Go files total, including tests), with no tree truncation. All 115 production files were reviewed for the timezone helper/wrapper/schedule-lock symbols across the repository (51 files), handlers (15), services (31), and remaining command/config/database/middleware/model/schooltime files (18).

- The final two previously uninspected repository files, `academic_assignment_pagination_repository.go` and `timetable_publication_assertion.go`, contain no direct timezone helper, schedule-lock, or school-local-date references.
- The repository-wide inventory therefore has no remaining uninspected production repository file. The known direct/helper call graph remains the callers documented in Sections 131–136, including the four `lockStaffProfileSchoolTimezone` lifecycle callers and four `lockAcademicScheduleWrite` callers in `timetable_version_repository.go`.
- No new direct DB lock caller was found in handlers, services, or other production Go packages. Handler timezone error mapping and the Platform Admin timezone endpoint are HTTP boundary behavior, not additional lock acquisitions.

### Targeted test-source review

The backend tree contains 179 Go test files, of which 119 are in the repository package. A targeted filename-based set of 55 timezone/lock/timetable/substitution/staff-lifecycle tests was selected and 52 unique files inspected for lock-helper references and relevant assertions (this is not a complete read of all 119 repository tests).

Relevant source assertions include:

- `assignment_timezone_v101_integration_test.go` checks the live catalog contract for `lock_school_timezone_row(bigint)`: SECURITY DEFINER, fixed `pg_catalog, public` search_path, FOR SHARE, no PUBLIC EXECUTE, runtime EXECUTE, no runtime UPDATE on schools, and owner `school_owner`.
- `school_timezone_lock_integration_test.go` exercises matching/stale/unconfigured/invalid/missing-school cases and verifies that a concurrent Platform Admin timezone update is blocked by the shared row lock.
- `staff_attendance_timezone_migration_integration_test.go`, `staff_substitution_v113_calendar_integration_test.go`, and `staff_substitution_v67_calendar_integration_test.go` inspect trigger definitions and cross-timezone date behavior.
- Schedule-writer, timetable-publication, staff-account lifecycle, and substitution concurrency tests inspect actual PostgreSQL advisory wait states and/or lock-order behavior.

These are source-level test expectations only; none of the tests were executed in this pass and no live catalog result is asserted.

### Migration ownership dependency found

- V103 creates `public.lock_school_timezone_row(bigint)` as SECURITY DEFINER with a fixed search_path and revokes PUBLIC, then conditionally grants EXECUTE to `school_runtime`. It does **not** explicitly `ALTER FUNCTION ... OWNER TO school_owner`.
- The catalog integration test expects the helper owner to be `school_owner`. The migration runner in `backend/cmd/migrate/main.go` supports optional `DB_MIGRATION_ROLE` by sending PostgreSQL startup option `-c role=...`; without that variable, the function owner is the migration session's effective role. The checked-in backend CI explicitly sets `DB_MIGRATION_ROLE=school_owner` and runs the ownership assertion script. Thus the intended owner is established by deployment/migration invocation, not by V103 itself.
- The existing production migration instructions must preserve this invariant: run migrations with the dedicated NOLOGIN owner role through the restricted migration login. Do not run V103 with an arbitrary login/effective role. The CI configuration is consistent with the intended path; no claim is made about a live database in this audit.
- V096 creates `school_local_date(bigint,timestamptz)` as an ordinary invoker PL/pgSQL function and does not declare a function-level search_path or explicit ACL/owner in that migration. Effective ownership/privileges therefore still require catalog verification; do not infer live PUBLIC EXECUTE or a particular owner from source alone.

### Historical migration lineage

The filename-targeted source review covered the historical IST-based functions in V049, V058, V060 and V067, then the tenant-timezone replacements in V096–V103 and V111–V113, plus V129 publication security. The old hard-coded calendar expressions are historical definitions subsequently replaced by later migrations; they are not evidence of the final installed function body. V103 and V111–V113 provide the later timezone-row lock calls for the date-sensitive trigger functions already inventoried in Section 132. This was a targeted migration review, not a scan of all 127 up-migrations and their down counterparts.

**Decision / remaining hold:** no code, SQL, migration, role, grant, or database changes. Preserve the migration owner invariant and continue with the raw SQL/migration artifact inventory and disposable-database catalog verification. No tests were run.


## 138. Targeted migration SQL lock-order and timezone lineage scan (2026-12-16)

A targeted source pass inspected 43 `.up.sql` migration files: the historical attendance/substitution/leave lock migrations (V049, V058, V060–V061, V067–V069, V072, V092, V094), V095–V114, and V115–V124 plus V127–V129. This is a targeted lineage scan, not a complete review of all 127 up-migrations or any down-migration set.

### Confirmed SQL-side lock and guard contracts

- V103 defines `lock_school_timezone_row(bigint)` as SECURITY DEFINER with a fixed `pg_catalog, public` search path, revokes PUBLIC EXECUTE, and installs calls in the attendance, student-date, and assignment effective-date guards. Its intended owner remains dependent on the migration runner's effective `school_owner` role as recorded in Section 137.
- V104 adds the school-timezone row lock and school-local date check to the substitution assignment lifecycle guard. V111–V113 replace the legacy substitution principal/staff/leave/login/timetable-history guards with tenant-local date evaluation and timezone-row locking; V111's migration assertions explicitly reject lingering `Asia/Kolkata` in the replaced function set.
- V115 requires the school schedule advisory mutex for runtime substitution and uncovered-period writes. V117 applies the same mutex guard to timetable versions, timing sets, weekday states, publications, periods, and entries, and separately enforces published-content immutability.
- V119, V121, V122, and V123 expose timetable metadata/configuration write functions that acquire or require the school schedule mutex. V129 checks that the caller already holds that mutex before appending a publication, changing version state, and recording the audit event.

### Historical timezone expressions

The scan found hard-coded `Asia/Kolkata` expressions in older V049, V058, V060, V067, V072, and V094 definitions. These are historical migration bodies subsequently replaced by school-local-date functions in V097–V102 and V111–V113 for the inspected guard paths; their presence in old migration history is not evidence that those expressions remain in the final installed function bodies. The later migration assertions and live-catalog integration tests remain the evidence needed for installed definitions.

### Remaining coverage boundary

- 43 of 127 migration up-files were inspected in this pass; 84 up-files and the down-migration set were not reviewed here.
- Deployment scripts, migration runner invocations outside the already-reviewed CI workflow, effective catalog ACLs, and the live trigger/function definitions still require their own evidence. Source inspection cannot establish installed ownership or grants.
- No migration, Go source, role, grant, schema, secret, deployment setting, or database was changed in this scan. No tests were run as part of the scan.

**Decision:** retain the Section 131 security hold and the Section 137 migration-owner invariant. Do not alter timezone-helper ACLs, schedule-lock privileges, or publisher execution capability on the basis of this partial migration inventory.


## 139. Complete migration up-file lock/timezone lineage pass (2026-12-16)

The migration inventory pass is now complete for all **127 existing `.up.sql` files** in `backend/migrations`. Section 138's 43-file targeted subset was extended by inspecting the remaining 84 files. This is a source-lineage review of migration up-files only; it is not a review of down-migrations or proof of the installed database catalog.

### Additional historical findings

- V026 introduced the original timetable period-overlap advisory lock and the original timetable entry uniqueness constraints. It predates the later school-wide schedule mutex and should be read as historical foundation, not as proof of the current lock boundary.
- V063 introduced a hard-coded `Asia/Kolkata` date in the timetable/substitution-history guard and an advisory lock for slot reuse. V070 and V071 added principal lifecycle and leave/substitution serialization, also with historical fixed-zone date expressions.
- V080 and V086 used `Asia/Kolkata` for staff-attendance date validation; V082 did so for student attendance. V087 and V089 used fixed-zone dates for teacher/class-incharge effective-date validation and used assignment-scoped advisory locks. V088 and V093 used fixed-zone dates in timetable/substitution assignment guards.
- V103 replaces the inspected attendance, student-date, assignment-effective-date, and future-substitution guard bodies with school-local date resolution and the narrowly scoped `lock_school_timezone_row(bigint)` helper. It revokes PUBLIC execution and conditionally grants execution to `school_runtime` when that role exists at migration time. The migration pipeline's role provisioning order and resulting effective ACL remain separately verified release requirements; source text alone is not installed-state proof.
- V111 and V112 replace the legacy substitution principal/staff/leave/login lifecycle guards with school timezone row locking and assert absence of the old `Asia/Kolkata` expressions in the inspected function definitions. V113 replaces the timetable/substitution-history guard with timezone-row locking. The historical expressions remain in immutable migration history and must not be mistaken for current function definitions.
- V026/V063/V070/V071/V087/V089 contain older advisory-lock schemes for narrower invariants. V115 and V117 later introduce the shared school schedule mutex for runtime substitution and timetable write paths; V119/V121/V122/V123 extend the guarded metadata/configuration functions, and V129 requires the schedule mutex before publication.
- V004 contains many identity, role, delegation, and audit triggers, but the keyword pass found no timezone or timetable schedule-lock behavior in those definitions. V014/V024 use separate platform-admin lifecycle advisory locks; those are not substitutes for the school schedule mutex.

### Scope and release decision

- **DONE:** all 127 migration up-files inventoried and searched for timezone expressions, school-local date helpers, advisory/schedule locks, and trigger/function definitions relevant to attendance, timetable, substitution, leave, and assignment lifecycle.
- **NOT REVIEWED:** migration down-files, deployment-specific migration invocations outside the audited CI workflow, and live installed function/trigger definitions and effective grants. These need independent catalog/deployment evidence.
- **NO MUTATIONS:** no source SQL, Go code, roles, grants, secrets, deployment settings, extensions, or database was changed as part of this lineage pass. No tests were run for this documentation-only audit.

**Decision:** the historical fixed-zone expressions found in V063/V070/V071/V080/V082/V086/V087/V088/V089/V093 are superseded for the inspected guard paths by V103/V111–V113. Preserve the V103 migration-owner/ACL verification and the V115/V117/V129 schedule-mutex gates. Do not infer that installed catalog definitions or ACLs are correct from migration source alone.


## 140. Critical timezone and publication rollback-path review (2026-12-16)

A targeted down-migration review covered V102–V104, V111–V113, V115, V117, V119–V124, and V129. This pass focuses on reverse behavior of the timezone helper, schedule mutex, and publication function; it is not a complete review of all down-migrations.

### Confirmed reverse behavior

- V103 down restores the prior attendance, student-date, teacher-assignment, class-incharge, and future-substitution trigger function bodies, revokes `school_runtime` execution from `lock_school_timezone_row(bigint)` when the role exists, and drops the helper. The restored bodies contain hard-coded `Asia/Kolkata` date resolution.
- V102 down likewise restores fixed-`Asia/Kolkata` teacher-subject and class-incharge effective-date guards. V104 down restores the prior fixed-zone substitution assignment lifecycle guard. V111/V112/V113 down restore fixed-zone substitution principal/staff/leave/login/timetable-history guard bodies.
- Therefore, a rollback across V102–V104 or V111–V113 is not timezone-neutral: it deliberately returns the affected guards to the legacy India-only date semantics. That may be acceptable only if the deployment's school-timezone support and tenant data policy explicitly permit the downgrade; it must not be treated as a routine zero-impact rollback for a multi-timezone deployment.
- V115 down removes the schedule-mutex triggers and helper. V117 down removes timetable write-mutex and published-content immutability triggers/helpers. V119/V121–V124 down remove or replace version metadata/configuration/readiness functions; V129 down drops `publish_timetable_version(...)`. These are capability removals, not data-preserving reversions of the feature contract.
- The observed ordering is consistent with descending migration rollback: V117 is reverted before V115, and V113/V112/V111 before V103, so later consumers are removed before the shared guard/helper they depend on. This is source-order evidence only; no rollback was executed.

### Operational gate

Any production rollback plan crossing V103 or V111–V113 must explicitly document the resulting fixed-zone semantics and verify that the affected schools are compatible before execution. Any rollback crossing V115/V117/V129 must account for the removal of schedule serialization, published-content immutability, and the publication procedure; it must not be treated as a simple code rollback while publication data or consumers remain active.

**Decision:** no down-migration was executed or changed. Add rollback compatibility to the release approval checklist. Preserve the current no-DB-mutation boundary and require an explicit deployment owner decision before any rollback touching these migrations.


## 141. Publisher-first row-lock test semantics corrected for compatible SHARE locks (2026-12-16)

The publisher-first race observer required a deeper correction after the first two observer changes did not match PostgreSQL's lock compatibility rules.

### Root cause

- V103's `lock_school_timezone_row(bigint)` performs `SELECT ... FOR SHARE` on `public.schools`.
- Publisher and competing timetable writers both request this compatible SHARE lock. A publisher holding SHARE does **not** block another writer's SHARE request. The shared row lock serializes these writes against a conflicting Platform Admin timezone UPDATE, not against other timetable writers.
- Therefore the original expectation that the competing timetable writer must wait directly on the publisher's timezone-row SHARE lock was invalid. A writer normally proceeds past the timezone SHARE lock and then waits on the shared school schedule advisory mutex. The previous generic waiter count and query-text filters were not reliable proofs of the intended ordering.

### Test design now committed (acceptance pending)

The publisher-first integration race now makes the row-lock ordering observable without changing production locking:

1. Hold the second draft's timetable-version row. Start the publisher and observe its transactionid wait after it has acquired the timezone SHARE lock and schedule mutex.
2. Start a separate test-only transaction requesting `FOR UPDATE` on that same school row, with a unique SQL comment marker. This exclusive request must queue behind the publisher's SHARE lock.
3. Start the competing legacy timetable writer. Its timezone SHARE request must queue behind the already-pending exclusive request, before it can reach the schedule advisory mutex.
4. Observe both the uniquely marked exclusive barrier and the competing school-row waiter. Release the draft barrier, wait for publication commit, allow the exclusive timezone barrier to acquire and commit, then verify the competing writer completes.

This test uses PostgreSQL's row-lock queue to prove that the writer requests the timezone lock before its later schedule-mutex acquisition. It does not assert that compatible SHARE locks block one another.

**Code commits:** `f4fd242d3331c5999d065d9f0dd6da27e81b393d`, `6a6d0c510fe820852f3b3f79a1f8114563a6aa5f`, and `acf60772e329feaf1ec192916bfe90ef858050dc`. Exact-head PostgreSQL integration acceptance is still required; this design is not marked validated until CI passes.

**Decision:** no production lock order, SQL migration, ACL, role, or database behavior was changed. Only the integration test and its diagnostic helper changed. No persistent database was touched.


## 142. Publisher-first barrier identity and blocker-chain assertion (2026-12-16)

The test-only timezone barrier now has a captured backend PID, and the competing writer assertion follows the PostgreSQL blocker graph rather than relying on a count of unrelated lock waiters.

- The test captures `pg_backend_pid()` from the exclusive timezone-barrier transaction before it starts waiting behind the publisher's existing SHARE lock.
- After the competing writer starts, `waitForPublicationLockWaitBlockedBy` requires a school-row SQL wait with `wait_event='transactionid'` whose `pg_blocking_pids(pid)` explicitly contains the captured timezone-barrier PID.
- This distinguishes the competing writer queued behind the test's exclusive school-row request from an unrelated permission-query wait or another transactionid waiter. The barrier itself is separately identified by its unique SQL comment and fail-fast result channel.
- The helper retains a bounded 15-second deadline and emits the blocker PID and observed query text on timeout. It does not change production lock behavior.

Code commits: `3663238010ebe1216985f93393a0356bcd4c32da` and `15a8a3f7af696566f97d6827eb5ca13ad605c3f4`. Exact-head PostgreSQL integration acceptance remains pending.


## 143. Publisher draft-row barrier also bound to its exact blocker PID (2026-12-16)

The publisher's initial wait assertion now uses the same blocker-identity method as the competing writer assertion:

- The test captures `pg_backend_pid()` from the transaction holding the second draft's `timetable_versions` row.
- The publisher must be in a `transactionid` lock wait whose `pg_blocking_pids(pid)` contains that exact version-barrier PID, with query text matching `%timetable_versions%`.
- This prevents an unrelated lock waiter from satisfying the publisher-first precondition. The later timezone barrier similarly identifies its exact PID and requires the writer to be blocked by that PID while executing the school-row lock query.
- The generic result-aware observer remains for the uniquely marked timezone-barrier request, where its SQL comment identifies the operation directly.

Code commit: `b69580dc6ff45961007744ca8fd737f1042193b4`. The exact-head Backend CI is queued; no acceptance is claimed yet.

## 144. Publication assertion timestamp canonicalization regression (2026-12-16)

Added focused Go test-source coverage for the timestamp portion of the V129 authorization assertion payload:

- Equivalent time.Time values represented in a non-UTC fixed-offset location and UTC produce identical canonical bytes.
- Sub-second clock differences within the same Unix second do not alter the payload, matching the documented Unix-second precision.
- Advancing the issuance instant by one full Unix second changes the payload.

This pins the existing IssuedAt.UTC().Unix() behavior without changing the canonical format, key handling, signing, database verifier, or publication call chain.

A same-second regression fixture initially added a positive 100ms offset to an issuance instant at `.987654321` seconds, which crossed into the next Unix second. Corrected the fixture to subtract 100ms and added an explicit assertion that both instants have the same `Unix()` value. The test now genuinely checks sub-second stability rather than accidentally checking a second-boundary change.

**Validation:** test source committed in `977b09bf4bae7acaebd0dcf1832cebc292368aad`; Go tests and go vet were not run.

## 145. Publication assertion key-ID allowlist regression (2026-12-16)

Added a focused test for the existing assertion key-ID contract: a 64-character ASCII identifier from the permitted character set is accepted; identifiers over the byte limit, containing separators/whitespace, or containing non-ASCII characters are rejected. No production validation logic or key lifecycle behavior changed.

**Validation:** test source committed; Go tests and go vet were not run. Database key storage, verifier, replay protection, grants and migrations remain unimplemented and blocked on deployment-owner confirmation of the PostgreSQL HMAC primitive, installation authority, trusted schema and ACL model.


## 146. Go publication assertion variable-field binding review (2026-12-16)

Completed a source-level review of the 13-field canonical payload against the documented order and V129's seven publication arguments.

- The Go serializer emits the format marker, key ID, operation, permission, actor principal, school, academic year, timetable version, effective date, normalized reason, nullable predecessor, UTC Unix-second issuance time and lowercase-hex nonce in the documented order.
- Dynamic string fields use UTF-8 byte-count length prefixes. A NULL predecessor is encoded as the exact `-1:` marker; a positive predecessor uses the ordinary length-prefixed decimal representation.
- V129 independently validates the seven actual publication arguments and currently trims/stores the reason using PostgreSQL `btrim`; its 1–500 UTF-8-octet check matches the Go reason normalizer. V129 does **not** yet read or verify the remaining assertion metadata, HMAC, freshness or nonce. Therefore this source review is Go serializer/documentation parity only, not a database authorization proof.
- Added `TestTimetablePublicationAssertionBindsEveryVariableField` to prove that changing each of the ten variable assertion fields (key ID, actor, school, academic year, version, effective date, reason, predecessor, issuance second and nonce) changes the canonical payload. Static format/operation/permission fields remain fixed by package constants.
- No production code, SQL, migration, extension, key storage, role, grant, database or API wiring changed. Go tests and `go vet` were **NOT EXECUTED**.

**Code commit:** `0f8e5dedf2d7995cbbbe03fed4ccf471a4992ccb`.

**Remaining gate:** obtain deployment-owner confirmation of the supported PostgreSQL HMAC primitive, extension installation authority, trusted schema and ACL model before designing/implementing the independent DB verifier and replay ledger. Keep V129 grants and API startup unchanged until that gate is approved.


## 147. Publication assertion cryptographic input-boundary regressions (2026-12-16)

Extended Go test-source coverage for fail-closed handling at the assertion's cryptographic boundary:

- Invalid UTF-8 reason bytes, a zero issuance timestamp and an all-zero nonce must be rejected before canonical payload signing.
- The HMAC-SHA-256 output is asserted to be exactly 32 bytes.
- The helper verifier must reject a key shorter than 256 bits and signatures of 0, 31 or 33 bytes.

This is unit-test source hardening only. It does not change the assertion wire format, signing implementation, authorization call chain, V129, database verification, key custody, replay protection, migrations, grants or startup wiring.

**Code commit:** `30546049b6701ed93134bc82529fb9203561e70a`. Go tests and `go vet` were **NOT EXECUTED**.

The independent PostgreSQL verifier remains blocked on deployment-owner confirmation of the supported HMAC primitive, extension installation authority, trusted schema and ACL model.


## 148. Publication assertion issuance timestamp lower-bound regression (2026-12-16)

Source review found that the assertion rejected Go's zero time but still accepted a non-zero timestamp before the Unix epoch. Such a value cannot be a legitimate issuance instant for this deployment contract and would only be rejected later by the planned database freshness verifier. Tightened canonicalization to fail closed when the UTC Unix-second value is zero or negative, and added a regression case for a pre-epoch timestamp. This is an input-contract guard only; it does not replace database-side freshness enforcement or activate signing in the publication call chain.

Code commits: `83d123dd0e20baabf06193c873d5f5c698810e2e` and `5f24fad1cc5f0b95b86092979b49e16a1278d9a5`. Tests and go vet were **NOT EXECUTED**. No SQL, migration, extension, key storage, role, grant, database, or API wiring changed.


## 149. PostgreSQL connection password opacity (2026-12-16)

Source review of the opt-in publisher connector found that the shared `ConnectAs` identity check used `strings.TrimSpace(password)` to decide whether a password was present. PostgreSQL passwords are opaque values: whitespace is significant, and a non-empty all-space password must not be silently rejected or normalized by a generic connection helper. Extracted identity validation and changed it to reject only an exactly empty password while continuing to reject blank usernames. The publisher-specific configuration validator retains its explicit non-blank policy, so this does not weaken the dedicated publisher credential policy.

Added focused source tests for all-space password acceptance and empty/blank credential rejection. Commits: `a072f079ab7bde3ac51ebd4136806ad38706411e` and `992e835f6beee1614528b5b10300fff2780beb50`. Tests and go vet were **NOT EXECUTED**; no connection was made and no database, migration, role, grant, secret or API startup setting changed.

## 150. Dedicated publisher password preservation at environment boundary (2026-12-16)

A follow-up trace across `config.Load`, `ValidateTimetablePublisherDatabase`, `ConnectTimetablePublisher` and the shared `ConnectAs` helper confirmed the intended split: the publisher policy rejects an all-whitespace secret as misconfiguration, but a configured nonblank password is otherwise opaque and must reach pgx unchanged. `Load` already preserves the exact environment value; the new regression assertion configures leading spaces and a trailing tab and verifies byte-for-byte preservation while validation still succeeds. No production code change was necessary.

This closes the environment-loading portion of the password-opacity review only. It does not prove successful authentication against PostgreSQL, activate publisher startup, or approve the publisher role/ACL. Tests and `go vet` were **NOT EXECUTED**. No database, migration, role, grant, secret, startup wiring or deployment setting changed.

## 151. Publisher connector and publication transaction boundary re-review (2026-12-16)

Re-read the current branch implementations of `ConnectTimetablePublisher`, `ConnectAs`, `validateDatabaseIdentity`, `NewAcademicRepositoryWithPublicationDB`, `PublishTimetableVersion`, `timetableAuthorize`, and `lockSchoolScheduleWrite`, plus the focused boundary/error-mapping tests.

Findings: the publisher helper remains opt-in; an absent credential pair returns no pool, partial/invalid credentials fail closed, the approved publisher role is required, and no runtime-identity fallback exists. `ConnectAs` uses `url.UserPassword` so reserved password characters are URL-escaped rather than concatenated into a DSN. The writer begins only on `publicationDB`, performs live authorization inside that transaction, verifies timezone before taking the per-school transaction advisory lock, reloads publication impact under the lock, and invokes V129 in the same transaction. The runtime pool is not used as a publication fallback. Existing tests cover missing-publisher fail-closed behavior and narrow `PZ001` mapping without leaking verifier detail.

No new source defect was established in this pass, so no production code was changed. This is source inspection only—not a successful restricted-role connection or a database concurrency proof. The HMAC verifier/replay ledger, transaction-local assertion transport, deployment-owner extension/ACL confirmation, restricted-runtime proof, exact-head integration validation, and authenticated School Admin visual/manual acceptance remain open or blocked as recorded in CURRENT STATUS. Tests and `go vet` were **NOT EXECUTED**; no database, migration, role, grant, secret, startup wiring or deployment setting changed.


## 152. HTTP publication reason normalization parity (2026-12-16)

A source-level trace found that the publication HTTP handler used Go's Unicode-aware `strings.TrimSpace` to reject an apparently empty reason, while the canonical assertion normalizer and V129 use PostgreSQL-compatible ASCII-space-only trimming (`strings.Trim(reason, " ")` / `btrim(text)`). Consequently, a reason consisting of a non-breaking space was accepted by the documented Go/SQL contract but rejected prematurely at the HTTP boundary.

Changed the handler's empty-reason check to trim ASCII spaces only, leaving the effective-date validation unchanged. Added a handler regression test proving a JSON non-breaking-space reason reaches the publication service unchanged. This keeps request validation aligned with the established UTF-8 byte-level assertion/V129 contract; it does not alter authorization, signing, V129, DB verification or replay protection.

**Code commits:** `71aa0c5b3fbaf788ea6cad8839b53ddaa5a66877` and `5ec13256f5e407612436c5511844b491fa1843ab`; the JSON Unicode-escape fixture correction is `0ef7c66301f8baea8720d35d55f3868af356da92`. Tests and `go vet` were **NOT EXECUTED**. No database, migration, extension, key, role, grant, secret or startup wiring changed.


## 153. Publication reason normalization consistency in the impact plan (2026-12-16)

- Follow-up review found that the impact loader called `normalizeTimetablePublicationReason` only as a validation check, then stored the original untrimmed request value in `candidate.Reason`. The publication writer later passes `impact.Plan.Reason` to V129, whose `btrim(text)` stores the ASCII-space-trimmed value. This left the read-only preview plan carrying a different reason representation from the eventual persisted publication and from the canonical HMAC payload.
- The loader now retains the normalized value returned by the shared helper and assigns it to `candidate.Reason`. This makes preview plan, writer argument, V129 persistence and future assertion serialization converge on the same normalized reason bytes. Non-ASCII whitespace remains untouched, matching PostgreSQL `btrim`.
- Source change: `ed9d23ccc7f39c26e09b0d8e528528b9ab64aa3a`. Existing helper tests cover ASCII trimming, non-ASCII whitespace, UTF-8 byte limits, invalid UTF-8 and NUL. **NOT EXECUTED:** Go tests, PostgreSQL integration and `go vet` remain pending; no DB, migration, extension, role, grant, key or API-startup change was made.


## 154. Publication append-plan reason contract parity (2026-12-16)

- A follow-up trace after Section 153 found a second normalization boundary: `PrepareTimetablePublicationAppend` still used `strings.TrimSpace` plus a 500-rune limit. That silently re-trimmed non-ASCII whitespace and accepted reasons whose UTF-8 representation exceeded V129's 500-byte limit, even though the impact loader had already normalized the value.
- The append planner now calls the shared `normalizeTimetablePublicationReason` helper and carries its exact normalized result into `TimetablePublicationAppendPlan.Reason`. Obsolete `strings`/`unicode/utf8` imports were removed. Resolver regression coverage now checks 500-byte acceptance, 502-byte rejection, and preservation of non-ASCII whitespace under PostgreSQL `btrim` parity.
- Source commits: `8b60f9dc`, `447da90b`, `29cf647a`. **NOT EXECUTED:** Go tests, gofmt, PostgreSQL integration and `go vet` remain pending. No database, migration, extension, role, grant, key or API-startup change was made.


## 155. Publication append-plan PostgreSQL DATE year-zero parity (2026-12-16)

- Continued the append-plan contract review and found that Go's date parser accepts year zero, while PostgreSQL DATE does not. The canonical assertion builder already rejects year-zero effective dates, but the standalone append planner did not, allowing a candidate/boundary domain that cannot be represented identically by the database.
- The planner now rejects year-zero academic-year start/end boundaries and year-zero effective dates, and explicitly requires the effective date to round-trip in canonical `YYYY-MM-DD` form. Regression cases cover a year-zero candidate date and both academic-year boundaries.
- Source commits: `ba8aaf1f` and `493751f2`. **NOT EXECUTED:** Go tests, gofmt, PostgreSQL integration and `go vet` remain pending. No DB, migration, extension, role, grant, key or API-startup wiring changed.


## 156. Affected-date expansion PostgreSQL DATE parity (2026-12-16)

A follow-up date-domain trace found that `TimetablePublicationAffectedDates` still accepted Go year-zero dates even though PostgreSQL DATE cannot represent year zero. It also relied only on `time.Parse` without explicitly requiring canonical `YYYY-MM-DD` round-tripping. This left the affected-date expansion helper with a wider input domain than the append planner, assertion serializer and database.

The helper now rejects year-zero start/end values and non-canonical date strings before expanding the half-open interval. Added regression cases for year-zero start/end and non-canonical start/end. This is Go source/test hardening only; it does not change SQL, V129, signing, database verification, key custody, replay protection, migration, grants or API startup wiring.

**Code commits:** `08db3b62e582c21d576d3cd5aa598952372615b2` and `9e647612fd970308e2acfad5358c89fbea5b7d21`. Go tests, gofmt, PostgreSQL integration and `go vet` were **NOT EXECUTED**.


## 157. Canonical PostgreSQL DATE parser across publication helpers (2026-12-16)

The Section 156 finding was narrower than the remaining date surface. Resolver inputs, ledger-row effective dates, the selected-publication interval helper, and append-planner ledger rows still had independent `time.Parse` calls. Those paths could accept year-zero or non-canonical date strings even though affected-date expansion and append candidates now reject them.

Added one shared `parseTimetablePublicationDate` guard (PostgreSQL DATE year >= 1 plus exact `YYYY-MM-DD` round-trip) and routed resolver scope/date inputs, publication ledger dates, selected/successor interval dates, and append-planner boundaries/ledger rows through it. Added focused regression coverage for resolver dates, academic-year end values, and invalid existing ledger rows. This remains standalone Go source hardening; no DB or migration behavior was changed.

**Code commits:** `483f914e7ca86c3e232ee5617905979736edd32a` and `98cfca02fd81d5950400e86eb458db59ddc2e023`. Go tests, gofmt, PostgreSQL integration and `go vet` were **NOT EXECUTED**.


## 158. Publication impact loader and conflict evaluator date-domain parity (2026-12-16)

A follow-up call-chain scan after Section 157 found two remaining publication-specific date parsers outside the resolver/append-plan path:

- `effectiveTimetableEntriesForPublicationDate` parsed each impact date directly with `time.Parse`, and the impact loader validated the requested effective date the same way. Go accepts year zero, so these paths still admitted a date PostgreSQL DATE cannot represent.
- `FindTimetablePublicationScheduleConflicts` independently parsed affected dates and then reparsed them for weekday calculation, also leaving year-zero acceptance in the publication conflict evaluator.

Both paths now call the shared `parseTimetablePublicationDate` helper. The impact evaluator uses the validated parsed date for weekday selection. Added focused test-source cases for year-zero and non-canonical impact dates and year-zero conflict-evaluator dates. This closes the remaining independently identified date-parser paths in the publication impact pipeline; it is source/test review, not runtime validation.

**Code commits:** `719a770dcbbf2be584e5ecd51827b959b385741a`, `4ee160d48e65f75c9aa547163101e0575f8b3d08`, `e329086402a5edb4c718f25756db4de56e448df2`, `7db41e0072b4286ef6f171a9e212082968de9b49`, `6c561bbd1d766f326b3818156f6b4cefb82eab05`. Go tests, gofmt, PostgreSQL integration and `go vet` were **NOT EXECUTED**. No SQL, V129, migration, database, extension, key, role, grant or API startup wiring changed.


## 159. Final publication date-parser consolidation (2026-12-16)

After Section 158, a targeted inspection of the append planner and resolver found remaining direct date parsing used only for sorting validated ledger rows, plus a separate direct parser in the affected-interval helper. Although malformed rows were rejected later, the sorting comparators silently fell back to publication IDs when parsing failed, leaving unnecessary independent parser behavior in the canonical path.

The resolver and append planner now sort canonical `YYYY-MM-DD` strings lexicographically (which is chronological for fixed-width ISO dates), with publication ID as the stable tie-breaker. `TimetablePublicationAffectedDates` now validates both half-open interval endpoints through `parseTimetablePublicationDate`. The shared parser is therefore used at the impact loader, conflict evaluator, resolver, append planner, selected/successor interval and affected-date boundaries; date ordering no longer reparses strings.

**Code commit:** `e79e857b65061e84a64c36cc7381d5484eaac930`. Go tests, gofmt, PostgreSQL integration and `go vet` were **NOT EXECUTED**. No SQL, V129, migration, database, extension, key, role, grant or API startup wiring changed.


## 160. Resolver lineage and precedence ordering without date reparsing (2026-12-16)

A final scan of `timetable_publication_resolver.go` found three remaining `time.Parse` calls in chain lineage validation and scope-candidate ordering. Every ledger effective date is already validated by `parseTimetablePublicationDate` before it enters these sort/selection paths. The repeated parses were therefore redundant and left avoidable fallback behavior in the ordering logic.

Replaced those conversions with direct comparisons of canonical fixed-width `YYYY-MM-DD` strings. Lexicographic order is chronological for this representation; publication ID remains the deterministic tie-breaker, and the existing date-domain validation remains the single parser boundary. No resolution precedence or chain semantics were intentionally changed.

**Code commit:** `7ec543d0db9e562e6528e351ad5e59dd522bb7f7`. Exact-head Backend/Frontend CI is pending. No SQL, V129, migration, database, extension, key, role, grant or API startup wiring changed.


## 161. V129 SECURITY DEFINER direct-invocation trust-boundary gap (2026-12-16)

A targeted call-boundary review of `000129_publish_timetable_version.up.sql`, `timetable_publication_writer.go`, `timetable_publication_assertion.go`, `timetable_repository.go`, `academic_repository.go`, and the V129 detachment integration test establishes that the current V129 function is not independently safe as an executable database boundary.

**Confirmed function contract and grants**
- V129 is `SECURITY DEFINER`, owned by `school_owner`, fixes `search_path=pg_catalog, public`, revokes PUBLIC EXECUTE, and conditionally grants EXECUTE to `school_runtime`.
- Inside the function, the supplied actor is checked only for an active `public.users` row belonging to the supplied school. The function does not evaluate the application's live effective RBAC permission `timetable.manage`.
- The function verifies that the transaction already holds the school schedule advisory mutex. It does not verify that the school timezone row lock is held.
- It rechecks version readiness, draft status, academic-year scope, chain predecessor and one-publication-per-version. It does not independently re-run the Go impact loader's full detached-entry / active-substitution / uncovered-record checks.
- The SQL comment documents caller obligations (timezone lock, mutex, complete impact revalidation), but a comment is not an enforceable guard.
- The Go writer currently performs live `timetable.manage` authorization, timezone-row locking, schedule-mutex acquisition and impact reload before calling V129. This protects that one supported service call path, not direct SQL invocation by another EXECUTE grantee.
- The HMAC assertion package and the `PZ001` error mapping exist as source scaffolding, but the writer does not construct/sign/transport an assertion and V129 does not independently verify one. The database verifier/replay boundary is therefore not active.

**Direct-call consequence**
A caller holding V129 EXECUTE can supply the ID of any active user in the target school and, after acquiring the schedule mutex, call the function without proving that actor's `timetable.manage` permission, the timezone-row lock, or the Go impact-loader result. The function's own readiness/chain checks do not substitute for those three checks. The migration's `school_runtime` EXECUTE grant makes this more than a hypothetical private-function concern; the exact effective role membership/ACL of the dedicated `school_timetable_publisher` connection still requires deployment-equivalent evidence.

**Release disposition — BLOCKED**
- Do not treat V129's current caller convention as a database-enforced security boundary, and do not enable/approve publisher use based solely on the Go writer path.
- Before activation, implement and test an owner-controlled database assertion verifier that binds the exact operation, permission, actor, tenant, academic year, version, date, normalized reason and predecessor; verifies HMAC with an approved PostgreSQL primitive/key-custody model; enforces freshness and one-time nonce/replay protection; and proves the required authorization/lock/impact evidence in the same transaction.
- Until the verifier and effective ACL are proven, remove broad application-role invocation from the approved deployment design or keep publication disabled. Do not guess an extension, create keys, alter roles/grants, or modify a deployed database in this source-only batch.
- Add PostgreSQL negative integration cases for direct calls with no assertion, wrong tenant/actor/permission, missing timezone lock, missing mutex, stale/replayed assertion, and impact that would detach future operational records. Positive tests must prove the exact publisher connection can publish only after the complete guard passes.

**Source call-site inventory**
- Production Go call site found: `AcademicRepository.PublishTimetableVersion` in `timetable_publication_writer.go`.
- Direct SQL call also exists in `timetable_publication_detachment_integration_test.go` as a V129 reason-input test helper; it intentionally tests SQL input guards and is not a production caller.
- No other production Go invocation of `publish_timetable_version` was found in the reviewed backend source tree.

No code, SQL migration, role, grant, extension, key, deployment setting, or database was changed in this audit. Exact-head PostgreSQL integration and `go vet` remain pending.


## 162. HMAC assertion verifier and transaction-local transport design (2026-12-16)

This section converts the V129 gap in §161 into an implementable protocol. It is a source/design decision only; it does not select or install a PostgreSQL crypto extension and does not activate publication.

### A. Trust boundaries and responsibilities

1. The authenticated Go publication writer is the only assertion signer. It must perform the live `timetable.manage` RBAC check and full publication-impact reload in the same publisher transaction that will call V129. The preview endpoint is never an authorization token.
2. The signing key is a dedicated timetable-publication HMAC key, distinct from JWT, TOTP, Parent OTP and database passwords. The key must be supplied through the deployment secret manager, never SQL, migration source, logs, audit metadata, API input or repository files. Key ID is public metadata; key material is not.
3. The database verifier reads the corresponding key from an owner-controlled key store that neither `school_runtime` nor `school_timetable_publisher` can SELECT/INSERT/UPDATE. Only the verifier owner context may read it. The publisher role receives EXECUTE on the guarded publication entry point, not key-store access.
4. V129 must reject a missing, malformed, stale, future-dated, wrong-key, wrong-operation, wrong-permission, wrong-actor, wrong-tenant, wrong-version, wrong-date, wrong-reason, wrong-predecessor or replayed assertion before any publication/audit/version write.
5. HMAC proves that the trusted signer approved the exact publication arguments after its checks; it does not make a compromised signer trustworthy. The runtime DB identity must not be able to access the signing key or the publisher credential.

### B. Wire contract — keep the existing canonical bytes

Use `TimetablePublicationAssertion.CanonicalBytes` unchanged as the byte-level contract: format/version, key ID, fixed operation, fixed `timetable.manage` permission, actor principal, school, academic year, timetable version, canonical effective date, PostgreSQL-`btrim` normalized reason, nullable predecessor marker, UTC Unix issue second, and 32-byte nonce hex. Length prefixes are UTF-8 byte lengths, not character counts. HMAC is SHA-256 and signatures are exactly 32 bytes.

The database must independently reconstruct the canonical bytes from the actual V129 arguments plus the assertion metadata. It must not trust a caller-supplied payload string as the source of truth. The Go canonicalization test vectors become cross-language SQL verifier fixtures, including non-ASCII reason bytes, embedded delimiters/newlines, NULL/non-NULL predecessor and the exact 500-byte boundary.

### C. Transaction-local transport

Preferred transport is explicit assertion metadata on the guarded SQL call (key ID, issue timestamp, nonce, signature), with V130 replacing the V129 signature atomically. Do not rely on session-level custom GUCs: pooled connections can leak session state. If implementation uses transaction-local `set_config(..., true)`, it must set all values after `BEGIN`, verify the exact same backend/transaction at the function boundary, clear/overwrite on every path, and still reconstruct the signed bytes from function arguments. Explicit function parameters are simpler to audit and avoid ambient mutable state.

The writer sequence is fixed:
1. Begin on the dedicated publisher connection.
2. Perform live RBAC authorization for the actor/school/`timetable.manage`.
3. Acquire the school timezone row lock, then the school schedule advisory transaction lock, in that order.
4. Load version/academic-year scope and full publication impact under those same locks; reject any blocker/conflict.
5. Derive the exact predecessor and normalized publication reason from the final impact plan.
6. Generate a fresh 256-bit nonce and issue time immediately before signing. Sign the exact final arguments; never reuse the assertion for a changed plan or retry.
7. Call the guarded database publication entry point with the assertion metadata; commit only after it returns the immutable publication row.

The SQL entry point must also enforce the lock order itself for direct callers: lock/verify the school's timezone row first, then acquire the schedule advisory transaction lock. This removes reliance on a caller comment and makes lock ownership a property of the function's own transaction. The existing Go pre-locks are re-entrant within the same transaction. Keep one documented lock-order contract across publisher, legacy timetable writers and substitution writers.

### D. Database verification and replay rules

- Use an approved cryptographic HMAC-SHA-256 implementation installed in an owner-controlled schema and schema-qualify the verifier call under a fixed safe `search_path`. Preferred candidate is `pgcrypto.hmac` (or the deployment-approved extension schema); this is only a candidate, not an assumption that the extension exists or may be installed.
- Key table records are versioned by key ID and contain key bytes plus validity state. No key bytes are returned to the application by SQL. Rotation permits a short overlap of current/retiring keys; retired keys are rejected after their explicit cutoff.
- Enforce a narrow freshness window (initial proposal: issue time no more than 30 seconds old and no more than 5 seconds in the future, evaluated against database time). Deployment owners must approve clock synchronization and window before implementation.
- Persist `(key_id, nonce)` under a unique constraint in an owner-only replay ledger in the same transaction, after signature/freshness verification and before the publication insert. A committed assertion can never be consumed twice. A rolled-back attempt leaves no publication and no committed nonce; a retry must create a new nonce and signature.
- Return one stable generic SQLSTATE (reserved `PZ001`) for all assertion failures. Do not leak whether actor, key, signature, nonce or freshness failed. Preserve existing business SQLSTATEs for ordinary publication conflicts/readiness failures.
- The verifier must bind all actual function arguments and fixed operation/permission constants. It must not accept caller-selected operation or permission values.

### E. Direct-call and regression matrix

Required PostgreSQL integration tests, using the actual restricted publisher login and a separate runtime login:
- Valid assertion succeeds once; same assertion replay fails; a new nonce for an otherwise identical authorized publication is evaluated against normal version/chain rules.
- No assertion, truncated/oversized signature, altered signature, wrong key ID, unknown/retired key, stale issue time and future issue time all fail with `PZ001` and leave publication count, version status and audit rows unchanged.
- Tampering each signed field (actor, school, academic year, version, effective date, reason, predecessor) fails before writes.
- Runtime role cannot execute the guarded function, cannot read keys/replay rows, and cannot mutate the key store. Publisher role cannot read keys/replay rows or directly insert publications/update versions.
- Cross-school actor/version combinations fail. A caller cannot skip timezone locking or schedule serialization; the function acquires locks in the canonical order itself.
- Impact blocker fixtures (future uncovered decision and active substitution detached by replacement) remain unpublishable. The assertion signer must not be called if the impact plan contains any blocker/conflict.
- Assert all failed cases are atomic: no publication ledger row, no published version transition and no success audit event.

### F. Decisions intentionally not made

Do not implement V130 or change V129 grants until deployment owner confirms: (a) approved HMAC primitive and exact installed schema/function signature, (b) authority and rollback plan for extension installation, (c) key provisioning/rotation/custody and clock synchronization, (d) the exact publisher/runtime login and effective membership/ACL, and (e) whether the publisher is a separate service boundary or merely a separate DB pool in the same process. No extension, role, key, grant, migration or database was changed in this design batch.


## 163. Publisher activation wiring and CI capability audit (2026-12-16)

This source-only audit checked whether the §162 design can be implemented safely against the currently committed startup and CI topology.

### Findings

1. `ConnectTimetablePublisher` exists in `backend/internal/database/connection.go`, and configuration validation requires the optional `TIMETABLE_PUBLISHER_DB_USER` / password pair together. However, `backend/cmd/api/main.go` still calls only `database.Connect(ctx, cfg)` and constructs `repository.NewAcademicRepository(db)`. It never calls `ConnectTimetablePublisher` or `NewAcademicRepositoryWithPublicationDB`. Therefore the dedicated publisher connection is not wired into the running API at all; the current production writer returns `ErrTimetablePublisherUnavailable` even if the optional credentials are configured.
2. `backend/.env.example` documents no publisher credential pair, and `.github/workflows/backend-ci.yml` provisions only `school_owner`, `school_migrator` and `school_runtime`. It does not create a `school_timetable_publisher` login, grant a publisher-only function privilege, or test its effective ACL.
3. Backend CI uses the stock `postgres:18` service and the inspected workflow does not install or enable `pgcrypto` (nor any other HMAC extension). This is not evidence that a deployment lacks the extension; it is evidence that the current CI contract does not provision or assert the crypto primitive needed by V130. V130 cannot safely assume it exists.
4. V129 explicitly grants `public.publish_timetable_version(...)` EXECUTE to `school_runtime`; it does not grant the function to `school_timetable_publisher`. V129 also requires the caller to pre-acquire the timezone row lock and schedule advisory mutex, while the SQL function verifies only the latter. Thus simply wiring the optional pool or renaming the login would neither close direct runtime invocation nor establish the §162 trust boundary.
5. `TimetablePublicationAssertion`, canonical serialization, nonce generation, HMAC-SHA-256 signing and signature verification are currently Go-side primitives with unit tests. The production publication writer does not construct/sign an assertion or transport it to SQL. No database verifier or replay ledger exists in the inspected V129 migration.

### Disposition

- Do not wire the optional publisher pool into API startup as an isolated change: V129 has no DB assertion verifier and the dedicated login is not provisioned/granted by the committed CI contract. Doing so could expose a misleading partially activated publisher path without the required DB trust boundary.
- Do not grant the dedicated role or revoke runtime EXECUTE speculatively. Both changes require the deployment owner's effective ACL/login inventory and a coordinated guarded-function migration.
- Do not add a V130 migration using assumed `pgcrypto`; first make the CI disposable PostgreSQL service explicitly provision the approved primitive and dedicated publisher role, then assert the actual role capabilities in integration tests.
- The safe next implementation batch, after deployment decisions are supplied, is a coordinated change across V130, CI provisioning/ACL assertions, API startup pool wiring, repository constructor injection, and writer assertion signing/transport. These must land together behind fail-closed configuration, not as independent partial changes.

No application code, migration, extension, role, grant, secret, DB or deployment setting was changed in this audit.


## 164. V129 function ownership added to migration-owner CI audit (2026-12-16)

A narrow test-intent gap was safe to close without changing database state or activating the publisher: `backend/scripts/assert_migration_object_ownership.sql` already verifies that protected SECURITY DEFINER functions are owned by the NOLOGIN migration owner, but its explicit function inventory omitted `public.publish_timetable_version`.

Added `('publish_timetable_version', TRUE)` to that inventory. The existing CI step runs this read-only assertion after all migrations have been applied, so a future ownership regression in V129 now fails the migration-owner audit. The V129 migration's own assertions still check its exact signature, owner, SECURITY DEFINER flag, fixed search_path, PUBLIC EXECUTE revocation and intended runtime grant; this addition extends the cross-migration ownership inventory rather than replacing those checks.

This does not solve the direct-call authorization gap, runtime EXECUTE grant, absent database HMAC verifier/replay ledger, missing publisher login provisioning, or API startup wiring. It does not create the publisher role or alter any grant. The change is a CI test-intent change and will naturally trigger the normal PR backend workflow; no duplicate/manual workflow dispatch was made.


## 165. V129 migration-owner audit now pins search_path and PUBLIC ACL (2026-12-16)

Extended the existing read-only `assert_migration_object_ownership.sql` CI check beyond owner/SECURITY DEFINER identity for the exact V129 signature. It now independently requires the function's `proconfig` to contain exactly the pinned `search_path=pg_catalog, public` setting and rejects any PUBLIC EXECUTE ACL entry (including an implicit/default ACL expansion).

The check resolves the exact seven-argument function through `regprocedure`, avoiding an ambiguous name-only match. This complements the V129 migration's own security assertions and makes the migration-owner audit explicitly cover the two critical SECURITY DEFINER hardening properties. It does not alter grants or remove the existing `school_runtime` EXECUTE grant; direct-call authorization remains a separate blocked trust-boundary issue.

This is a CI test-intent change only. No database, role, grant, migration, extension, secret or deployment setting changed. No manual workflow dispatch was made.


## 166. Publication direct-call test boundary review (2026-12-16)

Reviewed the current publication writer unit tests and V129 migration/CI path. The Go tests cover the fail-closed publisher connection boundary (no fallback to the runtime pool), dedicated PZ001 error mapping, and HMAC canonicalization/signature primitives. They do not execute the V129 SQL function as `school_runtime`, nor do they prove that a direct caller is rejected for missing or invalid authorization evidence.

The CI migration-owner audit runs after migrations and now checks the exact V129 function owner, SECURITY DEFINER flag, pinned search path and PUBLIC EXECUTE absence. The runtime privilege audit inventories effective function EXECUTE ACLs, but it is observational and intentionally does not assert that the current V129 runtime grant is safe.

No SQL direct-call negative test was added: V129 has no database-side assertion verifier/replay ledger, and its current runtime EXECUTE grant remains an acknowledged trust-boundary defect. Adding a test that treats the current behavior as an acceptable contract would institutionalize the bypass; adding a rejection test would fail until the separately approved verifier and publisher ACL contract exist. Keep this test gap explicit and blocked rather than masking it with a mock or a test-only grant change.

No database, role, grant, migration, extension, secret, or deployment setting changed. No duplicate CI workflow was dispatched.


## 167. Publication API capability fails closed when unavailable (2026-12-16)

Added a handler-level regression test for both timetable publication preview and publish endpoints when the configured timetable management service does not implement the optional publication capability. The handler must return HTTP 503 and must not attempt a preview or publish operation. The test keeps the base management interface satisfied while intentionally omitting the publication interface, so it exercises the actual runtime type-assertion boundary rather than a nil-handler shortcut.

This is an API availability boundary only; it does not establish database authorization or make V129 direct invocation safe. The existing authenticated actor/school context and service-level checks remain separate controls. No database, role, grant, migration, extension, secret or deployment setting changed. The new test has not yet been executed in CI.


## 168. Publisher-unavailable API response and route boundary (2026-12-16)

Reviewed the production route registration in `backend/cmd/api/main.go`: both publication preview and publish are behind `AuthMiddleware` and `RequirePermission("timetable.manage")`. The API startup still constructs the ordinary academic repository without a dedicated publication DB, so the writer's existing `ErrTimetablePublisherUnavailable` can reach the HTTP error mapper.

Added an explicit mapping of that sentinel to HTTP 503 with stable code `timetable_publisher_unavailable` and a generic operator-facing message. Added a handler test asserting the status/code and ensuring internal database/connection details are not exposed. The separate handler capability-absent regression from §167 also covers HTTP 503 when the optional publication service interface is not implemented.

This makes the existing fail-closed configuration state observable as service unavailable rather than an internal-server error; it does not wire or enable a publisher connection. Route registration already applies authentication and `timetable.manage`; no route permission changes were needed. No database, role, grant, migration, extension, secret or deployment setting changed. CI execution remains pending.


## 169. Publisher configuration startup validation and route authorization tests (2026-12-16)

Source review found `ValidateTimetablePublisherDatabase` and `ConnectTimetablePublisher` already reject partial credentials and identities other than `school_timetable_publisher`, and the connection helper does not fall back to the runtime DB identity. However, API startup called only `ValidateDatabase`; the optional publisher validation was not invoked, so a malformed partial pair could be silently ignored while the API continued with publisher disabled.

API startup now calls `ValidateTimetablePublisherDatabase` immediately after ordinary database configuration validation. This validates configuration only; it does not open a publisher pool, alter the runtime identity, or activate publication. The example environment file documents both optional variables and explicitly says to leave them blank until separately approved/provisioned.

Extended the existing live-permission route test with publication preview and publish cases. Requests without `timetable.manage` must be forbidden; authorized requests proceed to the handler's existing unavailable-capability response. This confirms route middleware enforcement without implying that the DB direct-call trust boundary is fixed.

No database, role, grant, migration, extension, secret or deployment setting changed. Source/test changes are committed; CI execution is pending.


## 170. Isolated API startup validation regression coverage (2026-12-16)

Extracted the optional publisher credential check into `validateTimetablePublisherStartupConfig`, which is called by API startup after ordinary database configuration validation. This keeps the behavior testable without invoking `run()`, opening a database connection, or creating a publisher pool.

Added a table-driven API-package test for four states: publisher disabled (accepted), approved dedicated publisher identity (accepted), partial credentials (rejected), and runtime identity (rejected). This specifically protects the startup call-site contract, complementing the lower-level config parser/validator tests. It does not test or enable network connectivity, role provisioning, or SQL authorization.

No database, role, grant, migration, extension, secret or deployment setting changed. The change is source/test-only; CI execution is pending.


## 171. API database-pool ownership and shutdown lifecycle review (2026-12-16)

Reviewed the API startup and shutdown path, the database connection helpers, and the academic repository constructors.

- The API currently opens exactly one database pool through database.Connect(ctx, cfg), which uses the ordinary runtime identity. The pool is closed by defer db.Close() in run(); this covers router-construction/listen failures, unexpected server termination, and the normal signal-driven shutdown return path.
- The HTTP server uses a bounded graceful-shutdown context. If graceful shutdown fails, the code force-closes the server and still waits for the Serve goroutine before run() returns and the runtime pool defer executes. No additional pool lifecycle hook is required for the currently wired single-pool topology.
- ConnectTimetablePublisher returns a separately authenticated pool but does not transfer cleanup ownership to a repository. NewAcademicRepositoryWithPublicationDB stores the supplied connection and does not close it; this is appropriate for a non-owning repository, but any future API composition that opens the publisher pool must retain the pool handle and close it explicitly on every exit path.
- Current API composition uses NewAcademicRepository(db), not NewAcademicRepositoryWithPublicationDB; the publication writer therefore remains unavailable and cannot silently use the runtime pool. Do not wire the optional pool until deployment identity, effective ACL, database-side assertion verification, key custody/rotation, and cryptographic implementation approvals are complete.
- No lifecycle defect requiring a source change was found in the currently active single-pool startup/shutdown path. A premature generic pool-manager abstraction or a test-only factory seam would add complexity without exercising a live second-pool lifecycle, so neither was introduced.

No database, role, grant, migration, extension, secret, or deployment setting changed. No persistent database was accessed and no duplicate CI workflow was dispatched.


## 172. HMAC assertion writer-to-database integration gap (2026-12-16)

Re-read the current assertion implementation, publication writer, writer tests, and V129 migration as one end-to-end trust-boundary path.

- Go provides canonical field encoding, a 256-bit random nonce generator, HMAC-SHA-256 signing, and constant-time MAC comparison. Unit tests cover canonicalization, variable-field binding, key/signature length rejection, nonce generation, and tamper detection.
- These primitives are not integrated into the production writer. PublishTimetableVersion currently performs live authorization and lock/impact checks, then calls V129 with only actor, school, academic year, version, effective date, reason, and expected predecessor. It does not create an assertion, select a key ID/key, sign the attempt, or transport payload/signature metadata.
- V129 currently accepts those seven ordinary arguments and has no independent HMAC verifier, trusted key lookup, issuance-time freshness check, or nonce replay ledger. Its active-school actor check is not equivalent to effective timetable.manage authorization. The migration still grants EXECUTE to school_runtime when that role exists.
- Consequently, the Go signing tests prove only the standalone cryptographic primitive. They do not prove that a publication attempt is authenticated at the database boundary, nor prevent a caller with function EXECUTE from bypassing the Go writer's RBAC and impact revalidation.
- The existing PZ001 error mapping is preparatory only: V129 does not currently emit PZ001 for assertion rejection. Do not add a test asserting database-side rejection until the verifier exists; do not treat a mock verifier as end-to-end evidence.
- Safe next implementation remains gated on deployment-owner decisions: approved database-side cryptographic primitive and installation authority; trusted schema/owner boundary; key custody, key IDs, rotation and revocation; clock synchronization and freshness window; actual publisher login identity and effective ACL; and the dedicated API pool lifecycle. Once supplied, implement a coordinated guarded-function migration, explicit assertion transport, owner-only key/replay storage, lock-order enforcement, and direct SQL negative/replay/tenant-isolation tests before enabling publication.
- No source, database, role, grant, migration, extension, secret, or deployment setting changed in this audit. No persistent database was accessed and no duplicate CI workflow was dispatched.


## 173. PostgreSQL publication security test-fixture readiness (2026-12-16)

Reviewed the existing PostgreSQL integration-test conventions, V117 runtime-role guard test, V118 constraint test, publication impact/detachment/race/uniqueness tests, and the read-only runtime privilege audit script.

- The repository already has a disposable PostgreSQL integration fixture (newStaffLeaveIntegrationFixture) that provisions isolated school/academic-year context and supports rollback-scoped tests. Publication impact, detachment, race, uniqueness, and resolver behavior are already covered by dedicated PostgreSQL integration tests.
- Existing direct-role testing is opt-in through RUN_POSTGRES_INTEGRATION_TESTS=1; the V117 runtime guard test additionally requires explicit STAFF_SUBSTITUTION_RUNTIME_DB_USER=school_runtime and a password. It temporarily grants INSERT/sequence privileges and revokes them in cleanup. This pattern must only ever run against a disposable, explicitly provisioned integration database—not school_management or any shared environment.
- The existing V117 proof demonstrates the project's established approach for testing a restricted runtime login against direct SQL operations, but it does not test V129 publication function execution or assertion verification. V118 tests SQLSTATE/constraint behavior using savepoints, which is suitable for future negative verifier cases.
- backend/scripts/audit_runtime_db_privileges.sql is explicitly read-only and captures actual session/current role, transitive membership, effective schema/table/sequence/function privileges, ownership, SECURITY DEFINER settings, and RLS policy inventory. It is useful evidence for a future dedicated publisher identity, but it audits a caller-supplied role and cannot establish the identity used by an API process unless run through that exact connection.
- Once an approved guarded publication function and dedicated publisher identity exist, the test plan can reuse the fixture and role-pool patterns: (1) no assertion / malformed assertion rejected; (2) one-field tamper and wrong school rejected; (3) valid assertion accepted once; (4) same nonce replay rejected; (5) expired/future-issued assertion rejected; (6) runtime role cannot execute guarded publication; (7) publisher role cannot DML publication ledger or update version rows directly; (8) cross-tenant actor/version pairing rejected; (9) failure leaves publication ledger, version state, and audit ledger unchanged. Use savepoints for expected SQL errors and verify state after each rejection.
- A direct SQL caller must be tested independently of the Go repository writer. A Go-only mock or writer integration test cannot prove the database boundary. Tests must connect with the actual dedicated publisher/runtime login identities and inspect effective privileges from those exact sessions.
- Current blocker remains unchanged: no verifier/key store/replay ledger exists, and V129 intentionally still grants EXECUTE to school_runtime. Therefore no direct-call rejection test can truthfully pass today. Adding a test that codifies the current bypass, or adding a negative assertion that fails on the current migration, would either institutionalize the defect or leave CI knowingly red. Defer those tests until the coordinated verifier/ACL migration is approved.
- No source/test/SQL changes were made. No database was connected, no roles/grants/migrations/extensions/secrets/deployment settings changed, and no CI workflow was dispatched.



## 174. Explicit runtime EXECUTE warning in privilege audit (2026-12-16)

Updated backend/scripts/audit_runtime_db_privileges.sql with a focused, read-only publication-boundary result for the exact V129 function signature. The report now distinguishes a missing function, a restricted runtime role, and the known review-required state where the audited role can directly execute the SECURITY DEFINER publication function. It includes the audited role, function owner, and SECURITY DEFINER flag.

This is intentionally a visibility/control-evidence improvement, not a remediation: V129 still grants EXECUTE to school_runtime, so the expected current result for that role is REVIEW_REQUIRED. The audit does not change ACLs, fail CI on the known pre-existing state, or imply that publication is safe. It also does not prove which identity a running API process uses; the script must be run through the exact connection being audited.

The script remains read-only. No database was connected, no role/grant/migration/extension/secret/deployment setting changed, and no direct publication security test was added before the verifier exists.


## 175. Assertion canonicalization and key-custody boundary review (2026-12-16)

Compared the Go assertion encoder, signing primitives, publication writer callsite, API configuration, and example environment file.

- Canonical contract currently binds format version, key ID, operation, permission, actor, school, academic year, timetable version, effective date, PostgreSQL-compatible normalized reason, nullable predecessor, UTC Unix-second issue time, and 32-byte nonce. Variable fields are UTF-8 byte-length-prefixed; nullable predecessor uses the unique -1: marker. Go tests cover field mutation, UTF-8 byte lengths, NUL rejection, PostgreSQL date compatibility, UTC/second precision, nonce generation, and HMAC tamper detection.
- No database-side implementation of this canonical encoder/verifier exists in V129. The Go package verifies only caller-supplied payload/signature/key bytes; it does not resolve a trusted key ID or enforce freshness/replay.
- The production writer still does not construct or sign an assertion. It invokes V129 with the seven legacy publication arguments. Therefore no existing runtime key selection or key rotation behavior can be claimed.
- Configuration currently has dedicated publisher DB credentials, TOTP encryption current/previous keys, and a separate Parent OTP HMAC key. There is no timetable-publication assertion key configuration or keyring. Reusing TOTP encryption material or Parent OTP HMAC material for timetable publication would violate their separate purpose boundaries and is explicitly not proposed.
- The existing TOTP previous-key parser is not a suitable implicit rotation contract for publication authorization: it models encryption-key versions and has no publication key IDs, activation windows, verify-only state, revocation semantics, or database-side trusted-key lookup. No new environment variable or secret was introduced because key custody and rotation authority have not been approved.
- Required key lifecycle contract before implementation: owner-controlled key records identified by immutable key_id; one active signing key at a time; explicitly bounded verify-only overlap for in-flight assertions; immediate revocation state; no key material readable by runtime/publisher SQL roles; signing key supplied only to the trusted API publisher boundary; verifier obtains keys through a narrowly privileged owner-controlled function; rotation and revocation audited without logging key bytes; replay nonce uniqueness enforced transactionally.
- Key lifecycle details requiring deployment-owner confirmation: who provisions and rotates keys, secret manager/HSM source, backup/recovery responsibility, rotation overlap duration, emergency revocation process, clock synchronization/freshness window, and whether DB-side verification uses an approved built-in/installed cryptographic primitive. Until confirmed, no key table, environment contract, DB verifier, or migration should be added.
- No source/test/SQL changes were made. No database was connected; no role/grant/migration/extension/secret/deployment setting changed; no CI workflow was dispatched.


## 176. Publication SECURITY DEFINER drift audit expansion (2026-12-16)

Expanded the existing read-only runtime privilege audit's exact V129 signature check. It now reports and evaluates:
- function installation and exact signature resolution;
- SECURITY DEFINER status;
- expected owner school_owner;
- pinned search_path=pg_catalog, public;
- explicit PUBLIC EXECUTE ACL (including PostgreSQL's default function ACL when proacl is NULL);
- effective EXECUTE privilege for the exact role passed as runtime_role.

The result distinguishes NOT_INSTALLED, individual REVIEW_REQUIRED drift conditions, and RESTRICTED only when all checked conditions hold. This remains an audit signal, not remediation: the current school_runtime EXECUTE grant is expected to produce REVIEW_REQUIRED until the deployment owner approves and provisions the final publisher/runtime boundary. It does not prove the API process's actual login; run the script through the exact connection being assessed and supply that connection's role.

The query is read-only and does not alter ACLs or function definitions. No database was connected and no role, grant, migration, extension, secret, deployment setting, or persistent data changed. No direct SQL rejection test was added because V129 still has no independent assertion verifier/replay guard.


## 177. CI lock-wait matcher correction (2026-12-16)

Backend CI run 49802770132 reached the PostgreSQL integration suite and failed only at `TestTimetablePublicationImpactAndAtomicPublishPostgresIntegration`, where the test timed out waiting for a lock waiter whose SQL text was matched as `%timetable_versions%`. The publisher is deliberately blocked inside the V129 call, so PostgreSQL exposes the outer active statement containing `publish_timetable_version`, not the inner table operation. Updated the test matcher to `%publish_timetable_version%` so it observes the actual blocked statement while retaining the transactionid wait-event and exact blocker PID checks. This is a test-observation correction; publication locking behavior is unchanged. Commit: `0277b333`. Backend CI for that commit is running; outcome not yet verified. The prior revision's read-only privilege audit SQL validation step passed, and Frontend CI passed on the prior docs-only head. No database, ACL, role, grant, migration, extension, secret, or deployment setting was changed.


## 178. PostgreSQL lock waiter observation made independent of SQL text (2026-12-16)

The first §177 correction exposed a second test assumption: even while V129 is waiting on the draft-row lock, PostgreSQL's `pg_stat_activity.query` is not a reliable discriminator for the nested PL/pgSQL statement. The test now passes an empty query pattern to the existing lock-wait helper for this specific barrier. The helper still requires `wait_event_type='Lock'`, exact `wait_event='transactionid'`, and `pg_blocking_pids(a.pid)` to contain the exact barrier backend PID. Thus the observation is constrained to a session demonstrably blocked by the test's own held row lock, without relying on SQL text representation. This changes only test observation, not application locking. Commit: `591408a4`. Previous CI still failed at the same wait assertion; rerun outcome pending. No database or security configuration changed.


## 179. Publisher-first timezone barrier observes the actual PostgreSQL blocker chain (2026-12-16)

- **FAILED / DIAGNOSED:** Backend CI [49805533137](https://github.com/TheSumitNain/school-management-system/actions/runs/49805533137) passed the version-row blocker-PID assertion but failed at the next timezone barrier observer. That observer depended on the test SQL comment appearing in `pg_stat_activity.query` and an assumed `transactionid` wait label; the exact barrier backend PID was already available, so query-text matching was unnecessary and brittle.
- **DONE (test observer source):** Replaced the timezone barrier's comment/query-text filter with an exact waiter PID check and a two-hop blocker chain: the timezone barrier backend must be in a PostgreSQL lock wait, and one of its blockers must itself be blocked by the exact version-barrier backend PID. This directly asserts the intended queue order without depending on nested SQL text or a particular lock wait subtype.
- **SCOPE:** Test-only observer change. No production lock order, SQL, migration, database, role, grant, secret, extension or deployment setting changed. Existing backend CI result remains failed; the new source is not validated until a fresh exact-head workflow completes.


## 180. Second-writer timezone queue observer removes SQL-text dependency (2026-12-16)

- **FAILED / ROOT CAUSE:** Backend CI [49806209094](https://github.com/TheSumitNain/school-management-system/actions/runs/49806209094) passed the publisher-to-timezone-barrier two-hop chain, then timed out waiting for the competing schedule writer. The assertion still filtered `pg_stat_activity.query` for `%FROM public.schools%`, although the writer may be waiting in a nested helper and PostgreSQL does not guarantee that inner statement text is exposed.
- **DONE (test-only correction):** Removed only that SQL-text filter. The assertion still requires a `transactionid` lock wait and the exact timezone-barrier backend PID in `pg_blocking_pids`, so it continues to identify the intended blocker rather than any arbitrary waiter.
- **SCOPE:** Test observation only; production locking, migrations, database state, roles/grants, secrets and deployment configuration unchanged. The correction is pending exact-head CI validation.


## 181. Second-writer timezone queue assertion avoids wait-subtype assumptions (2026-12-16)

- **FAILED / EVIDENCE:** Backend CI run [49806801747](https://github.com/TheSumitNain/school-management-system/actions/runs/49806801747) passed the earlier publisher-to-timezone-barrier chain, then timed out at the second-writer assertion while requiring `wait_event='transactionid'`. The observer found no session satisfying that subtype plus the exact timezone-barrier blocker PID.
- **DONE (test-only correction):** The competing writer assertion now requires PostgreSQL's `wait_event_type='Lock'` and the exact timezone-barrier backend PID in `pg_blocking_pids`, without constraining `wait_event` to `transactionid`. The exact blocker remains the proof of queue ordering; the lock subtype is not part of the contract.
- **SCOPE:** No production lock order, SQL, migration, database, role, grant, secret, extension, or deployment setting changed. The source correction requires fresh exact-head Backend CI validation; no pass is claimed.


## 182. Second-writer observer follows the complete PostgreSQL blocker chain (2026-12-16)

- **FAILED / ROOT CAUSE:** Backend CI run [49808414588](https://github.com/TheSumitNain/school-management-system/actions/runs/49808414588) passed the publisher-to-timezone-barrier chain, then timed out because the second writer was not directly blocked by the timezone-barrier backend PID. PostgreSQL lock queues can expose an intermediate waiter or the publisher as the direct blocker; requiring one direct PID does not represent the transitive queue.
- **DONE (test-only correction):** Added a bounded recursive pg_blocking_pids observer. The second-writer assertion now requires at least three distinct lock-waiting backends whose blocker chain reaches the exact version-row barrier PID: publisher, timezone barrier, and competing writer. It continues to require wait_event_type='Lock', and does not depend on SQL text, a particular wait subtype, or a single direct blocker.
- **VALIDATION:** Source commits daee9780, a9544725, and e67c12a9 are not yet validated by exact-head CI. This is an observer correction, not a production lock change; no pass is claimed.
- **SCOPE / SAFETY:** No production locking, SQL, migrations, database, role/grant, secret, extension, or deployment setting changed. No database was connected.


## 183. Exact-head CI accepts the transitive publication lock-chain observer (2026-12-16)

- **PASS:** Backend CI run [49809590216](https://github.com/TheSumitNain/school-management-system/actions/runs/49809590216) completed successfully on head `0b47b7f115f057b9adff0e7402dad96029211918`. Its disposable migration, read-only runtime privilege audit SQL validation, protected-object ownership audit, full backend tests including PostgreSQL integration, and `go vet` steps all passed.
- **PASS:** Frontend CI run [49809590247](https://github.com/TheSumitNain/school-management-system/actions/runs/49809590247) completed successfully on the same head. Frontend production build and all four Playwright browser acceptance shards passed.
- **ACCEPTED TEST CORRECTION:** The publication race test now observes three distinct lock-waiting backends whose transitive `pg_blocking_pids` chain reaches the exact version-row barrier PID. This avoids unstable assumptions about SQL text, direct blocker identity, and wait-event subtype. No production locking behavior changed.
- **NEXT RELEASE GATE:** The single-pool API shutdown lifecycle was reviewed; deferred runtime-pool close already occurs after HTTP shutdown, and no lifecycle defect justified a speculative abstraction. Dedicated publisher-pool activation, V129 database-side assertion verification/replay protection, key custody/rotation, and effective publisher/runtime ACL remain blocked on deployment-owner decisions. Do not activate the pool, add key config/migrations, or alter ACLs before those decisions.
- **SCOPE / SAFETY:** No persistent database was accessed; no role, grant, migration, extension, secret, or deployment setting changed. No duplicate workflow was dispatched.


## 184. V129 direct-call boundary: exact source review (2026-12-16)

- **VERIFIED — API path:** `PublishTimetableVersion` performs `timetableAuthorize(..., "timetable.manage")`, obtains and verifies the school timezone row lock, acquires the school schedule advisory mutex, then runs `LoadTimetablePublicationImpact` inside the same transaction before invoking V129. The impact loader checks assignment validity and operational records including active substitutions and open uncovered periods.
- **VERIFIED — V129 database guard:** V129 independently checks that the actor is active in the supplied school, that the caller holds the school schedule advisory mutex, that the academic year/version/scope are valid, that the version is ready, that the predecessor matches the current chain tip, and that the version has not already been published.
- **GAP — direct SQL invocation:** V129 does not independently prove the caller's effective `timetable.manage` permission, does not verify ownership of the school timezone row lock, and does not reproduce the Go impact loader's assignment/detachment/active-substitution/open-uncovered checks. The function is SECURITY DEFINER and `school_runtime` has EXECUTE, so a runtime DB principal with direct SQL access can bypass those Go-only checks while satisfying the function's own narrower predicates.
- **GAP — authorization assertion:** Existing Go HMAC canonicalization/sign/verify primitives and PZ001 error mapping are not wired into the writer or V129. No database-side trusted-key verifier, freshness check, or nonce replay ledger exists. The active-user check is not a substitute for permission-bound authorization.
- **DECISION:** This is a release-blocking trust-boundary gap, not a reason to make an unapproved ACL change. Required contract: dedicated publisher DB identity and effective ACL; assertion fields covering actor, school, permission, operation, exact publication arguments, issue time and unique nonce; trusted key lookup/rotation and DB crypto implementation; replay retention/atomic consumption; timezone-lock and impact-validation proof semantics. Until approved, keep publisher activation disabled and direct runtime EXECUTE flagged REVIEW_REQUIRED.
- **SCOPE:** Read-only source inspection and documentation only. No SQL migration, verifier implementation, key configuration, DB connection, ACL/role change, or deployment mutation.



## 185. Deployment-owner contract for closing the V129 trust boundary (2026-12-16)

This section records the decisions required before implementation. It is not approval to provision credentials, create database objects, install crypto extensions, or change ACLs.

| Decision area | Required owner decision / acceptance evidence | Safe implementation constraint |
|---|---|---|
| Publisher principal | Confirm the dedicated `school_timetable_publisher` login, its owning role, membership paths, connection source, and whether any operator or runtime principal can `SET ROLE` to it. | No runtime/postgres fallback; publisher identity must be separately authenticated and narrowly scoped. |
| Function ACL | Approve exact effective privileges for publisher, runtime, PUBLIC, and owner. Decide whether runtime direct EXECUTE is revoked and how API invocation remains possible. | No PUBLIC EXECUTE; runtime must not be able to inherit, SET ROLE, or otherwise reach publisher authority. Audit the exact connected identity and transitive memberships. |
| Assertion semantics | Approve the canonical signed claims: format/version, key ID, operation, permission, actor, school, academic year, version, effective date, reason, expected predecessor, issue time, nonce, plus explicit proof that live RBAC, timezone lock, and full impact validation occurred in the same transaction. | Database verifier must reconstruct the canonical bytes from actual function arguments and trusted transaction state; caller-supplied booleans alone are not proof. |
| Key custody | Name the secret owner and trusted source (secret manager/HSM or explicitly approved alternative), provisioning path, backup/recovery owner, and access audit. | Minimum 256-bit independent publication key; never reuse TOTP or Parent OTP secrets; no key material in source, ordinary config files, logs, or SQL literals. |
| Rotation / revocation | Approve key IDs, active signing key, verify-only overlap window, emergency revocation, and response to compromised publisher credentials. | Support explicit key ID lookup; old keys verify only during approved overlap; revocation must take effect without code deployment where feasible. |
| Freshness / clock | Approve maximum assertion age, permitted clock skew, timestamp precision, UTC source, and behavior on clock drift. | Database time is authoritative for freshness; reject future-issued and stale assertions; monitor clock synchronization. |
| Replay protection | Approve nonce uniqueness scope, retention period, cleanup ownership, and transaction failure semantics. | Consume nonce atomically with publication in the same transaction; unique constraint prevents concurrent replay; rollback must not leave a consumed nonce for an uncommitted publication. |
| Database verifier capability | Approve an implementation that performs HMAC-SHA-256 verification in the database and its extension/crypto dependency, version, patching and installation owner. | Fail closed if verifier or trusted key lookup is unavailable; no insecure fallback to Go-only verification or caller-supplied signature-valid flag. |
| Lock / impact proof | Approve how DB verifier establishes the required timezone row lock, schedule mutex and impact revalidation boundary. | The signature must attest to checks performed inside the same transaction and bind all publication arguments; stale preview data is never authorization. |
| Operations / observability | Assign owners for key rotation, replay-ledger retention, verifier health, failed assertion alerts, audit retention, incident response and recovery drills. | Never log keys or full signatures; expose stable generic API errors and non-sensitive correlation/audit metadata. |

**Approval record required before implementation:** named deployment owner; approved publisher role/ACL diagram; key source and rotation/revocation procedure; freshness and replay parameters; database crypto capability and installation authority; lock/impact proof design; operational runbook owner. Until every item is approved, keep publisher activation disabled and do not add migrations, key configuration, database verifier, ACL changes, or credentials.



## 186. Publisher configuration and identity reachability review (2026-12-16)

- **CONFIG VERIFIED:** Publisher credentials are optional only as an entirely absent pair. Partial credentials fail validation; the only accepted login name is `school_timetable_publisher`; blank password is rejected. Password bytes are preserved rather than trimmed because PostgreSQL passwords are opaque and whitespace-significant.
- **CONNECTION VERIFIED:** `ConnectTimetablePublisher` uses the dedicated configured username/password via `ConnectAs` and has no runtime-credential fallback. An absent pair returns nil pool; invalid pair fails closed.
- **STARTUP VERIFIED:** API startup validates optional publisher credentials but does not connect or activate the publisher pool. Current `main.go` still opens only the runtime pool and constructs `NewAcademicRepository(db)`; publication DB remains nil, so publish requests fail closed with 503 rather than falling back.
- **TEST COVERAGE VERIFIED:** Config tests cover absent pair, valid dedicated identity, partial pair, postgres/runtime identity rejection, blank password, and preservation of whitespace in a configured password.
- **LIMITATION:** Source/config validation does not prove the database role exists, its LOGIN/NOINHERIT attributes, membership graph, effective privileges, connection provenance, or whether another credential holder can assume its authority. Those require read-only evidence from the approved exact deployment connection; no database was contacted.
- **DECISION:** No code change is justified before the deployment-owner contract in §185 is approved. In particular, do not wire the pool into `main.go`, instantiate `NewAcademicRepositoryWithPublicationDB`, or add a second pool lifecycle until the publisher role/ACL and assertion-verifier design are approved.
- **SCOPE:** Read-only source/config/test inspection and documentation only.



## 187. Read-only role/ACL audit execution protocol (2026-12-16)

The existing `backend/scripts/audit_runtime_db_privileges.sql` is a parameterized read-only report, not proof that the API uses the audited identity. It reports the actual connected session separately from effective privileges calculated for `runtime_role`.

When the deployment owner approves evidence collection, preserve two distinct captures:

1. **Runtime session capture:** connect using the exact API runtime credential/connection settings and run with `-v runtime_role=school_runtime`. Confirm the printed `session_user` is `school_runtime` and record `current_user`, active role setting, database, application name and capture time. Do not substitute an administrator session and describe it as the API identity.
2. **Publisher session capture:** connect using the exact dedicated publisher credential/connection settings and run with `-v runtime_role=school_timetable_publisher`. Confirm printed `session_user` is `school_timetable_publisher`. This capture must independently include direct and transitive membership paths, `SET ROLE` reachability, and the V129 effective EXECUTE result.
3. **Independent administrator review (optional):** an approved read-only administrator may run the report for both role names to inspect catalog privileges, but those reports establish effective grants for the named role only; they do not establish which identity the API process actually authenticated as.

Example invocation (repeat on the corresponding exact credential/session; do not put passwords on the command line):

```powershell
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -v runtime_role=school_runtime -f backend/scripts/audit_runtime_db_privileges.sql
psql "$env:PUBLISHER_DATABASE_URL" -v ON_ERROR_STOP=1 -v runtime_role=school_timetable_publisher -f backend/scripts/audit_runtime_db_privileges.sql
```

Capture outputs as restricted operational evidence. Redact connection strings and credentials; do not commit secrets or raw sensitive catalog output. The report's `RESTRICTED` label is a narrow function-boundary result, not a blanket certification of the role. For this release, publisher must have only the specifically approved invocation path; runtime must not have direct V129 EXECUTE or any direct/transitive `SET ROLE` path to publisher authority. No execution was performed as part of this source review.



## 188. Publication invocation-path inventory (2026-12-16)

- **HTTP ENTRY POINT:** The timetable publish route is registered as `POST /school/timetable/versions/:versionID/publish` with authentication middleware and `RequirePermission("timetable.manage")`. The preview route is separate and read-only.
- **APPLICATION CALL CHAIN:** `TimetableHandler.PublishVersion` delegates to `TimetableService.PublishVersion`, which delegates through the publication repository interface to `AcademicRepository.PublishTimetableVersion`. The repository writer performs transaction-scoped live RBAC, school-timezone locking, schedule advisory locking, full impact reload, and then calls the V129 SQL function.
- **AVAILABILITY BEHAVIOR:** The handler returns service unavailable when publication is not supported; repository writer returns `ErrTimetablePublisherUnavailable` when the dedicated publication DB is nil. The current API composition still constructs the runtime-only repository, so there is no active application publication writer and no fallback to the runtime connection.
- **DATABASE ENTRY POINT:** V129 remains a separately callable SECURITY DEFINER function. Migration `000129_publish_timetable_version.up.sql` explicitly grants its EXECUTE privilege to `school_runtime` when that role exists. The function validates active same-school actor, schedule mutex, draft/readiness, academic-year bounds, predecessor chain and one-time publication, but it does not independently prove the HTTP permission, timezone row lock, or Go impact-loader checks. The HTTP route's middleware therefore does not constrain a direct SQL caller.
- **INVENTORY RESULT:** The reviewed production application chain has one publish route and one service/repository delegation path; no alternate application-level writer was identified in the inspected handler, service, repository construction, and API route registration. This is not a claim that database callers are limited to the API.
- **SECURITY DECISION:** Treat the direct `school_runtime` EXECUTE grant as a confirmed database trust-boundary bypass, not merely a missing HTTP check. Do not activate a publisher pool or change ACLs until the owner-approved contract is complete. Required remediation must make direct invocation fail closed unless a database-verifiable, same-transaction authorization assertion is presented, or otherwise remove all untrusted direct invocation paths through an approved privilege design.
- **SCOPE:** Read-only branch source review and documentation. No production code, SQL migration, DB, role, grant, credential, secret, or deployment setting changed.


## 189. V129 readiness dependency and migration ACL assertions (2026-12-16)

- **READINESS DEPENDENCY:** V129 invokes `public.get_timetable_version_readiness(bigint,bigint,bigint)`. V124 defines it as `STABLE SECURITY DEFINER`, pins `search_path=pg_catalog,public`, assigns owner `school_owner`, revokes PUBLIC EXECUTE, and grants EXECUTE to `school_runtime` when present. It is a readiness/read-only dependency; it does not add live actor permission, timezone-row-lock, or impact-loader authorization to V129.
- **V129 ACL ASSERTION:** V129's own migration explicitly requires that `school_runtime` have EXECUTE on the publication function and fails migration if that grant is missing. It separately asserts no PUBLIC EXECUTE and no direct INSERT/UPDATE on publication/version tables. This is intentional historical design in the migration, not a transient catalog drift.
- **SECURITY IMPLICATION:** Lack of direct table DML does not prevent invoking the SECURITY DEFINER publication routine. The migration's own assertion makes the direct-call capability a deliberate grant. A future least-privilege correction must change both the grant logic and migration assertions through an approved forward migration; editing historical migration files or relying on a manual revoke would not be a safe release fix.
- **BOUNDARY:** V124 readiness is not an authorization assertion and must not be treated as one. The caller's live RBAC and impact checks remain outside the database function; V129 does not receive a signed assertion or trusted proof of those checks.
- **SCOPE:** Read-only inspection of V124/V129 migration definitions and existing caller code. No migration was executed or edited; no database, role, grant, credential, secret, or deployment setting changed.


## 190. SECURITY DEFINER owner, RLS and lock-proof review (2026-12-16)

- **OWNER CONTEXT:** V129 is owned by `school_owner` and executes as that definer. Its migration pins `search_path=pg_catalog,public` and removes PUBLIC EXECUTE. The reviewed runtime privilege audit reports role attributes for the supplied runtime role, but does not report `school_owner` attributes (`rolsuper`, `rolbypassrls`, `rolinherit`, `rolcanlogin`) or prove its effective membership/SET reachability. Therefore the actual definer-role capability is not established by source-only review.
- **RLS:** The V116 definitions for `timetable_versions` and `timetable_publications` do not enable or force row-level security, and no matching explicit ENABLE ROW LEVEL SECURITY statement was found in the repository code search. Do not treat RLS as a tenant boundary for these tables; the SECURITY DEFINER routine relies on its explicit school predicates and constraints. A complete catalog audit is still required to establish deployed state and inherited policies.
- **ADVISORY LOCK PROOF:** V129 verifies that the current backend holds the expected schedule advisory lock. This proves only lock ownership in the current session, not that the caller acquired it through the approved Go writer, nor that a timezone row lock is held. Any session with function EXECUTE and the ability to acquire the same advisory key can satisfy this test.
- **ACTOR AUTHORIZATION:** V129 checks that the supplied principal maps to an active user in the supplied school. It does not verify the caller's effective `timetable.manage` permission, and the actor ID is an input parameter rather than a cryptographically bound assertion about the authenticated API request.
- **AUDIT GAP:** Existing read-only audit script inspects attributes and memberships for the caller-supplied runtime role, plus V129 owner/security-definer/search_path/EXECUTE status. It does not inspect the definer owner's role attributes and membership graph, table RLS flags/policies, or prove timezone row-lock ownership. Extend the read-only audit before relying on it for a release decision.
- **SCOPE:** Read-only inspection of V116/V119/V129 migration source and audit SQL. No database connection, migration, ACL, role, credential, secret, or deployment setting changed.


## 191. Read-only definer/RLS audit expanded (2026-12-16)

- **CODE CHANGE:** Extended `backend/scripts/audit_runtime_db_privileges.sql` with read-only catalog sections for the actual V129 SECURITY DEFINER owner role attributes, its transitive membership and SET ROLE reachability, publication table RLS enabled/forced flags, definer effective table privileges, and policies on `timetable_versions` / `timetable_publications`.
- **SAFETY:** The script remains SELECT/catalog-only. It performs no SET ROLE, DDL, DML, grants, revokes, or connection changes. It reports catalog state; it does not prove runtime transaction lock ownership or application provenance.
- **VALIDATION:** Change is committed on the feature branch. Fresh CI for the new head is pending/not yet confirmed; do not treat this as a validated release audit until Backend CI's SQL-script validation passes.


## 192. V129 transaction proof and authorization input review (2026-12-16)

- **DEFINER ASSERTION:** V129 begins by requiring `current_user = 'school_owner'`. Because it is SECURITY DEFINER and owned by `school_owner`, this confirms execution entered the intended definer context; it does not authenticate the original invoker or prove API provenance.
- **ACTOR INPUT:** `p_actor_principal_id` is caller-supplied. V129 checks only that the referenced principal is active in the supplied school. No permission grant lookup or `timetable.manage` check is performed in the function. A direct EXECUTE caller can supply another active same-school principal ID.
- **LOCK ASSERTION:** V129 queries `pg_locks` for the expected advisory lock on the current backend/database. This establishes lock presence only. It does not prove the lock was acquired by the intended Go path, nor prove the school timezone row is locked. The schedule lock is not a substitute for the missing timezone lock.
- **READINESS DEPENDENCY:** V124 readiness is read-only timetable structural readiness (weekday coverage, scope, timing-set and period checks). It does not check user authorization or the Go impact loader's detached-entry, active-substitution and uncovered-record blockers.
- **ATOMICITY:** V129 row-locks the draft version and publication-chain tip and appends the publication record in its transaction. Those row locks protect publication-chain consistency, but do not retrofit omitted authorization/impact checks.
- **DESIGN CONSEQUENCE:** A future database-verifiable assertion must bind at minimum the school, academic year, version, actor principal, effective date, reason, expected predecessor, and a freshness/replay identifier; it must be verified inside the same transaction before the publication writes. The trusted signing key and nonce ledger must not be caller-controlled. Lock provenance/timezone coordination requires a separate explicit database-verifiable mechanism or a privilege boundary that prevents untrusted direct invocation.
- **SCOPE:** Read-only source inspection of V124, V129 and the Go writer. No production implementation, migration, DB, ACL, role, credential, secret, or deployment setting changed.


## 193. Signed assertion contract and live RBAC boundary (2026-12-16)

- **APPLICATION RBAC:** The publication writer calls `timetableAuthorize(..., "timetable.manage")` inside its publication transaction before acquiring the timezone and schedule locks. `authorizeAcademic` validates an active staff principal in the requested school and delegates permission resolution to `loadEffectivePermissions`, which includes active system/custom-role grants, exact active delegation binding, user ALLOW overrides and explicit DENY overrides. This is the live effective-permission path, not a direct role-permission shortcut.
- **ASSERTION PAYLOAD ALREADY BINDS:** The V1 canonical payload includes format/version, key ID, operation, permission key, actor principal, school, academic year, timetable version, effective date, normalized reason, nullable expected predecessor, UTC Unix-second issuance time and a fresh 256-bit nonce. Length-prefixed UTF-8 fields avoid delimiter ambiguity. HMAC-SHA-256 signing and constant-time verification primitives exist and are unit-tested.
- **NOT YET A SECURITY BOUNDARY:** The assertion is not constructed or signed by the writer; no publication-specific keyring/configuration exists; V129 does not reconstruct or verify the payload; no trusted key lookup, freshness window or durable nonce/replay ledger is present. The Go verifier alone cannot protect a SECURITY DEFINER function that is directly executable by an untrusted database identity.
- **MINIMAL VERIFIER CONTRACT:** A future verifier must run in the same transaction and before any publication write; accept only an allowlisted active key ID; reconstruct the canonical bytes from the exact V129 arguments plus actor/key/timestamp/nonce metadata; compare HMAC in constant time; enforce a bounded issuance-age/future-skew window; and atomically claim the nonce under a unique constraint scoped to the publication operation/key. A failed verification must raise the dedicated non-retryable authorization SQLSTATE. Key bytes must be unavailable to the caller and ordinary runtime role.
- **RBAC TRUST BOUNDARY:** The application writer's live permission resolution is currently the source of authorization. A signed assertion attests that the trusted writer performed that check; it is not an independent SQL re-evaluation of the dynamic RBAC/delegation/override graph. The verifier must therefore be callable only by a dedicated publisher identity or an equivalently constrained trusted path. The signing key must not be exposed to `school_runtime`, SQL clients, or logs.
- **SEPARATE LOCK PROOF:** Current V1 does not attest timezone-row lock ownership or prove schedule-lock acquisition provenance. Those remain separate transaction invariants; do not imply that a valid HMAC alone proves them.
- **NO KEY REUSE:** TOTP encryption keys and Parent OTP HMAC material are purpose-specific and must not be reused for timetable publication. Publication key lifecycle requires separately approved provisioning, overlap/rotation, backup/recovery and revocation decisions.
- **SCOPE:** Read-only review of assertion primitives, live RBAC evaluator, writer and config. No key configuration, SQL verifier, nonce table, migration, DB access, publisher activation or credential/secret change.


## 194. Publisher identity and key-custody decision gate (2026-12-16)

- **CONFIG IDENTITY CONTRACT:** The optional application config accepts only the exact login name `school_timetable_publisher`; credentials must be supplied as a complete pair. `ConnectTimetablePublisher` does not fall back to the runtime identity. This is a safe fail-closed configuration seam, not evidence that the role exists or is correctly provisioned.
- **ACTUAL MIGRATION GRANT MISMATCH:** V129 currently revokes PUBLIC EXECUTE but explicitly grants `publish_timetable_version` to `school_runtime` when that role exists, and its migration assertion requires that grant. The intended dedicated publisher login is not granted by V129. Therefore the code/config seam and migration privilege contract are not yet aligned; simply setting publisher credentials cannot establish a working restricted publisher path.
- **STARTUP IS NOT WIRED:** API startup validates the optional publisher credential pair but opens only the ordinary `DB_USER` pool and constructs `NewAcademicRepository(db)`. It does not call `ConnectTimetablePublisher` or construct `NewAcademicRepositoryWithPublicationDB`. Publication consequently remains unavailable through the current API process, with no fallback to `school_runtime`.
- **KEY CUSTODY BASELINE:** Existing security guidance requires a secret manager, coordinated key rotation, backup/restore and retention policy. It documents TOTP-specific key rotation only; it does not establish a timetable-publication key source, key IDs, activation/verify-only overlap, revocation propagation, or recovery ownership. Existing TOTP and Parent OTP secrets remain separate-purpose and must not be reused.
- **DEPLOYMENT DECISIONS REQUIRED:** Before implementation, the deployment owner must confirm (1) secret manager/HSM and service identity access, (2) publication key generation/storage and separation from DB credentials, (3) key-ID activation and verify-only overlap/retirement, (4) emergency revocation and recovery/backup procedure, (5) dedicated publisher role ownership, LOGIN status, membership/SET ROLE graph, schema/table/function ACL and RLS expectations, and (6) deployment/CI provisioning and rollback ownership.
- **NO SAFE REPOSITORY-ONLY DEFAULT:** These are operational trust decisions, not values to infer from current local PostgreSQL role names or from the TOTP rotation procedure. Do not add a key env var, generate a secret, grant the publisher, revoke runtime EXECUTE, or wire the pool until the deployment owner approves the complete contract.
- **SCOPE:** Static inspection of V129, config, connection helper, API startup, writer and existing security/database guidance. No DB connection, migration, role/ACL mutation, secret/config change or publisher activation.


## 2026-12-16 — Publication key custody decisions approved; keyring configuration implemented

- **APPROVED:** Deployment-owner decisions received for a dedicated 256-bit publication signing key, key rotation with a 7-day verify-only overlap, replay protection, database access boundary, implementation, and the dedicated `school_timetable_publisher` identity.
- **SCOPE LIMIT:** Approval covers implementation in source and forward-migration artifacts only. Production DB access, migration execution, production role/password provisioning, secret-manager writes, and deployment changes remain blocked pending separate explicit approval.
- **DONE (source):** Added a publication keyring configuration parser with one active signing key and explicitly named verify-only previous keys. Keys must be Base64-encoded 32-byte values; key IDs are validated, duplicate IDs and active/verify overlap are rejected, and error messages never include key material.
- **DONE (source):** API startup now validates publication key configuration together with the dedicated publisher identity. The example environment file documents secret-manager provisioning and the 7-day verify-only overlap; no key or credential was generated or stored.
- **TESTS ADDED:** Unit coverage for valid active/previous key loading, malformed/short keys, duplicate/active key IDs, required publisher identity, and environment loading. Tests have not yet been run on this head.
- **NOT YET IMPLEMENTED:** Keyring is not yet connected to the publication writer; the DB HMAC verifier, trusted key-fingerprint registry, atomic nonce ledger/freshness enforcement, forward migration, and publisher pool lifecycle remain pending. Publication remains fail-closed.
- **NEXT:** Implement the database-side verifier and nonce/replay transaction contract, then wire writer signing and publisher pool lifecycle. Migration source may be committed, but must not be executed against production without separate approval.
- **SAFETY:** No DB connection, migration execution, role/grant mutation, extension installation, secret generation/storage, or deployment setting was changed.


## 2026-12-16 — Signed assertion, replay ledger, and publisher wiring implemented in source

- **DONE (source):** Added forward migration V130. It requires the separately provisioned `school_owner`, `school_runtime`, and `school_timetable_publisher` roles plus preinstalled `pgcrypto`; it does not create extensions or roles.
- **DONE (source):** V130 stores only SHA-256 key fingerprints in `timetable_publication_signing_keys`; plaintext HMAC keys remain outside PostgreSQL. A dedicated owner-controlled assertion verifier reconstructs the V1 canonical payload, checks the fingerprint, checks the 2-minute maximum age / 30-second future skew, and verifies HMAC-SHA-256 with a fixed-length byte comparison loop.
- **DONE (source):** The assertion verifier inserts a 256-bit nonce into a durable unique ledger in the same transaction as publication. A duplicate nonce rejects the assertion; failed publication rolls back nonce consumption with the transaction. Nonce rows are intentionally retained for replay prevention.
- **DONE (source):** The public publication function now requires the signed assertion, calls the verifier, and delegates to the private renamed V129 atomic writer. Runtime EXECUTE is revoked; only `school_timetable_publisher` receives EXECUTE. The publisher receives no direct table privileges.
- **DONE (source):** The Go writer now creates a fresh nonce, signs the exact school/year/version/actor/date/reason/predecessor payload, and calls the V130 wrapper. The repository fails closed if either publisher connection or active signing key is absent.
- **DONE (source):** API startup opens the publisher pool only when the complete dedicated identity and key configuration are present; the pool is independently closed during process shutdown. No fallback to runtime credentials exists.
- **DONE (source):** Added a deployment-owner SQL procedure that accepts only key ID and SHA-256 fingerprint (never the key), marks the previous active key verify-only for seven days, and prohibits reusing key IDs. It is an artifact only and has not been executed.
- **PENDING OPERATIONAL PREREQUISITES:** Preinstall pgcrypto; provision the dedicated login role and restricted ownership/ACL contract; register active key fingerprint; configure the secret manager and API publisher credentials; apply V130. Each production action still requires separate explicit approval.
- **VALIDATION:** Backend CI was observed running on the current branch during this batch; no test/CI pass is claimed yet. No database, extension, role, grant, secret store, or deployment was touched.
- **NEXT:** Review CI output and address only concrete failures. Then add migration/integration coverage for HMAC mismatch, stale/future assertions, key retirement, and duplicate nonce. Keep publication disabled until operational prerequisites are separately approved and satisfied.


## 2026-12-16 — V130 assertion/replay integration and publisher test wiring

- **DONE:** Reviewed V130's database verifier. It compares the supplied 32-byte key against a SHA-256 fingerprint held in the owner-only registry, reconstructs the V1 length-prefixed payload, verifies HMAC-SHA-256, enforces the 2-minute age / 30-second future-skew window, and inserts the 256-bit nonce in the same transaction as publication. Duplicate nonce and assertion failures map to PZ001.
- **FIXED:** Anchored the SQL key-ID allowlist regex at both ends, so PostgreSQL independently enforces the complete identifier rather than accepting a valid prefix.
- **DONE (tests):** Added a disposable PostgreSQL integration helper that seeds only a deterministic SHA-256 fingerprint in the CI/test database and injects the test key into the publisher repository. Updated publication impact, detachment, and leave-concurrency integration tests to use the signed publisher path. The V129 core reason-length regression test now calls the renamed unverified core function explicitly, rather than bypassing V130's signed wrapper by mistake.
- **TEST ADDED:** V130 integration coverage now exercises active-key signature acceptance, nonce replay rejection, stale assertion rejection, excessive future skew rejection, wrong-key rejection, verify-only previous-key acceptance during overlap, and expired previous-key rejection.
- **KEY ROTATION MODEL:** Application instances sign only with their active key. The database registry accepts prior key IDs only while their verify_until window remains valid; previous plaintext keys are never loaded as signing keys by the application. Registry fingerprint provisioning and retirement remain deployment-owner operations.
- **VALIDATION:** Backend CI and Frontend CI have been triggered by source commits and are in progress. No pass is claimed yet.
- **SAFETY:** All PostgreSQL writes above are test code intended for the disposable CI integration database only. No local or production database was accessed; no production role, key, secret, migration or deployment was changed.
- **NEXT:** Inspect CI results and resolve only any newly demonstrated failure. Then complete remaining migration/role audit and verify key-registry provisioning/retirement procedure without production access.


## 2026-12-16 — Database-enforced seven-day signing-key rotation

- **DONE:** Added forward migration V131 to make the approved verify-only overlap a database invariant. When an active key is retired, the database records the transition instant and rejects any verification expiry later than seven days after that instant.
- **DONE:** Verify-only keys cannot be reactivated; key IDs, fingerprints and creation timestamps are immutable; active keys cannot carry a verification expiry. Emergency early retirement remains allowed.
- **TEST ADDED:** PostgreSQL integration coverage checks rejection of an eight-day initial overlap, acceptance of exactly seven days, rejection of later extension, rejection of reactivation, and acceptance of emergency early retirement.
- **IMPLEMENTATION DETAIL:** The seven-day upper bound is enforced by a trigger using statement timestamps, not by a timezone-sensitive CHECK expression. A separate CHECK constraint validates the active/verify-only timestamp shape.
- **CI:** Backend CI for current migration/test changes is pending. No test pass is claimed.
- **SAFETY:** V131 is source-only. It has not been executed against any database. Production role/key provisioning and deployment remain separately gated.


### 2026-12-16 follow-up — operational artifacts and migration correction

- Added an owner-only publisher-role provisioning artifact. It enforces LOGIN + NOINHERIT, no elevated role attributes, a bounded connection limit, and no role memberships in either direction; password entry is deliberately left to the masked interactive \\password command and secret-manager storage.
- Added a key-revocation artifact that immediately disables the selected active or verify-only key by expiring its verification window. It accepts only a key ID and never handles plaintext key material.
- Key rotation remains a single operator-side procedure: previous active key becomes verify-only for seven days, new key ID is unique and cannot be reused, and V131 enforces the seven-day maximum in the database.
- The signing key is sent to PostgreSQL only over the dedicated publisher connection. Production must use verified TLS and ensure database statement/parameter logging does not record bind parameter values; never enable verbose parameter logging for this call path.
- Corrected the V130 key-ID predicate and removed a duplicated migration tail discovered by the first disposable CI migration attempt. The failed CI run was caused by that SQL syntax defect; a fresh Backend CI run is queued for the corrected head.
- No operational script has been executed. No production role, key, extension, database, or deployment has been changed.


- **Additional integration coverage:** V130 now has explicit PostgreSQL tests for a tampered signature (correct trusted key, altered HMAC bytes) and nonce rollback when the enclosing transaction is rolled back. Existing integration coverage already checks valid signatures, duplicate nonce replay, stale/future issuance, wrong key fingerprints, verify-only overlap, and expired keys; V131 tests enforce the seven-day cap and reject reactivation.
- **CI:** Corrected source head now has Backend CI and Frontend CI queued. No pass is claimed until the runs complete.


### 2026-12-16 — Publisher schema CREATE privilege correction

- Backend CI run `49830041629` demonstrated that the dedicated publisher login inherited `CREATE` on schema `public` through the legacy `PUBLIC` ACL. The audit correctly failed closed; no privilege check was relaxed.
- Added forward migration V132 to revoke schema `CREATE` from `PUBLIC`, `school_runtime`, and `school_timetable_publisher`, then assert the effective publisher/runtime privileges are absent. V131 remains the existing key-rotation migration.
- V132 has not been applied to any local or production database. CI validation is pending; no production role, ACL, secret, or deployment change occurred.
- Next: validate V132 and the dedicated-login audit, then enforce the complete explicit column-read allowlist rather than only representative positive/negative column checks.


### 2026-12-16 — Exact publisher column allowlist audit

- The first CI attempt after V132 passed the schema-creation privilege check and advanced to the column boundary assertion. It then exposed an inverted audit predicate: the expected SELECT grant on `timetable_entries.teacher_principal_id` was incorrectly treated as a violation.
- Corrected the predicate and strengthened the audit to compare the publisher's effective SELECT access across every column in the public schema against the complete explicit V130 allowlist. Missing expected columns and any extra exposed columns now fail closed; direct UPDATE remains denied.
- **VALIDATION PENDING:** The corrected audit script is committed as `06c4b6d`; wait for the resulting Backend CI. No production/local database, role, secret, or deployment was changed.


### 2026-12-16 — Deployment-owner activation and rotation runbook (source-only)

This is an operational sequence, not authorization to execute it. Every production step below requires a separately approved deployment change. Rehearse the full sequence against a disposable/staging database and secret store first.

1. **Preflight / change record:** Confirm a tested backup and restore point, PostgreSQL version, database name, verified TLS, pgcrypto availability in schema public, the migration-owner login/membership contract, and a maintenance/rollback owner. Confirm connection capacity before enabling the dedicated pool; the source role's connection limit is a guardrail, not a production pool-sizing recommendation.
2. **Provision identity:** A cluster role administrator runs backend/scripts/provision_timetable_publisher_role.sql with the intended database name. Set the password interactively with psql \password school_timetable_publisher; transfer it directly to the secret manager. Never put passwords in shell history, SQL literals, CI logs, or repository files. The publisher must have no role memberships in either direction and no elevated role attributes.
3. **Prepare key material:** Generate a fresh random 32-byte HMAC key in the approved secret manager. Assign a never-before-used key ID and calculate its SHA-256 fingerprint within the controlled deployment environment. Only the key ID and 64-character fingerprint are passed to backend/scripts/provision_timetable_publication_key_fingerprint.sql; never send plaintext key material to the database, a ticket, or logs.
4. **Database migration:** After confirming pgcrypto and the publisher/runtime identities, apply the complete reviewed migration set in ascending version order through the migration login that SET ROLEs to school_owner. The original publisher foundation includes V130, V131 and V132; later reviewed migrations through V139 (including the V139 verifier-comparison hardening) must also be included when deploying this branch. Do not cherry-pick only V130–V132 while omitting later required migrations. Do not run migrations as the publisher, runtime, or cluster superuser. Verify the migration ledger and run backend/scripts/audit_timetable_publisher_db_privileges.sql plus the runtime ACL audit using their respective restricted logins. Any audit failure is a stop condition; do not relax the allowlist.
5. **Register initial key:** Run the fingerprint provisioning script as school_owner with only the key ID and fingerprint. Confirm exactly one active registry row and no accidental previous-key rows. The script is transactional and V131 enforces the seven-day verify-only maximum.
6. **Configure application:** Store the dedicated publisher DB username/password and active key ID/key in the secret manager. Configure verified TLS and ensure PostgreSQL/application statement logging does not capture bind parameter values for the publication call. Keep publisher credentials absent until all database audits pass; without the complete credential/key configuration the API must remain fail-closed.
7. **Enable gradually:** Deploy to a controlled canary first. Verify startup, pool connectivity, publication success, replay rejection, invalid-signature rejection and rollback behavior using a non-production timetable. Confirm runtime credentials cannot call the publication wrapper. Expand rollout only after evidence is reviewed. School admins still use the same single publish action; no key/security setup is exposed in the UI.
8. **Routine rotation:** Create a new key and unique key ID in the secret manager; calculate its fingerprint; run the fingerprint provisioning script. In one transaction it changes the former active DB key to verify-only for seven days and inserts the new active fingerprint. Roll out the new active key ID/key to all publisher instances, checking that no old instance continues signing after the cutover. The old DB fingerprint expires automatically at its fixed deadline; never extend it or reuse its key ID. Remove the old plaintext key from active secret access after rollout, retaining it only if required by the documented recovery policy during the overlap.
9. **Emergency revocation / rollback:** For compromise, run backend/scripts/revoke_timetable_publication_signing_key.sql as school_owner with the affected key ID; this immediately ends DB verification for that key. Remove/disable the matching secret and stop publisher traffic. Do not roll back V130–V132 or later publisher-security migrations to restore broad privileges or bypass signed publication. If a migration rollback is required for an unrelated deployment defect, use the reviewed down migrations in strict reverse order under an approved change; V139 down restores the earlier V130 comparison body and is not an authorization bypass. Restore service only with a newly generated key, unique ID, approved fingerprint registration, and a verified publisher audit.
10. **Evidence / closeout:** Record change ID, migration versions, audit outputs, key IDs and activation/retirement timestamps—but never key bytes, passwords, or fingerprints in broadly accessible tickets. Confirm the publisher pool's configured maximum against replica count and PostgreSQL connection budget before final rollout.

**Hard stop conditions:** missing backup/restore evidence; unverified TLS; statement/bind-parameter logging that could expose the HMAC key; absent pgcrypto; unexpected role memberships/ACLs; any publisher allowlist mismatch; missing secret-manager access controls; or an unknown PostgreSQL connection budget. Do not proceed by weakening checks.

**Current execution state:** Documentation and scripts only. No production role, password, fingerprint, secret, extension, migration, DB ACL, pool setting, or deployment has been changed.

### 2026-12-16 — Publisher lifecycle smoke test CI evidence

- **BACKEND CI PASS:** Run 49833081377 on head 969a2c91 completed successfully. Disposable migration-owner provisioning, owner/login separation, complete migrations, publisher effective column-read allowlist, runtime privilege audit, protected-object ownership, Go/PostgreSQL integration tests, fingerprint provisioning and emergency revocation smoke test, and go vet all passed.
- **SMOKE TEST RESULT:** The provisioning/revocation lifecycle scripts were exercised only against disposable CI PostgreSQL with a synthetic fingerprint. The emergency revocation assertion confirmed the test key was disabled and its verify window expired. This is CI evidence only, not authorization to provision production credentials or keys.
- **FRONTEND CI:** On run 49833081378, production build and Playwright shards 1–3 passed; shard 4 was cancelled when a newer PR validation run superseded it. A fresh run 49833814914 on head b1fe3b33 is in progress; its production build has passed and all four Playwright shards are running. No complete Frontend CI pass is claimed yet.
- **SAFETY:** No local/production database, role/password, key/fingerprint, secret manager, extension, ACL, pool setting or deployment was changed.
- **REMAINING OPERATIONAL GATE:** Confirm deployment replica count and PostgreSQL connection budget before selecting the dedicated publisher pool maximum. Production activation still requires separate explicit approval and the documented preflight/audit sequence.

## 159. Timetable DELETE school-calendar context regression (2026-12-18)

- **ROOT CAUSE:** `TimetableHandler.DeleteEntry` passed the raw HTTP request context to the repository. The delete transaction's attendance-calendar snapshot / timezone-lock validation requires the authenticated school calendar attached by `timetableOperationContext(c)`; without it, the repository returned the configured-timezone conflict even though the school row contained `Asia/Kolkata`.
- **FIX:** DELETE now forwards `timetableOperationContext(c)`, matching the date-sensitive timetable write handlers. Added a handler regression test that attaches the authenticated `Asia/Kolkata` calendar and asserts that exact timezone reaches the service.
- **VALIDATION:** Backend CI [50075034974](https://github.com/TheSumitNain/school-management-system/actions/runs/50075034974) and Frontend CI [50075035118](https://github.com/TheSumitNain/school-management-system/actions/runs/50075035118) both passed on test head `a29b62cbf3f35799dfe9fdd65efc524aee789d32`. Manual verification **PASSED (2026-12-18)**: after pulling the fix, the user retried the same timetable-entry DELETE in the running application; deletion succeeded and the timezone 409 did not recur.
- **SAFETY:** No SQL, migration, role/ACL, persistent DB, or deployment changes. Do not alter timezone helper ACLs to work around this handler-context defect.
- **NEXT (historical section, reconciled 2026-12-18):** Continue the source inventory of effective `school_runtime` DML writers and confirm schedule-affecting writers are represented in the mutex/guard matrix. Cross-timing-set interval-conflict coverage is now confirmed present and CI-passing; see the 2026-12-18 reconciliation entry below. Production runtime privilege proof remains deployment-owner gated.

### 2026-12-18 — Current-head writer/runtime boundary inventory follow-up

- **REPOSITORY WRITER MATRIX RECOUNTED:** the current `schedule_write_lock_writer_integration_test.go` contains **42** barrier cases, not 41. The 41-case count in Sections 74/78 predates the separately added timetable-publication writer case. The current 42 cover legacy period/entry/reorder; academic-year/class/section/subject structure; teacher-subject and class-in-charge lifecycle; substitution and uncovered decisions; approved leave and manual attendance-leave paths; staff profile/onboarding/account lifecycle; Teacher-role assignment/revocation; publication; and version/timing-set/weekday/period/entry draft operations. The test observes each writer waiting on the held school mutex before it can proceed.
- **CURRENT SOURCE CLASSIFICATION CONFIRMED:** focused inspection of `timetable_repository.go`, `academic_assignment_repository.go`, `academic_repository.go`, `staff_substitution_repository.go`, `staff_leave_repository.go`, `staff_attendance_repository.go`, `user_repository.go`, and `role_repository.go` confirms those schedule-affecting repository paths are represented in the 42-case matrix. Adjacent curriculum/student-enrollment, guardian, qualification/certification, custom permission/delegation, password/session and Platform Admin lifecycle writes do not alter the current timetable allocation/teacher-eligibility dimensions; retain the Section 56 exclusions and revisit if resolver inputs change.
- **RUNTIME AUDIT COVERAGE GAP FOUND:** `staff_substitution_runtime_role_integration_test.go` currently checks table-level and column-level DML denial for 17 authoritative relations, including the academic/timetable/teacher/staff/leave source set, and separately checks the narrow substitution/uncovered/audit write surfaces. It does **not** include `class_incharge_assignments`. The same branch has four class-in-charge repository writers in the 42-case mutex matrix (create, revoke, replace, end), but V115's check-only runtime mutex triggers attach only to `staff_substitutions` and `staff_substitution_uncovered_periods`; V117 attaches to timetable version/timing/weekday/publication/period/entry relations, not class-in-charge assignments.
- **UNRESOLVED SECURITY/DEPLOYMENT QUESTION:** the repository code directly INSERTs/UPDATEs `class_incharge_assignments`, while the restricted-runtime integration audit does not establish whether the deployed `school_runtime` login has table- or column-level DML on that relation. No deployment grant manifest or actual runtime-connection privilege capture is checked in. Therefore this is a concrete missing row in the effective-DML proof, not evidence that production is currently exposed or that the API path is broken.
- **NEXT REQUIRED ACTION:** include `class_incharge_assignments` in the runtime privilege/trigger boundary proof. Determine the deployed effective DML grants from the deployment-owner connection evidence; if runtime DML is allowed, add a trigger-only, check-not-wait mutex assertion before treating the class-in-charge writer paths as protected against direct SQL. If runtime DML is denied, separately verify the intended application write identity/path rather than assuming the repository method is reachable. Do not change grants or apply a migration based on CI fixture assumptions.
- **VALIDATION / SAFETY:** source-only inventory and documentation review. No application code, tests, SQL migration, local/persistent database, role, grant, secret or deployment was changed. The existing 42-case barrier test is source evidence; exact-head CI remains the validation record for the branch. Production effective-grant proof remains deployment-owner gated.

### 2026-12-18 — Class in-charge runtime DML proof added

- **CODE/TEST CHANGE:** extended `staff_substitution_runtime_role_integration_test.go` to include `class_incharge_assignments` in the authoritative-relation table- and column-level DML privilege audit. Added explicit `school_runtime` denial assertions for INSERT, UPDATE, DELETE and TRUNCATE; the helper requires PostgreSQL SQLSTATE `42501`, so a foreign-key or other unrelated failure cannot produce a false pass.
- **WHY NO NEW TRIGGER/MIGRATION:** the integration fixture grants the restricted runtime login only its explicitly listed SELECT and narrow substitution/audit lifecycle privileges. It does not grant class-in-charge DML. The new assertions now make that expected boundary executable and fail if a table- or column-level grant is introduced. The four class-in-charge repository writers remain covered by the existing 42-case application mutex barrier matrix.
- **REMAINING DEPLOYMENT LIMIT:** this is proof for the repository's disposable PostgreSQL role fixture and checked-in grant setup, not a capture of the effective privileges of a deployed `school_runtime` login. Deployment-owner evidence is still required before claiming production privilege parity. Do not add a trigger or alter grants unless that evidence shows direct runtime DML is intended/possible.
- **VALIDATION:** Backend CI run [50215211365](https://github.com/TheSumitNain/school-management-system/actions/runs/50215211365) (run #11877) completed successfully for test commit `b17aaeb8d0d53772ce2def9c44e22e5965e5d1a8`; the PostgreSQL integration/test and vet job passed. This proves the checked-in disposable-role fixture, not the deployed runtime login's effective grants. No migration, live database, role, grant, secret or deployment was changed.


### 2026-12-18 — V139 publication HMAC comparison hardening

- **DONE:** Added reversible migration V139 to replace the publication verifier's per-byte mismatch branch with a fixed 32-byte XOR/OR difference accumulator. The verifier still uses the existing pgcrypto HMAC-SHA-256 primitive and preserves the V130 canonical payload, key lookup, freshness, nonce-consumption and transaction semantics. The down migration restores the prior V130 comparison body.
- **REGRESSION COVERAGE:** Updated the PostgreSQL integration test to tamper with signature bytes at the first, middle and final compared positions; each must be rejected with the verifier's expected SQLSTATE. This tests rejection behavior across the compared regions, not execution-time uniformity.
- **SECURITY QUALIFICATION:** This is a source-level constant-time-style comparison improvement only. PL/pgSQL execution is not formally guaranteed constant-time; do not describe this migration as a proven constant-time implementation.
- **VALIDATION PASS:** Exact source head `3195f0f7a54efe6035f6d8af866a4c080d0553d7`. Backend push CI [50313254618](https://github.com/TheSumitNain/school-management-system/actions/runs/50313254618), Backend PR CI [50313264060](https://github.com/TheSumitNain/school-management-system/actions/runs/50313264060), and Frontend PR CI [50313264099](https://github.com/TheSumitNain/school-management-system/actions/runs/50313264099) all completed successfully. Backend jobs include PostgreSQL integration tests and `go vet`; frontend job includes production build and all four Playwright shards. No manual rerun was dispatched.
- **SAFETY / RELEASE GATE:** No migration was applied to `school_management` or another persistent database; no extension, role, grant, secret, key, publisher activation or deployment was changed. V139 remains source/CI validated only. Deployment-owner confirmation of pgcrypto installation/schema/ownership and the publisher key/role/ACL/secret provisioning gates remains required before rollout.

### 2026-12-18 — Local publisher login audit blocked by missing credentials

- **LOCAL CONFIG REVIEW:** The user-provided local `backend/.env` variable list contains the ordinary development database configuration (`DB_USER=postgres`, `DB_NAME=school_management`) but none of the dedicated publisher database or publication signing-key variables documented in `backend/.env.example`.
- **EXPECTED PUBLISHER VARIABLES:** `TIMETABLE_PUBLISHER_DB_USER`, `TIMETABLE_PUBLISHER_DB_PASSWORD`, `TIMETABLE_PUBLISHER_DB_MAX_CONNS`, `TIMETABLE_PUBLICATION_SIGNING_KEY_ID`, and `TIMETABLE_PUBLICATION_SIGNING_KEY`. The Go config confirms that supplying the complete publisher credentials and signing-key configuration activates a separate publisher pool; these values must not be added as an ad-hoc local audit workaround.
- **LOGIN AUDIT RESULT:** A direct `school_timetable_publisher` connection attempt failed PostgreSQL password authentication before the read-only publisher privilege audit could execute. The role's existence and LOGIN attribute were confirmed separately, but its login-context effective privileges and complete column allowlist remain **UNVERIFIED**.
- **DISPOSITION:** Keep publisher login audit **BLOCKED** pending separately approved credential provisioning through the deployment owner's secret-management process. Do not reset the password, alter the role, generate/register a key, add publisher variables to the local `.env`, activate the API publisher pool, or change database grants as part of this local audit.
- **SCOPE / SAFETY:** No database, role, grant, migration, extension, key, secret, API process, or deployment setting was changed. No credential values were recorded in this document.

### 2026-12-18 — Cross-timing-set substitution overlap coverage reconciled

- **STALE BLOCKER CORRECTED:** Section 159's note that cross-timing-set interval-conflict tests were blocked pending timing-set/version schema is obsolete. V116–V124 already establish version-owned timing sets and weekday-to-timing-set binding; V120 explicitly permits period-number/clock-range reuse across distinct timing sets.
- **EXISTING REGRESSION COVERAGE:** `staff_substitution_clock_overlap_integration_test.go` creates two separately published section-override versions, each with its own timing set selected for Monday. It creates overlapping intervals in the two timing sets, verifies the substitute is excluded by candidate discovery and rejected by the database substitution guard, then verifies a non-overlapping control lesson remains eligible and can be covered.
- **VALIDATION:** Exact current branch head `69d98cb6a1520b594a0ce308e9d597b494ffa400` Backend CI run `50316558867` completed successfully. Its single job passed all migrations, dedicated publisher and runtime privilege-audit checks, protected-object ownership checks, PostgreSQL integration tests, publication key lifecycle smoke tests, and `go vet`. This is disposable CI evidence, not proof of deployed database grants or publisher credentials.
- **STATUS:** Cross-timing-set clock-overlap candidate/DB-guard regression coverage is **DONE / CI PASS**; remove it from the pending list. The separate deployed `school_runtime` effective-grant proof and local publisher login-context audit remain deployment-owner gated.
- **SAFETY:** Source/documentation review only. No persistent database, migration, role, grant, secret, key, API configuration, or deployment was changed.

### 2026-12-18 — Focused source inventory of schedule mutex inputs and adjacent writers

- **SCHEDULE-WRITER PREFIX REVIEW:** Rechecked the current repository implementations for academic assignment, academic structure, staff leave, staff substitution/uncovered decisions, timetable publication, timetable versioning, role assignment, and staff attendance. The schedule-affecting mutation paths use the common school timezone validation followed by `lockSchoolScheduleWrite` before taking their domain/row locks. The academic structure helper `lockAcademicScheduleWrite` preserves that same prefix. The corresponding representative writer operations are present in the 42-case barrier matrix described above.
- **STAFF ATTENDANCE DISTINCTION:** Ordinary attendance-only writes (`present`, `absent`, `half_day`) intentionally do not take the school schedule mutex. The accepted status set excludes `leave`; canonical leave creation/correction is routed through the dedicated manual-leave methods, which do take the school schedule mutex and per-staff leave-timeline lock. Candidate discovery reads approved `staff_leave_requests`, not ordinary attendance records. Therefore the ordinary attendance-only paths do not mutate a current substitution-eligibility input.
- **STAFF RECORDS DISTINCTION:** Qualification, certification and experience create/update methods do not take the schedule mutex. The current substitution candidate resolver does not read those records; eligibility is derived from active teaching staff profile/account state, effective teacher-subject assignment, operational timetable entries, active covers and approved leave. These staff-record paths therefore remain outside the current schedule-writer matrix.
- **OTHER EXCLUSIONS RETAINED:** Password/session changes, guardian/student profile and enrollment lifecycle, and non-schedule staff metadata remain outside the mutex matrix unless a future timetable resolver begins to consume those dimensions. Revisit the classification whenever substitution eligibility or timetable publication inputs change.
- **DISPOSITION:** This focused source pass found no additional schedule-affecting repository writer missing from the existing 42-case mutex barrier matrix. This is source classification, not a new concurrency stress test or deployed-grant proof. No code, test, migration, database, role, grant, secret or deployment was changed.
