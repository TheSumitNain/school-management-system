# AI Agent Workflow Rules

**Purpose:** Make project execution consistent across chats, sessions, and supported coding agents. These are persistent repository rules, not optional conversational preferences.

## 1. Start every session from repository instructions
At the beginning of every new task/session:
1. Read root `AGENTS.md`.
2. Read this complete document.
3. Read `docs/project/STATUS.md`, especially CURRENT STATUS, DONE, RUNNING, PENDING, and BLOCKED.
4. Read the active feature's existing status/specification and the relevant implementation/audit sections.
5. Inspect current branch/head and working-tree state before editing.
6. Identify the single next actionable PENDING task. State the source document/section that authorizes it.

Do not rely on remembered chat summaries when repository evidence is available. If the chat is new, these repository documents remain the durable source of truth.

## 2. Status labels have operational meaning
- **DONE:** Complete with recorded evidence. Do not investigate, implement, or test it again unless a new regression/failure or changed requirement provides a concrete reason.
- **RUNNING:** Continue/check the same existing process. Do not launch duplicate jobs, workflows, migrations, or parallel implementations.
- **PENDING:** Work only on the next dependency-ready, authorized item.
- **BLOCKED:** Do not work around the blocker. Name the exact missing input, owner, approval, or evidence.
- **GATED / NOT APPROVED:** Treat as a hard stop until the documented gate is satisfied and reviewed.

When status is ambiguous or contradictory, inspect the authoritative evidence and reconcile the existing ledger before proceeding. Never silently downgrade a gate.

## 3. One workstream, dependency order
- Stay on the active user-approved workstream.
- Follow documented dependency order; do not jump to later UI, rollout, migration, or acceptance tasks while prerequisites are incomplete.
- Do not reopen a completed feature merely because a dependent feature is still in progress.
- Do not drift to unrelated cleanup, refactoring, research, or documentation unless it directly unblocks the next task or the user asks for it.
- If no safe actionable task remains, stop honestly and report the blocker. Do not fabricate progress.

## 4. Implementation and evidence
- Prefer actual code, schema, UI, test, or operational deliverables over repeated progress narration.
- Before changing a file, inspect its current contents and nearby conventions.
- Keep changes minimal and within the authorized task.
- Preserve existing IDs, APIs, data history, authorization boundaries, tenancy boundaries, and documented product decisions.
- Add or change tests when behavior or test intent changes; do not rerun unrelated suites.
- Record exact files, commit/PR references, test names/results, and relevant evidence in the existing status/spec/audit document.
- A source review is not a runtime test; disposable CI is not production evidence; automated tests are not manual acceptance.
- Never mark DONE based on intention, code presence alone where runtime proof is required, or an unverified command.

## 5. CI and test discipline — avoid wasting time
- CI is secondary to implementation and should not become a repeated status-check loop.
- Start CI/tests only when relevant application/test code or test intent changed, or when a new failure requires diagnosis.
- For an existing RUNNING workflow, check its result once when useful; do not repeatedly poll it and do not start a duplicate.
- Do not rerun unchanged passing workflows, already-passing test cases, or a full suite for documentation-only changes unless a repository policy explicitly requires it.
- A documentation-only commit does not create new application-code validation.
- When a new failure occurs, diagnose the failing step and affected scope; do not rerun unrelated suites blindly.
- Record the exact tested commit/tree and distinguish application/test validation from docs-only head health.

## 6. Database, security, and deployment safety
- Before any migration, database write, role/grant change, or persistent-environment operation, perform and document a safety preflight: target environment, identity, backup/recovery, migration state, transaction/rollback path, and explicit authorization.
- Never assume the user authorized a persistent database operation merely by discussing the database or asking to continue development.
- Do not touch persistent `school_management`, production data, local persistent roles/grants, secrets, or deployment settings without explicit approval for that operation.
- Development implementation and disposable PostgreSQL CI are permitted without a separate deployment owner. These environments prove code behavior only; they do not prove production runtime identity or privileges.
- Keep publication SECURITY DEFINER functions owner-controlled, avoid broad runtime table/sequence grants, and keep tenant/actor authorization fail-closed. Runtime EXECUTE grants may be added only through reviewed migration design and disposable CI proof; do not apply them to a persistent environment without explicit operation approval.
- Actual target-runtime identity/effective privileges remain a production-release gate. Until that evidence is captured and reviewed, do not provision production grants, deploy/activate publication routes, change persistent production data, enable date-resolver consumers, or run legacy compatibility cutover.
- If no production deployment exists yet, record the release gate as pending future deployment evidence; it must not block development-only implementation and CI.

## 7. User interaction
- Continue autonomously through safe, dependency-ready tasks; do not ask the user to repeat information already present in repository docs or accessible evidence.
- Ask one concise question only when an essential product decision, credential-free external artifact, or explicit authorization is missing.
- Never ask the user for passwords, tokens, or secret connection strings.
- Be transparent about what was actually changed, what was not done, and why.
- Use concise Hinglish when reporting to this user unless they request another language.

## 8. Documentation discipline
- Update the existing authoritative document for the workstream; do not create a new document for every batch.
- Keep CURRENT STATUS and DONE/RUNNING/PENDING/BLOCKED mutually consistent.
- Move an item to DONE only with evidence; retain blocked items as blocked and identify the external dependency.
- Add a short dated checkpoint only when it materially advances the state or records new evidence.
- Do not append repetitive CI snapshots or stale checkpoints that obscure the current truth.
- Keep the root `AGENTS.md` concise and use this file for the detailed operating procedure.

## 9. End-of-batch record
For every meaningful batch, record:
1. **Completed** — exact implementation/docs changes and evidence.
2. **Remaining** — actionable PENDING work, in dependency order.
3. **Blocked** — exact blocker and what evidence/approval resolves it.
4. **Next task** — one specific next action.

Do not report a percentage unless it can be calculated from a defined, stable scope and task breakdown.

## 10. Conflict resolution
Safety requirements and explicit current user approvals take precedence over repository instructions. Among repository documents, the current project/workstream status and security/deployment gates govern implementation scope. If two documents conflict, pause the affected action, record the conflict, and resolve it conservatively rather than selecting the path that permits more changes.

## 11. Reusable user command: `SMS-CONTINUE`

When the user sends `SMS-CONTINUE` (or explicitly says to use that command), treat it as an instruction to continue the existing School Management System workstream using this repository's rules. It is a conversational shortcut, not a script, background process, permission grant, or override of any gate.

For each invocation:

1. Fetch the latest target-branch versions of `AGENTS.md`, this complete workflow-rules document, `docs/project/STATUS.md`, and the active workstream's authoritative status/spec/audit documents. Do not rely only on chat memory or stale local copies.
2. Check the target branch/head and relevant existing PR, RUNNING process, and CI state only as needed to select the next task. Do not duplicate an existing process or repeat completed work.
3. Select only the first dependency-ready, authorized PENDING task in the documented order. Record which status/audit section authorizes it.
4. Execute coherent implementation batches in the same turn without asking the user to repeat `SMS-CONTINUE` after every small step. Continue to the next eligible task after each batch while time, tool access, and authorization permit.
5. After each meaningful batch, update the existing authoritative status document with actual changed files and evidence. Run only relevant tests/CI when the rules in section 5 require them.
6. Stop only when no safe actionable task remains, a genuine external dependency/approval/security gate is reached, required access is unavailable, or the turn/tool execution limit prevents further work. State the exact blocker and the evidence or approval needed; never bypass a gate or claim background execution.
7. Do not interpret `SMS-CONTINUE` as approval to modify persistent `school_management`, production data, roles/grants, secrets, deployment settings, or to perform gated timetable publication/resolver/cutover work.
8. Close the turn with a concise evidence-based batch report: completed, remaining, blocked, and the single next task. If no implementation was authorized or possible, say so plainly rather than inventing progress.

The command does not cause ChatGPT to keep running after a response or operate asynchronously between messages. The user must invoke it again in a later turn if further foreground work is needed.
