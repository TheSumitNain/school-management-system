# School Timezone Consumer Inventory — Supplement 8

**Date:** 2026-12-09  
**Reviewed PR head:** `4044cdfda52418962fef1073cb99021b0c9dcca2`  
**Scope:** Evaluate a serialization protocol for the six residual SQL lifecycle guards from Supplement 7. Design analysis only; no runtime change.

## Existing lock contracts confirmed

1. Application date-sensitive repository writes call `lockAndVerifySchoolTimezone` before dependent domain/advisory locks. That helper takes `schools FOR SHARE` and holds it until commit.
2. Platform Admin timezone update takes the target school row `FOR UPDATE` (verified by the existing school-timezone lock integration test). It therefore waits for application `FOR SHARE` transactions.
3. V92 substitution validation locks timetable entry, then staff/user rows `FOR SHARE`, then assignment row `FOR UPDATE`, then the V61 slot advisory key. Preserve this exact compatibility contract.
4. V72/V94 leave approval takes the existing per-staff/per-weekday/per-period advisory keys in deterministic weekday/period order. Preserve the key format and order.
5. V60/V63/V67/V70/V94 residual lifecycle guards are row-level triggers on different domain tables. Their target row may already be locked before the trigger executes.
6. `public.school_local_date` (V96) reads the school timezone without taking a row lock. V97 independently adds a school-row `FOR SHARE` lock to its staff-attendance trigger.

## Candidate protocol: per-school transaction advisory serialization

A candidate for the six residual guards is a dedicated transaction advisory key derived from a namespaced school identifier, for example:

```sql
pg_advisory_xact_lock(
  hashtextextended('school-timezone-lifecycle:' || school_id::text, 0)
)
```

The intended ordering would be:

- **Platform timezone update:** acquire target school `FOR UPDATE`, then acquire the dedicated advisory key, update timezone, audit, commit.
- **Application date-sensitive writes:** keep the current school `FOR SHARE` first, then existing domain and slot locks. A row trigger may acquire the dedicated advisory key after the domain row lock; the shared school lock already prevents the timezone update from passing its first lock.
- **Direct SQL single-school writes:** the row trigger acquires the dedicated advisory key before reading the timezone through `school_local_date`. It must not acquire a school-row lock. The timezone update cannot commit while the direct writer owns the advisory key; if the update already holds the school row and waits for the advisory key, the direct writer reads the previously committed timezone and can finish without waiting for the school row. This gives a serial order: direct write first, then timezone change.

This is a candidate only. It is not yet an approved implementation contract.

## Blockers that must be resolved before coding

### 1. Multi-school SQL statements

A row-level trigger may visit rows in an unspecified order. A direct SQL statement touching multiple schools could acquire per-school advisory keys in inconsistent order and deadlock with another multi-school statement. The protocol must either:
- provide a proven statement-level mechanism to acquire all affected school keys in sorted order before row-level validation; or
- enforce and test a strict single-school-per-statement contract for these lifecycle tables without creating a new lock inversion.

Do not assume the application only writes one school and treat that as a database guarantee.

### 2. Existing V97 staff-attendance trigger

V97 currently obtains `schools FOR SHARE` from its row-level trigger. That path is separate from the six residual guards and may have the same domain-row → school-row ordering concern for direct SQL writers. It needs its own concurrency review before claiming the entire trigger family follows one protocol. Do not silently remove its lock or change its date guard in this batch.

### 3. Lock-key namespace and lock ordering

- Define one shared SQL helper/key derivation, with a collision-resistant namespace distinct from V61/V72 slot keys.
- Specify whether a transaction may acquire more than one school key, and if so, in deterministic order.
- Verify the timezone-update transaction obtains the school row lock before the new advisory key, and does not hold unrelated locks while waiting.
- Ensure trigger code does not acquire the school row lock after acquiring domain row locks.
- Preserve V92's FK-compatible `FOR SHARE` locks and V72/V94 slot lock order.

### 4. Validation and rollback matrix

Required PostgreSQL integration tests:
- For each of the six guards: direct SQL write vs concurrent timezone update, both commit orders.
- Application repository write vs timezone update, verifying existing `FOR SHARE` contract remains.
- Two concurrent direct SQL writes on the same school and on different schools.
- Multi-row single-school and multi-school statements, including reverse row ordering.
- Leave approval vs substitution create/cancel and timetable edit/reorder, both directions.
- Account disable/employment inactivation vs substitution create/cancel.
- Kolkata, Dubai, London and Los Angeles midnight boundaries.
- Missing/invalid timezone fails closed.
- Rollback restores the exact prior trigger definitions and constraints.

Use bounded lock timeouts and assert no SQLSTATE 40P01 (deadlock detected) or 55P03 (lock not available) is misreported as a domain validation result.

## Decision

Do not implement the six-trigger migration yet. The per-school advisory protocol is promising for single-school transactions but is not proven for multi-school direct SQL statements or V97. The next batch must resolve those two blockers and add tests before a forward migration is safe.

**Status:** Design investigation only. No runtime code, migration, trigger, or lock behavior changed.
