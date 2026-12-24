# Timetable publication snapshot consumer cutover audit

Date: 2026-12-24

## Rule

The V173 reader and Go content-snapshot loader are foundations only. No consumer is considered snapshot-backed until it derives the historical timetable facts (allocation tuple, period clock facts, weekday/timing-set configuration, and display labels) from the selected publication episode's V172 payload. A lifecycle resolver returning a version ID is not sufficient.

Dynamic authorization, current account state, staff employment eligibility, and current substitution history remain live checks where policy requires them. They must not replace immutable historical schedule facts.

## Audited Go consumers

| Consumer | Current source path | Required snapshot fields | Cutover constraint |
|---|---|---|---|
| Recurring Weekly Timetable | `listRecurringPublishedTimetableWeek` in `timetable_operational_resolver.go` | weekdays, timing_sets, periods, allocations; teacher username and subject/section/class labels | Must not query mutable version-owned periods/entries after selecting an episode. Preserve teacher-only filtering and dynamic substitution-history indicator. |
| Date-scoped operational week / workload | `listOperationalTimetableWeek` in `timetable_operational_resolver.go` | selected episode's weekday/period/allocation content for each school-local date | Resolve each date to a publication ID, not only a version ID. Handle a genuine no-timetable gap without legacy fallback. Workload aggregates immutable allocation facts. |
| Single substitution target | `resolveOperationalTimetableEntryReference` in `timetable_operational_resolver.go` | exact entry identity and weekday/period/teacher/subject/section tuple from the selected episode | A mutable timetable_entry ID can now represent edited content after Draft transition; lookup must locate the matching snapshot allocation and reject a stale/mismatched entry reference. |
| Substitution cover list | `ListMyTimetableSubstitutionCovers` in `timetable_substitution_covers.go` | selected episode allocation and period identity for cover date | Existing substitution audit snapshots remain authoritative for the historical cover display; operational validity must be checked against the episode snapshot for the cover date. |
| Assignment end-date dependency | `academic_assignment_repository.go` lifecycle-aware next-occurrence classifier | snapshot allocation teacher/subject/section/assignment and period/day facts | Must calculate the next occurrence from the episode snapshot, while checking current assignment revocation and eligibility dynamically. |
| Publication impact preview | `timetable_publication_impact_loader.go` | predecessor episode's immutable end date and immutable allocation/period facts | Candidate remains hypothetical/non-persisted; compare against predecessor snapshot, not mutable version children. |
| SQL substitution guard | `v135_timetable_entry_is_operational_on_date` and dependent V60/V127 guards | publication ID + snapshot allocation membership | SQL guard must use a SECURITY DEFINER snapshot-backed predicate before withdrawal/re-publish is exposed. |

## Identity and API contract

- Keep both `publication_id` and `timetable_version_id` in operational selections. Version ID alone is not an episode identity and cannot distinguish same-record republishing.
- Snapshot source IDs are traceability keys only. Never join a selected historical episode back to mutable timetable child rows to reconstruct the published content.
- Snapshot reader calls must remain inside the same repeatable-read operational read transaction as lifecycle resolution.
- Any missing snapshot, missing allocation, cross-school identity, digest mismatch, or inconsistent period/timing-set relation fails closed.
- The no-publication gap after a prior episode must stay empty; it must not restore legacy timetable rows.
- Preserve the current live authorization and staff status checks; immutable snapshot data does not grant permissions or freeze account status.

## Implementation order

1. Add publication ID to every operational selection and selected-publication result path.
2. Build typed snapshot projection helpers for weekday, timing-set, period, allocation and display fields; test malformed and cross-linked payloads.
3. Cut over recurring Weekly Timetable first, preserving output fields and teacher filtering.
4. Cut over date-scoped operational week and workload.
5. Cut over substitution target/list and SQL operational predicate.
6. Cut over assignment dependency and impact preview.
7. Audit exports/reports and remaining SQL callsites before V117, V128 or V129 changes.

## Safety

This document records a source audit and implementation sequence. It does not claim that any operational consumer is already snapshot-backed. No tests, CI, migration rehearsal, local migration, database mutation, timetable change, API/UI exposure, or deployment was performed. V169–V173 remain unapplied locally.
