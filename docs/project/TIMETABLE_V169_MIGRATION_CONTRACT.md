# V169 timetable lifecycle migration contract

Date: 2026-12-24
Branch: `feature/academic-assignment-lifecycle`
Status: design contract; not an executable migration

## Why V169 must be a coordinated cutover

The existing publication model has four coupled assumptions that block the approved same-record lifecycle:

1. `timetable_publications` is append-only and one publication row is permitted per timetable version.
2. `timetable_publication_school_lineage` is a single append-only chain with one successor per predecessor and one publication per school/effective date.
3. Publication validation compares a new publication against every historical publication window and requires the new effective date to be later than the historical chain tip.
4. Publication impact loading treats a publication as operational only while its linked mutable `timetable_versions.status` is `published`. That makes a status transition corrupt the interpretation of historical ledger rows.

The V130 signed publication assertion is a security boundary, not a convenience wrapper. Its payload binds actor, school, academic year, version, effective date, reason, expected predecessor, issued-at time and nonce. V169 must add a distinct signed withdrawal assertion; it must not reuse a publish signature for withdrawal or bypass nonce replay protection.

## Required data model

### Immutable publication episodes

Keep every existing `timetable_publications` row and every existing signed assertion/nonce row unchanged. A publish of the same timetable version after withdrawal creates a new publication row (new episode) with its own ID and signature. Remove the one-publication-per-version restriction only after the new episode model and all readers/writers are deployed in the same migration cutover.

### Append-only lifecycle events

Add an owner-controlled, append-only event table, conceptually:

- `id`: generated event identity.
- `school_id`, `publication_id`: event ownership and episode reference.
- `event_type`: at minimum `withdrawn`; publication itself remains represented by the signed publication row.
- `effective_at`: server timestamp recording the immediate withdrawal decision.
- `effective_school_date`: school-timezone date used by date-based timetable resolution.
- `actor_principal_id`, `reason`: auditable actor and reason.
- `assertion_key_id`, `assertion_issued_at`, `assertion_nonce`: reference to the consumed signed withdrawal assertion (never store plaintext signing key).

Enforce a single withdrawal event per publication episode. Validate publication/school ownership with a composite-safe FK or owner-controlled insert function. Reject UPDATE/DELETE with an append-only trigger. Runtime and publisher roles receive no direct DML.

### Episode semantics

- A publication episode is operational from its signed `effective_from` inclusive until the earliest of configured `end_date + 1 day`, the next non-overlapping active publication's effective date, or its withdrawal school date.
- Withdrawal takes effect immediately in the school's timezone and is inclusive for date resolution. The transaction must calculate the school-local date only after acquiring the existing timezone-row lock, then the school schedule write mutex in the established order.
- Withdrawal never reactivates an earlier publication. A date outside all active episode windows resolves to no timetable.
- Republishing the same version creates a new publication episode and a new signed publish assertion. It does not reopen or update the old episode.
- Historical withdrawn windows do not block new publication merely because their old configured dates overlap. Only currently active episode windows participate in overlap rejection.
- Weekly Timetable resolves the currently active episode, not the immutable historical chain tip.

## Lineage redesign

Do not add a second mutable pointer or drop the append-only guard to repair the existing chain. Keep historical predecessor links as immutable evidence. The new episode/event projection must permit multiple publication episodes for one timetable version and must represent withdrawal boundaries without rewriting old predecessor rows.

The existing unique-successor chain cannot represent a later republish branching from a previously withdrawn episode if it is also expected to retain the original future successor. V169 must explicitly choose and test an episode-aware lineage representation (for example, append-only event sequence per school with predecessor episode references) and migrate old chain rows into it. Do not simply remove `ux_timetable_publication_school_lineage_successor` or `ux_timetable_publications_version_once` without replacing their integrity guarantees.

## Atomic withdrawal transaction

The owner-controlled withdrawal function must:

1. Consume a distinct HMAC assertion bound to actor, school, version, publication episode, reason, issued-at, nonce and expected lifecycle head.
2. Acquire timezone row lock, then the existing school schedule write mutex, preserving the established lock order.
3. Lock the timetable version, target publication episode and any scheduled/processing auto-publish row.
4. Revalidate live `timetable.manage` authorization and confirm the target episode is currently active for the school-local date.
5. Reject or safely serialize a worker holding a live lease; cancel pending scheduled work and prevent a stale worker from publishing after withdrawal.
6. Append exactly one withdrawal event; transition the same version to `draft`; write audit evidence; invalidate/refresh operational resolution within the same transaction.
7. Commit all state together. Duplicate requests must be idempotent and must not append duplicate withdrawal events.

Deletion must call the same withdrawal semantics before audited tombstoning/removal. It must not reuse V164's trigger-disable/delete-substitution behavior. Staff substitution and uncovered-period history must remain intact.

## Coordinated cutover checklist

- [ ] Add withdrawal signing-key assertion format and Go signer/verifier tests.
- [ ] Add append-only event table, owner-only insert function, immutable trigger and least-privilege grants.
- [ ] Add episode-aware publication projection and safe backfill from existing global lineage.
- [ ] Rework publish SQL to check active episode overlap only and allow same-version republish as a new episode.
- [ ] Rework impact loader, date resolver, Weekly resolver, operational entry resolver and every publication consumer to use lifecycle events.
- [ ] Rework Auto-publish schedule validation, claim/lease execution and cancellation race handling.
- [ ] Replace clone-on-open with same-record edit after Published → Draft; retire V167/V168 clone workflow only in this cutover.
- [ ] Replace V164 deletion path; preserve substitutions, uncovered periods, signed publication evidence and audit.
- [ ] Add integration tests for publish → withdraw → no timetable, publish → withdraw → republish same version, historical date resolution, active overlap, worker race, delete, audit preservation and unauthorized calls.
- [ ] Run migration up/down rehearsal against a disposable schema snapshot and verify no production/local database side effects.
- [ ] Only after review: fresh local backup and explicit user approval before applying to local `school_management`.

## Explicit non-goals

- Do not apply V168 independently.
- Do not mutate existing publication rows or signing nonce rows.
- Do not disable append-only triggers as a routine workflow.
- Do not delete staff substitution or uncovered-period history.
- Do not enable frontend Draft transition until all database and resolver consumers are lifecycle-aware.
- No migration is authorized for local application by this design document.
