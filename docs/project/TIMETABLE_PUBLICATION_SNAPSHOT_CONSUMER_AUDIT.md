# Timetable publication snapshot consumer cutover audit

Date: 2026-12-24

## Rule

The V173 reader and Go content-snapshot loader are foundations. The recurring Weekly Timetable has now been cut over: it selects a publication episode, loads that exact episode's V172 snapshot, and derives weekday/timing-set/period/allocation facts and display labels from the immutable payload. Other consumers remain pending. A lifecycle resolver returning a version ID is not sufficient.

Dynamic authorization, current account state, staff employment eligibility, and current substitution history remain live checks where policy requires them. They must not replace immutable historical schedule facts.

## Audited Go consumers

| Consumer | Current source path | Required snapshot fields | Cutover constraint |
|---|---|---|---|
| Recurring Weekly Timetable | `listRecurringPublishedTimetableWeek` + `timetable_publication_snapshot_operational_mapper.go` | weekdays, timing_sets, periods, allocations; teacher username and subject/section/class labels | **CUT OVER:** resolves the publication effective on the school's current local date (not merely the latest ledger event), loads its publication ID through V173, validates typed projection, maps immutable snapshot rows, and queries only live substitution-history indicators. Future/expired/withdrawn windows display no timetable; there is no fallback. No mutable version-owned period/entry joins remain in this reader. Mapper unit-test source added; tests not run. |
| Date-scoped operational week / workload | `listOperationalTimetableWeek` in `timetable_operational_resolver.go` | selected episode's weekday/period/allocation content for each school-local date | **CUT OVER:** each section/date selection retains publication ID; each unique episode is loaded once through V173 and mapped from V172. Version-owned rows no longer join mutable timetable children. Legacy NULL-version rows are queried only before the first published episode; expiry/withdrawal gaps stay empty. listOperationalTimetableWeek, ListPublishedTimetableEntriesForDate, and ListTeacherWorkloadReport all consume snapshot-backed date resolution. |
| Single substitution target | `resolveOperationalTimetableEntryReference` in `timetable_operational_resolver.go` | exact entry identity and weekday/period/teacher/subject/section tuple from the selected episode | **CUT OVER:** resolves the publication for the cover date, loads that publication snapshot, and returns the matching allocation tuple from immutable content. A stale/missing entry reference is rejected. Legacy NULL-version targets are accepted only before the first publication episode. |
| Substitution cover list | `ListMyTimetableSubstitutionCovers` in `timetable_substitution_covers.go` | selected episode allocation and period identity for cover date | **CUT OVER:** retains immutable substitution audit display fields, but validates each candidate cover against the exact publication snapshot allocation, original teacher, period ID, and cover weekday before pagination. It no longer relies on the mutable-row SQL operational predicate. |
| Assignment end-date dependency | `classifyTeacherAssignmentTimetableEntries` in `academic_assignment_repository.go` | snapshot allocation teacher/subject/section/assignment and period/day facts | **CUT OVER IN SOURCE:** for each published entry ID, inspect every immutable episode snapshot for the matching section/assignment/teacher tuple, calculate the next occurrence from the snapshot weekday, and compare the selected publication ID. Current assignment revocation/eligibility remains live. Draft rows remain draft; expired/superseded episodes do not block. |
| Publication impact preview | `timetable_publication_impact_loader.go` | predecessor episode's immutable end date and immutable allocation/period facts | **CUT OVER IN SOURCE:** candidate Draft content remains a live hypothetical input; each predecessor is loaded by publication ID from its immutable snapshot. Impact selection uses an internal publication-episode identity, so same-version episodes cannot mix. Predecessor name is read from snapshot metadata; assignment and substitution blockers use snapshot allocation tuples rather than mutable timetable child joins. |
| SQL substitution guard | V174 `v135_timetable_entry_is_operational_on_date` plus V127 trigger | publication ID + snapshot allocation membership | **CUT OVER IN SOURCE:** V174 replaces the established predicate body with an owner-controlled episode resolver and exact immutable snapshot allocation membership. V127 continues through the unchanged function signature. V60 still validates live staff/assignment eligibility and captures immutable substitution display fields. V174 has not been migrated or rehearsed locally. |

## Identity and API contract

- Keep both `publication_id` and `timetable_version_id` in operational selections. Version ID alone is not an episode identity and cannot distinguish same-record republishing.
- Snapshot source IDs are traceability keys only. Never join a selected historical episode back to mutable timetable child rows to reconstruct the published content.
- Snapshot reader calls must remain inside the same repeatable-read operational read transaction as lifecycle resolution.
- Any missing snapshot, missing allocation, cross-school identity, digest mismatch, or inconsistent period/timing-set relation fails closed.
- The no-publication gap after a prior episode must stay empty; it must not restore legacy timetable rows.
- Preserve the current live authorization and staff status checks; immutable snapshot data does not grant permissions or freeze account status.

## Implementation order

1. Preserve publication ID in every remaining operational selection and selected-publication result path; the recurring reader already selects and loads by publication ID.
1. Date-scoped operational week/workload cutover is complete; preserve its publication-ID and no-fallback rules in subsequent changes.
2. V174 SQL predicate source is complete; audit remaining SQL consumers/guards and rehearse V169–V174 together before any local migration approval.
3. Publication impact preview is now snapshot-backed for predecessor episodes; audit exports/reports and remaining SQL callsites.
4. Only after the complete cutover audit, replace V117's blanket guard with a narrow signed Published → Draft transition, then revisit V128/V129 same-version republish constraints.

## Safety

This document records the source audit and implementation sequence. All identified Go operational consumers and the V174 SQL operational predicate now use immutable publication snapshots in source. Candidate impact preview remains hypothetical and uses live Draft candidate data plus immutable predecessor snapshots. V175 narrows withdrawal authorization; V176 allows a previously withdrawn version to append a new immutable episode after the current global predecessor, provided its latest episode has signed withdrawal evidence and no active publication window overlaps. No tests, CI, migration rehearsal, local migration, database mutation, timetable change, API/UI exposure, or deployment was performed. V169–V173 remain unapplied locally.
