# School-wide single-active timetable publication

Status: product decision approved on 2026-12-21; implement the school-wide model.

## Approved product invariant

At any school-local date, the school has at most one active published timetable version across the entire school. Once that version reaches its configured inclusive End Date, no prior publication or legacy timetable is restored. The school may have no active timetable until an administrator publishes another version or an Auto-publish schedule takes effect.

## Existing implementation facts

- `timetable_versions` and `timetable_publications` support `school_default` and `section_override` scopes, plus `all_week` and `selected_weekdays` masks.
- The publication table's predecessor foreign key is scope/day-chain-specific. Unique indexes also allow independent roots and effective dates for school-default and section-override chains.
- V129 publication append currently finds the predecessor tip only within the candidate version's exact scope/day chain.
- V135 SQL and the Go resolver select a section override ahead of school-default publication. Different sections can therefore resolve different active versions.
- V143/V144 schedule conflict and worker-order rules also group pending work by the immutable scope/day chain.
- V147 Auto-publish date-window overlap is already school-wide (it checks every Auto-publish version in the school, independent of scope).
- V130 signed assertion binds actor, school, academic year, timetable version, effective date, reason, expected predecessor publication ID, issued-at and nonce. Its canonical payload must remain byte-for-byte compatible.

## Safe implementation direction

A single school-wide active version cannot be achieved by merely changing the date resolver: the append function, predecessor FK/chain constraints, scheduled worker ordering, operational SQL resolver, Go resolver and publication impact planner must all agree on one school-wide chain.

The simplest consistent model is:
1. One chronological append-only publication chain per school across all academic years.
2. The published version is a school-wide timetable (`school_default`, no section, `all_week`, weekday mask 127). Individual section/class allocations remain rows inside that one version.
3. Section-specific and selected-weekday publication scopes are not independently publishable. If the product must retain these as separate active timetable overrides, the approved one-active-timetable-across-the-whole-school invariant cannot be guaranteed.
4. V151 preflights append-only published ledger rows and fails closed rather than silently reinterpreting publication history. The UI now creates/edits drafts only as School Default + All Week; legacy non-default drafts are labelled for explicit conversion when edited. Do not rewrite historical publication rows.
5. V151 should replace the underlying unverified append function while leaving the V130 signed wrapper and canonical assertion payload unchanged. The predecessor parameter remains the expected global chain tip; the same nonce consumption and signature checks remain intact.
6. V151 should update SQL and Go resolution to select the single school-wide chain for every section. Expiry returns no active timetable; no legacy or previous-version fallback.
7. Worker ordering and pending-schedule guards are school-wide across academic years, not scope/day-chain-specific. The existing V147 school-wide Auto-publish overlap check remains authoritative.
8. Impact validation compares every section against the same school-wide candidate version and treats an expired active publication as an empty before-state.
9. Add migration integration tests for cross-scope predecessor rejection, one global chain, no fallback after expiry, same-date conflicts, pending schedule order, and signature compatibility using the unchanged V130 signer/verifier.

## Product decision — APPROVED 2026-12-21

The user confirmed: one timetable applies to all classes and sections across the school. Section overrides and selected-weekday publication are not supported as independent active timetables. All sections are represented inside one school-default/all-week version. Implement this model; do not ask for this decision again. Do not auto-convert existing records.

## Migration safety

- Do not edit or rewrite existing append-only publication rows.
- Do not add End Date, scope, or any new field to the V130 signed assertion payload.
- Do not run V146–V156 against local or production DB without explicit approval.
- If preflight finds existing published overrides or non-default scope drafts, stop and report the exact records; do not silently migrate them.

## Global predecessor lineage across academic years

The existing `timetable_publications.supersedes_publication_id` foreign key includes `academic_year_id`; it cannot represent a successor whose predecessor belongs to the previous academic year. Do not weaken that historical FK or update old publication rows.

The next migration should introduce a separate append-only school-wide lineage table:
- one row per publication, keyed by publication ID + school ID;
- a nullable predecessor publication ID referencing the previous school publication, without academic-year scoping;
- unique one-successor-per-predecessor and unique school/effective-date constraints;
- preflight all existing publications ordered by school-local effective date, fail on duplicate dates or configured End Date overlap, then backfill the separate lineage table without modifying `timetable_publications`;
- replace the unverified append function to compare the V130-signed expected predecessor ID against the global lineage tip, insert the publication row using the existing same-year predecessor FK only when valid, and append the global lineage row;
- keep the V130 signed assertion payload, canonical byte encoding, key lookup and nonce consumption exactly unchanged.

The Go publication ledger loader and impact planner must load the global lineage predecessor alongside the publication rows. Resolver behavior remains academic-year scoped for timetable-entry data, but append concurrency and the “one active timetable across the school” boundary must be school-wide.

## Implementation status — source committed, validation pending (2026-12-21)

- V152 adds the separate append-only global lineage table with fail-closed preflight/backfill; V153 appends against the global predecessor while preserving the V130 signed wrapper and legacy same-year FK; V154 switches SQL operational resolution to the global lineage; V155 enforces school-wide Auto-publish schedule scope/date/uniqueness; V156 adds durable admin alerts; V157 rejects creation/editing of independently scoped timetable versions.
- Go operational/impact readers and the resolver load the global lineage. The resolver returns no active timetable after expiry and does not restore a previous publication or legacy baseline.
- Cross-academic-year Go resolver and PostgreSQL lineage tests are now in source. The SQL integration test asserts one root and the next academic year's global successor.
- The schedule worker refreshes deduplicated upcoming, expiry and failed-publication alerts. School admins can view and acknowledge alerts in the Timetable page.
- Create/Edit timetable UI now fixes publication scope to School Default + All Week; working-day configuration remains separate and can still model non-working Sundays or Saturdays.
- V146–V156 have not been applied to local or production DB. No gofmt, Go tests, PostgreSQL integration tests, frontend build or CI has been run for this batch. Treat migrations and alert UI as unvalidated until focused tests complete.
