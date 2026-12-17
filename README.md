# School Management System

A multi-tenant School Management System being developed as a production-oriented modular monolith.

## Product scope

- **Phase 1 priority:** Complete the web application and school dashboards for Platform Admin, School Admin and school staff. The immediate product priority is the school-facing dashboard and its operational workflows.
- **Parent OTP is deferred:** Do not implement parent OTP login, OTP/SMS delivery or parent-facing workflows now. Parent access and Driver experiences remain Phase 2 work, after the Phase 1 web product is complete.
- **Planning scale:** 25–30 schools, approximately 400–500 students per school. These are targets, not tested capacity limits.

## Technology

| Area | Technology | Status |
|---|---|---|
| Backend API | Go, Gin | Implemented and actively developed |
| Database | PostgreSQL, pgx/pgxpool | Implemented |
| Migrations | golang-migrate | Versioned migration chain |
| Web frontend | React 19, TypeScript, Vite | Foundation and initial Platform Admin workflows in progress |
| Mobile apps | To be decided | Phase 2 |

## Current repository status

**As of 2026-11-07:** the backend includes principal-aware authentication, refresh-session family validation and rotation, mandatory administrator TOTP MFA, MFA recovery and encryption-key rotation, live database-backed RBAC, delegation and permission overrides, staff and Platform Admin account lifecycle, school onboarding, and selected academic, attendance and guardian APIs.

The latest merged backend milestone also exposes the caller's current effective permission keys through `GET /auth/me` for frontend navigation bootstrap. Those keys are informational only; every protected operation is still authorized by the backend.

The backend is **not yet the complete school product and is not production-ready**. Full resource/tenant/assignment/field-level authorization across all modules, remaining academic/business modules and deployment hardening remain to be completed. The existing React frontend is being extended incrementally; see the frontend architecture and implementation notes.

## Documentation map

- [Project status](docs/project/STATUS.md) — authoritative implementation status, verification evidence and next work.
- [Product requirements](docs/product/REQUIREMENTS.md) — approved scope and delivery boundaries.
- [Calendar and Date Eligibility Policy](docs/product/CALENDAR-DATE-ELIGIBILITY-POLICY.md) — **mandatory read before any calendar/date-related design, implementation, review or testing.**
- [Phase 1 roles and permissions](docs/product/PHASE1-RBAC.md) — role, account and authorization requirements.
- [Staff Management roadmap](docs/product/STAFF-MANAGEMENT-ROADMAP.md) — phased staff/teacher scope, tabs, forms, required/optional fields, lifecycle and acceptance gates.
- [Architecture](docs/architecture/ARCHITECTURE.md) — system structure and tenant boundaries.
- [Backend documentation](docs/backend/README.md) — API, database, security and testing references.
- [Frontend documentation](docs/frontend/README.md) — frontend status and planned integration contract.

## Development principles

1. Continue from this repository; do not replace it with a parallel implementation.
2. Keep implemented behavior separate from approved requirements and future plans.
3. Enforce authorization and school/resource scope on the server; frontend visibility is never a security boundary.
4. Use additive, reviewed database migrations. Never run migrations against a persistent database without explicit approval.
5. Keep credentials, encryption keys, `.env` files and real student data out of Git.
6. Verify changes with automated tests and `go vet`; do not claim production readiness from compilation or tests alone.

## AI-assisted development execution rules

When continuing implementation with an AI coding assistant, follow this workflow in order:

1. **Establish the current checkpoint:** verify the active branch and latest commit; read the authoritative project status and the relevant feature documents. Treat each document's CURRENT STATUS, DONE, RUNNING, PENDING and BLOCKED sections as the source of truth. Do not repeat work already marked DONE.
2. **Keep one active workstream:** select the next actionable, unblocked PENDING task and stay on that feature/page until its scoped work is complete or a genuine blocker is reached. Do not switch to unrelated work mid-batch.
3. **Inspect before changing:** trace the existing UI, API, service, repository, database schema/migrations, authorization and tests relevant to the task. Follow established architecture and product decisions; do not create parallel implementations.
4. **Implement, do not just report:** make the necessary code, API, UI, database (when authorized), and test-intent changes. Complete a coherent batch of related work rather than stopping after status checks or a trivial isolated edit.
5. **Validate only changed intent:** run focused tests and required checks after relevant code/test changes or to investigate a new failure. For an existing RUNNING CI workflow, inspect that same run; never start duplicate workflows or rerun unchanged successful checks without a reason.
6. **Respect safety gates:** perform the documented safety preflight before migrations, database-role, grant or persistent-environment changes. Never touch the persistent `school_management` database without explicit approval. Do not bypass deployment, authorization, concurrency or runtime-evidence gates.
7. **Record evidence in existing documentation:** update the relevant existing status/spec/audit document with the change, commit or PR reference, test/CI evidence, remaining work and blockers. Avoid creating a new document when an existing one is the right home.
8. **Control scope and claims:** do not reopen DONE work, add unrelated refactors, duplicate tests, or invent progress/percentages. Distinguish source review, disposable CI evidence, local manual acceptance and production/deployment evidence.
9. **Close each batch with accountability:** report concrete completed changes and evidence, remaining items, exact blockers, and the next actionable task. If the next item is blocked, look for a genuinely independent unblocked task within the same workstream; otherwise stop and state why. Never claim background work is continuing.

The assistant's priority is sustained, evidence-backed feature completion—not repeated status narration or GitHub activity for its own sake.

## Local backend checks

From `backend\` on Windows:

```cmd
go test -count=1 -p 1 ./...
go vet ./...
```

PostgreSQL integration tests are opt-in and require a dedicated test database. Follow [backend testing documentation](docs/backend/TESTING.md). Never point tests at a production database.

## Getting started

See [backend/README.md](backend/README.md) for configuration and API startup. The frontend development server is available. See [frontend/README.md](frontend/README.md) for Windows setup, dependency installation, development and production-build verification.
