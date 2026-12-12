# Restricted Runtime Approved Leave and Uncovered Resolution (Supplement 52)

**Date:** 2026-12-11  
**Batch:** 68  
**Status at the time of this supplement:** Integration implementation committed; backend CI validation was pending. Later CI state is recorded only in the current-status ledger.

## Scope

Extend the two-pool PostgreSQL runtime-role integration fixture to cover two trigger-owned lifecycle paths without granting `school_runtime` broad UPDATE access.

## Approved leave reference

The privileged setup connection creates a full-day leave request for the original teacher for 2027-01-04 and approves it through `StaffLeaveRepository`. The substitution is then created through the separate `school_runtime` connection with that approved request ID.

This exercises the database's V60 leave-reference validation and V107 effective-end-date guard. The fixture is a valid positive case: the linked request remains approved through the cover date. It does not yet prove rejection after partial cancellation shortens `effective_end_date`.

## Uncovered-period resolution

Before the runtime Create call, the privileged setup connection inserts a valid open `staff_substitution_uncovered_periods` decision for the same timetable entry/date.

The runtime Create transaction must cause the V105 AFTER INSERT trigger to transition that exact declaration to `resolved`, link it to the new substitution ID, and write exactly two uncovered-decision audit events: marked and resolved.

The privileged assertion pool verifies the status, linked substitution ID, and audit count after the runtime transaction completes.

## Security and transaction boundary

- Fixture setup and assertions use the privileged integration pool.
- The application Create call uses the authenticated `school_runtime` pool.
- V105 trigger entry points retain the V108 SECURITY DEFINER owner/search-path boundary.
- No table-level UPDATE grant is added to `school_runtime`; uncovered resolution is performed inside the protected trigger.
- No production database, persistent grant, or migration is changed.

## Validation

- Uncovered resolution test commit: `85148c87bd84f45bdf2125b9a50c7d35a2ffc1ce`.
- Approved leave test commit: `6987662482fbbccfdba1d299add137f3a6466b73`.
- Backend PostgreSQL integration and `go vet` must pass before marking this supplement validated.
