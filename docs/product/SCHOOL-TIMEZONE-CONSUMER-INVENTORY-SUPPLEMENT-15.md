# School Timezone Consumer Inventory — Supplement 15

**Date:** 2026-12-09  
**Reviewed PR head:** `de88bf330e269f06e6f8c4712390db855c3555ed`  
**Scope:** Evaluate whether a statement-level all-school row-lock gate can safely serialize the six remaining substitution lifecycle date guards with Platform Admin timezone changes.

## Candidate examined

A proposed alternative to a global advisory key was:

1. Install a BEFORE STATEMENT trigger on each date-sensitive lifecycle write table.
2. In that trigger, lock every `schools` row `FOR SHARE` in ascending school ID order.
3. Change every matching application repository path to acquire the same all-school shared locks before taking any domain row or advisory lock.
4. Leave Platform Admin timezone update acquiring the target school row `FOR UPDATE`.

This would let ordinary tenant operations share the school rows concurrently while making a timezone change wait for in-flight lifecycle writes. It also avoids trying to discover affected school IDs from a BEFORE STATEMENT trigger, which has no row transition table.

## Why this is not certified safe

The all-school lock proposal still cannot establish a safe order for arbitrary direct SQL transactions:

- A direct SQL transaction can first lock an unrelated domain row in statement A.
- It can then execute a guarded statement B, whose BEFORE STATEMENT trigger attempts to lock all school rows.
- Meanwhile an application transaction can already hold the all-school shared locks and later wait for the unrelated row held by the direct SQL transaction.
- The direct SQL transaction waits for the application's school locks, while the application waits for the direct SQL transaction's domain row: a deadlock cycle.

Moving the lock into a row trigger is worse because PostgreSQL has already entered the target-row locking path. A transaction-scoped advisory key has the same inversion if acquired only after the direct SQL transaction has taken other row locks.

Locking all schools also adds O(number of schools) row-lock work to every guarded statement and requires every matching application caller to acquire all schools in the same order before *any* dependent row/advisory lock. With 25–30 expected tenants the raw row count is manageable, but the global coordination and caller migration are still material and do not fix arbitrary multi-statement SQL ordering.

## What is known about the database access boundary

- Backend configuration reads a single `DB_USER` / `DB_PASSWORD` pair and the API connects through the shared PostgreSQL connection pool.
- The reviewed migrations define row triggers and application tables, but this audit has not established a separate restricted runtime role, a stored-procedure-only write boundary, or deployment grants that prevent arbitrary direct table DML.
- No deployment configuration or infrastructure ownership evidence has been found in the repository that proves all writes originate from repository methods in a known lock order.
- Therefore, it would be unsafe to claim that direct SQL is restricted or that a trigger-only global gate is sufficient.

## Decision and next required evidence

Do not implement the all-school gate, global advisory gate, or a row-trigger school lock as a quick fix.

Before migrating the six remaining fixed-IST guards, establish one of these enforceable boundaries:

1. **Controlled write boundary:** confirm a dedicated runtime database role and restrict direct DML on guarded tables to approved stored procedures (or equivalent database-enforced operations) that acquire school/timezone serialization before domain locks; or
2. **Explicitly bounded writer model:** document and enforce that all direct SQL writers are single-statement transactions with no prior conflicting row locks, and test this contract. This is weaker and must be accepted by the deployment owner, not assumed by the application team.

Required evidence includes actual production role grants, migration/deployment role setup, all direct SQL writers, and a two-connection PostgreSQL deadlock/race suite covering both same-school and cross-school transactions.

Once the boundary is proven, the six guards can derive their local date from `schools.timezone` through the tenant calendar contract, retaining existing SQLSTATE/constraint names, trigger event scopes, V61/V62/V72/V94 advisory-key formats, deterministic ordering, and leave/substitution history semantics.

**Status:** Lock-gate alternatives evaluated; neither is approved for implementation. Six fixed-IST guards remain an explicit rollout blocker. No runtime code or migration was changed in this supplement.
