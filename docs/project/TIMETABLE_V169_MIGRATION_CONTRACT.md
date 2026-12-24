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

A republish does not branch from the old withdrawn publication. It appends a new publication row after the current global/local predecessor, so the existing unique-successor publication lineage remains linear and is retained as compatibility/audit evidence. V169's append-only lifecycle event stream is authoritative for publish/withdraw ordering. V176 removes only the one-publication-per-version and same-date uniqueness constraints; it retains the unique-successor integrity guarantees.

## Episode-aware lifecycle event stream (selected V169 model)

V169 uses one append-only school-wide lifecycle event stream as the authoritative ordering and concurrency head. The V152 publication lineage remains append-only compatibility/audit evidence and continues to receive one new row for each new publication, always linked to the current global predecessor. It is never updated or branched. The V169 lifecycle event stream is authoritative for operational ordering because it also records withdrawals.

Each lifecycle event has:
- `id BIGINT GENERATED ... PRIMARY KEY`: immutable event identity.
- `school_id`: event ownership.
- `event_type`: `published` or `withdrawn`.
- `publication_id`: the immutable publication episode referenced by this event.
- `predecessor_event_id`: prior lifecycle event in the same school, nullable only for the first backfilled event.
- `effective_school_date`: date boundary used by operational resolution.
- `actor_principal_id`, `reason`, `recorded_at`.
- `assertion_key_id`, `assertion_issued_at`, `assertion_nonce` for signed events; legacy backfill events are explicitly marked as migration provenance and have no fabricated assertion.

Integrity rules:
- Composite FK `(predecessor_event_id, school_id)` references the same-school event; unique partial index on `(school_id, predecessor_event_id)` prevents forks; one root per school.
- Unique partial index on `publication_id` for `event_type='published'` and another for `event_type='withdrawn'` enforce one publish event and at most one withdrawal event per episode.
- A publication row may be referenced by a new publish event only once. Republishing the same timetable version inserts a new immutable publication row and therefore a new episode ID.
- Every new publish or withdrawal compares the signed `expected_lifecycle_head_id` to the actual school head while holding the school schedule mutex and school row lock, then appends exactly one event whose predecessor is that head. A mismatch is a serialization conflict; no stale request can branch the stream.
- The backfill inserts one `published` event per existing publication in the exact order of V152 lineage, preserving publication IDs and effective dates. It must fail if lineage is incomplete, branched, cross-school, or inconsistent. No legacy assertion or nonce is fabricated.
- V169's resolver reads publication episodes and their lifecycle events. The old lineage is retained read-only for audit/backward traceability, but is no longer the active concurrency head after cutover.
- New publication events are allowed to reference the previous lifecycle event, not the previous publication row. The legacy `supersedes_publication_id` column continues to link each new publication to the current academic-year-local predecessor for compatibility; V169 readers use the lifecycle event stream and immutable publication IDs as the authoritative post-cutover chain.

This event stream is the lifecycle head bound by the withdrawal assertion. The expected head is nullable only when a school has no backfilled publication/event history. Event IDs are not treated as timestamps; predecessor links define order.

## SQL withdrawal assertion verifier

The additive V169 migration defines `consume_timetable_publication_withdrawal_assertion(...)` as a private `SECURITY DEFINER` helper owned by `school_owner`. It is not granted to either application role. A future public withdrawal wrapper must invoke it in the same transaction that appends the withdrawal event and changes the timetable version status.

The verifier reconstructs the exact Go canonical payload:
- Domain `SMS-TIMETABLE-WITHDRAW-AUTH-V1`, operation `withdraw_timetable_publication`, permission `timetable.manage`.
- Actor, school, timetable version, publication episode, current school-local effective date and normalized reason.
- Nullable expected lifecycle head marker, Unix-second issue time and lowercase 64-character nonce hex.
- UTF-8 byte lengths, not character counts.

It verifies the registered key fingerprint and active/verify-only rotation window, HMAC-SHA256 signature (all 32 bytes compared), 2-minute past / 30-second future freshness, exact second precision, active actor in the school, school schedule advisory mutex, publication/version/school binding, current school-local date, expected school-wide event head, and that the target episode has a publish event but no withdrawal event. It inserts the one-time nonce only after all checks pass. Nonce uniqueness and transaction rollback provide replay protection.

The expected lifecycle head serializes the school-wide append; it does not have to be the target publication's own publish event. This deliberately allows an older/superseded Published episode to be moved back to Draft while retaining its historical effective dates. A withdrawal event is appended at today's school-local date, so past-date resolution remains historically accurate.

The private verifier alone does not perform withdrawal. It does not append lifecycle events, change version status, cancel pending/processing Auto-publish jobs, refresh alerts, or update the operational resolver. Those actions must be performed atomically by the future wrapper under the established timezone-row then school-schedule-mutex lock order.

## Auto-publish lease fencing

A worker claim is not authorization to publish by itself. The worker carries both schedule ID and lease UUID into the dedicated publisher transaction. After acquiring the existing timezone-row lock followed by the school schedule advisory mutex, the Go writer calls the owner-controlled `assert_timetable_publication_schedule_lease(schedule_id, lease_token, school_id, version_id)` function. The publisher role receives EXECUTE on this function only; it receives no direct schedule-table access.

The withdrawal wrapper, while holding the same school schedule mutex, calls the owner-only `cancel_timetable_publication_schedules_for_withdrawal(actor, school, version)` function. It cancels both `scheduled` and `processing` rows, clears their lease token and expiry, and writes an audit event for each cancellation. It must run in the same transaction as the withdrawal event and Draft transition.

This mutex establishes a deterministic race outcome:
- If the worker obtains the mutex first and its lease is still processing, publication commits first; the later withdrawal then withdraws that publication.
- If withdrawal obtains the mutex first, it cancels/invalidate the processing lease; the worker subsequently obtains the mutex, fails lease validation, and must not publish.
- A worker that observes an invalidated lease treats it as an expected terminal cancellation; it must not retry or overwrite the cancelled schedule.

Heartbeat renewal alone is not the fence. The schedule lease must be revalidated inside the publication transaction after the mutex is acquired.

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

- [x] Add withdrawal signing-key assertion format and Go signer/verifier boundary source; execution remains pending.
- [x] Add the additive append-only event/withdrawal-nonce schema foundation, historical backfill, immutable UPDATE/DELETE/TRUNCATE guards and least-privilege grants. Owner-only insert functions and live writer integration remain pending.
- [x] Add episode-aware publication projection, historical backfill, immutable configured-window and content snapshots, and secure readers (V169–V174).
- [x] Rework publish SQL to check immutable active episode overlap and allow same-version republish as a new episode after signed withdrawal (V176).
- [x] Rework impact loader, date resolver, Weekly resolver, operational entry/workload resolver, assignment dependency preview and substitution membership consumers to use lifecycle snapshots (V171–V174 and Go cutover).
- [x] Rework Auto-publish lease fencing and withdrawal cancellation race handling in the source transaction boundary (V169).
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

## Implemented atomic withdrawal transaction boundary

V169 now defines `withdraw_timetable_publication(...)` as a publisher-only `SECURITY DEFINER` wrapper. It calls the private HMAC verifier/nonce consumer, locks and validates the target same-school Published timetable episode, invalidates both scheduled and processing Auto-publish leases, appends the withdrawal event against the signed expected lifecycle head, transitions the same timetable version to Draft, turns Auto-publish OFF, writes audit evidence, and returns the lifecycle event ID. All effects roll back together on any failure.

The repository entry point `AcademicRepository.WithdrawTimetablePublication` performs live `timetable.manage` authorization and takes the established timezone-row then school-schedule-mutex locks before signing and invoking the wrapper. It is not yet exposed through the HTTP handler or UI. This is deliberate: the existing publish wrapper still appends only to V152 lineage. Withdrawal must not be enabled until the signed publish wrapper appends its `published` event to V169 in the same transaction, and resolver consumers read the lifecycle stream.

The withdrawal transition also switches Auto-publish OFF so the status change cannot leave an automatic publication intent attached to the now-Draft record. The schedule cancellation helper invalidates processing leases under the same mutex, preventing a stale worker from publishing after withdrawal.

## Implementation delta — 2026-12-24

The V169 source has progressed beyond the original design-only state above:

- The migration now defines both the publisher-only `publish_timetable_version_with_lifecycle(...)` wrapper and the publisher-only `withdraw_timetable_publication(...)` wrapper.
- The publish wrapper calls the established signed V129/V130 publication writer and appends its signed `published` event in the same transaction, linking it to the current lifecycle event head.
- The Go publish repository method now calls the lifecycle wrapper. Direct publisher/runtime EXECUTE on the legacy publish function is revoked in V169; the SECURITY DEFINER wrapper invokes it as `school_owner`. The down migration restores the original V130 publisher grant.
- Publisher-login integration source now verifies the new wrapper's assertion boundary and denies direct invocation of the legacy writer.
- Withdrawal's Go repository method and SQL wrapper are present, but withdrawal remains intentionally unexposed.

**Original V169 checkpoint — superseded by V170–V176:** the operational readers, impact loader, assignment preview, substitution membership predicate and same-version republish constraints have since been cut over in source. V175 provides the narrow signed Published → Draft guard; V176 enables a new immutable episode after signed withdrawal and active-window overlap checks. Withdrawal remains intentionally unexposed through HTTP/UI until the remaining deletion/UI workflow and validation plan are complete.

**Validation:** source changes only. No tests, migration rehearsal, local migration, local DB mutation, UI/API exposure, or deployment. V169 must remain unapplied until the complete migration chain and integration suite pass in the isolated test database and the user separately approves local application.

## V170 operational resolver migration delta — 2026-12-24

V170 now replaces `v135_timetable_entry_is_operational_on_date(...)` with a V169 lifecycle-aware predicate. It verifies event-chain reachability, chooses the latest published episode effective on the requested school date, closes only that episode at its inclusive withdrawal date, and does not restore an earlier publication or legacy baseline after withdrawal/expiry. It deliberately does not treat mutable version status as the authority for historical publication validity. The down migration restores the V154 predicate.

This was the initial V170 checkpoint. Go recurring Weekly Timetable, date-scoped selectors, impact loading and snapshot-backed consumers were subsequently cut over in V171–V174; V176 replaces the remaining same-version republish constraints. HTTP/UI withdrawal remains unexposed. V169–V176 have not been applied locally; tests and migration rehearsal remain pending. No local database has been changed.
## V170 immutable publication window contract — 2026-12-24

V170 must not use the mutable timetable version row as the historical source of a publication's configured date window. A timetable can transition Published → Draft and then have its date range edited on the same record; that edit must not rewrite the already-recorded publication episode.

V170 therefore creates owner-only append-only `timetable_publication_configured_windows` rows keyed by publication ID. Existing publication windows are backfilled from the version's configured Start Date and End Date and migration aborts unless the backfill count exactly matches the immutable publication ledger and every publication effective date is within its snapshotted range. Future publication inserts snapshot the dates through an AFTER INSERT trigger. UPDATE, DELETE, and TRUNCATE are rejected; runtime and publisher roles receive no direct table privileges.

The V170 operational predicate resolves expiry from the snapshot's inclusive configured End Date. The snapshot remains unchanged when the same timetable version later returns to Draft and its editable date range changes. Down migration removes the snapshot table only after restoring the V154 predicate.

V169/V170 remain unapplied pending the full Go consumer/impact-loader cutover and isolated migration/integration validation. No local DB changes are authorized by this source-only work.

## V170 immutable configured windows and V171 read boundary

V170 stores each publication's configured Start Date and End Date in the separate owner-only append-only `timetable_publication_configured_windows` table. The AFTER INSERT snapshot trigger captures the version's configured window at publication time; UPDATE, DELETE and TRUNCATE are rejected. The operational End Date is therefore not rewritten when the same timetable version later moves from Published to Draft and its editable date range changes.

V171 exposes the read model through `read_timetable_publication_lifecycle_snapshot(school_id)`, a fixed-search-path `SECURITY DEFINER` function owned by `school_owner`. The function returns the publication episode, V170 configured End Date snapshot, V152 predecessor metadata, and all V169 lifecycle events in one database statement. It fails closed when a publication is missing either its immutable window or its published lifecycle event.

After V171, runtime and publisher roles have no direct SELECT on the V169 lifecycle event table; runtime receives EXECUTE only on the validated reader. The V170 configured-window table remains owner-only. The Go loader consumes this function and deduplicates publication rows while retaining every lifecycle event.

The Go date resolver, date-scoped timetable entry reader, recurring Weekly Timetable resolver, operational week/workload resolver, and publication impact preview now use the lifecycle event stream. A date before the first published episode may still use the legacy baseline; after a publication has taken effect, withdrawal or configured expiry produces an empty timetable and never restores the legacy baseline. Recurring Weekly Timetable selects the latest published episode only when it has not been withdrawn.

The impact preview appends a non-persisted hypothetical publish event to an in-memory copy of the event chain and uses the same lifecycle resolver as operational reads. Its replacement confirmation reads the predecessor's immutable configured End Date, not the mutable timetable version row.

V171 is additive and has a down migration that restores the V169 lifecycle-event SELECT grants before dropping the reader. Subsequent Go consumer cutovers, V172/V173 snapshots, V174 membership and V176 republish constraints complete the source architecture. No migration has been applied locally. Go tests, SQL tests, and migration rehearsal remain pending.

The teacher-assignment end-date dependency classifier is also wired to the V171 lifecycle snapshot. Its next-weekday check now resolves the publication episode and withdrawal boundary, rather than relying on V152 publication lineage alone. Unit-test fixtures cover lifecycle stream validation for this path; tests have not been executed.


## V174 snapshot-backed SQL operational membership

V174 replaces the body of the established `v135_timetable_entry_is_operational_on_date(school_id, entry_id, date)` function without changing its signature or caller grants. The V127 trigger continues to call this shared predicate, so both substitution and uncovered-period writes inherit the new episode membership rule.

- A private owner-controlled resolver selects the latest lifecycle publication episode for the requested school, academic year, and date. It validates the event-chain root/reachability/fork boundary, publication backfill, immutable configured window, and inclusive withdrawal date. An expired or withdrawn winner returns no episode; it never falls back to an earlier episode.
- The public-facing predicate then checks the exact entry ID, school, academic year, and ISO weekday inside that selected episode's immutable V172 allocation JSON. It does not compare the mutable entry's current `timetable_version_id`, teacher, section, subject, period, or weekday to decide historical membership.
- The current entry row is used only to establish the school/academic-year scope and to identify the pre-publication legacy baseline. Legacy NULL-version entries are operational only before the first published lifecycle event.
- The selected snapshot's JSON allocation count and SHA-256 digest are rechecked inside the SECURITY DEFINER boundary. Missing or corrupt snapshot evidence fails closed.
- V174 keeps the established V135 predicate owner and grants, revokes direct runtime access to the private resolver, and asserts fixed search_path/SECURITY DEFINER ownership. Its down migration restores the V170 resolver body before dropping the V174 helper.
- V174 depends on V169 lifecycle events, V170 configured windows, V172 content snapshots, and V173 snapshot reader. It is source-only until migrations are rehearsed in dependency order; do not apply locally without explicit approval.

## V175 narrow signed Published → Draft transition

V175 replaces only the V117 published-version trigger function. It does not disable the trigger or grant a runtime/publisher bypass.

A Published → Draft update is accepted only when all of the following are true:

- The update changes only `status`, `auto_publish`, `updated_by_principal_id`, and `updated_at`; status becomes `draft`, auto-publish becomes false, and the actor is present.
- A matching append-only lifecycle event exists for the same school, version, academic year, and publication. It is a `withdrawn` event with `provenance='signed'`, follows that publication's `published` event, and is the current school lifecycle chain head.
- The withdrawal event's actor matches `NEW.updated_by_principal_id`; the event has a matching consumed nonce row with the same signing key, issued-at, actor, school, version, publication, and expected predecessor head.
- The withdrawal belongs to the latest published episode for that timetable version. A withdrawal of an older episode cannot move a newer published episode to Draft.
- All other updates/deletes of a Published version continue to fail. Published child content (weekdays, timing sets, periods, allocations) remains immutable.

V175 keeps the existing V117 trigger and school schedule mutex. Its down migration restores the original blanket V117 guard. The transition is still source-only until V169–V175 are rehearsed together; no local migration or DB mutation is authorized by this implementation.

## V176 same-version republish as a new publication episode

V176 removes the V128 one-publication-per-version index and the two same-school/same-date uniqueness indexes that prevented a withdrawn episode from being replaced on the same effective date. It does not mutate or reuse a publication row.

- A version with prior publication history may be republished only when its latest publication episode has a signed, consumed withdrawal event. It need not be the current global lineage tip: the new episode always appends after the current global tip, and every still-active publication window (regardless of version) is checked for overlap. The version must already have transitioned to Draft through V175.
- A new publication row and a new V169 `published` lifecycle event are appended. V170 captures a fresh configured window; V172 captures a fresh immutable content snapshot. The prior publication, its window, content snapshot, and lifecycle events remain immutable.
- Same-day successors are permitted only when the immediately preceding publication episode was withdrawn on or before the candidate effective date. The current lifecycle head must match the global publication tip.
- Overlap checks use each predecessor's immutable V170 configured End Date and signed withdrawal date. A predecessor is inactive on its withdrawal date (inclusive); an active predecessor still blocks overlapping publication dates. No fallback is introduced.
- The V153 writer now permits an effective date equal to the current chain-tip date only when the chain-tip episode is inactive on that date; dates before the chain tip remain rejected. A withdrawn older version may be republished after later publication windows have expired or been withdrawn, but the new episode always supersedes the current global/local predecessor.
- `PrepareTimetablePublicationAppend` mirrors the SQL checks using lifecycle events, immutable windows, and publication IDs. Impact preview compares exact episode IDs, so same-version episodes never mix.
- V176 down refuses rollback if any version has multiple publication rows or if school-default/lineage effective dates are duplicated; only then does it restore the V128 and same-date unique indexes and the original V153 writer.
- V176 depends on V169–V175 and V173 snapshot readers. It remains source-only until full migration rehearsal and tests are approved.
