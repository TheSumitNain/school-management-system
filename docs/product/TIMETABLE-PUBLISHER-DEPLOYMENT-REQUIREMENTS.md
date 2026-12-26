# Timetable Publisher — Deployment Requirements and Handover

**Status:** Source/documentation complete; deployment facts are not yet supplied. Publisher activation remains disabled until every release gate is evidenced and separately approved.

**Audience:** Deployment owner, platform/SRE owner, PostgreSQL/DBA owner, security/secrets owner, release owner.

**Purpose:** Provide one practical place to discover what information is needed, who supplies it, why it matters, exactly where it is configured or verified in this repository, and what evidence is required. This document deliberately does not guess deployment topology or production values.

## 1. Current decision and what is still unknown

The user has not supplied deployment topology or PostgreSQL capacity values. That is acceptable at this stage. Keep these entries as **TBD** until the responsible owner provides evidence.

| Required fact | Current value | Who must provide it | Evidence to attach to the change record |
|---|---|---|---|
| Maximum simultaneous API replicas/processes, including autoscaling ceiling and rollout surge | TBD | Platform/deployment owner | Deployment manifest, Helm values, autoscaler limits or hosting configuration |
| PostgreSQL endpoint/cluster and target database identity (no passwords) | TBD | DBA/platform owner | Approved environment inventory |
| Effective PostgreSQL `max_connections` and version-specific reserved connection settings | TBD | DBA owner | Read-only server configuration output |
| Existing connection demand from every service/application using this PostgreSQL instance | TBD | DBA/platform owner | Connection inventory grouped by application and role |
| Runtime API pool maximum per process/replica | TBD; inspect actual deployed configuration and pgxpool effective value | Backend + platform owner | Redacted effective configuration and replica count |
| Migration, monitoring, backup, admin, incident-response and emergency reserve | TBD | DBA/operations owner | Explicit connection-budget allocation |
| Publisher pool maximum per API process | TBD; do not set until budget is calculated | Backend + DBA + platform owner | Reviewed calculation in the release change |
| Publisher role connection limit | Source artifact currently enforces **8** | DBA + backend owner | Reviewed role audit; any change requires a source/migration review before provisioning |
| Deployment platform and exact configuration page/file | TBD | Platform owner | Exact path/console page and environment scope |

Do not use a current replica count when the autoscaler can scale higher. Use the maximum concurrent process count during normal peak and rolling deployment/surge. If separate regions, blue/green environments, canaries or workers can connect to the same database, include all of them.

## 2. Connection budget — how to calculate it

The pool maximum is **per API process**, not a cluster-wide total. A setting that looks small in one container can multiply across replicas.

First calculate the PostgreSQL connection budget available to application traffic:

```text
usable_application_budget =
  max_connections
  - PostgreSQL/system-reserved connections
  - DBA/admin/incident-response reserve
  - migration/maintenance reserve
  - monitoring/backup/other required reserve
```

Then account for all existing clients:

```text
remaining_budget =
  usable_application_budget
  - (maximum API replicas × runtime pool max per process)
  - all other applications' maximum connection demand
  - other independently scaled workers/jobs
```

Then allocate a publisher budget:

```text
publisher_cluster_budget =
  min(remaining_budget, approved publisher-role connection allowance)

publisher_pool_max_per_process =
  floor(publisher_cluster_budget / maximum concurrent publisher processes)
```

This is a budgeting framework, not an automatic recommendation. The DBA must account for the actual PostgreSQL version and all reserved settings; do not blindly subtract settings that do not exist on the target version. Include rollout surge and overlapping old/new revisions. Keep additional headroom for connection churn and operational incidents.

**Repository constraint:** `backend/scripts/provision_timetable_publisher_role.sql` currently creates/validates `school_timetable_publisher` with `CONNECTION LIMIT 8` and fails if an existing role differs. That is a role-wide limit shared by every process, not a per-process pool size. The sum of simultaneous publisher connections across all processes must fit within it. If the deployment calculation requires a different limit, stop and review/update the source provisioning contract and its safety tests before any role provisioning; do not silently change the database role.

**Do not set** `TIMETABLE_PUBLISHER_DB_MAX_CONNS` from a guess, local developer DB, CI default, or the role limit alone.

## 3. Exact repository configuration map

| Requirement / setting | Exact file or location | What it controls / action |
|---|---|---|
| Shared PostgreSQL host, port, database, runtime identity and TLS mode | `backend/.env.example`; parsed in `backend/internal/config/config.go` | `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`, `DB_SSLMODE`. Production requires `DB_SSLMODE=verify-full`. Secret values belong in the approved secret manager, never in Git. |
| Dedicated publisher DB login | `backend/.env.example`; `backend/internal/config/config.go` | `TIMETABLE_PUBLISHER_DB_USER` must be `school_timetable_publisher`; `TIMETABLE_PUBLISHER_DB_PASSWORD` is supplied as a complete pair. No runtime identity fallback is allowed. |
| Per-process publisher pool ceiling | `backend/.env.example`; `backend/internal/config/config.go`; `backend/internal/database/connection.go` | `TIMETABLE_PUBLISHER_DB_MAX_CONNS` must be a positive integer when publisher credentials are configured. It is the maximum for one API process. |
| Publication signing key | `backend/.env.example`; `backend/internal/config/config.go` | `TIMETABLE_PUBLICATION_SIGNING_KEY_ID` and `TIMETABLE_PUBLICATION_SIGNING_KEY`. The key is 32 random bytes, Base64 encoded, and must be delivered through the approved secret manager. Never commit or log it. |
| API pool lifecycle / enablement | `backend/cmd/api/main.go`; `backend/internal/database/connection.go` | The API creates a separate publisher pool only when the complete validated credentials and key configuration are present. It closes that pool independently. Do not configure these values until the release gates are met; their presence activates the publisher path. |
| Publisher role creation / connection limit | `backend/scripts/provision_timetable_publisher_role.sql` | Enforces LOGIN, NOINHERIT, no elevated attributes, no memberships and currently connection limit 8. Cluster role administrator only; separately approved operation. |
| Publisher effective privilege audit | `backend/scripts/audit_timetable_publisher_db_privileges.sql` | Verifies dedicated publisher access boundary and exact allowlist. Run using the actual publisher login; retain redacted evidence. |
| Runtime identity / effective privilege audit | `backend/scripts/audit_runtime_db_privileges.sql` | Run through the exact runtime connection. A role name supplied to an audit is not proof of the API process identity. |
| Initial key fingerprint registration | `backend/scripts/provision_timetable_publication_key_fingerprint.sql` | Stores key ID and SHA-256 fingerprint only; never send plaintext key to SQL or tickets. Owner-controlled, separately approved operation. |
| Emergency key revocation | `backend/scripts/revoke_timetable_publication_signing_key.sql` | Immediately disables the selected key in the database registry. Follow incident response and secret revocation procedure. |
| Database assertion/replay, publisher boundary and timetable lifecycle enforcement | Forward migrations V130–V137 under `backend/migrations/` | Source artifacts only until separately approved migration execution. V130 verifies signed assertions and nonce replay; V131 caps verify-only overlap at seven days; V132 removes PUBLIC schema CREATE and asserts privilege boundaries; V133 pins the publication SECURITY DEFINER search path; V134–V136 enforce assignment-end dependency classification, exact-date substitution resolution and academic-year boundaries; V137 adds only the missing publisher column-level `SELECT(id)` needed to order substitution blocker records. The publisher privilege audit must match the exact effective column allowlist. |
| Full operator sequence and hard stops | `docs/product/TIMETABLE-CONCURRENCY-LOCK-AUDIT.md`, section “Publisher activation and rotation runbook” (2026-12-16) | Detailed preflight, provisioning, migration, key, canary, rotation, revocation and closeout procedure. This document adds the missing discovery and capacity worksheet; it does not replace that runbook. |
| Project gate / current status | `docs/project/STATUS.md`, latest “NEXT PENDING (deployment-gated)” entry | Source of truth for pending work and approval boundaries. Update after each evidence-backed milestone. |

**User-facing page:** No school-admin page or extra user step is required for these deployment settings. Signing keys, DB credentials, replay protection and pool sizing are operator/backend concerns. The school administrator should continue to see one straightforward timetable publish action. Do not add key-management controls to the school UI.

**Infrastructure configuration page/file:** Not yet known because the deployment platform and repository infrastructure-as-code location have not been identified. The platform owner must provide the actual service/deployment configuration path (for example, the exact Helm values file, manifest, app-service configuration page or equivalent). Do not invent a path or assume Kubernetes.

## 4. Information request — who should answer what

### Platform / deployment owner
1. What platform hosts the API, and what exact repo file or console page defines the service?
2. What is the maximum concurrent API process/replica count, including autoscaler maximum, canary and rolling-update surge?
3. Are multiple environments, regions, workers or background services connecting to the same PostgreSQL cluster?
4. Where are environment variables injected, and who can read/change the production secret references?
5. What is the approved rollout, rollback and maintenance-window owner?

### PostgreSQL / DBA owner
1. What PostgreSQL version and cluster/database will serve the deployment?
2. What is the effective `max_connections`, and which reserved-connection settings apply on that version?
3. What are the runtime pool maximums and current peak/normal connection counts for every client?
4. How many connections must remain available for migrations, backups, monitoring, administrators and emergency access?
5. Is verified TLS configured end-to-end, and are statement/bind-parameter logs prevented from recording signing-key values?
6. Can the DBA provide read-only evidence and later run the approved audits using the exact restricted identities?

### Security / secrets owner
1. Which secret manager/HSM stores the dedicated publisher password and 32-byte signing key?
2. Which service identity can read each secret, and how is access audited?
3. Who owns key generation, unique key IDs, seven-day verify-only rotation, emergency revocation and recovery?
4. Who verifies that secret values never enter source control, shell history, tickets, telemetry or application logs?

### Release owner
1. Who approves the production change and the separate production DB/role/secret/migration/deployment actions?
2. What is the tested backup/restore evidence and rollback decision owner?
3. What non-production canary will prove successful publication, invalid-signature rejection, replay rejection, rollback behavior and runtime-role denial before rollout?

## 5. Evidence checklist before a pool value can be chosen

- [ ] Deployment platform and exact service configuration file/page identified.
- [ ] Maximum simultaneous publisher-enabled process count confirmed, including autoscaling and rollout surge.
- [ ] PostgreSQL version and effective connection limits/reserved settings captured.
- [ ] Runtime pool maximum per process confirmed from deployed configuration.
- [ ] All other database clients and their peak/maximum demand inventoried.
- [ ] Migration, monitoring, backup, DBA and emergency connection reserves explicitly agreed.
- [ ] Publisher role-wide connection limit (currently 8 in source) compared with the total publisher demand.
- [ ] Per-process publisher pool maximum calculated and reviewed by platform + DBA + backend owners.
- [ ] `TIMETABLE_PUBLISHER_DB_MAX_CONNS` value recorded in the change record with its calculation; no secret value included.
- [ ] Verified TLS, secret-manager access controls and parameter-log redaction confirmed.
- [ ] Publisher/runtime actual login identity and effective privilege audits pass.
- [ ] Disposable/staging rehearsal and canary evidence reviewed.
- [ ] Separate explicit production approval received for each production role, secret, migration and deployment operation.

A missing item is a stop condition for production activation. Do not weaken ACL audits or use a larger pool to compensate for an unknown connection budget.

## 6. Safe way to collect values without sharing secrets

Ask the platform/DBA owner for **redacted, read-only configuration evidence**. Accept numeric capacity values, version information, pool ceilings, role names and deployment file paths. Do not request passwords, signing keys, Base64 key material, connection strings, tokens, private certificates or unredacted secret-manager exports in chat or repository documents.

Record only:
- the source file/page and environment (for example, production service configuration; exact path supplied by the owner);
- the non-secret numeric value;
- who confirmed it and when;
- a redacted evidence location/change ID;
- any caveat such as autoscaling, surge or multiple regions.

## 7. Current project state and next action

- **Known:** Source supports a separate publisher pool and a positive per-process maximum; the sample environment file exposes the exact variables. The role provisioning artifact currently fixes the role-wide connection limit at 8.
- **Unknown:** Deployment platform/path, maximum simultaneous process count, PostgreSQL connection budget, runtime pool ceilings, other client demand and operational reserve.
- **Next action:** Obtain the above non-secret facts from the platform and DBA owners, fill in the worksheet, review the calculation, then update the deployment configuration plan. Until that happens, leave publisher credentials/key configuration absent and keep publication disabled.
- **Not authorized by this document:** Production database access, role creation/alteration, grants/ACL changes, extension installation, migration execution, secret generation/storage, production configuration changes, deployment or activation. Each still needs separate explicit approval and the documented preflight.
