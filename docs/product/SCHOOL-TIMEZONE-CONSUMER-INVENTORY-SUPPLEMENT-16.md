# School Timezone Consumer Inventory — Supplement 16

**Date:** 2026-12-09  
**Reviewed PR head:** `ff56d1c855255049f6b33f43fd172e5ec90bd49d`  
**Scope:** Verify the repository's runtime/migration database identity configuration and the evidence available for direct-DML privilege boundaries.

## Confirmed source evidence

### Runtime API connection

`backend/internal/config/config.go` reads a single `DB_USER` and `DB_PASSWORD` pair. `backend/internal/database/connection.go` uses those same values to create the pgx connection pool. There is no separate runtime role configuration in these files.

### Migration connection

`backend/cmd/migrate/main.go` also reads the same `config.Load()` values and builds its migration URL from the same `DB_USER` / `DB_PASSWORD` pair. The current repository does not expose a distinct migration-only database identity in this command.

### Checked-in defaults and CI

- `backend/.env.example` sets `DB_USER=postgres` as the development example.
- `.github/workflows/backend-ci.yml` provisions an ephemeral PostgreSQL service with `POSTGRES_USER=postgres` and sets `DB_USER=postgres` for migration, backend integration tests, and vet.
- CI therefore verifies the migration chain and tests using the PostgreSQL bootstrap/superuser identity, not a least-privilege application role.

### Deployment evidence not present

The reviewed repository tree contains no checked-in Docker Compose, Kubernetes, Helm, Terraform, or other deployment provisioning file that defines production PostgreSQL roles or grants. No production role membership, ownership, table privileges, default privileges, or deployment-specific migration credentials can be established from the checked-in sources reviewed here.

This does **not** prove that a production deployment uses a superuser, nor does it prove that direct SQL writes are possible to an external actor. It means the repository does not provide enough evidence to certify a restricted direct-write boundary.

## Consequences for the six remaining SQL guards

1. Do not assume that arbitrary direct SQL is prevented by production grants.
2. Do not add the global advisory gate, all-school row-lock gate, or a row-trigger school lock as a substitute for a verified writer boundary.
3. The existing CI database role is too privileged to validate least-privilege runtime behavior. A future role-separation change should add an integration-test role with production-equivalent grants and verify that:
   - the API runtime can perform only intended DML;
   - migration execution uses a separate elevated identity;
   - guarded-table writes are either limited to approved procedures or explicitly included in a proven lock-order protocol;
   - trigger functions retain only the required execution rights.
4. Obtain deployment-owner evidence for actual production roles/grants before choosing the database-side serialization design.

## Recommended next engineering batch

Introduce explicit, separately configurable migration credentials only alongside a concrete least-privilege role/grant design—not as an isolated cosmetic split. Add disposable PostgreSQL CI setup that creates both roles, applies migrations as the migration identity, and runs integration tests as the runtime identity. Then test direct-DML restrictions and concurrent timezone/lifecycle behavior under the actual runtime privileges.

This role separation must account for ownership and SECURITY DEFINER trigger functions: changing the migration owner or revoking table privileges without testing trigger execution could break school provisioning and other guarded writes.

**Status:** Runtime/migration identity audit completed. A separate production runtime role and restricted direct-write boundary remain unverified. Six fixed-IST lifecycle guards remain a rollout blocker. No application code, SQL migration, or deployment configuration was changed.
