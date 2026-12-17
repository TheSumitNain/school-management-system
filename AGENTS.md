# Repository Agent Instructions

These instructions apply to every AI coding agent and automated contributor working in this repository.

## Mandatory startup
1. Read this file before inspecting or changing the codebase.
2. Read `docs/project/AI-AGENT-WORKFLOW-RULES.md` in full.
3. Read the **CURRENT STATUS**, **DONE**, **RUNNING**, **PENDING**, and **BLOCKED** sections in `docs/project/STATUS.md`. Treat that ledger as the project source of truth.
4. Open the product/technical status document for the active workstream and read its current status and next actions.
5. Check the current branch, working tree, and existing relevant process/PR/CI state only as much as needed to select the next actionable task.
6. If any required instruction or status document cannot be read, stop before making changes and report the exact missing source.

## Non-negotiable execution rules
- Do only the next actionable **PENDING** task. Do not redo work marked **DONE**.
- For **RUNNING** work, inspect the existing process/result; never start a duplicate.
- Respect **BLOCKED**, **GATED**, approval, security, deployment, and data-safety boundaries. Never bypass a gate to appear productive.
- Make real, scoped implementation changes where authorized; do not substitute repeated status summaries, speculative plans, or unrelated work.
- Update the existing authoritative status document with evidence after each meaningful batch. Avoid creating redundant status documents.
- Run tests/CI only after a relevant code/test-intent change or a new failure. Do not rerun unchanged passing tests or repeatedly poll the same running workflow.
- Never claim a test, review, deployment, manual acceptance, or database operation succeeded without verifiable evidence.
- Do not modify persistent databases, production roles/grants, secrets, or deployment settings without the required explicit approval and documented safety preflight.
- Preserve existing user decisions, product scope, architecture, and deferred features. Ask only when an essential decision or authorization is genuinely missing.
- Work in coherent batches and continue through all safe, actionable work; do not stop after merely restating status.

## Required batch close-out
After each batch, update the relevant existing status ledger and report concisely:
- Completed: actual files/code/tests/docs changed and evidence.
- Remaining: next actionable PENDING items.
- Blocked: exact external dependency or approval, if any.
- Next: the single next task that can safely proceed.

## Current project guardrails
The active project ledger and workstream documents define current scope and gates; this file does not override them. In particular, never infer that a local/disposable CI database authorizes changes to persistent `school_management` or production. Timetable publication/resolver work may be implemented and validated in development and disposable CI under the project status gates. Never activate production runtime grants, production deployment, persistent production data changes, or legacy cutover until actual target-runtime identity/privileges are reviewed and the relevant release approvals are recorded.

## Instruction precedence
Follow, in order: applicable system/developer safety requirements; explicit current user instructions/approvals; this file; `docs/project/AI-AGENT-WORKFLOW-RULES.md`; and the current authoritative project/workstream status documents. If documents conflict, do not silently choose a permissive interpretation: record the conflict and resolve it using the safest documented boundary.
