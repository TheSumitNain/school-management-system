# V169–V176 timetable lifecycle source audit

Date: 2026-12-24  
Branch: `feature/academic-assignment-lifecycle`  
Scope: static source inspection only; no SQL execution or runtime validation.

## Findings fixed

### V169 duplicate append-only triggers

The V169 up migration contained two copies of the same four `CREATE TRIGGER` statements targeting the lifecycle event and withdrawal nonce tables. The second block appeared after the publish-wrapper grant section. PostgreSQL does not permit creating the same trigger name twice on the same relation, so V169 would fail before reaching its final assertions.

The redundant late block (function replacement, four duplicate trigger creations, repeated table revokes and SELECT grant) was removed. The original guard function and first trigger set remain. A follow-up scan across all V169–V176 up/down migration files found no duplicate `CREATE TRIGGER` names within an individual migration file.

## Static contract checks completed

- V169 publish wrapper signature is 12 arguments and matches the Go writer call to `publish_timetable_version_with_lifecycle`. The wrapper invokes the existing signed publisher and appends the matching `published` lifecycle event in the same transaction.
- V169 withdrawal wrapper signature is 12 arguments and matches the Go withdrawal writer argument order: key ID, signing key, signature, issue time, nonce, actor, school, version, publication episode, school-local effective date, reason, expected lifecycle head.
- V171 lifecycle reader returns the lifecycle/publication/window projection. The Go loader selects and scans the 19 fields it needs; omitting the optional returned `published_at` field is valid because the SELECT names its columns explicitly.
- V173 content reader signature is two BIGINT inputs and matches the Go loader. The Go loader selects the 10 metadata/content fields it consumes; omitting returned `captured_at` is valid.
- V174 preserves the established three-argument operational predicate signature, so existing V127 substitution guards continue calling the same contract.
- V175's Published → Draft trigger exception permits only `status`, `auto_publish`, `updated_by_principal_id`, and `updated_at` to change. These match V169's withdrawal UPDATE. The exception is tied to a signed withdrawal, consumed nonce, same version/academic year, and current lifecycle head; child timetable content remains immutable.
- V176 removes the one-publication-per-version and same-date uniqueness constraints required for immutable republish episodes. Its writer still serializes on the school row/mutex, checks the expected global predecessor, rejects active effective-window overlap, and requires the latest episode of a previously published version to have a signed, consumed withdrawal. Its down migration checks the original uniqueness conditions before restoring the old indexes and writer.

## Important migration semantics

- V170 configured-window trigger is named `trg_snapshot_timetable_publication_configured_window`; V172 content-capture trigger is named `trg_zz_capture_timetable_publication_content_snapshot`. PostgreSQL's alphabetical same-event trigger ordering places the configured-window snapshot before content capture.
- V172's down migration deliberately refuses to drop populated immutable content snapshots. This protects publication evidence, but means a normal rollback chain will stop at V172 after later migrations have been rolled back. Any rollback rehearsal must explicitly account for this evidence-preservation boundary; do not weaken it merely to make rollback appear clean.
- V176's down migration is intentionally conditional. Once a version has multiple publication episodes or same-date publication rows exist, restoring the old uniqueness indexes is unsafe and the down migration must fail.

## Remaining before migration approval

1. Inspect every V169–V176 SECURITY DEFINER function's owner, fixed search_path, grants, and privilege assertions against the actual migration role model.
2. Verify all migration preflight dependencies and down-migration ordering as a single chain, including V172's evidence-preserving rollback stop.
3. Rehearse the complete migration sequence against a disposable copy of the approved local DB backup, not the user's active database. No new database/port is to be created without approval.
4. Run focused Go/SQL tests and migration rehearsal only after the user explicitly approves validation. Until then, no local DB changes, migrations, tests, CI, API/UI exposure, or deployment.

## Validation status

Static source inspection only. The V169 duplicate trigger block was corrected in commit `e41a34b5`; duplicate trigger-name scan is clean. No SQL parser, PostgreSQL execution, Go tests, CI, migration rehearsal, or database mutation was performed.


## Security-definer and rollback-chain review (2026-12-24)

A second static pass inspected the executable V169, V170, V171, V172, V173, V174, V175 and V176 up/down sources.

### Security boundary findings

- V169's private withdrawal-assertion consumer, Auto-publish cancellation helper, and withdrawal/publish lifecycle wrappers are owned by `school_owner`, use fixed `pg_catalog,public` search paths, and are not executable by application roles except for the explicitly publisher-only transaction wrappers. The schedule-lease assertion is publisher-only. The legacy signed publish writer is no longer directly executable by runtime/publisher; the lifecycle wrapper invokes it as owner.
- V170's configured-window capture and append-only guards are owner-owned SECURITY DEFINER functions with fixed `pg_catalog,public,pg_temp` search paths. Runtime and publisher receive no direct access to the configured-window table or private helpers. The established operational predicate retains its signature and owner-controlled execution boundary.
- V171 revokes direct lifecycle-event table reads and exposes the validated lifecycle projection through the owner-owned, fixed-search-path reader. Its down migration restores the prior V169 SELECT grants before dropping that reader.
- V172's snapshot capture and mutation-guard functions are owner-owned, fixed-search-path SECURITY DEFINER functions. Snapshot storage remains owner-only; runtime and publisher receive no direct SELECT/INSERT access. Capture is attached to publication insertion after the V170 configured-window trigger by the deliberately later `trg_zz_capture...` name.
- V173 exposes only the owner-owned, fixed-search-path content reader to runtime; publisher and runtime direct table access remain revoked. Its down migration removes only the reader and its grants, preserving V172 evidence.
- V174's private episode resolver is not executable by application roles. The existing V135 operational predicate keeps its established signature/grants and delegates membership checks to immutable V172 snapshot data; the down migration restores the V170 predicate before dropping the private resolver.
- V175 changes only the V117 trigger guard. The guard remains owner-owned, fixed-search-path SECURITY DEFINER and is not directly executable by runtime/publisher; the trigger itself remains enabled. Down restores the blanket guard and its original PUBLIC privilege revocation.
- V176's internal unverified append writer remains owner-owned, fixed-search-path SECURITY DEFINER and inaccessible to runtime/publisher. The existing signed V130 wrapper remains the external authorization boundary.

No missing owner assignment, fixed search_path, or unintended application-role EXECUTE/table grant was found in the inspected function definitions and explicit migration assertions. This is a static source finding only, not a PostgreSQL catalog/runtime proof.

### Rollback-chain findings

- Forward dependencies are consistent with the intended order: V169 lifecycle stream → V170 immutable configured windows → V171 lifecycle reader → V172 content snapshots → V173 content reader → V174 snapshot-backed membership → V175 signed Published-to-Draft guard → V176 same-version episode republish.
- Reverse order restores consumers before removing their dependencies: V176 restores the original writer/indexes only after duplicate preflight; V175 restores V117; V174 restores the V170 predicate; V173 removes only its reader; V172 refuses to discard populated immutable snapshots; V171 restores the V169 event SELECT boundary; V170 restores V154 before removing configured windows; V169 refuses rollback when signed lifecycle evidence/withdrawal nonces exist.
- V172 is an intentional evidence-preservation stop in a populated environment. A full rollback must not bypass it or delete publication snapshots. V169 also refuses to erase signed lifecycle evidence. A rollback rehearsal must record the expected stop and must not describe the chain as fully reversible after evidence exists.
- V176's down preflight correctly blocks restoring old uniqueness rules if multiple episodes per version or duplicate school/date lineage rows have been created.

### Still pending

- Continue repository-wide handler/service review for indirect operational timetable reads outside the already audited repository consumers, including any alternate report/export or substitution paths.
- Prepare a deterministic Go/SQL test matrix and migration rehearsal procedure only. Do not execute tests, CI, migration rehearsal, or any local DB operation without explicit approval.
- No migration, test, CI, local database mutation, API/UI exposure, timetable change, or deployment was performed in this pass.
