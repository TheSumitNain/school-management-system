# Timetable lifecycle — approved product contract

Date: 2026-12-24
Branch: `feature/academic-assignment-lifecycle`

This document records the approved end-user behaviour for SchoolDesk timetable management. It supersedes the earlier product assumption that Published timetable versions are immutable and must be copied before editing.

## User-facing statuses

Only these statuses are presented in the timetable management UI:

- **Draft** — editable; not operationally applied.
- **Ready to Publish** — editable; configuration passes readiness checks but is not operationally applied.
- **Published** — currently operationally applied for its effective date window.

Do not expose technical lifecycle terms such as INACTIVE, archived source, revision copy, original, copy, or Already Published.

## Actions

Every timetable is manageable from the Versions workspace.

- Edit settings, date range, weekdays, timing sets, periods, breaks and class allocations for Draft, Ready to Publish and Published versions.
- A Published timetable can be moved to Draft in place. This withdraws its operational effect immediately, preserves its configured data and allows the same timetable record to be edited and later published again.
- Draft and Published timetables can be deleted. Deleting a Published timetable must first withdraw its operational effect in the same atomic operation.
- Existing substitution history and publication/audit evidence must be retained. Do not silently erase historical evidence.
- A pending Auto-publish schedule must be safely cancelled as part of a Draft transition or deletion; a worker already processing publication must be serialized/rejected with a clear retryable conflict.

## Date and resolution rules

- Draft date ranges may overlap any other Draft or Published date range because Drafts are not operational.
- At most one Published timetable may be effective for a given school/date/scope. Publication must reject conflicts with a clear timetable name and conflicting date range.
- Drafting or deleting a Published timetable removes its effective coverage immediately. Do not silently fall back to a previous Published timetable outside that previous timetable's own configured date range.
- Historical dates may be configured in Drafts even if a later date range is currently Published. Manual publication remains bounded by the candidate timetable's configured inclusive Start/End dates.
- Auto-publish overlap validation remains enforced at scheduling and execution time, not only in the UI.

## Atomicity and history

The status transition, publication-chain/operational resolver changes, schedule cancellation, audit event and relevant version state changes must be transactional under the existing school-wide timetable write lock. No intermediate state may allow two effective Published timetables or leave a withdrawn timetable active in the resolver/cache.

Publication ledger/signature history is append-only. A withdrawal must be represented by a supported, auditable lifecycle event/ledger transition; do not rewrite or delete old signed publication rows to simulate a Draft transition. Re-publication must produce a new valid publication event/chain link.

Deleting a timetable may remove its editable configuration after withdrawal, but must preserve audit evidence and any records required by staff substitution history, publication signatures, foreign keys or legal traceability. If dependent history prevents physical deletion, use an audited tombstone/soft-delete that removes it from the normal Versions list.

## UI requirements

- Versions remains the place for create/edit/delete/publish/draft actions.
- Weekly Timetable remains a read-only operational view of the currently effective Published timetable.
- Published versions expose Edit, Move to Draft and Delete; no Publish button while Published.
- Draft/Ready versions expose Edit, Delete and Publish when readiness allows.
- Confirm destructive actions with timetable name and date range.
- Do not require the user to create a replacement timetable merely to make a small change or to have no timetable applied.

## Implementation and validation gate

This is a cross-layer lifecycle change, not a UI-only unlock. Implement database functions/migrations, publication resolver/ledger, Auto-publish worker, backend authorization and transaction handling, frontend actions/statuses, tests and STATUS documentation as one coordinated batch.

Required regression cases include: Published → Draft withdraws immediately; Published → Draft → edit → re-publish same version; Published → Delete withdraws immediately; a date with no Published timetable remains empty; previous date windows remain editable despite later Published windows; overlapping Drafts are allowed; overlapping Published windows are rejected; schedule cancellation/worker races are safe; substitution history survives; repeated requests are idempotent; unauthorized users cannot mutate lifecycle; page refresh and backend restart preserve the state.

No database migration or local timetable data change is authorized by this document. Migrations must be backed up and explicitly approved before applying to the local `school_management` database.
