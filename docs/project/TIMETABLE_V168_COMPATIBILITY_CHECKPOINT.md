# Timetable V168 compatibility checkpoint — 2026-12-24

- User-approved product contract is same-record lifecycle: Published -> Draft -> edit -> republish the same timetable record. Clone/revision workflows are superseded.
- Local `school_management` was verified at migration version 167, dirty=false. A fresh custom-format pg_dump was created with pgAdmin, archive listing and full archive read passed, and the extracted migration row confirmed `167 f`. SHA256: `ADE63A9037F9C266C31805A2AD1C5C3FDDA7EAC5BA2CA67020B60DBF1BCA3477`.
- V168 up migration was changed to drop `public.create_timetable_revision_from_inactive(BIGINT,BIGINT,BIGINT)`, removing the legacy SECURITY DEFINER clone capability introduced by V167. V168 down intentionally does not restore it.
- V169–V178 remain pending. No database migration has been applied. User explicitly approved the local `school_management` target after backup verification; production/deployment remains out of scope.
- Next: pull the branch, verify V168 source and pending migration order, then run the repository migration command with `DB_MIGRATION_ROLE=school_owner` against `school_management`. Verify schema version/dirty state and V168 function absence before continuing with DB-backed lifecycle checks.
- Existing Go package tests and frontend typecheck/build are already PASS; do not repeat them.

## V169 SQL repair and failed local attempt — 2026-12-24

- The local `school_management` migration attempt was explicitly approved after the V167 custom-format backup was archive-verified (SHA256 `ADE63A9037F9C266C31805A2AD1C5C3FDDA7EAC5BA2CA67020B60DBF1BCA3477`).
- `go run ./cmd/migrate -steps 1` attempted V169 and failed with a PL/pgSQL syntax error. Read-only inspection shows `schema_migrations=169, dirty=true`; all checked V169 tables, index, functions and triggers are absent, so no partial V169 schema remains.
- V169 source was repaired in commit `ccabf009355128d33e495eabebd77c8a4fceb58d`: the withdrawal assertion function body is rejoined, the key-id regex condition is completed, and the append-only trigger/security block is moved outside the function to after dependent wrappers.
- Structural source checks passed (single consume-function terminator, single append-only function, four triggers, two security assertion blocks, balanced dollar-quote tags). This does not replace PostgreSQL execution validation.
- No migration retry, dirty reset/force, or manual schema change has occurred. Do not rerun migration until the repaired up/down SQL is reviewed and the dirty-state recovery step is explicitly planned.
- Next: pull commit `ccabf009355128d33e495eabebd77c8a4fceb58d`, review V169 up/down and migration runner semantics, then recover dirty version to 168 and apply V169 once after validation. Local `school_management` only; no production/deployment.


## Restricted V169 dirty-marker recovery helper — 2026-12-24

- Added `-recover-v169-dirty` to the migration runner in commit `fc235e43fadc4a02702e1988bd5466739374b0a4`.
- It is hard-restricted to local `school_management` on loopback port 5432 with `DB_MIGRATION_ROLE=school_owner`; it first checks the migration state is exactly `169 / dirty=true`, then calls `m.Force(168)` without executing migration SQL.
- User must pull the helper, run it once, verify `168 / dirty=false`, and only then run `-steps 1` to attempt V169. Do not combine recovery with migration execution.
