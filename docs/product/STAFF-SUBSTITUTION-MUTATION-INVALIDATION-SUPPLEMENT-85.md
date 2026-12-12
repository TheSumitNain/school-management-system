# Staff Substitution Mutation Invalidation — Supplement 85

> **Historical evidence note.** This supplement records a focused UI/query lifecycle contract and the validation checkpoint available when it was written. The present browser CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Pending, queued, cancelled or in-progress wording below is not the live dashboard.

## Query groups

The substitution query namespace separates:

- `history`: paginated substitution history variants.
- `uncovered`: paginated uncovered-decision history variants.
- `eligible-candidates`: lesson/date/exclusion-specific candidate lookups.
- `timetable-year`: current timetable-year metadata.
- `lesson-options`: debounced, paginated lesson lookup.

## Mutation-to-query contract

| Mutation | History | Uncovered history | Eligible candidates | Audit | Timetable year / lesson options |
|---|---:|---:|---:|---:|---:|
| Create substitution | Invalidate | Invalidate | Mark stale; do not refetch immediately | Invalidate | Preserve |
| Cancel substitution | Invalidate | Invalidate | Refresh active queries | Invalidate | Preserve |
| Replace substitute | Invalidate | Invalidate | Mark stale; do not refetch immediately | Invalidate | Preserve |
| Mark period uncovered | Preserve | Invalidate | Preserve | Invalidate | Preserve |

Create/cancel/replace can change both history lists and teacher availability for a lesson/date. Create and replace clear the assignment form after success, so candidate caches are invalidated as stale without starting a request that the UI is about to make obsolete. Cancel leaves the assignment form intact; active candidate lookups are refreshed so newly available teachers can be selected. Marking a period uncovered changes only the uncovered-decision history and audit trail; it does not change teacher availability.

## Implementation

`staffSubstitutionQueryKeys` exposes stable prefixes for history and eligible-candidate variants. Mutation hooks use explicit invalidation scopes rather than invalidating the entire substitution namespace. The history list key has its own `history` segment so it can be invalidated without touching candidate, timetable-year or lesson-option data.

## Validation

- Existing exact-page recovery invalidation continues to target the exact page query.
- Candidate invalidation is restricted to eligible-candidate query variants. Create/replace use `refetchType: none`; cancel uses `refetchType: active`.
- Timetable-year and lesson-option keys are outside the mutation invalidation prefixes.
- The existing assignment/replacement/cancellation Playwright flow asserts lesson-option and timetable-year lookups are not refetched by those mutations.
- The no-eligible-candidate/uncovered-decision Playwright flow asserts marking a period uncovered does not refetch lesson options, timetable-year metadata or eligible candidates.
- Confirm frontend CI on the final branch head before treating the changes as validated.
