# Timetable V168 compatibility checkpoint — 2026-12-24

- User-approved product contract is same-record lifecycle: Published -> Draft -> edit -> republish the same timetable record. Clone/revision workflows are superseded.
- Local `school_management` was verified at migration version 167, dirty=false. A fresh custom-format pg_dump was created with pgAdmin, archive listing and full archive read passed, and the extracted migration row confirmed `167 f`. SHA256: `ADE63A9037F9C266C31805A2AD1C5C3FDDA7EAC5BA2CA67020B60DBF1BCA3477`.
- V168 up migration was changed to drop `public.create_timetable_revision_from_inactive(BIGINT,BIGINT,BIGINT)`, removing the legacy SECURITY DEFINER clone capability introduced by V167. V168 down intentionally does not restore it.
- V169–V178 remain pending. No database migration has been applied. User explicitly approved the local `school_management` target after backup verification; production/deployment remains out of scope.
- Next: pull the branch, verify V168 source and pending migration order, then run the repository migration command with `DB_MIGRATION_ROLE=school_owner` against `school_management`. Verify schema version/dirty state and V168 function absence before continuing with DB-backed lifecycle checks.
- Existing Go package tests and frontend typecheck/build are already PASS; do not repeat them.
