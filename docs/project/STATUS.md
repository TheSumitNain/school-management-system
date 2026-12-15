## CURRENT STATUS — Timetable version lifecycle (2026-12-15)

- **DONE — persistent AI-agent operating instructions:** root `AGENTS.md` now requires every supported repository coding agent to read the project workflow rules and current status before acting; `docs/project/AI-AGENT-WORKFLOW-RULES.md` records session startup, DONE/RUNNING/PENDING/BLOCKED discipline, CI restraint, implementation evidence, database/deployment safety, documentation updates and batch close-out. This makes the rules repository-persistent rather than chat-only. Agents/tools that do not automatically load repository instructions must still be explicitly directed to read `AGENTS.md` at session start. Documentation-only change; no application/test input changed and no CI run is warranted.

- **DONE — publication implementation boundary/dependency order:** audit section 100 rechecks registered routes, handler/service interfaces and V116/V119/V124 SQL. There is no publish/preview endpoint or date resolver; V116 ledger is append-only storage only, V119 provides list/create-draft functions, and V124 readiness is not publishability. Section 100 now permits development implementation and disposable-CI proof while keeping production grants/deployment activation, operational consumer cutover and legacy compatibility cutover behind future target-runtime evidence and release approval. Source audit only; no code/DB/tests.

- **DONE — draft configuration lifecycle:** V121 initializes seven weekday rows; V122–V124 provide restricted timing-set/weekday configuration and read-only readiness; V120 scopes periods to timing sets; version-owned entry CRUD and UI configuration are present. See the implementation history below and the timetable concurrency audit.
- **DONE — design contracts:** date-effective resolution/section override precedence and half-open interval semantics are in audit section 75; V116 ledger invariants and transaction order are in sections 79–80; section 81 policy is DECIDED (affected future cover/open uncovered records hard-block if detached; reconciliation separate); section 84 maps existing lock-prefix/writer/race-test evidence; sections 85–86 define the preview/publish API contract (academic year derived from the path version).
- **DONE — readiness boundary cross-check:** V124 source, readiness route permission and existing PostgreSQL integration fixture were reconciled in timetable concurrency audit section 88. `is_ready` means configuration prerequisites only; it does not prove entry allocation completeness, conflict freedom or publishability. No redundant test rerun or code change was needed.
- **DONE — source review:** V116 schema and V117/V124 guards were rechecked against section 83. The append-only ledger stores `effective_from` and predecessor lineage only; it has no stored `effective_to`. The end boundary is derived from the next successor in the same chain (or the academic-year end boundary). No migration is needed merely to add a redundant end date unless a later measured query/design requirement justifies it.
- **DONE — restricted-runtime publication write-path review:** V116 creates the publication ledger without direct `school_runtime` DML/sequence grants; V119/V122/V124 establish narrow `school_owner` SECURITY DEFINER entry points as the existing pattern. Audit section 89 records that publish must use a narrow atomic owner-controlled function, not broad ledger grants. This is a source/design constraint; development implementation may proceed while production activation remains gated.
- **DONE — publication actor/tenant binding review:** V119's draft SECURITY DEFINER function accepts positive actor/school IDs but does not independently prove active same-school staff identity; audit section 90 records this boundary and requires the new publish/preview path to bind authenticated actor, school and version, with live `timetable.manage` authorization in the service. Negative cross-school/inactive/non-staff cases are required in the future publication suite. No runtime code changed.
- **DONE — existing authorization path traced:** timetable handler takes actor/school only from middleware context; repository applies shared live `authorizeAcademic` checks (`timetable.manage` for writes) before calling SECURITY DEFINER functions. Audit section 91 records the end-to-end evidence; no existing draft-route authorization defect found. New publication endpoints must preserve this flow.
- **DONE — publisher FK/actor predicate and lock-helper reuse review:** V116's publisher FK guarantees same-school user linkage but not active staff status; section 92 records the exact active actor predicate from `authorizeAcademic` and confirms publication should reuse `lockAcademicScheduleWrite` (timezone row lock → shared school mutex) rather than duplicate lock SQL. No schema change is needed for these checks.
- **DONE — V128 one-publication-per-version database invariant:** added a `school_owner`-owned migration with a unique index and catalog assertion plus a scoped down migration. Recorded in audit section 79. No persistent database was touched. Exact-head backend CI passed in run 49581219053.
- **DONE — development/release gate correction:** root `AGENTS.md`, `docs/project/AI-AGENT-WORKFLOW-RULES.md`, this ledger and audit section 100 now explicitly allow development implementation and disposable PostgreSQL CI without a separate deployment owner. Actual target-runtime identity/effective grants are a future production-release gate; persistent `school_management`, production grants/activation, operational consumer cutover and legacy cutover remain prohibited without their separate evidence/approval. Documentation-only; no application/test input changed and no CI rerun is warranted.
- **DONE — V128 publication uniqueness invariant:** added `backend/migrations/000128_enforce_one_publication_per_version.up.sql` and matching down migration. The up migration requires `school_owner`, adds `ux_timetable_publications_version_once` on `timetable_publications(timetable_version_id)`, and asserts the index is unique, valid and targets exactly that column. This makes one immutable version → at most one publication a database invariant, not merely an application check. Not applied to any persistent database. Exact-head migration-chain and restricted-runtime CI passed in run 49581219053.
- **DONE — V128 uniqueness behavior integration test:** added `backend/internal/repository/timetable_publication_uniqueness_integration_test.go`. The PostgreSQL test inserts an initial publication, attempts a successor reusing the same immutable version, requires the named `ux_timetable_publications_version_once` unique violation, and verifies exactly one ledger row remains. Exact-head PostgreSQL integration validation passed in backend CI run 49581219053.
- **DONE — V129 false-positive audit corrected and withdrawn:** source review confirmed V26 unique indexes include `period_id`; V120 binds periods to version-owned timing sets and V118 requires entry period/version alignment. Thus different versions necessarily use different period IDs and the existing indexes already allow parallel drafts. Removed the unnecessary V129 migrations/test and corrected audit section 101. No persistent database changed.
- **DONE — exact-head CI after V129 withdrawal:** PR head `bffc57894616a3962c68de8a0ff879377236d01d` passed Backend CI [49581219053](https://github.com/TheSumitNain/school-management-system/actions/runs/49581219053), including full migration chain, restricted-runtime privilege audit, PostgreSQL integration tests and `go vet`; Frontend CI [49581221089](https://github.com/TheSumitNain/school-management-system/actions/runs/49581221089) passed TypeScript/Vite build and all four Playwright shards. The later status-only commit does not change application/test inputs; no rerun is warranted.
- **DONE — pure publication allocation-conflict evaluator:** added `backend/internal/repository/timetable_publication_conflicts.go` and focused unit tests for half-open interval overlap, teacher/section/room collisions, normalized room comparison, blank rooms and invalid intervals. This is only a pure per-date/per-selected-version primitive; publication chain resolution, eligibility, operational-record impact, preview/publish integration and exact-head CI remain pending. No route or database changed.
- **DONE — pure date-effective publication resolver:** added `backend/internal/repository/timetable_publication_resolver.go` and unit tests for complete-chain lineage, school-local date bounds, ISO weekday scopes, section-override replacement, priority/date ordering and default fallback. Added `TimetablePublicationEffectiveUntilExclusive` to derive the immediate successor boundary (or academic-year exclusive end) with fork/scope checks. These are in-memory pure primitives only; no PostgreSQL ledger query, route, operational consumer or preview/publish integration exists yet. Exact-head CI pending; no database changed.
- **PENDING — development implementation proof:** PostgreSQL publication-ledger repository/query, effective-until calculation, publication preview and impact validation, chain-tip/date/actor/school/readiness/operational validation, atomic ledger/version/audit transaction, and publication-specific both-order PostgreSQL concurrency tests remain unimplemented. Pure date-selection and allocation-conflict helpers exist but are not connected to runtime paths. Development implementation and disposable CI are authorized; no persistent database or production activation is implied. Existing 41-writer mutex matrix and leave/substitution/period race tests are already present; reuse them rather than repeating them.
- **DONE — substitution publication integration audit:** V127 unconditionally rejects version-owned entries; substitution create, uncovered create, candidate lookup and cover-list queries also filter to NULL-version legacy rows. Audit section 95 records the required date-resolver integration across these paths and direct-runtime trigger enforcement. These are publication rollout dependencies, not completed substitution defects in the current legacy workflow.
- **DONE — legacy baseline backfill contract review:** V116's `legacy_compatibility` marker, V26's single AY period catalogue, V118's school-default multi-section rule, V121's seven-day `needs_review` initialization and V124 readiness checks define a safe compatibility baseline sequence. Audit section 96 requires explicit weekday review, period mapping before entry linking, in-place entry-ID preservation, and coordinated substitution/V127 rollout. No backfill migration currently exists; implementation remains PENDING.
- **DONE — backfill publication-gate reconciliation:** the migration proposal's earlier instruction to publish a legacy version immediately conflicted with V121/V124's explicit `needs_review` weekday gate. Stage B now prepares an unpublished compatibility draft and performs entry linking + initial publication + audit atomically only after all seven weekdays and the read-only reconciliation pass. Audit section 97 records the correction and missing backfill integration-test coverage; implementation remains PENDING.
- **DONE — operational consumer migration audit:** audit section 98 confirms the visible timetable grid, legacy period catalogue, staff workload panel/report and assignment-dependency preview/end path are not publication-date aware. It defines the date/reporting semantics and required version-aware migration/tests; no UI/API consumer is activated before the publication gates.
- **DONE — assignment-end and period mutation audit:** audit section 99 confirms assignment dependency preview/end currently mixes legacy, draft and published-linked entries, while published mutation guards fail closed; legacy period reorder is NULL-timing-set only and no version timing-set reorder API is exposed. It records date-resolved dependency policy, draft-vs-operational separation, preserved history and required PostgreSQL concurrency/rollback tests. Source review only; no code or DB changes.
- **DONE — legacy cutover strategy:** sections 96–97 and `TIMETABLE-VERSIONING-MIGRATION-PROPOSAL.md` now define a reviewed, unpublished compatibility-draft baseline and atomic entry-link + initial-publication + audit cutover. Product/deployment approval and implementation-specific dry-run remain required; do not auto-backfill or synthesize publication history.
- **DONE — existing timetable read-path audit:** `ListTimetableEntries` serves only legacy rows (`timetable_version_id IS NULL`); version-entry reads require an explicit version ID. Neither resolves `timetable_publications` by date or applies publication precedence. Audit section 93 records that the date-effective resolver is a genuinely new capability; do not adapt legacy list results as published output.
- **DONE — legacy cutover/V127 trigger-order review:** V116 does not backfill legacy timetable rows; V127 keeps version-owned entries out of substitution/uncovered operations until effective publication. V115's `trg_aa` mutex assertion sorts before V127's `trg_guard` row-lock check, so the guard preserves the established lock prefix. Audit section 94 records the evidence; legacy-to-publication cutover still needs an explicit rollout policy.
- **DONE — latest validated application/test-head CI:** Backend run [49560985884](https://github.com/TheSumitNain/school-management-system/actions/runs/49560985884) and Frontend run [49560985859](https://github.com/TheSumitNain/school-management-system/actions/runs/49560985859) both completed SUCCESS on application/test head `4568258cf197939b2d2150ce7df57c2912509e05`. Backend passed disposable migration-owner/runtime-role separation, full migration chain, restricted-runtime ACL and protected-object ownership checks, complete Go/PostgreSQL integration suite and `go vet`. Frontend passed TypeScript/Vite production build and all four Playwright browser-acceptance shards. All commits after this tested application/test head through the current PR head are documentation-only; no application, test, migration or CI input changed, so no duplicate workflow was started. These disposable CI runs do not provide target-runtime production evidence. Do not rerun unchanged passing workflows.
- **DONE — latest PR-head CI checkpoint (documentation-only head):** Backend run [49562751602](https://github.com/TheSumitNain/school-management-system/actions/runs/49562751602) and Frontend run [49562751668](https://github.com/TheSumitNain/school-management-system/actions/runs/49562751668) both completed SUCCESS on PR head `4e9a3f8fe7c692a8aebb2c43791725dfdbafab79`. Backend steps passed disposable owner/runtime separation, full migration chain, restricted-runtime privilege audit, protected-object ownership, Go/PostgreSQL integration tests and `go vet`; frontend production build and all four Playwright shards passed. This head contains documentation-only changes after the separately validated application/test head `4568258c`; the run confirms branch-head workflow health but does not add new application-code validation or satisfy deployment-owner runtime evidence. No duplicate workflow is needed.
- **DONE — exact current PR-head CI result:** Backend run [49563667846](https://github.com/TheSumitNain/school-management-system/actions/runs/49563667846) and Frontend run [49563667849](https://github.com/TheSumitNain/school-management-system/actions/runs/49563667849) both completed SUCCESS on documentation-only PR head `43f6356b75077304e24b0d2b3bb5ea28cd2d1d21`. Backend passed disposable migration/owner-runtime separation, restricted-runtime ACL and ownership checks, Go/PostgreSQL integration tests and `go vet`; frontend production build and all four Playwright browser-acceptance shards passed. This confirms exact-head workflow health only; no application/test inputs changed and it does not satisfy future target-runtime production evidence.
- **DONE — latest exact PR-head CI (documentation-only):** Backend run [49566775571](https://github.com/TheSumitNain/school-management-system/actions/runs/49566775571) and Frontend run [49566775566](https://github.com/TheSumitNain/school-management-system/actions/runs/49566775566) both completed SUCCESS on PR head `92c9009c01b034f7aa54d0b9e5bbec1ad3c4dd8e`. Frontend TypeScript/Vite production build and all four Playwright shards passed; backend Go/PostgreSQL integration and vet job passed. This commit only updates development workflow guidance in README; no application, test, migration or CI inputs changed. Record as branch-head workflow health only, not new application-code validation or target-runtime production evidence. Do not rerun unchanged workflows.
- **DONE — evidence capture tooling:** read-only runtime ACL audit records the actual session identity/role/search-path and capture timestamp before effective privilege inventories (audit section 87); the exact-head CI run also successfully executes it against the disposable restricted runtime login.
- **BLOCKED — production-release evidence (not a development blocker):** no separately deployed target runtime has been identified, so actual target-runtime login identity/effective grants cannot yet be captured. When staging/production exists, capture the redacted evidence in section 82 through its actual application connection and review it before production provisioning/activation. Disposable CI evidence remains development proof only.
- **OPEN — manual acceptance:** authenticated School Admin live timetable workflow acceptance and desktop/mobile Light/Dark visual review still require a real approved school environment and recorded evidence; automated CI is not a substitute.
- **GATED — production only:** do not provision production runtime grants, deploy/activate publication routes, switch operational consumers to date resolution, modify production data, or perform legacy compatibility cutover until actual target-runtime identity/effective grants are reviewed and publication-specific concurrency/source gates pass. Development code and disposable-CI coverage may proceed. Do not modify local/persistent `school_management` DB or roles as a substitute.
- **PR:** #8 remains OPEN + DRAFT, base `work`. No production grants, secrets, persistent database or deployment settings were changed.



## 2026-12-15 — V120 exact-head validation complete; timing-set configuration next

- **DONE / Backend PASS:** exact-head Backend CI [49508249103](https://github.com/TheSumitNain/school-management-system/actions/runs/49508249103) completed the disposable migration chain, owner/runtime separation and ACL checks, full Go/PostgreSQL integration suite, and `go vet`.
- **DONE / Frontend PASS:** exact-head Frontend CI [49508249093](https://github.com/TheSumitNain/school-management-system/actions/runs/49508249093) passed TypeScript/Vite production build and Playwright shards 1–4. Shards 2 and 4 required retry after cancellation; the final attempts both passed. Do not rerun successful jobs.
- **DONE / V120 fixture correction:** commit `6d89de12d7006c6c6d46e1079dc75f3afa68cb0a` supplies creator and updater principals in the valid versioned-entry fixture. No production schema behavior changed by that correction.
- **DONE / V116–V120 foundation:** version/timing-set/weekday/publication schema, published-content guards, versioned-entry scope validation, restricted version list/create functions, and timing-set-scoped period numbering/overlap are present. V120's period ownership probe now uses an active disposable academic year.
- **SUPERSEDED — weekday/timing-set configuration:** this was the next task at the time of this checkpoint. It is now DONE: V121–V124, the configuration APIs/UI, readiness flow and exact-head validation are recorded in the CURRENT STATUS block above. Do not reopen this work.
- **PENDING / GATED — publication lifecycle:** effective-date publication/replacement/resolution, date-effective conflict validation and publication-specific concurrency proof remain pending under the current gate. Do not compare all drafts or all published versions globally; resolve the effective version/section override for each requested date first. See CURRENT STATUS and audit sections 80–87 for the active gate and exact sequence.
- **BLOCKED:** production runtime-role provisioning remains gated on deployment-owner evidence and review. PR #8 remains OPEN + DRAFT.
- **Safety:** no local/persistent `school_management` database, migration, role, grant, secret or production setting was touched. CI used disposable databases only.

---

## 2026-12-15 — V120 updater fixture correction (exact-head CI running)

- **Failure evidence:** Backend run [49496031310](https://github.com/TheSumitNain/school-management-system/actions/runs/49496031310) passed disposable migration application, restricted-runtime ACL audit and protected-object ownership checks, then failed only the V120 integration fixture because `timetable_entries.updated_by_principal_id` was NULL (SQLSTATE `23502`). Frontend run [49496031487](https://github.com/TheSumitNain/school-management-system/actions/runs/49496031487) passed build and all four Playwright shards.
- **DONE:** code commit `6d89de12d7006c6c6d46e1079dc75f3afa68cb0a` supplies both creator and updater principal IDs from the same fixture admin principal. No production schema/behavior change.
- **RUNNING / exact-head validation:** docs checkpoint commit `7e1a11d7341898e660f09f4542bc013fac4c508b` triggered Backend run [49507927787](https://github.com/TheSumitNain/school-management-system/actions/runs/49507927787) and Frontend run [49507927689](https://github.com/TheSumitNain/school-management-system/actions/runs/49507927689). Backend disposable migration, role-separation, runtime ACL audit and protected ownership checks have passed; full Go/PostgreSQL integration is running and `go vet` is pending. Frontend TypeScript/Vite build passed; all four Playwright shards are running. An earlier run on the code commit was automatically cancelled when the docs commit triggered the current exact-head runs; it is not counted as validation.
- **NEXT PENDING:** after exact-head CI passes, implement and adversarially test cross-timing-set teacher, section and normalized-room conflicts using half-open time intervals; adjacent periods must remain valid.
- **OPEN / BLOCKED:** production runtime-role provisioning evidence and authenticated timetable acceptance remain separate gates. PR #8 remains OPEN + DRAFT.
- **Safety:** no local/persistent `school_management` DB, migration, role, grant, secret or production setting was touched. CI uses disposable database fixtures only.

---

## 2026-12-15 — Current timetable mutex + V116 foundation checkpoint

- **Branch:** `feature/academic-assignment-lifecycle`; application/test code head: `27330146073e3d0b73a6f27f7e695a8f4c90f175`. PR #8 remains **OPEN + DRAFT**, base `work`.
- **DONE / backend validated:** 21-case repository writer-prefix matrix, including timetable, assignment, substitution, leave, staff profile/account and class in-charge lifecycle paths, passed Backend CI on `8ed1d2cc` (run [49467132827](https://github.com/TheSumitNain/school-management-system/actions/runs/49467132827)).
- **DONE / schema foundation:** V116 adds `timetable_versions`, `timetable_timing_sets`, explicit seven-day `timetable_version_weekdays`, append-only `timetable_publications`, and nullable legacy links from periods/entries. It records all-week vs selected-weekday scope, weekday masks, priority, and distinct `out_of_scope` / `needs_review` / `working` / `non_working` states. V116 schema integration passed Backend CI [49468199916](https://github.com/TheSumitNain/school-management-system/actions/runs/49468199916).
- **DONE / 24 writer paths validated:** source inventory found three additional eligibility writers outside the mutex: staff onboarding with profile, Teacher-role assignment and Teacher-role revocation. The shared timezone→schedule-mutex prefix and three additional barrier probes are in `3b0f0a36`; corrected role-handler calendar propagation and guardian integration fixture are in `01b3183f` / `b7f04509`. Exact-head Backend CI passed [49470516398](https://github.com/TheSumitNain/school-management-system/actions/runs/49470516398).
- **DONE / 26 writer paths backend-validated:** Staff Attendance manual Leave mark and Leave update methods also create/update canonical approved `staff_leave_requests`; both now acquire the schedule mutex after the timezone lock. Two valid writer-barrier probes passed. Ordinary attendance-only Mark/Update paths remain outside the schedule mutex. Exact-head Backend CI [49473149870](https://github.com/TheSumitNain/school-management-system/actions/runs/49473149870) passed PostgreSQL integration and `go vet`.
- **DONE / 33 writer paths backend-validated:** `SaveAcademicYear`, Class save/deactivation, Section save/deactivation and Subject save/deactivation now acquire the authenticated timezone row lock then the schedule mutex before catalog/root-row locks. Seven writer-barrier probes passed in Backend PR CI [49475047299](https://github.com/TheSumitNain/school-management-system/actions/runs/49475047299) and Backend push CI [49475041270](https://github.com/TheSumitNain/school-management-system/actions/runs/49475041270), including full PostgreSQL integration and `go vet`.
- **DONE / browser flake stabilized:** Frontend run [49470516436](https://github.com/TheSumitNain/school-management-system/actions/runs/49470516436) passed all four shards, but exposed one retry-only flake: the substitution staff lookup typed at 25 ms/key and occasionally issued an intermediate `Teacher 5` request before `Teacher 57`. The E2E typing cadence is now 5 ms/key. On current code head `21637f08`, Backend CI [49471322028](https://github.com/TheSumitNain/school-management-system/actions/runs/49471322028) passed; Frontend CI [49471322065](https://github.com/TheSumitNain/school-management-system/actions/runs/49471322065) passed build and all four Playwright shards with no flaky tests (249 tests total).
- **DONE / V117 validated:** exact-head Backend CI [49479006448](https://github.com/TheSumitNain/school-management-system/actions/runs/49479006448) and Frontend CI [49479006457](https://github.com/TheSumitNain/school-management-system/actions/runs/49479006457) passed on `a91aa33c`; V117 migration chain, runtime ACL/ownership checks, PostgreSQL integration and `go vet` passed. Frontend build and all four Playwright shards passed.
- **DONE / Backend PASS:** expanded V117 direct-runtime mutex proof passed Backend CI [49483311253](https://github.com/TheSumitNain/school-management-system/actions/runs/49483311253), including migration, restricted-runtime ACL, protected-object ownership, full PostgreSQL integration and `go vet`. **DONE / Frontend PASS:** [49483311194](https://github.com/TheSumitNain/school-management-system/actions/runs/49483311194) TypeScript/Vite production build and all four Playwright shards passed. The test now temporarily grants DML to the disposable runtime role and asserts SQLSTATE `55000` for direct INSERT attempts on all six V117-guarded relations: versions, timing sets, weekdays, publications, periods and entries. It also retains the positive version INSERT with the mutex. Do not start duplicate runs.
- **DONE / backend validated — runtime trust boundary:** `principal_roles` is included in the restricted-runtime table-level and column-level DML audit because Teacher-role membership changes schedule eligibility. Exact-head Backend CI [49472104823](https://github.com/TheSumitNain/school-management-system/actions/runs/49472104823) passed. The disposable fixture confirms no direct DML on `principal_roles`; this does not establish the deployed runtime's effective grants. Continue the remaining schedule-writer source inventory and request deployment-owner grant evidence.
- **DONE / V118 validated:** versioned timetable entries are now constrained to their version's weekday mask, working-day timing set, same-version period, non-break period and section override. A versioned entry cannot be detached to the legacy path. Corrected exact-head Backend CI [49484718569](https://github.com/TheSumitNain/school-management-system/actions/runs/49484718569) passed migration, full PostgreSQL integration and `go vet`; Frontend CI [49484718595](https://github.com/TheSumitNain/school-management-system/actions/runs/49484718595) passed build and all four Playwright shards.
- **DONE / V119 metadata foundation:** restricted SECURITY DEFINER functions now list timetable versions and create draft metadata, with runtime EXECUTE only and no direct timetable_versions DML. The Timetable page draft version manager and API client are present. Exact-head `7e453b20` exposed two backend integration defects: a composite-return scan included generated scope_key (18 columns vs 17 model fields), and a runtime SQL probe passed INTEGER instead of SMALLINT. Both are fixed by explicit column selection and a SMALLINT cast in `54b162c5`.
- **DONE / V119 CI PASS:** Backend push [49488987301](https://github.com/TheSumitNain/school-management-system/actions/runs/49488987301) and Backend PR [49488994221](https://github.com/TheSumitNain/school-management-system/actions/runs/49488994221) passed after the explicit column-scan and SMALLINT-cast corrections. Frontend PR [49488994185](https://github.com/TheSumitNain/school-management-system/actions/runs/49488994185) passed build and all four Playwright shards.
- **DONE (code, validation pending) / V120:** period numbering and clock-overlap are now scoped to a timing set; legacy rows with NULL timing_set_id retain their original academic-year-wide numbering/overlap rule. The trigger now observes timing_set_id updates. Added PostgreSQL probes for cross-set same-number/same-time acceptance, same-set overlap rejection, adjacent acceptance, same-set number uniqueness, update-time scope validation and legacy behavior. Down migration refuses rollback if cross-set reuse/overlap exists.
- **DONE / V120 base behavior validated:** Backend PR [49489711079](https://github.com/TheSumitNain/school-management-system/actions/runs/49489711079) passed migration, full Go/PostgreSQL integration and `go vet`; Frontend PR [49489711437](https://github.com/TheSumitNain/school-management-system/actions/runs/49489711437) passed build and all four Playwright shards. A follow-up source review found that changing a period's timing_set_id after a versioned entry exists could invalidate V118's ownership check. V120 now rejects that move and the integration test creates a valid versioned allocation before attempting it. This follow-up is pending exact-head CI.
- **PENDING — next timetable work:** draft metadata editing, timing-set/weekday configuration APIs and UI, date-effective publication/resolver workflow, legacy backfill/compatibility review, and cross-timing-set teacher/section/normalized-room half-open interval conflict enforcement. Adjacent intervals must remain valid. Writer source classification is recorded in Timetable Concurrency Lock Audit section 56.
- **OPEN:** authenticated School Admin workflow acceptance and desktop/mobile Light/Dark visual acceptance. The preceding Frontend head also failed on the recurring unrelated Staff Experience datepicker focus assertion near staff-management.spec.ts:3175; build and three other Playwright shards passed. Track separately, not as a timetable regression.
- **BLOCKED / NOT APPROVED:** production DB-role provisioning and deployment-equivalent restricted-runtime proof still require the deployment owner's actual provisioning artifact/procedure and explicit review. Publication rollout remains gated on global writer/runtime proof and interval-conflict design.
- Safety: no local/persistent `school_management` database, DB role, migration, production grant, secret or deployment setting was changed. All CI database work uses disposable fixtures.

---

---

---

## 2026-12-15 — V115 runtime guard + expanded writer proof accepted

- **DONE / PASS:** V115 migration chain, owner/security/search_path checks, runtime direct-DML guard tests, 17-case repository writer-prefix test, full PostgreSQL integration suite and `go vet` passed in Backend CI [49465779024](https://github.com/TheSumitNain/school-management-system/actions/runs/49465779024) on code head `ba008905df9139e80286195b069fb2055e702a6e`.
- **DONE:** direct runtime INSERT to `staff_substitutions` and `staff_substitution_uncovered_periods`, plus lifecycle UPDATE to `staff_substitutions`, are rejected without the school mutex (SQLSTATE `55000`). Repository paths pass with the mutex.
- **DONE:** disposable runtime ACL test now checks table-level and column-level DML grants on authoritative source tables; no INSERT/UPDATE/DELETE/TRUNCATE grants are present on schools, timetable entries, staff profiles, users, teacher assignments, principals or leave requests. V115 protects the only permitted schedule-related runtime DML tables in this fixture.
- Frontend CI [49464589367](https://github.com/TheSumitNain/school-management-system/actions/runs/49464589367) passed TypeScript/Vite and all four Playwright shards; no frontend source changed after that run.
- **PENDING / BLOCKED:** production runtime role/provisioning artifact is still unavailable, so the disposable grant proof cannot be generalized to production. Verify actual deployed runtime login and effective grants before declaring global bypass closure.
- **NEXT PENDING:** after production-role evidence, finish cross-timing-set interval conflict design/tests and then reconsider timetable versioning DDL. V26 still prevents overlapping periods within one AY; no interval schema has been added.
- Safety: no local/persistent `school_management` database, DB role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — V115 narrow lifecycle UPDATE trigger assertion corrected

- Follow-up source inspection found a second probe in the same runtime integration test: unlike the create-only phase, the Replace phase grants the four narrow lifecycle UPDATE columns to `school_runtime`. That direct UPDATE should reach the V115 BEFORE trigger and be rejected with SQLSTATE `55000`, not ACL `42501`.
- DONE (test correction): the create-only probe continues to expect `42501` (no UPDATE grant); the Replace-phase direct lifecycle UPDATE probe now expects `55000` (narrow column grants present, mutex absent). This keeps the test honest about the two distinct permission states.
- Correction commit: `206aed97a21b57551480a691a1b2b7c859a816e2`.
- RUNNING / pending: Backend CI [49464589558](https://github.com/TheSumitNain/school-management-system/actions/runs/49464589558) and [49464583202](https://github.com/TheSumitNain/school-management-system/actions/runs/49464583202); Frontend CI [49464589367](https://github.com/TheSumitNain/school-management-system/actions/runs/49464589367), for the corrected code head. Older attempts on prior heads are not evidence for this correction.
- PENDING: verify V115 trigger rejection on the narrow lifecycle UPDATE path, plus restricted-runtime repository Cancel/Replace and uncovered workflows. No passing result is claimed until exact-head CI completes.
- Safety: no local/persistent `school_management` database, role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — V115 runtime ACL test correction

- Backend CI for V115 code head `44e9b0002bbfe4164050b0fcb536f4c60e7ad944` reached migration-chain, owner/runtime separation, runtime ACL audit and protected-object ownership successfully, then failed one assertion in `TestStaffSubstitutionRuntimeRoleCanCreatePostgresIntegration`.
- Failure evidence: the create-only runtime fixture explicitly has no UPDATE privilege on `staff_substitutions`; the direct lifecycle UPDATE probe was therefore rejected by PostgreSQL ACL with SQLSTATE `42501` before the V115 trigger could execute. The test incorrectly expected trigger SQLSTATE `55000`.
- DONE (test correction): changed this create-only probe to expect `42501` and clarified that it proves the ACL boundary, not V115 UPDATE-trigger behavior. Dedicated Cancel/Replace runtime fixtures separately grant only lifecycle-column UPDATE privileges and exercise their repository paths.
- Correction commit: `33cea2653945ab9c0462f13ecc03f736c5508943`.
- RUNNING: Backend CI [49464440759](https://github.com/TheSumitNain/school-management-system/actions/runs/49464440759) and [49464432894](https://github.com/TheSumitNain/school-management-system/actions/runs/49464432894); Frontend CI [49464440570](https://github.com/TheSumitNain/school-management-system/actions/runs/49464440570), all for the corrected exact code head. Do not start duplicate workflows.
- PENDING: confirm exact-head V115 migration/trigger and restricted-runtime create/cancel/replace/uncovered tests. If cancellation/replacement trigger assertions fail, fix the actual test or migration behavior rather than weakening the mutex requirement.
- Safety: no local/persistent `school_management` database, role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — V115 direct UPDATE test placement corrected

- First V115 backend attempt [49464046471](https://github.com/TheSumitNain/school-management-system/actions/runs/49464046471) passed migration application, owner/runtime separation, runtime ACL audit and protected-object ownership. The direct runtime INSERT-without-mutex assertions for substitutions and uncovered decisions reached the V115 guard and were rejected with SQLSTATE `55000`.
- One test assertion was placed in the create-only privilege phase, before the fixture granted narrow lifecycle UPDATE. It therefore correctly failed earlier with `42501` (permission denied), not the expected guard SQLSTATE.
- DONE (test correction): moved the direct lifecycle UPDATE-without-mutex assertion to after the fixture grants the four allowed lifecycle UPDATE columns. It now tests the trigger guard rather than the privilege layer. Commit `060bf8372606d2dc0d3e42dfeb7f2139cecd7537`.
- RUNNING / queued: Backend CI [49464405329](https://github.com/TheSumitNain/school-management-system/actions/runs/49464405329) for corrected code head `060bf8372606d2dc0d3e42dfeb7f2139cecd7537`. Do not duplicate.
- PENDING: confirm direct UPDATE rejection SQLSTATE `55000`, positive repository lifecycle path and full backend CI.
- Safety: no local/persistent `school_management` database, role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — V115 direct-runtime mutex guard submitted for CI

- DONE (code): additive V115 adds a SECURITY DEFINER assertion trigger before INSERT/UPDATE on `staff_substitutions` and `staff_substitution_uncovered_periods`. It checks the current backend already holds the exact school advisory mutex; it does not acquire/wait from a row trigger. Trusted superuser/migration-owner sessions are exempt for fixture seeding.
- DONE (tests added): restricted-runtime direct INSERT without mutex is expected to fail SQLSTATE `55000` for both tables; direct lifecycle UPDATE without mutex is also rejected. Existing repository create/cancel/replace/Mark flows provide the positive path after Go acquires the mutex.
- Files: V115 up/down migrations and assertions in `staff_substitution_runtime_role_integration_test.go` and `staff_substitution_runtime_uncovered_integration_test.go`.
- RUNNING / queued: Backend CI [49464046471](https://github.com/TheSumitNain/school-management-system/actions/runs/49464046471) for exact code head `44e9b0002bbfe4164050b0fcb536f4c60e7ad944`. Prior run [49464031207](https://github.com/TheSumitNain/school-management-system/actions/runs/49464031207) is on the preceding intermediate head and does not include the uncovered direct-DML assertion. Do not start duplicate workflows.
- Frontend CI [49463150413](https://github.com/TheSumitNain/school-management-system/actions/runs/49463150413) passed TypeScript/Vite and all Playwright shards on code head `c3ff0267`; no frontend source changed in V115.
- PENDING: inspect V115 migration chain/ownership and restricted-runtime negative/positive integration tests on exact head. Repair only newly observed failures.
- BLOCKED: production grant approval and full application runtime DML audit remain blocked on deployment provisioning artifact/equivalent role evidence. Timetable versioning DDL remains blocked on complete mutex/runtime proof.
- Safety: no local/persistent `school_management` database, role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Uncovered-decision mutex prefix passed Backend CI

- Tested code head: `c3ff0267b71d34705914f3084deb183353ab350e`.
- **Backend PASS:** [49463150403](https://github.com/TheSumitNain/school-management-system/actions/runs/49463150403) completed SUCCESS, including migration chain, runtime ACL audit, protected-object ownership, all PostgreSQL integration tests and `go vet`.
- **DONE:** `MarkStaffSubstitutionUncovered` now follows calendar → secured timezone lock → school mutex before V105's timetable-entry lock. The restricted-runtime uncovered workflow test attaches the school calendar, and the 12-case writer-prefix integration test includes the uncovered-decision route.
- Frontend CI [49463150413](https://github.com/TheSumitNain/school-management-system/actions/runs/49463150413): TypeScript/Vite build PASS; Playwright shards still running at last poll. Backend-only source change does not alter frontend source.
- **NEXT PENDING:** add trigger-side assertion for outer mutex on direct runtime INSERT/UPDATE to `staff_substitutions` and `staff_substitution_uncovered_periods`, with restricted-runtime negative direct-DML tests and repository positive-path tests. This is required because disposable runtime grants permit those direct writes and current V60/V105 triggers do not assert the outer mutex.
- **BLOCKED:** no V115 guard migration or timetable versioning DDL until trigger proof and remaining runtime DML grant review pass.
- Safety: no local/persistent `school_management` database, role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Uncovered writer compile correction

- First CI attempt on code head `9ff06de49cfe229bfc84284f05872ed9d1852f8c` failed at Go compile only: `staff_substitution_uncovered_repository.go` used `time.Now` for the school calendar snapshot without importing `time`. No integration tests executed on that head.
- DONE (code): added the missing `time` import in commit `c3ff0267b71d34705914f3084deb183353ab350e`.
- RUNNING / queued: corrected backend CI is starting for code head `c3ff0267b71d34705914f3084deb183353ab350e`; do not duplicate.
- PENDING: confirm the uncovered repository writer and restricted-runtime calendar path in PostgreSQL integration; repair only a newly observed failure.
- Safety: no local/persistent `school_management` database, role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Uncovered-decision writer fixed; runtime bypass identified

- DONE (code): source audit found `MarkStaffSubstitutionUncovered` missing the common writer prefix. It now obtains the school calendar/timezone lock and school mutex before V105's timetable-entry lock. Its restricted-runtime test now attaches the school calendar; writer-prefix test includes this path.
- RUNNING: Backend CI [49462880218](https://github.com/TheSumitNain/school-management-system/actions/runs/49462880218) and [49462873427](https://github.com/TheSumitNain/school-management-system/actions/runs/49462873427) for code head `9ff06de49cfe229bfc84284f05872ed9d1852f8c`; Frontend CI [49462880201](https://github.com/TheSumitNain/school-management-system/actions/runs/49462880201). Do not duplicate.
- SOURCE AUDIT FINDING: disposable `school_runtime` matrix grants direct INSERT on `staff_substitutions` and `staff_substitution_uncovered_periods`, plus narrow lifecycle UPDATE on substitutions. Existing V60/V105 triggers do not assert the outer schedule mutex. Direct SQL can therefore bypass the repository mutex on those two paths.
- NEXT PENDING: after current CI, implement a trigger-side **assertion** (not lock acquisition) that requires the transaction already hold the correct school mutex on substitution INSERT/UPDATE and uncovered INSERT/UPDATE; add restricted-runtime direct-DML negative tests and repository positive tests. Reconcile V108 SECURITY DEFINER owner/search_path. Verify any further effective runtime DML grants before declaring full coverage.
- BLOCKED: V115/trigger enforcement and timetable versioning DDL until exact CI and trigger design proof pass. No migration has been created yet.
- Safety: no local/persistent `school_management` database, role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Expanded writer-prefix proof passed Backend CI

- Tested code head: `573e019a579d6a1bf49469bd101ad0506bc5db58`.
- **Backend PASS:** [49462014632](https://github.com/TheSumitNain/school-management-system/actions/runs/49462014632) completed SUCCESS, including all migrations, runtime ACL audit, protected-object ownership, the full Go/PostgreSQL integration suite and `go vet`.
- The 11-case `TestScheduleMutexRepositoryWriterPrefixesPostgresIntegration` passed. It covers timetable period save, timetable entry save/delete, teacher assignment revoke/end-with-resolutions, substitution create/cancel, leave decision, staff profile update and account disable/re-enable.
- **Frontend evidence:** [49461043143](https://github.com/TheSumitNain/school-management-system/actions/runs/49461043143) passed TypeScript/Vite and all four Playwright shards on code head `3e1fa10f77eec2ea9fba2614378c64f3f1eb9d44`. Subsequent commits in this batch changed only backend integration-test source; no frontend source changed.
- **NEXT PENDING:** complete runtime direct-DML bypass review against effective table/column grants and protected-object trigger behavior; identify every SQL writer that can bypass the repository mutex.
- **BLOCKED:** timetable versioning DDL/fine-grained lock migration until runtime trust boundary and complete writer proof are accepted. Cross-timing-set interval tests depend on future timing-set schema.
- Safety: no local/persistent `school_management` database, DB role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Writer-prefix test compile correction

- Expanded writer-prefix test code head `20545fff8278907fb5b2b23477c6c2e5ef209a81` failed at Go compile only: two new valid staff account cases retained the old struct field name `wantErr` after the test switched to `wantSuccess`. No integration test executed on that head.
- DONE (code): corrected both struct literals in commit `573e019a579d6a1bf49469bd101ad0506bc5db58`.
- RUNNING / queued: Backend CI [49462014632](https://github.com/TheSumitNain/school-management-system/actions/runs/49462014632) for corrected code head `573e019a579d6a1bf49469bd101ad0506bc5db58`. Do not duplicate it.
- Frontend CI [49461698714](https://github.com/TheSumitNain/school-management-system/actions/runs/49461698714) continues on the prior test-only code head; TypeScript/Vite build passed and Playwright shards were running. This latest correction changes only backend integration test source.
- PENDING: confirm compile + writer-prefix integration tests, then repair only a real new failure. No test pass is claimed for the corrected code head yet.
- Safety: no local/persistent `school_management` database, role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Expanded writer-prefix coverage submitted for validation

- DONE (code): expanded `TestScheduleMutexRepositoryWriterPrefixesPostgresIntegration` from seven to eleven real repository writers. Added teacher-assignment end-with-resolutions, staff profile update, staff account disable and staff account re-enable. The last three valid lifecycle operations mutate only their disposable integration fixture; all invalid-target probes remain non-mutating.
- RUNNING: Backend CI [49461698770](https://github.com/TheSumitNain/school-management-system/actions/runs/49461698770) and [49461692686](https://github.com/TheSumitNain/school-management-system/actions/runs/49461692686) for code head `20545fff8278907fb5b2b23477c6c2e5ef209a81`; Frontend CI [49461698714](https://github.com/TheSumitNain/school-management-system/actions/runs/49461698714) running. These workflows already exist; do not start more.
- PENDING: inspect exact-head CI; repair only newly exposed failures. Then complete runtime direct-DML bypass review and lock-prefix coverage audit.
- BLOCKED: timetable versioning DDL and fine-grained lock migration until all writer paths and runtime trust boundary are proven.
- Safety: no local/persistent `school_management` database, DB role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Writer-prefix proof batch CI accepted

- Tested code head: `3e1fa10f77eec2ea9fba2614378c64f3f1eb9d44`; current branch HEAD contains only documentation updates after that code head.
- **Backend PASS:** [49461035470](https://github.com/TheSumitNain/school-management-system/actions/runs/49461035470) and [49461043163](https://github.com/TheSumitNain/school-management-system/actions/runs/49461043163) completed SUCCESS. Includes new `TestScheduleMutexRepositoryWriterPrefixesPostgresIntegration`, all Go/PostgreSQL integration tests, migration owner/runtime separation, migration chain, runtime ACL audit, protected-object ownership and `go vet`.
- **Frontend PASS:** [49461043143](https://github.com/TheSumitNain/school-management-system/actions/runs/49461043143) completed SUCCESS: TypeScript/Vite build and Playwright shards 1–4.
- **DONE:** representative writer-prefix test verifies timetable period save, timetable entry save/delete, teacher-assignment revoke, substitution create/cancel and leave decision block on the outer mutex before continuing.
- **NEXT PENDING:** extend writer-prefix proof to assignment-end with resolutions, staff profile update, staff account disable/re-enable; then complete runtime direct-DML bypass review.
- **BLOCKED:** timetable versioning DDL and fine-grained lock migration until complete writer coverage and runtime trust boundary are proven. Cross-timing-set interval tests remain dependent on timing-set schema.
- Safety: no local/persistent `school_management` DB, DB role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Representative repository-writer prefix proof passed

- **DONE / PASS:** Backend CI [49461035470](https://github.com/TheSumitNain/school-management-system/actions/runs/49461035470) completed SUCCESS on exact code head `3e1fa10f77eec2ea9fba2614378c64f3f1eb9d44`. This run includes `TestScheduleMutexRepositoryWriterPrefixesPostgresIntegration`, full PostgreSQL integration, migration-owner/runtime separation, migration chain, runtime ACL audit, protected-object ownership and `go vet`.
- The new test verifies real timetable period save, timetable entry save/delete, teacher-assignment revoke, substitution create/cancel and leave decision methods wait on the school mutex before proceeding. The operations exit on invalid/missing targets after release.
- Frontend CI [49461043143](https://github.com/TheSumitNain/school-management-system/actions/runs/49461043143) was still running at last poll; TypeScript/Vite build passed and Playwright shards were in progress.
- **NEXT PENDING:** extend writer-prefix coverage to remaining assignment-end, staff profile and account lifecycle methods; then complete runtime direct-DML bypass proof. Do not add interval-overlap DDL/tests for cross-timing-set rows until timing-set schema is implemented and the lock/runtime gates are accepted.
- **BLOCKED:** timetable versioning DDL and fine-grained lock migration remain blocked on full writer coverage and runtime trust boundary.
- Safety: no local/persistent `school_management` database, DB role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Representative writer-prefix integration test added

- DONE (code): added `backend/internal/repository/schedule_write_lock_writer_integration_test.go`, test `TestScheduleMutexRepositoryWriterPrefixesPostgresIntegration`. It holds the outer school mutex and verifies real timetable period/entry, assignment revoke, substitution create/cancel and leave decision repository calls queue on it before they can proceed to domain locks. Each probe resumes into a deliberately invalid/missing-target exit.
- RUNNING: Backend CI [49461043163](https://github.com/TheSumitNain/school-management-system/actions/runs/49461043163) and [49461035470](https://github.com/TheSumitNain/school-management-system/actions/runs/49461035470) for exact code head `3e1fa10f77eec2ea9fba2614378c64f3f1eb9d44`; Frontend CI [49461043143](https://github.com/TheSumitNain/school-management-system/actions/runs/49461043143) also running. These workflows already exist; do not start another.
- PENDING: inspect the existing run result, repair only any newly exposed failure, then expand the writer-prefix proof to remaining account/profile/assignment-end paths and complete runtime direct-DML bypass review.
- BLOCKED: timing-set cross-period interval integration tests and timetable versioning DDL until timing-set schema and global writer/runtime proof are accepted.
- Safety: no local/persistent `school_management` database, role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Schedule mutex backend + frontend CI accepted

- Code head validated: `c58431964680a3a561ddd97ff8a20a047a9b35cb`; current branch HEAD includes only documentation follow-ups after that code head.
- **Backend PASS:** [49460052545](https://github.com/TheSumitNain/school-management-system/actions/runs/49460052545) and [49460044845](https://github.com/TheSumitNain/school-management-system/actions/runs/49460044845): migration owner/runtime separation, full migration chain, runtime ACL audit, protected-object ownership, Go/PostgreSQL integration tests and `go vet`.
- **Frontend PASS:** [49460052488](https://github.com/TheSumitNain/school-management-system/actions/runs/49460052488): TypeScript/Vite production build and Playwright shards 1–4 all SUCCESS.
- This closes the current exact-code CI repair gate. The earlier failed runs remain documented as diagnostic attempts, not accepted validation.
- **Next PENDING:** representative real repository-writer tests proving the outer mutex wait happens before the first domain/root-row lock. Then complete runtime direct-DML bypass proof. Cross-timing-set interval conflict tests remain dependent on timing-set schema; V26 disallows overlapping periods within one academic year.
- **BLOCKED:** no timetable versioning DDL/fine-grained lock migration until all mutex writer paths, runtime trust boundary and concurrency proof are accepted.
- No local/persistent `school_management` DB, role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Schedule mutex test repair verified by Backend CI

- Code head tested: `c58431964680a3a561ddd97ff8a20a047a9b35cb`. Documentation-only follow-up commits advanced branch HEAD to `998041728ad51fea6f2407201685c14da78e09ae`; no code changed after the tested code head.
- **DONE / PASS:** Backend CI [49460052545](https://github.com/TheSumitNain/school-management-system/actions/runs/49460052545) and duplicate workflow instance [49460044845](https://github.com/TheSumitNain/school-management-system/actions/runs/49460044845) both completed SUCCESS on code head `c58431964680a3a561ddd97ff8a20a047a9b35cb`. This includes disposable migration owner/runtime separation, full migration chain, runtime privilege audit, protected-object ownership, all Go/PostgreSQL integration tests and `go vet`.
- **DONE:** concurrency test assertions now distinguish first writer waiting on its legacy row/slot barrier from second writer waiting on the outer per-school mutex. `EnableStaffAccount` preserves its `ErrUserNotFound` contract with a non-locking preflight before timezone/mutex acquisition, then rechecks under `FOR UPDATE`.
- **RUNNING:** Frontend CI [49460052488](https://github.com/TheSumitNain/school-management-system/actions/runs/49460052488): TypeScript/Vite production build PASS; Playwright shards 1–4 still running at last poll. Do not duplicate the workflow.
- **PENDING:** after frontend CI, add representative writer-level PostgreSQL tests proving each repository writer acquires the mutex before its first root-row lock; finish the runtime direct-DML bypass proof. Cross-timing-set interval conflict integration tests depend on the future timing-set schema because V26 currently forbids overlapping periods within one academic year.
- **BLOCKED:** timetable versioning DDL/fine-grained lock migration until complete writer coverage, runtime trust boundary and concurrency proof pass.
- Safety: no local/persistent `school_management` database, DB role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Mutex concurrency test repair and exact-head validation

- Current branch head: `c58431964680a3a561ddd97ff8a20a047a9b35cb`.
- Prior exact-head backend run [49458478019](https://github.com/TheSumitNain/school-management-system/actions/runs/49458478019) failed in concurrency tests: existing assertions watched legacy inner row/slot waits even though the new outer school mutex now serializes the writers first. It also exposed two `EnableStaffAccount` error-contract regressions because calendar validation ran before not-found/authorization preflight.
- First repair attempt [49459685576](https://github.com/TheSumitNain/school-management-system/actions/runs/49459685576) reduced the failures to two; those remaining tests were still observing the wrong wait edge for the first writer. The first writer must continue to be observed waiting on its held row, while the second writer must be observed waiting on the school mutex.
- DONE (code): added `countSchoolScheduleWriteMutexWaiters` to the existing mutex integration-test file; updated assignment/substitution, leave/substitution, concurrent substitute, and timetable period/substitution race tests to distinguish the first writer's legacy row/slot wait from the second writer's outer mutex wait. Kept first-writer row wait assertions where that is the actual barrier.
- DONE (code): `EnableStaffAccount` now performs a non-locking existence/authorization preflight before calendar validation, then acquires timezone → school mutex → principal lock and repeats the same target/authorization predicate under `FOR UPDATE`. This preserves the established `ErrUserNotFound` behavior without taking root-row locks before the mutex.
- Code commits in this repair batch: helper observer 09c6b32c; concurrency test updates cc7df521, 89b6e8dd, 6e06d437, 111f6f6e, 102cc9d9, c609ef1e; account preflight 1a01b7ff; first-writer wait correction c5843196 (plus intermediate test refinements ff6f357c and f2ef4a85).
- **RUNNING:** exact-head Backend CI [49460052545](https://github.com/TheSumitNain/school-management-system/actions/runs/49460052545) for code head `c58431964680a3a561ddd97ff8a20a047a9b35cb`. Disposable migration-owner/runtime separation, full migration chain, runtime ACL audit SQL and protected-object ownership have passed; PostgreSQL integration tests are running; `go vet` pending. Frontend CI [49460052488](https://github.com/TheSumitNain/school-management-system/actions/runs/49460052488) is pending. Do not start duplicate workflows.
- PENDING after CI: add representative repository-writer tests proving mutex acquisition before first root-row lock; complete runtime direct-DML bypass proof; then resolve the interval-overlap test dependency on the future timing-set schema. V26 currently prevents overlapping period times within one academic year, so distinct-period-ID cross-timing-set integration tests cannot be meaningful until timing sets exist; no versioning DDL is authorized yet.
- BLOCKED: timetable versioning DDL/fine-grained lock migration until full writer coverage, runtime trust boundary and concurrency proof pass.
- Safety: no local/persistent `school_management` database, role, migration, production grant or deployment setting was changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — School schedule mutex implementation slice

- Strategy decision DONE: first rollout uses one transaction-scoped school schedule writer mutex; fine-grained resource/day keys remain deferred. Decision/trade-offs: [Timetable Versioning Schema Design](../product/TIMETABLE-VERSIONING-SCHEMA-DESIGN.md), section 37.
- Code added: `schedule_write_lock.go` helper, plus call sites after timezone `FOR SHARE` and before domain/root-row locks in timetable period save/reorder and entry create/update/delete; teacher-subject assignment create/revoke/end/end-with-resolutions; substitution create/cancel/replace; leave create/decision/cancel; staff profile update; staff account disable/re-enable.
- DeleteTimetableEntry now acquires the authenticated school timezone lock before the mutex. Re-enable is included because it restores active login eligibility for substitution; username/password-only changes remain outside scope.
- Added `TestSchoolScheduleWriteMutexSerializesTransactionsPostgresIntegration`, which observes the actual PostgreSQL advisory wait event and verifies acquisition after the first transaction commits.
- Code commits: helper a4e5e1da; timetable a988257a and 56d169e3; assignment b1425ac4 and 678b8f5e; substitution fd0e5bf3; leave 646f39df; staff profile/disable ac44c84b; re-enable b1f9e477; integration test 4b154f93.
- **RUNNING / validation pending:** backend and frontend workflows were queued for code head `b1f9e477ae5fee4bb467818fdfa3457439a2b13d` (Backend [49458317761](https://github.com/TheSumitNain/school-management-system/actions/runs/49458317761), Frontend [49458317737](https://github.com/TheSumitNain/school-management-system/actions/runs/49458317737); an additional backend run [49458311806](https://github.com/TheSumitNain/school-management-system/actions/runs/49458311806) was also queued). Older attempts for earlier code heads were cancelled by subsequent pushes; they are not validation failures. Do not duplicate CI.
- **PENDING:** inspect exact-head CI and repair any existing concurrency tests whose observed wait edge moved to the outer mutex; audit complete writer and direct SQL coverage; add writer-level wait-before-row-lock tests and cross-timing-set interval tests (teacher, section, normalized room, adjacent intervals).
- **BLOCKED:** no DB migration/trigger-only mutex, fine-grained lock migration or timetable versioning DDL until all writer paths, runtime DML trust boundary and PostgreSQL interleavings pass.
- Manual Staff Substitution admin acceptance and desktop/mobile Light/Dark acceptance remain PENDING. Production DB-role/deployment proof remains BLOCKED pending the deployment provisioning artifact.
- Safety: no local/persistent `school_management` database, DB role, migration, production grant or deployment setting changed. PR #8 remains OPEN + DRAFT.
- Documentation commits: schema implementation note a4a407fd; audit implementation inventory d6cee96e; this status entry follows.

---

## 2026-12-15 — Schedule writer lock strategy selected

- Verified the prior latest-head Backend CI and Frontend CI for code head f595a0b15ac96dc9b89da975255fb38ea52af06f: both completed SUCCESS ([Backend 49456520934](https://github.com/TheSumitNain/school-management-system/actions/runs/49456520934), [Frontend 49456520991](https://github.com/TheSumitNain/school-management-system/actions/runs/49456520991)).
- DONE (design decision): compared coarse per-school serialization with fine-grained sorted resource/day keys. Selected the coarse transaction-scoped school schedule writer mutex for the first correctness rollout. Fine-grained keys remain a later scale-up option, not part of the first implementation.
- DONE (source evidence): exact mutex insertion points for timetable period/entry save/delete, assignment end, substitution create/cancel/replace, leave timeline writers, staff profile/employment update and account disable are recorded in [Timetable Concurrency Lock Audit](../product/TIMETABLE-CONCURRENCY-LOCK-AUDIT.md), section 40. The design and trade-offs are in [Timetable Versioning Schema Design](../product/TIMETABLE-VERSIONING-SCHEMA-DESIGN.md), section 37.
- PENDING (next implementation): add a shared Go transaction helper and integrate it into the complete listed writer set as one atomic batch. Correct DeleteTimetableEntry's missing timezone-lock prefix. Every writer must take timezone FOR SHARE → school mutex → existing domain locks → writes/audit → commit. Keep existing inner locks initially.
- PENDING (proof): PostgreSQL tests must prove every writer waits on the mutex before acquiring its first root-row lock, force both transaction orders for legacy writer pairs, and verify distinct-period-ID half-open teacher/section/normalized-room overlap plus adjacent-period acceptance. Add bounded timeouts and no-partial-write/audit assertions.
- BLOCKED until implementation proof: timetable versioning DDL, fine-grained lock migration, and publication schema. No partial mutex rollout is allowed.
- Runtime boundary gate: audit all effective runtime DML grants and ensure no uncoordinated direct SQL writer can bypass the repository mutex. A row-level trigger cannot establish the prefix because UPDATE/DELETE may already hold the target tuple.
- Manual acceptance still PENDING: authenticated School Admin Staff Substitution workflow and desktop/mobile Light/Dark review. Production DB-role/deployment proof remains BLOCKED pending the deployment provisioning artifact.
- Safety: no application code, SQL migration, local/persistent school_management DB, role, production grant or deployment setting changed in this design batch. PR #8 remains OPEN + DRAFT.
- Documentation commits: schema decision 3f8a2fdb02b5819730465a1e59888694b81c1cde; writer insertion matrix 86e4d5bb2b69b749f0ce4ca5880b872a1f2cefbc; this status checkpoint follows.

---

## 2026-12-15 — Latest verified continuation checkpoint (staff lifecycle writer inventory)

- Current branch: feature/academic-assignment-lifecycle, exact head before this documentation batch: a6a903a6953520f3dc9ba99ba06e585927475b97. PR #8 is OPEN + DRAFT, base work; no merge/ready action taken.
- DONE: V114 assignment-end-first stale-snapshot correction is verified. Backend CI [49455207102](https://github.com/TheSumitNain/school-management-system/actions/runs/49455207102) completed SUCCESS on exact code head 1bd24323cb3a456454c49a48ea3b058303e58a1a: disposable migration-owner/runtime separation, full migration chain, runtime ACL audit, protected-object ownership, PostgreSQL integration tests and go vet all passed.
- RUNNING: current-head Backend CI [49455880058](https://github.com/TheSumitNain/school-management-system/actions/runs/49455880058) and Frontend CI [49455879941](https://github.com/TheSumitNain/school-management-system/actions/runs/49455879941) are already running for a6a903a6953520f3dc9ba99ba06e585927475b97. At last poll, backend integration had completed and go vet was running; frontend TypeScript/Vite build passed and Playwright shards 1–4 were running. Do not duplicate these workflows; inspect their final results.
- DONE: current-tree source inventory for staff profile/account and substitution cancel/replace paths is recorded in Timetable Concurrency Lock Audit, section 39. No separate profile-only admin/import writer exists; bulk import remains design-only behind the staff-identity schema gate. Login-only username edits and credential re-enable are distinguished from employment eligibility changes.
- PENDING: approve and prove one complete lock acquisition strategy for all schedule-affecting writers (timetable entry/period, assignment end/replacement, leave approval, substitution create/cancel/replace, employment profile, publication). Current row and period-ID locks still do not protect cross-timing-set half-open interval overlap. Next: compare a coarse school-wide schedule serialization key against sorted fine-grained resource/day keys, then force both transaction orders in PostgreSQL. No partial lock migration and no timetable versioning DDL until the proof passes.
- PENDING (manual acceptance): authenticated School Admin Staff Substitution workflow and desktop/mobile Light/Dark visual acceptance; record real observations, not mocked CI.
- BLOCKED / NOT APPROVED: production DB-role provisioning/deployment-equivalent runtime proof until the deployment owner supplies the actual provisioning artifact/procedure and it is reviewed. Disposable CI roles are not production approval.
- Safety: no local/persistent school_management DB, local DB role, production grant, credential, or deployment setting was touched. No migration was applied. PR remains OPEN + DRAFT.
- Documentation commit for this checkpoint: audit section 39 plus this status entry. The code head is unchanged; current-head CI results above remain tied to the code head listed above.

---

## 2026-12-15 — Corrected assignment/substitution lock-order finding

- Rechecked V60, V92, V93, the assignment-end repository query and the full body of `TestTeacherAssignmentEndRejectsFutureSubstitutionOnEndingTeacherPostgresIntegration` before adding a new deadlock test.
- The earlier suspected assignment-row/entry-row deadlock is a false positive: assignment-end locks entries assigned to the ending teacher, while V60 locks the substitute teacher's assignment; the covered entry's original teacher must differ from the substitute. Assignment-end therefore does not need the entry row held by substitution while it waits on the assignment row.
- V92 already changes staff/user validation locks to `FOR SHARE` to avoid the real FK KEY SHARE inversion. V93 explicitly serializes assignment end and substitution eligibility on the same assignment row; first writer wins and the later operation revalidates.
- Corrected [Timetable Concurrency Lock Audit](../product/TIMETABLE-CONCURRENCY-LOCK-AUDIT.md) section 32 and [Timetable Versioning Schema Design](../product/TIMETABLE-VERSIONING-SCHEMA-DESIGN.md) section 33. No expected-deadlock test or broad advisory-lock protocol will be added for this false positive.
- Next targeted test: force the reverse V93 order (assignment-end owns the substitute assignment first; substitution queues on that assignment while holding its independent covered entry; after assignment-end commits, substitution must fail eligibility with no partial history/audit). This is an eligibility/serialization test, not a deadlock test.
- No runtime code, migration or database object changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Assignment/substitution crossed-lock gap confirmed

- Deeper review of `academic_assignment_substitution_concurrency_integration_test.go` found an important remaining gap: assignment-end locks `teacher_subject_assignments FOR UPDATE` before linked `timetable_entries`; V61 substitution locks the timetable entry first and V60 later locks the matching assignment. The crossed state (A owns assignment/waits entry; B owns entry/waits assignment) is not forced by the existing tests.
- Existing tests prove several serialized outcomes but do not prove this exact deadlock cycle is impossible. The timezone helper's `FOR SHARE` lock is compatible between these writers and is not the cause.
- Updated [Timetable Concurrency Lock Audit](../product/TIMETABLE-CONCURRENCY-LOCK-AUDIT.md) section 31 and [Timetable Versioning Schema Design](../product/TIMETABLE-VERSIONING-SCHEMA-DESIGN.md) section 32. The next engineering gate is a bounded crossed-lock PostgreSQL test, then a shared resource/day advisory lock acquired before root row locks by every relevant writer (including staff lifecycle/leave), followed by re-read/revalidation.
- No code, SQL migration, API/UI or DB object changed. Timetable versioning DDL remains blocked until the cycle is resolved and tested. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Timetable lock test inventory reconciled

- Checked all existing PostgreSQL concurrency test files before adding any new test. Confirmed current branch already covers assignment-end/replacement vs substitution, timetable-entry update/delete vs substitution, both directions of entry update, period edit/reorder in both directions, leave approval vs substitution, and V94 non-overlapping academic-year lock scope.
- Recorded exact test names and proven lock-queue outcomes in [Timetable Concurrency Lock Audit](../product/TIMETABLE-CONCURRENCY-LOCK-AUDIT.md), section 30. Do not duplicate these legacy tests.
- Clarified V103 timezone helper uses `FOR SHARE`: date-sensitive writers can hold the school-row lock concurrently; it blocks Platform Admin timezone UPDATE, while downstream entry/assignment/period/leave locks govern writer ordering.
- New tests still required are specifically for resource/day locking across different timing-set period IDs and half-open teacher/section/room interval overlap; publication concurrency tests follow after publication ledger exists.
- No code, SQL migration, API/UI or DB object changed. Next: implement the versioned resource/day lock helper and interval overlap tests only after a single acquisition sequence is proven against the already-covered legacy writers.

---

## 2026-12-15 — Timetable versioning: cross-timing-set resource identity design

- Rechecked the locked product specification, current V26 schema and the existing versioning migration proposal before proceeding. The product scope remains school-wide default + complete section override, date-driven seasonal activation, per-version working-day patterns and version-owned timing sets; no product decisions reopened.
- Confirmed V26's `timetable_periods_number_unique` and period-overlap guard are academic-year-wide; V61/V63 conflict identity is `school + teacher + weekday + period_id`. This cannot detect overlapping clock intervals when two timing sets have different period IDs.
- Added a concrete resource identity proposal: `school_id + resource_kind + canonical_resource_id + ISO_weekday` for teacher, section and normalized room. It intentionally excludes academic-year/version/timing-set/period/interval IDs so different schedules representing the same real resource/day contend. Actual conflicts use half-open interval overlap. A separate exact-scope publication-chain key protects append-only publication lineage.
- Enumerated resource sets for timetable entry changes, timing-set/period edits, substitution, leave approval, assignment end/replacement and publication. Added explicit handling for user's rule: same subject may have multiple teachers in one section when their periods do not overlap.
- **Not approved yet:** global lock acquisition order and migration sequence. Existing writers still begin with different locks (assignment row, timetable entry row, period-set key, leave timeline/row). Must force both transaction orders in PostgreSQL before replacing V61/V63/V72/V94 locks.
- Updated [Timetable Versioning Schema Design](../product/TIMETABLE-VERSIONING-SCHEMA-DESIGN.md) section 30 and [Timetable Versioning Migration Proposal](../product/TIMETABLE-VERSIONING-MIGRATION-PROPOSAL.md) section 19. No SQL migration, API/UI code or DB object changed in this batch.
- Next: implement the forced concurrency matrix for legacy writer pairs and decide a single acquisition sequence. Timetable versioning DDL remains blocked until that proof. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Timetable V113 timezone guard: behavior tests and CI closure

- Expanded `staff_substitution_v113_calendar_integration_test.go` to dynamically choose a timezone whose local date differs from IST, then exercise actual active-cover UPDATE and substitute-slot reuse outcomes in both directions. A school-current cover must block edits even when IST considers it past; a school-past cover must not block edits even when IST considers it current.
- Fixed test fixture username and employee-code lengths after the first attempt exposed the 32-character username constraint. The earlier failed run is recorded as a fixture failure, not a pass.
- **Final exact code head:** `88ccd5f934c54fcc1ddc2bb3cf3cf4d244b62b92`.
- **Backend CI PASS:** [49451332168](https://github.com/TheSumitNain/school-management-system/actions/runs/49451332168) — migrations applied as disposable migration owner; restricted-runtime ACL and protected-object ownership checks passed; full Go tests including PostgreSQL integration passed; `go vet ./...` passed.
- **Frontend CI PASS:** [49451332019](https://github.com/TheSumitNain/school-management-system/actions/runs/49451332019) — TypeScript/Vite production build and all four Playwright shards passed.
- V113 date behavior is now verified. **Still open:** forced PostgreSQL lock-wait interleaving for direct SQL timetable-entry mutation versus repository substitution creation; do not call the global lock protocol proven. Cross-timing-set half-open interval identity and timetable versioning/publication DDL remain blocked pending that concurrency design/test matrix.
- No local/persistent DB or production role/credential changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Timetable V113 timezone guard implementation batch

- Pre-work check completed against current branch source: V60/V61/V63/V88/V101/V103/V111/V112, timetable/leave/assignment/substitution repositories, and existing timezone/concurrency integration tests.
- Added migration V113 to replace the V63 timetable-entry history/slot guard's fixed `Asia/Kolkata` date with `school_local_date` for the affected school, using the secured `lock_school_timezone_row` helper. Preserved the V63 history-protected DELETE rule, active current/future UPDATE conflict rule, active substitute slot-reuse predicate and existing V61 advisory-key format.
- Added V113 down migration restoring the V63 function body. No timetable or substitution data/FKs/snapshots/history are rewritten.
- Added `staff_substitution_v113_calendar_integration_test.go` to assert the installed guard/trigger and explicit date divergence for `Pacific/Kiritimati` vs `Pacific/Pago_Pago` at one fixed UTC instant.
- Code commits: migration up `3eb500eb`, migration down `035a73f7`, integration test `297ac6e0`. Current branch head at checkpoint: `297ac6e054264046564d3b552863f9e45a71f2a6`.
- Backend CI [49450042783](https://github.com/TheSumitNain/school-management-system/actions/runs/49450042783) and Frontend CI [49450042853](https://github.com/TheSumitNain/school-management-system/actions/runs/49450042853) were **in progress** at the checkpoint. Do not claim validation complete until results are reviewed.
- **Validation limits:** no local tests were run and V113 has not been applied to the user's local or persistent database. The new test checks function definition/trigger attachment and timezone helper boundary values; it does not yet prove active-cover UPDATE/slot-reuse outcomes or both directions of a concurrent lock-wait interleaving.
- **Next:** inspect exact-head Backend CI result/logs; then add behavior-level active-cover and slot-reuse coverage plus a bounded PostgreSQL lock-order test. Keep timetable versioning DDL blocked until the shared half-open interval resource protocol is separately proven. PR #8 remains OPEN + DRAFT; no merge/ready action taken.

---

## 2026-12-15 — Timetable lock audit: V63 tenant-calendar gap identified

- Continued the required pre-work check against V61, V63, V72, V93, V94, V101, V111 and V112 plus current timetable, leave, assignment and substitution repository write paths.
- **New confirmed gap:** the active V63 `guard_v60_timetable_substitution_history()` still uses `Asia/Kolkata` for current/future timetable-entry update and active substitute-slot reuse checks. V101, V111 and V112 do not replace this V63 function. Non-IST tenants can therefore get incorrect boundary decisions around local midnight.
- Repository write paths now commonly acquire the school timezone row before their application-level row/advisory locks. This is a shared prefix, not a complete global lock order. V61/V63/V94 still serialize by period ID and cannot detect clock-interval overlap across separate timing sets.
- **Next batch:** design a narrow additive migration to make the V63 guard use `school_local_date`, preserving DELETE/history rules and the existing advisory key. First prove trigger/tuple-lock ordering and add two-timezone PostgreSQL boundary + concurrency tests. Do not mix this fix with the future interval-lock redesign.
- Timetable versioning DDL remains blocked until the V63 consumer is reconciled and the shared half-open interval resource protocol is proven. No runtime code, migration or tests changed in this checkpoint.

---

## 2026-12-15 — Timetable continuation: pre-work source check and design status

- Checked branch `feature/academic-assignment-lifecycle` and PR #8 at exact head `99add3cc0c1d3140f39169b78e142e32ff86be1a`. PR #8 remains **OPEN + DRAFT**, base `work`; no merge/ready action taken.
- Exact-head CI already completed successfully: Backend [49211264217](https://github.com/TheSumitNain/school-management-system/actions/runs/49211264217) and Frontend [49211264235](https://github.com/TheSumitNain/school-management-system/actions/runs/49211264235). Do not rerun unchanged workflows.
- Read the product specification, V26 timetable migration, timetable repository/UI, existing versioning schema/migration design, concurrency audit, and current migration inventory (V1–V112) before selecting the next task.
- Corrected the timetable design record: Platform Admin timezone capture/resolution is already implemented (V95 nullable column, onboarding validation, existing-school resolution UI/API, and V111/V112 tenant-local substitution lifecycle guards). Legacy unresolved schools remain supported; no blanket timezone backfill is allowed.
- **Timberline status:** V26 recurring timetable foundation exists; version/timing-set/publication lifecycle is not implemented. No timetable versioning migration or runtime code was added in this checkpoint.
- **Next engineering gate:** complete the canonical date-resolved, half-open interval resource and lock-order contract across timetable mutations, substitutions, approved leave, assignment end/replacement and publication. Existing V61/V63/V72/V94 period-ID locking cannot by itself protect overlapping clock intervals across different timing sets.
- **Safety:** preserve V26 timetable IDs, substitution FKs/snapshots and history. Do not write versioning DDL or weaken legacy guards before the shared protocol and forced PostgreSQL interleaving tests are reviewed.
- This checkpoint is documentation-only; no local/persistent database, roles, secrets, migrations or application source changed. Detailed evidence: [Timetable Versioning Schema Design](../product/TIMETABLE-VERSIONING-SCHEMA-DESIGN.md), section 27.

---

## 2026-12-14 — Exact current PR-head CI and release-gate checkpoint

- PR #8 / branch head `2ba3e778ec04ba89b35371f893de612aaa102896` (base `work`), **OPEN + DRAFT**. Frontend and Backend PR workflows both completed successfully on this exact head.
- Frontend PR CI [49206665363](https://github.com/TheSumitNain/school-management-system/actions/runs/49206665363): **SUCCESS** — TypeScript/Vite production build and Playwright shards 1/4, 2/4, 3/4 and 4/4 all passed.
- Backend PR CI [49206665376](https://github.com/TheSumitNain/school-management-system/actions/runs/49206665376): **SUCCESS** — Go/PostgreSQL integration, disposable migration-owner/runtime-role separation, full migration chain, restricted-runtime privilege audit, protected-object ownership checks and `go vet` all passed.
- Updated the Staff Substitution current-status ledger and page completion specification with exact current-head evidence. This documentation batch does not alter application, E2E, API, migration or database source.
- **DONE:** exact current PR-head automated frontend/backend CI and all four Playwright shards. Do not rerun unchanged passing workflows.
- **OPEN / PENDING:** authenticated School Admin live workflow acceptance and actual desktop/mobile Light/Dark visual acceptance; execute the existing run sheet only in an authenticated approved school environment and record observed evidence.
- **BLOCKED / NOT APPROVED:** production DB-role provisioning and deployment-equivalent restricted-runtime proof until the deployment owner supplies the actual provisioning artifact/procedure and it is reviewed/tested. Disposable CI roles are not production approval.
- **RUNNING:** no active workflow or implementation process was observed at this checkpoint.
- PR #8 remains **OPEN + DRAFT**. Persistent `school_management`, local DB roles/migrations, production grants, secrets and settings remain untouched.

---

## 2026-12-14 — Manual acceptance run sheet and documentation checkpoint

- Latest application/test head with verified automated checks: `714b7716a7212030b030a541926ffd9ed819cbe0`; frontend PR CI [49202191997](https://github.com/TheSumitNain/school-management-system/actions/runs/49202191997) **SUCCESS** (build + all four Playwright shards), backend PR CI [49202192052](https://github.com/TheSumitNain/school-management-system/actions/runs/49202192052) **SUCCESS** (Go/PostgreSQL integration, disposable restricted-role provisioning/audit, protected-object ownership checks and vet).
- Follow-up commits are documentation-only: current-status ledger now contains an actionable authenticated School Admin workflow + desktop/mobile Light/Dark acceptance run sheet; the Staff Substitution completion specification's top CI evidence block now points to the 14 Dec exact tested application/test head.
- Latest PR/branch head before this status-only update: `4efa99d944733e24826063004e05c3d044474a26`. No application, E2E, API, migration or database source changed in this documentation batch.
- **DONE:** acceptance run sheet documented in the existing authoritative status ledger; stale completion-spec CI header refreshed.
- **OPEN / PENDING:** perform the run sheet in an authenticated approved school environment and record real outcomes. Do not mark items complete from mocked CI.
- **BLOCKED / NOT APPROVED:** production DB-role provisioning and deployment-equivalent restricted-runtime proof until the deployment owner provides the actual provisioning artifact/procedure and explicit review.
- PR #8 remains **OPEN + DRAFT**. Persistent `school_management`, local DB roles/migrations, production grants, secrets and settings remain untouched.

---

## 2026-12-14 — Latest PR-head CI and release-gate reconciliation

- Verified PR #8 / branch head `714b7716a7212030b030a541926ffd9ed819cbe0`.
- Frontend PR CI [49202191997](https://github.com/TheSumitNain/school-management-system/actions/runs/49202191997): **SUCCESS**. TypeScript/Vite production build and Playwright shards 1/4, 2/4, 3/4 and 4/4 all passed.
- Backend PR CI [49202192052](https://github.com/TheSumitNain/school-management-system/actions/runs/49202192052): **SUCCESS**. Disposable migration-owner/runtime-role provisioning, migration chain, restricted-runtime privilege audit, protected-object ownership assertions, Go/PostgreSQL integration tests and `go vet` all passed.
- The frontend failure on prior docs head `954cc825` was isolated to the Teacher Assignments class-in-charge E2E autocomplete reopening after a rejected validation submit. Test-only correction `714b7716` explicitly reopens the field before selecting the eligible teacher; current-head CI confirms the correction. No Staff Substitution runtime change was made.
- **DONE:** latest exact-head automated frontend/backend CI and all Playwright shards. Do not rerun unchanged passing workflows.
- **OPEN / PENDING:** authenticated School Admin live workflow acceptance and actual desktop/mobile Light/Dark visual acceptance. These require a real authenticated school environment and recorded evidence; CI is not a substitute.
- **BLOCKED / NOT APPROVED:** production DB-role provisioning and deployment-equivalent restricted-runtime proof pending the deployment owner's actual provisioning artifact/procedure and explicit review. Disposable CI roles do not approve production provisioning.
- PR #8 remains **OPEN + DRAFT**, base `work`; do not merge or mark ready. Persistent `school_management`, local DB roles/migrations, production grants, secrets and settings remain untouched.

---

## 2026-12-14 — Latest exact PR-head CI refresh

- PR #8 / branch head at verification: `03f04c4a655ee553ba64f592f6edb8bb07ea2fac`; this is the current checkpoint before this documentation-only status update.
- Backend PR CI [49200863474](https://github.com/TheSumitNain/school-management-system/actions/runs/49200863474): **SUCCESS** on that exact head.
- Frontend PR CI [49200863475](https://github.com/TheSumitNain/school-management-system/actions/runs/49200863475): **SUCCESS** on that exact head, including the configured frontend build and browser test workflow.
- Automated exact-head CI is **DONE**; do not rerun unchanged passing workflows.
- **OPEN:** authenticated School Admin live workflow acceptance and actual desktop/mobile Light/Dark visual acceptance; record evidence only after these are performed in an authenticated school environment.
- **BLOCKED / NOT APPROVED:** production DB-role provisioning and deployment-equivalent restricted-runtime proof pending deployment-owner provisioning artifact/procedure and explicit review. Disposable CI roles do not establish production approval.
- PR #8 remains **OPEN + DRAFT**, base `work`; do not merge or mark ready. Persistent `school_management`, local DB roles/migrations, production grants, secrets and settings remain untouched.

---

## 2026-12-14 — Latest exact PR-head CI verified

- PR #8 head at verification: `00784a697dc8b72ca188d96fd7b2871e08851f64`.
- Backend PR CI [49199783970](https://github.com/TheSumitNain/school-management-system/actions/runs/49199783970): **SUCCESS** — migration-owner/runtime-role separation, complete migration chain, restricted-runtime privilege audit, protected-object ownership checks, Go/PostgreSQL integration tests and `go vet`.
- Frontend PR CI [49199783955](https://github.com/TheSumitNain/school-management-system/actions/runs/49199783955): **SUCCESS** — TypeScript/Vite production build and all four Playwright shards.
- Exact-head automated CI is DONE. Do not rerun unchanged passing workflows. This entry supersedes the older `d403f41c...` exact-head reference.
- **OPEN:** authenticated School Admin live acceptance and actual desktop/mobile Light/Dark visual acceptance; evidence must be recorded after these are performed in an authenticated school environment.
- **BLOCKED / NOT APPROVED:** production DB-role provisioning and deployment-equivalent restricted-runtime proof pending deployment-owner provisioning artifact/procedure and approval. Disposable CI roles do not establish production approval.
- PR #8 remains **OPEN + DRAFT**, base `work`; do not merge or mark ready. Persistent `school_management`, local DB roles/migrations, production grants, secrets and settings remain untouched.

---

## 2026-12-14 — Exact PR-head CI completed successfully

- Verified branch / PR #8 head `d403f41c970e5468fd0af9fb28a4729a874312d4`; this is documentation-only beyond the already validated application/test checkpoint.
- Backend PR CI [49197903945](https://github.com/TheSumitNain/school-management-system/actions/runs/49197903945): **SUCCESS**. Disposable migration-owner/runtime-role provisioning, role separation, complete migration chain, restricted-runtime privilege audit, protected-object ownership assertions, full Go/PostgreSQL integration tests and `go vet` all completed successfully.
- Frontend PR CI [49197903948](https://github.com/TheSumitNain/school-management-system/actions/runs/49197903948): **SUCCESS**. TypeScript/Vite production build and Playwright shards 1/4, 2/4, 3/4 and 4/4 all completed successfully.
- This closes the exact current PR-head automated CI gate. Do not rerun unchanged passing workflows.
- **DONE:** corrected application/test checkpoint CI and exact current PR-head backend/frontend CI.
- **OPEN:** authenticated School Admin live acceptance and actual desktop/mobile Light/Dark visual acceptance. These require a real authenticated school environment and recorded results; CI does not substitute for them.
- **BLOCKED / NOT APPROVED:** production DB-role provisioning and deployment-equivalent restricted-runtime proof remain dependent on the deployment owner's actual provisioning artifact/procedure and approval. Disposable CI roles are not production approval.
- PR #8 remains **OPEN + DRAFT**, base `work`; do not merge or mark ready. No persistent `school_management` database, local DB roles/migrations, production grants, secrets or settings were changed.

---

## 2026-12-14 — Current-head Staff Substitution CI reconciliation

- At reconciliation start, branch / PR #8 head was `9155ab27fd7f7f3fd689140bfa9588ecc2da2617`; the corrected application/test checkpoint remains `e57c82d61fc4c6915f87147699f29fd17145fdec`. This status update itself is documentation-only and does not change application or test inputs.
- Frontend CI [49196617741](https://github.com/TheSumitNain/school-management-system/actions/runs/49196617741): **SUCCESS** — TypeScript/Vite production build and all four Playwright shards passed.
- Backend PR CI [49196617724](https://github.com/TheSumitNain/school-management-system/actions/runs/49196617724) and backend push CI [49196582037](https://github.com/TheSumitNain/school-management-system/actions/runs/49196582037): **SUCCESS** — disposable migration-owner/runtime-role provisioning, migration chain, restricted-runtime privilege audit, protected-object ownership assertions, Go/PostgreSQL integration tests and `go vet` passed.
- This supersedes the older 14 Dec modal-CI-pending/cancelled notes above. Do not rerun unchanged passing CI or repeat Staff Substitution implementation/tests without a new defect.
- **DONE:** Staff Substitution modal theme/viewport E2E correction and complete branch browser/build + backend CI gates. The `.app-modal-content` scroll-owner assertion matches the shared modal CSS contract.
- **PENDING / OPEN:** authenticated School Admin live workflow acceptance and actual desktop/mobile Light/Dark visual acceptance. These require an authenticated school environment and must be recorded only after performed.
- **BLOCKED / NOT APPROVED:** production DB-role provisioning and deployment-equivalent restricted-runtime proof remain dependent on deployment-owner provisioning evidence and approval. CI disposable roles are not production approval.
- PR #8 remains **OPEN + DRAFT**, base `work`; do not merge or mark ready. Persistent `school_management`, local DB roles/migrations, production grants, secrets and settings remain untouched.
- **Next actionable item:** complete the authenticated School Admin acceptance and capture the desktop/mobile Light/Dark visual evidence; keep production DB work blocked until the deployment owner supplies the required evidence. No percentage is inferred from CI status.

---
## 2026-12-14 — Staff Substitution modal theme × viewport regression coverage

- Added automated acceptance to the existing `frontend/e2e/staff-substitution-responsive.spec.ts` for the Assign substitute modal in both Light and Dark theme token modes at 320, 390, 768, 1024 and 1440px.
- The new assertions cover modal viewport bounds, horizontal fit, modal-owned vertical scrolling, reason-field/modal surface parity, visible Cancel/Assign actions and document-level horizontal overflow. Existing populated-history responsive/landscape checks are retained unchanged.
- Code/test commit: `c2e0d2ace1875abb86ca0ec22d39ba5b91298467`. No runtime/API/backend/migration/DB change. Persistent databases remain untouched.
- CI started for this exact commit: backend runs [49195511504](https://github.com/TheSumitNain/school-management-system/actions/runs/49195511504) and a duplicate [49195517139](https://github.com/TheSumitNain/school-management-system/actions/runs/49195517139) are in progress at disposable PostgreSQL setup. Frontend check is not yet visible for this exact commit; do not claim the new theme/viewport assertions pass until the Playwright job completes.
- Next: inspect the existing exact-head workflow results (do not start duplicate runs), fix only a reproduced failure, then update the substitution current-status gate. Authenticated School Admin live acceptance remains OPEN; production DB-role provisioning remains BLOCKED pending deployment-owner evidence. PR #8 remains OPEN + DRAFT.

## 2026-12-14 — Staff Substitution modal CI result review

- Reviewed the exact runs recorded in the 2026-12-13 modal checkpoint. Frontend [49123475159](https://github.com/TheSumitNain/school-management-system/actions/runs/49123475159) concluded **CANCELLED**: TypeScript/Vite production build completed successfully, but Chromium installation was cancelled and Playwright was skipped. This run is not browser-suite verification.
- Backend [49123475188](https://github.com/TheSumitNain/school-management-system/actions/runs/49123475188) and duplicate [49123471277](https://github.com/TheSumitNain/school-management-system/actions/runs/49123471277) both concluded **CANCELLED** during Go/PostgreSQL integration tests. Migrations, disposable owner/runtime-role separation, read-only privilege-audit SQL validation and protected-object ownership assertions completed successfully; Go tests were cancelled and `go vet` was skipped. Neither run is a backend pass.
- The frontend run produced no failure artifact. No new CI run was started and no already-passing tests were repeated.
- **Next pending acceptance:** verify the Assign substitute modal at desktop and mobile widths in both Light and Dark themes, including scroll ownership, action visibility, textarea surface parity and absence of horizontal overflow. Automated browser verification remains pending because the recorded frontend run was cancelled. No API, backend, migration or database change was made; persistent databases remain untouched. PR #8 remains OPEN + DRAFT.

## 2026-12-13 — Staff Substitution Assign modal and global UI adoption

- User explicitly requested the Staff Substitution **Assign substitute** form be presented in a modal, applying the already-defined global UI rules at the same time.
- Converted the inline form to a shared `Modal` workflow with a **New substitution** page action. Replacing an existing cover opens the same modal automatically. Successful assignment closes it; validation and server errors remain in-context; pending mutations prevent accidental dismissal.
- Reused the documented UI contract rather than inventing a local dialog: shared Modal shell and scroll ownership, shared form tokens/FieldLabel, shared Select/DatePicker, `--color-surface` control surfaces, shared modal action row, responsive wrapping and horizontal-overflow protection.
- Added modal-entry coverage to six substitution Playwright scenarios and explicit assertions for modal visibility, textarea/modal surface parity and horizontal overflow.
- CI for this exact head was still running: Frontend [49123475159](https://github.com/TheSumitNain/school-management-system/actions/runs/49123475159); Backend [49123475188](https://github.com/TheSumitNain/school-management-system/actions/runs/49123475188) and duplicate [49123471277](https://github.com/TheSumitNain/school-management-system/actions/runs/49123471277). Do not claim pass until completed. Intermediate runs cancelled after subsequent pushes are not verification.
- Remaining for this UI batch: review completed CI, then verify desktop/mobile and Light/Dark modal behaviour. No backend/API/database/migration changes. PR #8 remains OPEN + DRAFT; persistent DBs untouched.

## 2026-12-13 — Frontend E2E pending-badge token correction / CI checkpoint

- On code head `58d4ad194a2804c7d716f435ed6157a0baec6442`, backend CI [49121736881](https://github.com/TheSumitNain/school-management-system/actions/runs/49121736881) passed; frontend CI [49121736946](https://github.com/TheSumitNain/school-management-system/actions/runs/49121736946) completed with **248 passed / 1 failed**. Design-token check and TypeScript/Vite production build passed.
- The sole failure was `staff profile creates education, certification and experience records` at `expectTokenTextColor` (test line 2857), on both initial attempt and retry. The pending badge is explicitly styled with `color: var(--color-warning)` in `StaffWorkspace.profile-shared.css` (rule `.staff-record-status.is-pending`); the E2E incorrectly expected `--color-text-muted`. This was a test expectation mismatch, not a runtime defect.
- Corrected the helper's allowed token and the pending badge assertion to use `--color-warning`. Code commit: `82ceacbb4bd1b33d13b0ce5b8f9b537807b37eec` (`test: assert pending record badge warning token`).
- Fresh CI for the corrected code head is running: Frontend [49122792478](https://github.com/TheSumitNain/school-management-system/actions/runs/49122792478); Backend runs [49122792508](https://github.com/TheSumitNain/school-management-system/actions/runs/49122792508) and [49122789336](https://github.com/TheSumitNain/school-management-system/actions/runs/49122789336). Do not claim the corrected E2E passes until the frontend run completes.
- Staff Substitution has no failure in the completed Playwright run; its visible scenarios (including uncovered-history filters, directory search, pagination recovery, date-range filtering, CSV cancellation and export locking) passed. No substitution runtime/test source changed in this batch.
- PR #8 remains OPEN + DRAFT. Persistent `school_management` and local DB roles/migrations remain untouched. Production role provisioning remains BLOCKED pending deployment-owner evidence; authenticated School Admin live acceptance remains OPEN.

---

## 2026-12-09 — Executable runtime DB privilege audit

- Added `backend/scripts/audit_runtime_db_privileges.sql`, a read-only psql catalog report for runtime role flags/memberships, schema/table/sequence/routine privileges, ownership, trigger function execution context, RLS policies and default ACLs.
- Added [Runtime PostgreSQL Privilege Audit Supplement 24](../product/SCHOOL-TIMEZONE-RUNTIME-PRIVILEGE-AUDIT-SUPPLEMENT-24.md) and linked it from timezone rollout design.
- Corrected trigger ACL interpretation: PostgreSQL checks trigger-function EXECUTE when creating a trigger, not every time an existing trigger fires. Invoker-context trigger SQL still requires the invoking role's underlying table privileges.
- The script is not a grant generator and has not yet been executed against an ephemeral restricted-role PostgreSQL instance. No production/persistent DB touched; no role, grant, migration, app code or CI configuration changed.
- Latest CI for prior code head `ab2c2a55`: Backend migrations passed, but PostgreSQL integration tests were cancelled and go vet was skipped; Frontend TypeScript/Vite build passed, but Playwright was cancelled. Both workflows concluded cancelled, so this is not a complete CI pass. The new script/docs commits are after that CI checkpoint.
- Commits: `17363bf1` (audit script), `1874a359` (trigger ACL interpretation fix), `4b14ab1d` (Supplement 24), `e06530ec` (rollout design).
- Continue: execute the audit in disposable PostgreSQL under a non-superuser role, then codify expected/forbidden privilege assertions in CI. Keep deployment-owner confirmation as a prerequisite for production role changes.

## 2026-12-09 — Timezone trigger execution-privilege audit

- Inspected V60, V96–V102 and the audit-event policy in V4. Most timezone date helpers/guards are invoker-context functions: runtime needs the exact SELECT/row-lock/helper/domain privileges used by their SQL.
- V60 `grant_staff_substitution_permissions()` is a SECURITY DEFINER exception with fixed `search_path=pg_catalog,public` and explicit PUBLIC EXECUTE revocation; its owner/ACL/trigger relationship must be retained and tested.
- V4 already documents audit_events application access as INSERT/SELECT only, with UPDATE/DELETE/TRUNCATE denied and ownership separate.
- Added [Timezone Trigger Privilege Inventory Supplement 23](../product/SCHOOL-TIMEZONE-TRIGGER-PRIVILEGE-INVENTORY-SUPPLEMENT-23.md) and updated rollout design.
- **No grants, ownership, function security modes, triggers, runtime code or CI credentials changed.** This is not yet a complete grant matrix.
- CI for code head `9fae1d9` was cancelled after subsequent documentation commits: frontend build completed successfully, but Playwright was cancelled; backend migrations completed successfully, but Go integration tests were cancelled and vet skipped. Documentation paths are excluded from CI. Do not claim a complete CI pass.
- Latest docs commits: `44a648c9` (Supplement 23), `f2e463d5` (rollout design); status update pending.
- Next: build the full table/sequence/view/function ACL inventory from all migrations and repository SQL, then prepare disposable-PostgreSQL role proof. Do not touch persistent DBs.

## 2026-12-09 — School timezone DB identity / privilege separation audit

- Confirmed repository currently has one `DB_USER` / `DB_PASSWORD` pair shared by API, migration runner and operational commands (`bootstrap-platform-admin`, `dbstatus`, `devseed`, `guardianaudit`, `lgdvalidate`, `recover-platform-admin-password`).
- Backend CI provisions PostgreSQL as `postgres` and runs both migrations and Go/PostgreSQL integration tests using that superuser. This verifies schema/application behavior under CI's privileged identity, not runtime least privilege.
- No checked-in production deployment manifest or production grant definition was found in the inspected tree. Production role configuration remains unknown; do not infer it from CI or local .env examples.
- Added [Timezone Database Role Separation Supplement 22](../product/SCHOOL-TIMEZONE-DATABASE-ROLE-SEPARATION-SUPPLEMENT-22.md) and updated [timezone rollout design](../product/SCHOOL-TIMEZONE-ROLLOUT-DESIGN.md).
- Proposed boundaries: non-login object owner, controlled migrator, least-privilege API runtime, read-only operational identity, and explicit development-only credentials. CI should provision with setup-only credentials, migrate as migrator, then run integration tests as a runtime-equivalent non-superuser with negative DDL/ownership assertions.
- **No code, migration, grant, credential, or CI behavior changed.** Deployment-owner confirmation of hosting, migration execution, operational access, connection pooling and backup/restore is required before implementation.
- No local tests run. Documentation-only changes are excluded by both CI workflows' path filters; previous code-checkpoint CI must not be treated as verification of these documents or future privilege separation.
- Latest commits: `c265b564` (Supplement 22), `5339daa6` (rollout design), status update pending.
- Continue: map exact table/sequence/function grants required by repository SQL and trigger call paths, then prepare an ephemeral PostgreSQL restricted-role proof without touching persistent databases.

## 2026-11-30 — Staff Attendance specific leave marking and immutable catalogue

- Continued the one-page focus on Staff Attendance. The existing Daily Register already contains the agreed per-staff Leave picker: CL/SL/EL first, See More for the remaining system list, Full Day default, optional Half Day; backend records the leave type code and duration; Monthly Summary renders the status as L.
- Confirmed the manual status model: P, A, HD and L. Bulk top-level actions remain Present/Absent only. Historical Late records remain readable/filterable, but new Mark/Update/homogeneous-bulk/mixed-bulk writes now reject Late.
- Hardened the centrally maintained leave catalogue: school-facing permission resolution ignores stale staff.leave.manage_types grants, and the school permission catalogue no longer offers that permission. Attendance and Leave Requests now receive only the ten fixed system codes in canonical order/names; legacy custom types are hidden from new selections, and old renamed/deactivated system rows still appear with canonical names. New leave requests accept only fixed system codes. Attendance-only roles can read the catalogue with staff.attendance.read without needing staff.leave.read; Leave Requests still require staff.leave.read. School users cannot add, rename, deactivate or delete types.
- Added service and repository tests for rejecting new Late writes while preserving historical Late reads, and extended the Leave popup Playwright scenario to assert only Present/Absent/Half Day are offered as individual attendance statuses.
- Updated the Attendance backend contract, product roadmap and access matrix. No schema migration or persistent school database change. Approved Leave Request decisions remain informational; this batch does not silently create/overwrite attendance rows. Payroll/Paid-Unpaid calculation remains separate and deferred.
- Code commits: 311266cb, b08a8abb, f4a094d1, 2ce93fb6, 063476f5, 6f244d90, 77835ba9, 60c56bd4, 57d42934, 8aa89522, 57f6a8f0, 2f3d2ce5, 1d2b8604, c7194165, ed980b82, abc58ca7, 90930813, 234f8908, aaef2214, 4eaba55c, 907ee11e on work. Documentation commits: 4beff062, 07910611, e14e6f53, 4b39e73b, 4f7bcc11, 4b4ba2ef, afe30dd5, plus this status update. main remains untouched.
- **Verification pending:** no CI status checks/workflow runs were visible for the latest code commit when inspected. Do not claim this batch passes or Daily Attendance is 100%. User must pull and run full backend tests/vet, frontend design-token/typecheck/build, Staff Attendance Playwright and responsive Playwright; then manually verify the Leave popup, Full/Half duration persistence, L in Monthly Summary, legacy Late read-only behaviour and read-only leave catalogue permissions.

---

## 2026-11-29 — Staff Attendance individual action and recoverable draft batch

- User's local run on 2cac4abc: full Go suite and go vet ./... passed; frontend design-token/typecheck and production build passed; Staff Attendance Playwright 7/8 passed and responsive 1/1 was not reached because the chained command stopped at one Playwright timeout.
- The one failing E2E timed out waiting for the one-person batch label while the search filter was still transitioning; the test now waits for the filtered roster. This was a UI test synchronization timeout, not a reported backend write failure.
- On work, added an explicit per-row Mark action for one employee, a Reset control beside the P/A/L/HD default controls, compact Submit button with accessible count label, and row-action disabling while a batch is pending.
- Batch confirmation already includes exact unmarked employee count and status breakdown; retained and documented.
- Draft status/remarks now persist in localStorage scoped by the signed-in principal identity. Failed submissions retain drafts; successful single/update/batch writes clear only their matching drafts. Reset clears visible unmarked drafts for the selected date without changing saved records.
- Playwright now exercises direct individual marking and waits for the filtered result before acting. Docs updated in docs/backend/STAFF-ATTENDANCE.md.
- Latest code/docs commits: 8b71a502, 29989d10, 6cd88249, 71f7a53b, 960437b5, 9b6770ee, 14bdc3d1 on work. CI status has not yet reported checks for the latest commit; do not claim this batch passes or Attendance is 100%.
- No migration or persistent school database change. main remains untouched.
- Next: user pulls latest work, runs backend tests/vet, frontend typecheck/build, Staff Attendance E2E and responsive E2E. If those pass, manually verify one-person Mark, multi-staff mixed batch, Reset, and failed-submit recovery across refresh; then close Attendance only after manual acceptance.

---

## 2026-11-28 — Qualifications & Experience credential verification implementation in progress

- Continue the current one-page focus: Staff Profile → Qualifications & Experience. Do not switch to another Staff tab until this workflow is verified.
- Implemented on `work`: V074 adds non-delegable `staff.credentials.verify`, backfills existing School Admin system roles and provisions future schools; runtime allowlist updated.
- Implemented backend: qualification/certification Verify/Reject service, handlers and routes; active School Admin + live permission + same-school staff/record checks; rejection reason validation; verifier/time/note metadata; transactional audit events.
- Factual edits reset verification to Pending and clear reviewer metadata only when values change; no-op edits preserve the decision. Employment history remains self-reported.
- Implemented frontend: API/query mutations, permission-gated Verify/Reject controls, rejection reason form, status/reviewer/time, and History & Activity labels. UI explicitly says no supporting document was uploaded or reviewed.
- Added/updated service validation tests, handler availability/nil-result tests, repository PostgreSQL integration scenarios for verify/reject metadata, same-value preservation, factual-edit reset, cross-school denial and audit-failure rollback, plus runtime permission allowlist test.
- Documentation updated: roadmap, backend contract, permission dictionary and access matrix (ACCESS-22). Document upload remains deferred/excluded; no delete/archive behaviour added.
- Latest implementation code checkpoint: `3211eb7273db3a9d22c38c112afe6bd76df2bf48` on `work`; docs commits follow. `main` remains untouched.
- **CI results:** Backend CI [46157756067](https://github.com/TheSumitNain/school-management-system/actions/runs/46157756067) **PASS** on code checkpoint `3211eb7273db3a9d22c38c112afe6bd76df2bf48` (migration chain, full Go tests including PostgreSQL integration, and `go vet`). Frontend CI [46157304037](https://github.com/TheSumitNain/school-management-system/actions/runs/46157304037) **SUCCESS** (TypeScript, design-token check, Vite production build, 200 Playwright tests: 198 passed and 2 flaky tests passed on retry). Both credential verification Playwright tests passed. The two flaky cases are one Academic Structure timing test and one Staff Reports navigation-selector test; neither is in the Qualifications & Experience workflow. No local Windows test output or authenticated manual acceptance yet; do not mark this tab complete or claim 100%.
- **Next:** user pulls `work`, applies V74 to the local app and test databases, then runs local Backend Go + PostgreSQL integration + vet; Frontend typecheck + build; focused Staff Management Playwright; responsive workspace tests; and authenticated School Admin/no-verification-permission checks on desktop/tablet/mobile. Only then decide whether Qualifications & Experience can be closed.
- Keep one batched local command for the user after source review is complete. Preserve local uncommitted changes; never reset the user's checkout.

---

## Mandatory continuation protocol for future chats

1. Before any Staff Management work, read this file's latest dated entry, docs/product/STAFF-MANAGEMENT-ACCESS-MATRIX.md and docs/product/STAFF-MANAGEMENT-ROADMAP.md.
2. Continue from the latest explicit “Next” action. Do not restart the general audit or switch to a different module unless the user asks.
3. Work in batches, keep moving through the planned sequence without asking the user to approve every small step. Ask only when a genuine product-policy choice cannot be safely inferred.
4. Complete one page/workflow at a time. For each batch: inspect existing code → document actual visibility/permissions → implement the agreed fix → add backend + UI regression tests → verify CI → give one exact Windows command for local confirmation.
5. Update the access matrix, roadmap and this status file at the end of every meaningful batch. Record actual commit SHA, tests run and tests pending. Do not claim a test passed unless its output/CI result is visible.
6. Do not call a page 100% until role-wise manual acceptance, responsive UI, backend authorization, database behaviour, error/edge cases and automated tests are verified. Separate “automated pass” from “manual acceptance pending”.
7. Use work branch only; never touch main. Preserve uncommitted local files; do not reset, delete or revert package-lock/test-results without explicit review.
8. Document upload remains deferred and excluded from Staff Management completion percentage.

---

## 2026-11-28 — Account & Access responsive UX batch implemented; verification pending

- Implemented a permission-aware three-dot action menu for Staff Directory rows on mobile (up to 520px). The menu is rendered in a body portal to avoid clipping by the horizontally scrollable table, closes on outside click/Escape/viewport changes, and only includes actions allowed by the current user's permissions and target account state. Desktop row actions remain unchanged.
- Updated the shared workspace sidebar breakpoint from 740px to 900px: at 900px and below it becomes a hamburger-controlled drawer; above 900px the fixed sidebar remains visible. The separate Dashboard content-stacking breakpoint remains 740px.
- Fixed the Account & Access override form so the Effect selector is disabled whenever no Platform Admin individual-override delegation is available; Save remains disabled as before.
- Added Playwright coverage for the mobile action menu and permitted menu items, the no-delegation Effect/Save disabled state, and sidebar behaviour at 768px, 900px and 901px.
- Current code checkpoint before this documentation commit: `613016782d95b32516511963f774fac2efcb11f8` on `work`.
- Follow-up polish in code commit `613016782d95b32516511963f774fac2efcb11f8`: explicitly hide the three-dot trigger above 520px, and extend the Playwright test to assert desktop-hidden/mobile-visible behaviour.
 Frontend CI [46146670940](https://github.com/TheSumitNain/school-management-system/actions/runs/46146670940) and Backend CI [46146671047](https://github.com/TheSumitNain/school-management-system/actions/runs/46146671047) were pending when checked; earlier intermediate runs were cancelled by subsequent commits. No local Windows verification has been run for this batch.
- Manual acceptance already observed: mobile modal opens from the bottom and tablet modal remains centred. The new mobile row menu and 768px/900px sidebar behaviour still need local verification after pulling.
- Account & Access remains open. Teacher eligibility, role assign/remove confirmation, and audit-history entries passed the user's manual checks. Effect selector issue is addressed in code but awaits Playwright/CI/local confirmation. Do not declare the page 100% or move to another Staff page until the new responsive checks and remaining role-wise acceptance pass.
- `main` remains untouched. Staff document upload remains deferred and excluded from completion percentage.

---

## 2026-11-28 — Teacher and Non-teaching experience gaps added to the access map

- Added ACCESS-18/19: Teacher currently has a generic Dashboard, My Workload, Students, Attendance and Timetable; homework.read/notices.read are not surfaced by navigation; no self-profile or self-service leave workflow exists. Non-teaching accounts receive no default role and only shared Dashboard/Settings until a custom role is assigned.
- Added ACCESS-20: Staff Directory table shows Employment status but not Login status; login filter and profile Overview expose the latter. Disable uses users.disable; enable uses users.update and requires complete profile + Active employment; employment Inactive revokes login sessions, and reactivation does not automatically re-enable login.
- Role & permission control map records exact screens and gates: Platform Admin delegation; School Admin Roles & permissions; Staff Profile → Account & Access for role assignment and ALLOW/DENY overrides. Role creation/assignment/override mutation capabilities remain non-delegable under current policy.
- Backend CI is green for the latest backend code checkpoint. Frontend production build/typecheck is green; Playwright browser acceptance suite is still running. Local Windows verification remains pending.
- Continue from docs/product/STAFF-MANAGEMENT-ACCESS-MATRIX.md. Keep document upload deferred/excluded; keep main untouched.

---

## 2026-11-28 — Staff access matrix and role-specific UX implementation in progress

- Canonical continuation document: docs/product/STAFF-MANAGEMENT-ACCESS-MATRIX.md. Start every future chat by reading this file and this status entry; continue on work only, never main.
- Batch 1 audit has mapped shared navigation, Staff workspace tabs, profile tabs, default role bundles, Platform Admin delegation, School Admin custom roles, staff role assignments, ALLOW/DENY overrides, and employment-vs-login lifecycle.
- Default system bundles confirmed: School Admin 63 permissions; Teacher 7 permissions. Non-teaching accounts receive no default Teacher role. New Teaching staff receive Teacher role during account creation; existing accounts are not backfilled.
- ACCESS-11 code implemented: V73 DB guard + repository validation + API 422 + effective-permission suppression for legacy mismatches + UI filter. Changing away from Teaching requires revoking Teacher role first in Account & Access; profile update returns 409 with the exact route. No existing role rows are silently rewritten.
- ACCESS-12 code implemented: timetable-only users now see My Workload navigation/page, personal-only workload summary/export labels, and no staff search/employment filters. School Admin retains school-wide report.
- Staff create/edit forms now explain the automatic Teacher role on new Teaching staff and the manual role workflow when editing staff type.
- Regression tests added for role eligibility, legacy permission suppression, profile conversion prerequisite, non-teaching role picker, and teacher-only workload view. Old PostgreSQL test fixtures were updated to create Teaching profiles before Teacher role assignment.
- CI history: initial Backend CI failed on fixture assumptions and a legacy assertion; those were corrected. The next run was pending/in progress at latest code commit a73f16c2c750fae9d18f2601e0f6766c553f8fd1. Frontend CI for role/workload changes was also pending/in progress. No local Windows tests have been run in this turn; do not mark the batch complete until both CI workflows and user local verification pass.
- Latest code branch head at this checkpoint: a73f16c2c750fae9d18f2601e0f6766c553f8fd1. Documentation update itself will create a newer docs-only commit.
- Next: get Backend + Frontend CI green; run local full backend tests/vet, frontend typecheck/build and focused Playwright; then continue Account & Access and permission lifecycle audit. Document upload stays deferred/excluded.

---

## 2026-11-28 — Teacher-role eligibility guard implementation

- ACCESS-11 implementation is on work: V73 database triggers, repository pre-check, API 422, effective-permission filter for legacy inconsistent rows, Account & Access UI filtering, PostgreSQL integration test and Playwright test.
- Rule: Teacher role requires active login + Teaching staff type + Active employment. Revoke Teacher role in Account & Access before changing a profile away from Teaching. No existing role assignment is silently removed.
- CI was pending for both Backend and Frontend at commit d38e4e23996a99ab98a86462e8cb2a8a7967bd29. Local tests not yet run. Do not mark as complete until CI and focused local verification pass.
- Continue using docs/product/STAFF-MANAGEMENT-ACCESS-MATRIX.md as the canonical handoff in future chats.

---

## 2026-11-28 — Staff Management role/page audit completed

- Exact Staff workspace tab predicates and default role bundles are now recorded in [STAFF-MANAGEMENT-ACCESS-MATRIX.md](../product/STAFF-MANAGEMENT-ACCESS-MATRIX.md).
- Default roles: School Admin 63 permission keys after V58/V59/V60 additions; Teacher exactly 7 permission keys. New Teaching staff get Teacher role; Non-teaching staff do not get Teacher role by default; existing accounts are not auto-backfilled.
- Identified P0 gap ACCESS-11: manual Teacher role assignment does not enforce target active Teaching profile. Next batch is to fix UI + repository + database guard and add regression tests.
- Other documented findings: non-delegable Staff operational permissions; Teacher sees Staff navigation because timetable.read and lands on Workload Report; Account & Access profile tab remains visible with partial-access messages; employment status and login status are separate.
- No application code changed in this audit checkpoint. No test run is claimed for documentation-only commits.
- Continue on work only; main untouched. Document upload is deferred and excluded.
- Latest documentation commit after this status update is recorded in the branch history.

---

## 2026-11-28 — Staff Management access audit baseline

- Canonical continuation document: [Staff Management Access Matrix](../product/STAFF-MANAGEMENT-ACCESS-MATRIX.md). Use it at the start of every new chat before continuing implementation.
- Batch 1 has documented confirmed navigation gates and current control locations, including Platform Admin permission delegation, School Admin custom roles, staff-level role/override management, employment status and login account status.
- Audit is in progress: exact Staff tab predicates, seeded role bundles, role-specific login/navigation, account lifecycle and backend/UI authorization alignment remain to be verified. No blanket Staff Management completion claim is made.
- Continue on `work` only; do not touch `main`. Document upload is deferred and excluded from scope.
- Initial documentation commit: `5c2bc51d4f8ef5eb0cb48da76e520030a3441100`; subsequent documentation commits are on `work`.

---

## 2026-11-26 — paginated staff reads bounded and snapshot-consistent

- Staff Directory, Attendance Daily/Monthly, Qualifications/Experience reports, Leave Requests and Substitutions now keep authorization and their count/page reads in a single read-only repeatable-read transaction for pool-backed requests. Existing caller-owned transactions retain their isolation level.
- Leave and Substitution page repositories authorize the active actor/school before validating date filters, then read count and rows from the same snapshot. This preserves fail-closed authorization ordering.
- Attendance limit is bounded to 1–100 (default 50) and offset to 0–1,000,000 at the handler/service/repository boundaries; Daily search and status filters are applied server-side before pagination.
- Backend CI [45827227688](https://github.com/TheSumitNain/school-management-system/actions/runs/45827227688) **PASS** on `ec0825d386889bbc84bd4a243f0d58fe2ced6881`: all migrations, Go/PostgreSQL integration tests and `go vet`. Frontend CI [45825300711](https://github.com/TheSumitNain/school-management-system/actions/runs/45825300711) **PASS** on the preceding frontend checkpoint with 154 Playwright tests.
- No schema migration or persistent school-data change. Changes remain on `work`; `main` remains untouched.

---

## 2026-11-26 — Staff directory and attendance read snapshots hardened

- Staff Directory page counts and page rows now run in one read-only repeatable-read transaction for pool-backed requests. The directory summary's authorization and aggregate query also share one snapshot. Caller-owned transactions retain their existing isolation.
- Staff Attendance Daily and Monthly totals and rows now use the same read-only repeatable-read pattern for pool-backed requests, preventing page totals from drifting away from returned rows while attendance is being marked or corrected.
- Backend CI [45826370084](https://github.com/TheSumitNain/school-management-system/actions/runs/45826370084) **PASS** on `34d626dc613cfe1d0d94332c7fedd9a842fdabc5`: full migrations, Go/PostgreSQL integration tests and `go vet`.
- Frontend CI [45825300711](https://github.com/TheSumitNain/school-management-system/actions/runs/45825300711) **PASS** on the preceding frontend checkpoint: TypeScript, Vite production build and 154 Playwright tests.
- No schema migration or persistent school-data change. Changes remain on `work`; `main` remains untouched.

---

## 2026-11-26 — Staff Attendance global filters and consistent pagination verified

- Daily Attendance now applies employee search (name, employee code, designation) and status filters on the server before pagination. Supported status filters are all, unmarked, present, absent, late and half-day; search is trimmed and bounded to 100 Unicode code points.
- Daily count and page rows are read in one read-only repeatable-read transaction for pool-backed requests, so the filtered total cannot disagree with the returned page because an attendance mark changed between separate queries. Caller-owned transactions retain their existing isolation.
- Daily and Monthly pagination remain bounded (default 50, maximum 100). Bulk marking is still limited to visible, unmarked employees on the current page and remains atomic.
- PostgreSQL integration and service/handler tests cover search/status filtering, filter validation and exact filtered totals. Playwright now verifies that searching for a staff member beyond the first 50-row page returns that employee, and that status filters update the filtered total before pagination.
- Backend CI [45825300901](https://github.com/TheSumitNain/school-management-system/actions/runs/45825300901) **PASS** on `c78032b27df34672e7e7cc0d258cc8ce90b78917`: full migrations, Go/PostgreSQL integration tests and `go vet`. Frontend CI [45825300711](https://github.com/TheSumitNain/school-management-system/actions/runs/45825300711) **PASS** on the same checkpoint: TypeScript, Vite production build and **154 Playwright tests passed**.
- No schema migration or persistent school-data change. Changes remain on `work`; `main` remains untouched.

---

## 2026-11-26 — Staff qualification and experience report consistency hardened

- Qualifications/Certifications and Experience report endpoints now validate supported filter enums, enforce page sizes from 1–200, and cap offsets at 1,000,000 in both handler and repository layers. Backend CI [45824021653](https://github.com/TheSumitNain/school-management-system/actions/runs/45824021653) **PASS** on `e1032f027b5b1e14a000bbe337c760ea6fe60c51`, including full migrations, Go/PostgreSQL integration and `go vet`.

- School-wide Qualifications/Certifications and Experience report reads now execute aggregate count and paginated row queries in one read-only repeatable-read transaction for pool-backed requests. This prevents concurrent record changes from making a response's total/count summary disagree with its returned rows.
- Existing caller-owned transactions are respected; the repository uses a nested transaction/savepoint and does not attempt to change the caller's isolation level.
- Backend CI [45821044755](https://github.com/TheSumitNain/school-management-system/actions/runs/45821044755) **PASS** on `dfd88270723ab8e4ab069380c7c66d6a12b97d37`: full migrations, Go tests including PostgreSQL integration, and `go vet`.
- A dedicated PostgreSQL integration test exercises both report endpoints through the production pool-backed transaction path, including permission resolution and count/page queries under read-only repeatable-read isolation. Backend CI [45823465290](https://github.com/TheSumitNain/school-management-system/actions/runs/45823465290) **PASS** on `e9a4e4d1963053d8d4d9a0718f2037d933fb5f14`.
- Frontend CI [45818884034](https://github.com/TheSumitNain/school-management-system/actions/runs/45818884034) **PASS** on `a105ebd50c6e32c2160750c39743059c02786d7d`: TypeScript, Vite production build and 153 Playwright tests, including staff qualification/experience report and complete-export coverage.
- No schema migration or persistent school data change. Changes remain on `work`; `main` remains untouched.

---

## 2026-11-26 — Staff Attendance pagination, page recovery and complete exports verified

- Staff Attendance Daily and Monthly APIs now support bounded `limit`/`offset` pagination (default 50, maximum 100) with exact school-scoped totals. Daily reads retain the active-employment roster; monthly reads retain inactive employees with attendance history in the selected month.
- The workspace provides Previous/Next navigation for both registers. Search, status filters and displayed attendance totals are explicitly scoped to the loaded daily page; bulk marking applies only to visible, unmarked staff and remains atomic.
- If roster changes make the selected page invalid, the workspace returns to the last valid page and invalidates cached attendance pages so an old cached total cannot remain visible after the reset.
- Monthly CSV export fetches every attendance page, validates offsets, totals, row counts and unique staff identities, and refuses to download a partial report if pagination cannot be verified. Free-text attendance remarks and leave reasons remain excluded. The Staff Operational Reports attendance view also loads all monthly pages.
- PostgreSQL integration tests verify daily/monthly page ordering, distinct rows across pages and exact totals; service/handler tests cover bounds and invalid query parameters. Playwright covers 101 staff across multiple pages, complete CSV export through the final staff record, and recovery when the roster shrinks while page 2 is open.
- Backend CI [45818884079](https://github.com/TheSumitNain/school-management-system/actions/runs/45818884079) **PASS** on `a105ebd50c6e32c2160750c39743059c02786d7d`: full migration chain, Go/PostgreSQL integration suite and `go vet`. Frontend CI [45818884034](https://github.com/TheSumitNain/school-management-system/actions/runs/45818884034) **PASS** on the same commit: TypeScript, Vite production build and **153 Playwright tests passed**.
- No schema migration or persistent school data change. Changes remain on `work`; `main` remains untouched.

---


## 2026-11-26 — Timetable teacher filters and workload scope regression coverage

- Teacher-filtered timetable reads require the selected same-school profile to be explicitly classified as Teaching with active employment, preventing legacy timetable rows from being exposed for Non-teaching, Unclassified or inactive employees.
- Preserved the documented School Admin workload contract: the school-wide report includes all same-school staff profiles, including Non-teaching, Unclassified and inactive employees, with employment/login status visible. Teacher-role workload access remains self-only and requires an active Teaching profile.
- Extended the PostgreSQL workload integration fixture with Non-teaching, Unclassified and inactive Teaching profiles, and asserts that School Admin sees all five same-school profiles while the Teacher sees only their own row.
- Changes are on the existing `work` branch. GitHub Actions run `45802850948` for commit `5fb07b83d997fc4263feca2b865ddcd314fef9f4` completed successfully: all migrations, backend tests including PostgreSQL integration, and `go vet` passed. No migration or persistent school data change.

---

## 2026-11-26 — Teaching assignment eligibility enforced by Staff Type and employment status

- Teacher subject and class in-charge assignment writes now require a same-school staff profile explicitly classified as Teaching with active employment, in addition to the existing active principal, Teacher role, School Admin permission and tenant checks.
- The eligible-teacher API excludes unclassified, Non-teaching, inactive-employment and inactive-login accounts. Legacy NULL Staff Type records remain visible in the Staff Directory's Unclassified filter but cannot receive new teaching assignments until explicitly classified.
- V65 adds database-level guards for both assignment tables and prevents changing a Teaching employee to Non-teaching or Inactive while active subject/class-in-charge assignments remain. The profile row lock serializes concurrent assignment creation against type/employment changes.
- Conflicts return HTTP 409 with an actionable message. No automatic Teacher role grant is introduced; role assignment remains a separate authorization/product-contract gate.
- PostgreSQL integration coverage verifies non-teaching and inactive-employment assignment rejection, eligible-teacher filtering, and rollback-safe rejection of Staff Type/employment changes while assignments remain active. Automated CI for this checkpoint is pending.
- No persistent database migration has been applied. V65 is included in the repository migration chain only; main remains untouched.

---

## 2026-11-26 — Staff substitution history page recovery and full CI verification

- Added a page-clamp safeguard to Substitution History: if concurrent changes or refreshed server data reduce the filtered total below the currently selected page, the workspace returns to the last valid page instead of leaving an empty out-of-range view.
- Added a Playwright regression that opens page 2 of a 51-row history, simulates the server total shrinking to 50, refreshes and verifies the view returns to page 1 with correct navigation state.
- Frontend CI [45753794052](https://github.com/TheSumitNain/school-management-system/actions/runs/45753794052) **PASS** on `d7fabf411e7a18cba4cf16902c668b27b41fd585`: TypeScript, Vite production build and **144 Playwright tests passed**. Backend CI [45753794146](https://github.com/TheSumitNain/school-management-system/actions/runs/45753794146) **PASS** on the same checkpoint: full migrations, Go/PostgreSQL integration suite and `go vet`.
- No schema migration or persistent school data change. Manual authenticated School Admin browser sign-off and previously documented approval gates remain outstanding; `main` remains untouched.

---

## 2026-11-26 — Staff-specific read-only workspace browser acceptance pass

- Added Playwright coverage for a principal with only `staff.attendance.read`: Attendance opens directly, while Staff Directory and all `/school/staff` directory/profile API requests remain absent.
- Added Playwright coverage for a principal with only `staff.substitutions.read`: dated substitution history opens read-only, without Staff Directory access or staff-directory API requests.
- Frontend CI [45744694369](https://github.com/TheSumitNain/school-management-system/actions/runs/45744694369) **PASS** on `185f3e3a2e97f8801a4f7cfc313c293cd235743c`: TypeScript, Vite production build and **134 Playwright tests passed**.
- Backend CI [45744694365](https://github.com/TheSumitNain/school-management-system/actions/runs/45744694365) **PASS** on the same checkpoint: full migrations, Go/PostgreSQL integration suite and `go vet`.
- No production code, schema migration or persistent school data change in this E2E-only addition. Manual authenticated-school sign-off and previously documented product approval gates remain outstanding; `main` remains untouched.

---

## 2026-11-26 — Inactive staff attendance history retention verified

- Added a real-PostgreSQL lifecycle regression: after an employee becomes inactive, the employee disappears from the current daily attendance roster, while the monthly attendance report continues to include their historical attendance within that month.
- Backend CI [45744221945](https://github.com/TheSumitNain/school-management-system/actions/runs/45744221945) **PASS** on `dc825e94b33c3535097a562205b33bdd1e1d5dfd`: full migration chain, complete Go/PostgreSQL integration suite and `go vet`.
- The same passing backend suite includes single attendance audit-failure rollback, update rollback preserving old values, daily/monthly read permission enforcement, cross-school read denial, and existing bulk atomicity/concurrency coverage.
- No schema migration or persistent school data change. Frontend source unchanged; latest Frontend CI [45737923385](https://github.com/TheSumitNain/school-management-system/actions/runs/45737923385) remains **PASS** with 132 Playwright tests. Manual authenticated-school sign-off and product approval gates remain outstanding; `main` remains untouched.

---

## 2026-11-26 — Staff Attendance single-write rollback and read authorization pass

- Added real-PostgreSQL regression coverage proving a failed audit insert rolls back a single attendance mark (no attendance row and no success audit event).
- Added a forced audit-failure update regression proving the prior attendance status and remarks remain unchanged and no update audit event is committed.
- Added daily/monthly read checks against actual attendance rows, including correct present-day aggregation, and verified that a caller without `staff.attendance.read` cannot access either read endpoint at repository level.
- Added cross-school daily/monthly read denial checks. Existing bulk attendance atomicity, invalid-target rollback, duplicate-target rejection and concurrent-write serialization tests remain in the same passing suite.
- Backend CI [45743894444](https://github.com/TheSumitNain/school-management-system/actions/runs/45743894444) **PASS** on `66a0f0377ba194c908fd39ded500da91b5704784`: full migration chain, complete Go/PostgreSQL integration suite and `go vet`.
- Frontend source was unchanged; Frontend CI [45737923385](https://github.com/TheSumitNain/school-management-system/actions/runs/45737923385) remains **PASS** with TypeScript, Vite production build and 132 Playwright tests.
- No schema migration or persistent school data change. Manual authenticated-school sign-off and previously documented product approval gates remain outstanding; `main` remains untouched.

---

## 2026-11-26 — Staff Leave/Substitution pagination ordering and filter coverage pass

- Extended real-PostgreSQL Leave Requests coverage to verify inclusive overlapping date-range filters in addition to single-date filters, exact totals, multi-page results, stable newest-first ordering and cross-school denial.
- Extended real-PostgreSQL Substitution History coverage to two records on one date in different periods, verifying deterministic period ordering across separate pages, exact totals, staff filtering, empty out-of-range pages and cross-school denial. The fixture also cancels both temporary future covers so existing timetable lifecycle checks remain independent.
- Backend CI [45741181833](https://github.com/TheSumitNain/school-management-system/actions/runs/45741181833) **PASS** on `607576b79d16f933677b8e860759fbe8aebc9ded`: full migrations, complete Go/PostgreSQL integration suite and `go vet`.
- Frontend source and browser tests were unchanged; the latest frontend CI [45737923385](https://github.com/TheSumitNain/school-management-system/actions/runs/45737923385) remains **PASS** with TypeScript, Vite production build and 132 Playwright tests.
- No schema migration or persistent school data change. Manual authenticated-school sign-off remains outstanding; approval-gated identity, leave-policy, payroll and private-storage work remains deferred. `main` remains untouched.

---

## 2026-11-26 — Staff Leave/Substitution pagination PostgreSQL and service regressions pass

- Added real-PostgreSQL repository coverage for Leave Requests pagination: five matching rows across three pages, stable newest-first ordering, exact totals, status/staff filtering, single-date filtering, empty out-of-range pages and cross-school denial.
- Added real-PostgreSQL Substitution History coverage for the paginated query, filtered staff results, exact totals, out-of-range pages and cross-school denial. Added service validation/forwarding tests for both workflows, including invalid filters, page bounds and offset overflow.
- Backend CI [45739937574](https://github.com/TheSumitNain/school-management-system/actions/runs/45739937574) **PASS** on `c5ad27a213da8249e2010b70a07129020376eacf`: full migration chain, complete Go suite including PostgreSQL integration tests, and `go vet`.
- Frontend source and E2E tests were unchanged in this backend-only batch; the latest frontend CI [45737923385](https://github.com/TheSumitNain/school-management-system/actions/runs/45737923385) remains **PASS** with TypeScript, Vite production build and 132 Playwright tests.
- No schema migration or persistent school data change. Automated acceptance is verified; manual authenticated-school browser sign-off remains outstanding. Product approval gates remain unchanged; `main` remains untouched.

---

## 2026-11-26 — Staff Leave/Substitution pagination and complete report export verified

- Staff Leave Requests and Substitution History now use bounded server-side pagination (default 50, maximum 100), exact filtered totals, stable ordering and Previous/Next navigation. Filter changes reset the page; query keys include page state to prevent cache collisions.
- Staff Leave report CSV export fetches all matching pages in bounded batches, validates pagination metadata and fails visibly rather than silently exporting a partial result. The export retains its privacy allowlist and excludes free-text leave reasons.
- Backend CI [45737923468](https://github.com/TheSumitNain/school-management-system/actions/runs/45737923468) **PASS** and Frontend CI [45737923385](https://github.com/TheSumitNain/school-management-system/actions/runs/45737923385) **PASS** on `b164d1b9ffe838e25df9034b39b27340847b522e`. Backend verification includes migrations, Go/PostgreSQL integration tests and `go vet`; frontend verification includes TypeScript, production build and **132 Playwright tests**.
- No schema migration or persistent school data change. Automated acceptance is verified; manual authenticated-school browser sign-off remains outstanding. Identity-schema, approved leave-policy, payroll and private-storage gates remain unchanged. Work remains on `work`; no production database was migrated.

---

## 2026-11-25 — Staff attendance audit-history cache refresh verified

- Attendance mark, bulk-mark and update mutations now invalidate both staff-attendance data and staff audit-history queries, so the History & Activity panel refreshes after attendance writes. The history query uses a 30-second freshness window while explicit mutation invalidation still forces it stale.
- Existing Playwright coverage in `staff-management.spec.ts` already exercises this exact lifecycle: it reads the employee's history, performs individual and bulk attendance changes, reopens the employee profile, and asserts a fresh audit-history request.
- Frontend CI [45623944157](https://github.com/TheSumitNain/school-management-system/actions/runs/45623944157) **PASS** and Backend CI [45623944253](https://github.com/TheSumitNain/school-management-system/actions/runs/45623944253) **PASS** on `248287a36ea205aa4ef2bb1ed7205984b9e632e3`. Frontend TypeScript, Vite production build and full Playwright suite passed; backend full migration chain, Go/PostgreSQL integration suite and `go vet` passed.
- No schema migration, persistent database or application data changed. Manual authenticated-school sign-off and existing product approval gates remain separate.

## 2026-11-25 — Staff ID card and audit-history privacy review

- Reviewed the printable staff ID card workspace and its Playwright coverage: only active, complete profiles with employee code, name and designation are eligible; disabled login alone does not exclude an otherwise active employee. Card output is limited to approved identity fields and does not expose mobile/email, username, login state, password or permissions. Expiry date is optional and cannot be set in the past.
- Reviewed staff History & Activity UI, handler, service and repository: the UI makes no audit request without `school.audit.read`; backend independently enforces live permission, same-school active actor and target membership. Query is scoped by authenticated school and target principal, bounded to 1–100 events, ordered newest-first with stable ID tie-break and paginated using `has_more`.
- Existing tests cover permission-denied no-fetch, event rendering, switching employee without stale history, pagination, profile reopen cache refresh, JSON metadata exclusion and PostgreSQL cross-school denial.
- No new production defect found. Existing backend and frontend CI checkpoints [45602855583](https://github.com/TheSumitNain/school-management-system/actions/runs/45602855583) and [45602855658](https://github.com/TheSumitNain/school-management-system/actions/runs/45602855658) **PASS** on source checkpoint `bb7e0af18c3eb2af3e0bb4129c1408f0a41f12f5`; this review made documentation-only changes.
- No production code, schema, persistent database or application data changed. Manual authenticated-school sign-off and product approval gates remain separate.

## 2026-11-25 — Staff reports CSV formula-injection regression verification

- Added browser regression coverage for CSV formula injection when user-controlled report text begins with a tab character; the export must prefix the value as text rather than allowing spreadsheet formula interpretation.
- Backend CI [45602855583](https://github.com/TheSumitNain/school-management-system/actions/runs/45602855583) **PASS** and Frontend CI [45602855658](https://github.com/TheSumitNain/school-management-system/actions/runs/45602855658) **PASS** on `bb7e0af18c3eb2af3e0bb4129c1408f0a41f12f5`. Backend migrations, Go/PostgreSQL integration tests and `go vet` passed; frontend production build and full Playwright browser suite passed.
- Report review reconfirmed school-scoped report queries, bounded pagination, active-only qualification/certification rows, retained inactive-employee experience history, and exclusion of credential references, verifier notes and free-text experience descriptions from report exports.
- Test/documentation-only verification checkpoint; no production code, schema, persistent database or application data changed. Manual authenticated-school sign-off and existing product approval gates remain separate.


## 2026-11-25 — Staff Leave concurrency verification

- Backend CI [45600058755](https://github.com/TheSumitNain/school-management-system/actions/runs/45600058755) **PASS** on `decc195c592003394d0b01e72f9498c9162b3c0e`: full Go unit/integration suite against ephemeral PostgreSQL and `go vet`.
- New PostgreSQL regression races approval against cancellation for one pending request and confirms exactly one audited state transition commits; the losing action cannot overwrite it or add a second audit event.
- Staff Leave/holiday review found no new production defect. School-specific leave entitlement rules remain approval-gated; automatic approval for leave types marked `requires_approval=false` is intentionally not assumed.
- No production code, schema, persistent database or school data changed. Other Staff Management identity, payroll and private-storage gates remain unchanged.


## 2026-11-25 — Staff Attendance bulk verification checkpoint

- Bulk HTTP handler tests passed in Backend CI [45598938508](https://github.com/TheSumitNain/school-management-system/actions/runs/45598938508).
- Backend CI [45599478011](https://github.com/TheSumitNain/school-management-system/actions/runs/45599478011) **PASS** on `41851e988b17bd90a32c9cf623913aa61556ae28`: all ephemeral database migrations, full Go tests including PostgreSQL integration, and `go vet`.
- Added service validation coverage for actor/school/status/remarks, empty/duplicate/non-positive staff IDs, and the 1,000-target batch boundary. Added a concurrent PostgreSQL bulk-mark regression proving one full transaction wins and the conflicting transaction leaves no partial records or audit events.
- No production code, schema, persistent database, or application data changed. Staff Management's existing identity-schema, leave-policy, payroll and private-document-storage approval gates remain unchanged; document upload remains excluded from the Staff Management completion estimate.

## 2026-11-25 — Latest Staff Management verification on b8e46ac

- Backend CI [45593176075](https://github.com/TheSumitNain/school-management-system/actions/runs/45593176075) **PASS**: complete Go tests, PostgreSQL integration suite and `go vet`.
- Frontend CI [45593176068](https://github.com/TheSumitNain/school-management-system/actions/runs/45593176068) **PASS**: TypeScript, Vite production build and full Playwright browser acceptance suite.
- Rechecked staff profile/query lifecycle: employee-specific qualification, certification, experience and audit queries are keyed by principal ID and removed when the profile closes; authentication/session changes clear the shared React Query cache, preventing previous-school records from remaining available after sign-out/account changes.
- Closed the older substitution test-gap note below: current `staff_substitution_v60_workflow_integration_test.go` contains forced audit-failure rollback checks for both assignment and cancellation, and `staff_substitution_v61_concurrency_integration_test.go` verifies concurrent substitute-slot serialization. These are included in the passing backend suite above.
- No new production defect found in this review. Phase 1 is recorded as partially met because profile-only employee onboarding (and teaching/non-teaching staff-type confirmation) remains blocked on identity-schema approval; Phase 4 remains policy-gated and Phase 6 Bulk Import shares the identity-schema gate. No document upload work was started; private storage and staff-scoped secure download remain separately deferred and excluded from the Staff Management completion estimate. This verification does not claim manual authenticated-school browser sign-off or persistent-database migration.

## 2026-11-25 — Staff Management consolidated automated-acceptance audit

- Re-audited the Staff Management browser suite across `staff-management.spec.ts`, `staff-reports.spec.ts`, `staff-monthly-report.spec.ts` and `staff-responsive.spec.ts`. Coverage includes directory/profile onboarding and account controls, qualification/experience records and reports, academic assignments, history pagination, attendance, leave/holidays, substitutions, workload, CSV privacy, ID cards, permission-limited views and responsive layouts.
- Frontend CI [45546968103](https://github.com/TheSumitNain/school-management-system/actions/runs/45546968103) **PASS** on `129a6e1e3383a783529940e5e99892d992169737` (TypeScript, Vite production build and full Playwright suite). A GitHub compare against current `work` HEAD confirms the 13 commits since that frontend checkpoint changed only backend report tests and documentation; no frontend source, E2E spec, package manifest or lockfile changed. Therefore that successful browser run remains applicable to the current frontend tree.
- Latest Backend CI [45550085168](https://github.com/TheSumitNain/school-management-system/actions/runs/45550085168) **PASS** on `f9291fe9e721188907d136f49cb1363a35b93922`, including ephemeral PostgreSQL migrations/integration tests and `go vet`.
- Automated acceptance is verified for the current code tree; this is not a claim of manual authenticated-school browser sign-off. Remaining explicit gates: school-approved leave quota/accrual/carry-forward policy; identity-schema approval for profile-only onboarding and Bulk Import; external private-storage selection/approval for document/photo upload; separate approval for payroll and sensitive personal fields. These are not counted as defects and were not implemented. Persistent databases were not migrated.

## 2026-11-25 — Staff report API filter-forwarding and qualification pagination verification

- Backend CI [45550085168](https://github.com/TheSumitNain/school-management-system/actions/runs/45550085168) **PASS** on `f9291fe9e721188907d136f49cb1363a35b93922`: all migrations applied to ephemeral PostgreSQL, the complete Go test suite including PostgreSQL integration passed, and `go vet` passed.
- Added qualification-report PostgreSQL assertions for both first and second page boundaries, total-count consistency and stable record ordering.
- Added handler tests proving valid qualification/certification and experience report filters plus limit/offset values reach the service unchanged. Existing malformed query tests continue to require HTTP 400.
- Regression coverage only; no production behavior, schema, persistent database or application data changed. Approval-gated work and document/photo-storage deferral remain unchanged.

## 2026-11-25 — Staff report API and PostgreSQL pagination regression verification

- Backend CI [45547729975](https://github.com/TheSumitNain/school-management-system/actions/runs/45547729975) **PASS** on `64ee5559d50eb7ac58582ba3fd0c62fcf684506a`: all migrations applied to ephemeral PostgreSQL, the complete Go suite including PostgreSQL integration passed, and `go vet` passed.
- Added real-PostgreSQL Experience History report pagination assertions for a three-row filtered dataset: first page (2 rows), second page (1 row), stable descending date order, total count, current-only filtering and employment-type filtering.
- Added HTTP handler regressions requiring HTTP 400 for malformed limit/offset parameters on both report endpoints and invalid `current_only` values on Experience History. Existing service tests continue to cover negative and excessive offsets and invalid limits.
- Together with Frontend CI [45546968103](https://github.com/TheSumitNain/school-management-system/actions/runs/45546968103) **PASS**, report pagination now has backend database, handler-contract and browser navigation coverage. No production behavior, schema, persistent database or application data changed; `main` remains untouched.

## 2026-11-25 — Staff Experience History pagination browser verification

- Frontend CI [45546968103](https://github.com/TheSumitNain/school-management-system/actions/runs/45546968103) **PASS** on `129a6e1e3383a783529940e5e99892d992169737`: TypeScript/Vite production build and the complete Playwright browser acceptance suite passed.
- The new Experience History browser scenario verifies 51-row pagination (50 + 1), Next/Previous navigation, offset=50 request behavior, and filter reset to the first page. Qualifications pagination and filtering remain covered in the same report scenario.
- Paired Backend CI [45546968090](https://github.com/TheSumitNain/school-management-system/actions/runs/45546968090) **PASS** on the same test checkpoint: ephemeral PostgreSQL migrations, full Go/PostgreSQL integration suite and `go vet` passed.
- No production schema, persistent database or application data changed; this checkpoint adds regression coverage only.

## 2026-11-25 — Staff report pagination regression backend verification

- Backend CI [45546968090](https://github.com/TheSumitNain/school-management-system/actions/runs/45546968090) **PASS** on the report-pagination test checkpoint: all migrations applied to ephemeral PostgreSQL, the complete Go test suite including PostgreSQL integration passed, and `go vet` passed.
- The paired Frontend CI [45546968103](https://github.com/TheSumitNain/school-management-system/actions/runs/45546968103) is still running its Playwright browser acceptance suite. The new Experience History pagination browser scenario is not marked verified until that run completes successfully.
- No production code, schema, persistent database or application data changed in this verification checkpoint.

## 2026-11-25 — Staff Substitution transactional and concurrency regression verification

- Added a distinct, valid-length teacher username to the V60 database-guard fixture after CI exposed the 32-character username constraint; no production behavior or schema was changed.
- Backend CI [45546585508](https://github.com/TheSumitNain/school-management-system/actions/runs/45546585508) **PASS** on `c516b63716bbba555d6abdbb78328476b149791f`: all migrations applied to ephemeral PostgreSQL, the complete Go test suite including PostgreSQL integration passed, and `go vet` passed.
- This run verifies the V60 database-guard integration fixture and the new V61 repository-level concurrent substitution race plus forced audit-failure rollback coverage. No persistent database, schema or application data changed. `main` remains untouched.

## 2026-11-25 — Staff Leave and Substitution consistency audit

- Re-verified Staff Leave repository workflows and PostgreSQL integration coverage: school-scoped authorization, active staff/leave-type eligibility, concurrent overlap serialization per school/staff, pending/approved overlap rejection, row-locked decisions, self-approval prevention, rejection-reason validation, and transactional audit rollback for decisions/cancellations.
- Re-verified School Holiday writes use school-scoped transactions and audit events; integration coverage checks duplicate/conflicting dates and rollback on audit failure. Holiday overlays remain informational for attendance; no attendance status is automatically mutated.
- Re-verified Staff Substitution validation and database guards: same-school timetable/period scope, matching original teacher and weekday, active original/substitute staff, enabled substitute login, matching active class/subject assignment, optional approved full-day leave reference for the original teacher/date, duplicate active cover constraints, teacher-period conflicts, and timetable write serialization. Current/future active covers block relevant timetable, assignment and staff/login lifecycle changes; cancellation retains immutable history and releases the recurring slot.
- Substitution repository create/cancel writes and their audit events share a transaction. Follow-up test gap retained: the inspected substitution integration suite does not contain a dedicated forced-audit-failure rollback scenario or a true concurrent repository-level assignment race test. Existing unique constraints, database triggers, V61 lock-order coverage and database-guard integration tests are present; this follow-up is not being represented as a known production defect.
- No application code, schema migration, production data, leave-policy entitlement rules, or attendance auto-marking behavior changed. No approval-gated policy was introduced.

## 2026-11-25 — School-wide staff report browser acceptance audit

- Re-inspected the complete Staff Management Playwright spec and confirmed dedicated scenarios exist for Qualifications & Certifications and Staff Experience History. The scenarios exercise the respective aggregate report endpoints, type/status filters, visible result rows and CSV export privacy allowlists.
- The qualification CSV regression asserts credential references and verification notes are absent; the experience CSV regression asserts free-text descriptions are absent. The complete frontend Playwright suite passed in CI [45543354522](https://github.com/TheSumitNain/school-management-system/actions/runs/45543354522) on `4eb297516f652de07d4900455fcab4a119b0da57`. Backend CI [45543354503](https://github.com/TheSumitNain/school-management-system/actions/runs/45543354503) also passed on the same code checkpoint.
- This closes the previously documented gap about not locating dedicated report-screen Playwright scenarios. It does not claim separate browser coverage for every pagination interaction. No schema migration, persistent database or application data changed.

## 2026-11-25 — Staff profile Unicode validation acceptance

- Aligned the Staff Directory profile form's full-name (160), designation (100), and email (254) client-side limits with the backend service's Unicode-code-point validation. Employee code (32) and mobile number constraints were already aligned.
- Added Playwright regression coverage for supplementary Unicode input and the profile field limits. The follow-up browser suite passed on `4eb297516f652de07d4900455fcab4a119b0da57`; Frontend CI [45543354522](https://github.com/TheSumitNain/school-management-system/actions/runs/45543354522) **PASS**. Backend CI [45543354503](https://github.com/TheSumitNain/school-management-system/actions/runs/45543354503) **PASS** on the same code checkpoint.
- This follows the record-field Unicode limit fix and its regression tests in the preceding commits. No production schema, migration, persistent database or application data changed. Approval-gated identity/profile schema work and deferred document/photo storage remain unchanged.

## 2026-11-25 — Staff reports contract audit

- Reviewed the school-wide Qualifications & Certifications and Experience History report implementations end-to-end across route registration, handlers, service validation, repository SQL, frontend API client and report workspace.
- Confirmed both routes derive school identity from authenticated context and require live `users.read`; repository authorization independently resolves the active same-school School Admin's effective permissions. Qualification/certification rows are restricted to active employees; experience history intentionally includes inactive employees.
- Confirmed controlled filter validation (`record_type`, `verification_status`, `employment_type`, and `current_only`), bounded 50-row frontend / 200-row API pagination, count metadata, same-school joins, and omission of credential references, verification notes and free-text experience descriptions from report output/CSV.
- PostgreSQL integration tests cover mixed record types, pending filters, pagination/counts, same-school identity joins and cross-school denial. Latest Backend CI [45424385188](https://github.com/TheSumitNain/school-management-system/actions/runs/45424385188) and Frontend CI [45424385301](https://github.com/TheSumitNain/school-management-system/actions/runs/45424385301) passed on code checkpoint `6019bc1802567d98a2a3c73e609a8189c77796fa`.
- Follow-up audit on 2026-11-25 located dedicated Playwright scenarios already present in `frontend/e2e/staff-management.spec.ts` for both school-wide report screens. They verify the aggregate endpoints, filters, rendered rows and safe CSV exports (qualification export excludes credential references/verification notes; experience export excludes free-text descriptions). The complete frontend suite passed in CI [45543354522](https://github.com/TheSumitNain/school-management-system/actions/runs/45543354522), so this previously recorded discovery gap is closed. This does not claim every possible report pagination interaction has separate browser coverage. No schema migration or persistent database was changed. Document upload/photo storage remains excluded/deferred.

## 2026-11-25 — Staff History & Activity pagination verification

- Staff History & Activity now loads audit events in bounded pages of 50, ordered newest-first with stable ordering and an explicit `has_more` indicator. The frontend exposes Older/Newer navigation and the current page indicator.
- The endpoint retains the live `school.audit.read` permission check and school-scoped history query; pagination uses bounded limit/offset inputs. PostgreSQL integration coverage verifies page boundaries.
- Frontend Playwright acceptance verifies page 1 → page 2 → page 1 navigation. The first browser run exposed stale route interceptors that did not match pagination query strings; commit [6019bc1](https://github.com/TheSumitNain/school-management-system/commit/6019bc1802567d98a2a3c73e609a8189c77796fa) corrected the test route patterns to match query-string URLs.
- Backend CI [45424385188](https://github.com/TheSumitNain/school-management-system/actions/runs/45424385188) **PASS**: all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite and `go vet`. Frontend CI [45424385301](https://github.com/TheSumitNain/school-management-system/actions/runs/45424385301) **PASS**: TypeScript, Vite production build and full Playwright browser acceptance suite.
- No schema migration, persistent database or application data changed. Staff Management consolidated acceptance remains open; documented leave-policy and identity-schema approval gates remain unchanged. Document/photo storage remains deferred and excluded from the active implementation scope.

## 2026-11-24 — Shared DatePicker early-year correctness fix

- Replaced JavaScript date constructors that remap years 0001–0099 into 1901–1999 with a shared date constructor based on `setFullYear`. ISO serialization now zero-pads years below 100; invalid year 0000 remains rejected.
- Applied the corrected date construction to month grids, month-length calculations, calendar navigation, keyboard day movement and range checks. The default minimum year is now 0001.
- Added Playwright browser regression coverage opening a staff joining date of `0001-02-28`, navigating one day forward across the month boundary, and selecting `0001-03-01`.
- Frontend CI [45421371233](https://github.com/TheSumitNain/school-management-system/actions/runs/45421371233) **PASS** on `8327933b9642398d9c0fd618ee59419569690eaa`: TypeScript/Vite production build and the full Playwright browser acceptance suite passed.
- Backend CI [45421371169](https://github.com/TheSumitNain/school-management-system/actions/runs/45421371169) **PASS** on the same commit: full Go tests, ephemeral PostgreSQL integration and `go vet` passed.
- No schema, migration, persistent database or application data changed.

## 2026-11-24 — Staff operational reports early-year month-boundary fix

- Fixed operational attendance/leave report month-end calculation for years 0001–0099 using `setUTCFullYear` rather than `Date.UTC`, which remaps JavaScript years 0–99 into 1900–1999. The report month validator also rejects year 0000.
- Added Playwright regression coverage proving February 0001 requests attendance month `0001-02` and leave range `0001-02-01` through `0001-02-28`.
- Frontend CI [45418687118](https://github.com/TheSumitNain/school-management-system/actions/runs/45418687118) **PASS** on `49c94ac066d5433b299f43eeaa7804f02e7cd8c9`: TypeScript/Vite production build and the full Playwright browser acceptance suite passed.
- Backend CI [45418687451](https://github.com/TheSumitNain/school-management-system/actions/runs/45418687451) **PASS** on the same commit: full Go tests, ephemeral PostgreSQL integration and `go vet` passed.
- The first frontend run on `b0139cc` exposed a test-only issue: native `input[type=month]` rejects year 0000 before the component handler runs. The regression test was corrected to assert the supported early-year case; no production behavior was changed by that correction.
- No schema, migration, persistent database or application data changed.

## 2026-11-24 — Staff attendance early-year month-boundary fix

- Fixed monthly attendance context date calculation for years 0001–0099. JavaScript's `Date.UTC` remaps years 0–99 into 1900–1999; the component now constructs the month-end date with `setUTCFullYear` and rejects year 0000.
- Added Playwright regression coverage verifying February 0001 requests attendance month `0001-02` and the exact leave/holiday range `0001-02-01` through `0001-02-28`.
- Frontend CI [45416803915](https://github.com/TheSumitNain/school-management-system/actions/runs/45416803915) **PASS** on `b291e11baef26a0cf78a4a3fcad75a5898bdf252`: TypeScript/Vite production build and the full Playwright browser acceptance suite passed.
- Backend CI [45416803934](https://github.com/TheSumitNain/school-management-system/actions/runs/45416803934) **PASS** on the same commit: full Go tests, ephemeral PostgreSQL integration and `go vet` passed.
- No schema, migration, persistent database or application data changed.

## 2026-11-24 — Staff attendance PostgreSQL write-path rollback verification

- Added real-PostgreSQL integration assertions for successful individual attendance marking, same-day update and bulk marking in the existing staff-record integration fixture.
- Added database-trigger fault injection proving an audit insert failure rolls back an individual attendance write, and a failure on the second employee's bulk audit insert rolls back every attendance row and audit event in that batch.
- Backend CI [45415860549](https://github.com/TheSumitNain/school-management-system/actions/runs/45415860549) **PASS** on `d09500b14b6c7291ecddae74e3a24b4be0d38173`: all migrations applied to the ephemeral PostgreSQL database, full Go tests including PostgreSQL integration passed, and `go vet` passed.
- No production attendance repository behavior, schema, migration, persistent database or application data changed. This closes the previously documented attendance write-path integration coverage gap.

## 2026-11-24 — Staff profile record-isolation regression coverage

- Added delayed-response Playwright coverage proving a staff profile does not display the previous employee's qualifications, certifications or employment history while another employee's records load.
- Added PostgreSQL integration assertions proving a staff member cannot read or update another employee's qualification, certification or experience record by supplying that record ID under their own same-school profile route.
- Frontend CI [45356454122](https://github.com/TheSumitNain/school-management-system/actions/runs/45356454122) **PASS** with TypeScript, Vite production build and **118 Playwright tests**. Backend CI [45356977023](https://github.com/TheSumitNain/school-management-system/actions/runs/45356977023) **PASS** with full Go tests, ephemeral PostgreSQL integration and `go vet`.
- No schema migration, seed, persistent database or application data changed. The approved profile-only onboarding, Bulk Import, document-storage and sensitive personal-field approval gates remain unchanged.

## 2026-11-24 — Staff designation and employment-type contract

- Extended the proposal-only staff identity design with a school-scoped `staff_designations` master, explicit applicability to Teaching / Non-Teaching staff, case-insensitive tenant-safe uniqueness, audited deactivation and impact-preview requirements.
- Defined profile Employment Type machine values and explicitly separated them from employment status, login status, payroll/leave policy and the legacy previous-experience employment-type field.
- No migration, seed data, runtime API or UI behavior was added. This remains a design proposal and requires approval before implementation.

## 2026-11-24 — Staff roadmap scope and privacy alignment

- Aligned the Staff Management roadmap with the documented classification proposal: Teaching / Non-Teaching Staff Type; school-configurable Designation; school-managed Department; and Permanent, Contract, Part-time, Temporary, Internship and Visiting Faculty employment types.
- Corrected the roadmap's storage scope: staff document upload/download and profile-photo upload are deferred until go-live and approval of an external private-storage provider. The Documents tab remains an explanatory disabled state; no local/mock storage or file APIs are in scope now.
- Gated DOB, gender, home addresses and emergency-contact fields pending dedicated schema, field-level access, retention and privacy/legal review. These fields must not be collected through placeholder or local-only forms.
- Documentation-only changes on `work`; no application behavior, migrations, persistent database or data changed. Latest code verification remains Backend CI and Frontend CI **PASS** on `528c976c`; the recent documentation commits have no code changes.

## 2026-11-24 — Staff classification catalog proposal

- Documented the proposed distinction between Staff Type (Teaching / Non-Teaching), school-configurable Designation, school-managed Department and controlled Employment Type values in `docs/backend/STAFF-IDENTITY-SCHEMA-DESIGN.md`.
- Added suggested teaching/non-teaching designation and department catalogs, plus rules for custom school values, historical labels, auditability and migration safety.
- This is a product/schema proposal only: no migration, enum enforcement, seed data or application write path was added. Existing staff classification must not be guessed from designation text. Final catalog values still require product approval.
- Latest verified code checkpoint remains `528c976c`: Backend CI and Frontend CI both **PASS**. This documentation-only commit does not change runtime behavior.

## 2026-11-23 — Staff list response contract hardening

- Staff qualifications, certifications, experience and history list endpoints now serialize nil service collections as empty JSON arrays.
- Staff leave type/request/holiday lists, substitution lists, and daily/monthly attendance lists now follow the same stable empty-array contract.
- Qualification and experience report responses also normalize nil rows/counts to empty arrays when the report object itself is present; nil report objects still return HTTP 500.
- Added handler regression tests covering nil-success list results across the staff records, leave, substitution and attendance endpoints.
- Backend CI [45192895559](https://github.com/TheSumitNain/school-management-system/actions/runs/45192895559) **PASS**: ephemeral PostgreSQL migrations, full Go/PostgreSQL integration suite and `go vet`.
- The previous frontend CI [45191624510](https://github.com/TheSumitNain/school-management-system/actions/runs/45191624510) **PASS**: frontend production build and full Playwright browser acceptance suite.
- No persistent database migrations/data changes. Staff Management final acceptance and previously documented profile identity/Bulk Import/storage approval blockers remain open.

## 2026-11-23 — Staff attendance write-result and permission-query hardening

- Attendance mark and update handlers now reject a successful service response with a nil record instead of returning an empty success payload. Added handler regression coverage for both write paths.
- Attendance-related approved-leave and holiday context queries now require the staff attendance read permission in addition to their respective leave/holiday read permissions.
- Backend CI [45191624401](https://github.com/TheSumitNain/school-management-system/actions/runs/45191624401) **PASS**: all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite and `go vet`.
- Frontend CI [45191624510](https://github.com/TheSumitNain/school-management-system/actions/runs/45191624510) is still running the full Playwright browser acceptance suite; production build has passed.
- No persistent database migration or data changes. Staff Management final acceptance and existing profile identity/Bulk Import/document-storage approval blockers remain open.

## Staff Management — complete leave-history lifecycle coverage (2026-11-23)

- Expanded the real PostgreSQL Staff History & Activity integration test to create and approve, reject, and cancel actual leave requests. It verifies that approval, rejection and cancellation audit rows—which intentionally omit staff IDs from metadata—are resolved through the leave request resource ID with school scoping.
- Backend CI [45189417822](https://github.com/TheSumitNain/school-management-system/actions/runs/45189417822) **PASS** on [1fbf642](https://github.com/TheSumitNain/school-management-system/commit/1fbf6429132fe52c1c0a7026a24150ed9ad085a2): all migrations on ephemeral PostgreSQL, full Go/PostgreSQL integration suite and `go vet`.
- No migration was added or applied and no persistent database/data changed. Staff Management remains in progress pending approved staff identity/profile schema decisions and consolidated final acceptance.

---

## Staff Management — Attendance authorization-first hardening (2026-11-23)

- Staff attendance mark, bulk mark and update operations now authorize live attendance-write permissions before validating staff/record IDs, status values, remarks or bulk input shape. Existing authorization-before-target lookup and transactional/audit behavior are preserved.
- Added PostgreSQL integration regression assertions that unauthorized callers receive access denied for malformed individual mark, update and bulk-mark inputs.
- Backend CI [45188644143](https://github.com/TheSumitNain/school-management-system/actions/runs/45188644143) **PASS** on `8ee7d74d6b4e5508eac0e483ccff983558627a67`: ephemeral PostgreSQL migrations, full Go/PostgreSQL integration tests and `go vet`.
- No migration was added or applied; no persistent database/data changed. Staff Management remains in progress pending the documented identity/profile schema approvals and consolidated final acceptance.

---

## Staff Management — Substitution authorization-order hardening (2026-11-23)

- Staff substitution list and cancellation now authorize live `staff.substitutions.read/manage` permission before validating user-supplied staff/record IDs, matching the existing authorization-first date-filter and create behavior.
- Added PostgreSQL integration regression coverage proving unauthorized callers receive access denied for invalid list staff IDs and cancellation IDs.
- Backend CI [45188074769](https://github.com/TheSumitNain/school-management-system/actions/runs/45188074769) **PASS** on `9cb73a7203149fae2904dda07e684b74c8e51c7b`: full ephemeral PostgreSQL migrations, Go/PostgreSQL integration tests and `go vet`.
- No migration was added or applied and no persistent database/data changed. Staff Management remains in progress pending approved identity/profile schema decisions and consolidated final acceptance.

---

## Staff Management — Leave authorization-first regression hardening (2026-11-23)

- Extended authorization-first behavior across Leave Type create/update, leave approve/reject and leave cancellation. Actor permission is checked before validating user-controlled names, request IDs or rejection comments; invalid actor/school context still fails closed.
- Added PostgreSQL integration assertions that unauthorized staff actors receive access denied for malformed leave-type, decision and cancellation inputs.
- Backend CI [45187627049](https://github.com/TheSumitNain/school-management-system/actions/runs/45187627049) **PASS** on `4f797795176ea37107187d7ccf2fd4ec1a4ff2a5`: full ephemeral PostgreSQL migration chain, Go tests including PostgreSQL integration and `go vet`.
- No migration was added or applied and no persistent database/data changed. Staff Management remains in progress pending the documented schema/product approvals and consolidated final acceptance.

---

## Staff Management — Leave authorization-order hardening (2026-11-23)

- Staff Leave Type create/update and approve/reject repository operations now authorize the actor before validating user-controlled names, decision IDs or rejection comments. This preserves authorization-first behavior and avoids exposing validation differences to callers without the relevant live permission.
- Added PostgreSQL integration regression coverage proving an unauthorized staff actor receives access denied for malformed leave-type and decision inputs.
- Backend CI [45187091815](https://github.com/TheSumitNain/school-management-system/actions/runs/45187091815) **PASS** on `176fdbb168f014d6f79eceacced48d2144170818`: full migration chain on ephemeral PostgreSQL, Go tests including PostgreSQL integration and `go vet`.
- No migration was added or applied; no persistent database/data changed. Staff Management remains in progress pending schema/product approvals and consolidated final acceptance.

---

## Staff Management — History & Activity final verification checkpoint (2026-11-23)

- Extended Staff History & Activity to include leave request/decision/cancellation and class-substitution assignment/cancellation audit events. The API resolves the relevant staff principal from privacy-safe audit metadata or school-scoped resource relationships; raw audit metadata is not returned to clients.
- Added readable frontend labels and Playwright regression fixtures/assertions for leave and substitution events. Aligned the frontend `StaffAuditEvent` type with the privacy-safe API contract by removing the undeclared `metadata` field.
- Backend CI [45185769374](https://github.com/TheSumitNain/school-management-system/actions/runs/45185769374) **PASS** on `9b9b86d12220d5499b991e0365db126d7b86865b`: migration checks, PostgreSQL integration tests and `go vet`. Frontend CI [45185769313](https://github.com/TheSumitNain/school-management-system/actions/runs/45185769313) **PASS** on the same commit: TypeScript, Vite production build and full Playwright browser acceptance suite.
- No migration was added or applied and no persistent database/data was changed. Staff Documents remain deferred until an external storage provider is selected/purchased and explicitly approved.
- Staff Management is **not yet complete**. Profile-only employee creation and Bulk Import remain blocked pending approval of the decoupled staff identity schema; Staff Type, Department, Employment Type and expanded personal details also require schema/product approval.

---

## Staff Management — Leave, substitution and activity-history verification (2026-11-23)

- Extended the school-scoped Staff History & Activity feed to include leave-request and class-substitution audit events. The UI now renders readable labels for leave requested/approved/rejected/cancelled and substitution assigned/cancelled events.
- Added PostgreSQL integration fixtures for leave and substitution history, plus Playwright regression coverage for the new event labels and panel description.
- Kept raw audit metadata excluded from the API response for privacy and aligned the frontend `StaffAuditEvent` TypeScript contract with that response.
- Backend CI [45185769374](https://github.com/TheSumitNain/school-management-system/actions/runs/45185769374) **PASS** and Frontend CI [45185769313](https://github.com/TheSumitNain/school-management-system/actions/runs/45185769313) **PASS** on commit [9b9b86d](https://github.com/TheSumitNain/school-management-system/commit/9b9b86d12220d5499b991e0365db126d7b86865b). Backend migration checks, PostgreSQL integration tests and `go vet` passed; frontend production build and the full Playwright suite passed.
- No migration was added or applied and no persistent database was changed. Staff Management remains in progress: profile-only staff creation/Bulk Import and Staff Type, Department, Employment Type and expanded personal details still require explicit schema/product approval. Document upload/download remains deferred pending an approved external storage provider.

---

## Staff Management — printable ID cards and bulk-import architecture gate (2026-11-23)

- Added a permission-gated **ID Cards** workspace to Staff Management. It selects only active employees with complete profiles, supports Classic/Compact/Modern print layouts, optional validity date, multi-select, responsive preview and print-only A4 layout.
- Printed fields are restricted to employee name, designation, employee code, joining date, employment status and optional validity. No QR code, contact details, login credentials or permission information are included. QR remains deferred until a secure verification endpoint is designed.
- Added Playwright acceptance for active/inactive/incomplete/unknown profile eligibility, approved fields, template switching, initials and empty-selection behavior. Expanded browser coverage also verifies the print action, print-only visibility, 85mm physical card sizing and responsive selector layout at 390px, 768px and 1280px. Frontend CI [45119987775](https://github.com/TheSumitNain/school-management-system/actions/runs/45119987775) **PASS** (TypeScript, design-token check, Vite production build and full Playwright suite). Backend CI [45119987870](https://github.com/TheSumitNain/school-management-system/actions/runs/45119987870) **PASS** (all migrations on ephemeral PostgreSQL, Go tests, PostgreSQL integration and go vet).
- Extended ID card browser acceptance to verify the print action, print-only visibility, exact physical card sizing and responsive selector layout at 390px, 768px and 1280px. Print CSS now uses border-box sizing so each 85mm card stays within its print grid track. Latest verification for these additional checks is running in Frontend CI [45119987775](https://github.com/TheSumitNain/school-management-system/actions/runs/45119987775) and Backend CI [45119987870](https://github.com/TheSumitNain/school-management-system/actions/runs/45119987870); earlier complete browser suite passed in [45119417571](https://github.com/TheSumitNain/school-management-system/actions/runs/45119417571).
- Bulk Import is not implemented yet. Architecture inspection found `staff_profiles.principal_id` is a required FK to `users`, while the approved product contract requires profiles to exist independently of login accounts. The existing create-with-profile endpoint also creates credentials. Generating usernames/passwords or silently provisioning accounts is prohibited. Added [Staff Bulk Import Architecture Gate](../backend/STAFF-BULK-IMPORT-DESIGN.md) documenting the required decoupled identity design, compatibility/backfill review, atomic all-or-nothing import contract and migration approval gate.
- The same schema gate blocks profile-only single-employee creation: the current Add Staff wizard always creates a login account and requires username/password. The approved optional Create Login Account decision is not implemented yet. The current staff model also lacks Staff Type, Department, Employment Type, DOB, gender, photograph, addresses, emergency contact, reporting manager and branch/work location; the architecture gate now lists these for a reviewed future schema design.
- Audited the roadmap navigation counts against the actual Staff Management UI and corrected the documented nine permission-gated workspaces and nine profile tabs (Workload & Timetable is permission-conditional).
- Corrected Staff Directory completeness classification: only explicit `profile_complete=true` counts as Complete; false or unknown values count as Incomplete in filters, summary metrics, directory status and CSV. Added Playwright coverage with a missing/unknown value. First run [45120632286](https://github.com/TheSumitNain/school-management-system/actions/runs/45120632286) exposed a test setup issue: the previous Disabled account filter remained active while checking the unknown active account. The test now resets account scope to All accounts before profile filtering; rerun [45121009614](https://github.com/TheSumitNain/school-management-system/actions/runs/45121009614) is queued. Backend CI [45120632271](https://github.com/TheSumitNain/school-management-system/actions/runs/45120632271) **PASS**.
- No database migration was added or applied; no persistent database was changed. Document upload/download remains deferred until an external storage service is purchased and approved.
- Implementation checkpoints: ID card workspace `99a91ef`; print styles `97afd0e` / design token correction `958467e`; page integration `3d60270`; strict active/complete eligibility `1dea2c0`; whitespace initials fix `920a41c`; scoped Playwright assertion `1a0d2fd`; print sizing `554ec1f`; print/browser acceptance `4d82932`; mobile/tablet/desktop coverage `13ab625`; responsive regex correction `036ab3b`; import design `e323153`; onboarding roadmap note `b409c61`; roadmap navigation `5811eea`; completeness audit `75b9f04`; audit baseline `819f572`.

---

## Staff Management — school-wide experience history report implementation (2026-11-23)

- Qualifications & Certifications report CI verified: Frontend CI [45116869749](https://github.com/TheSumitNain/school-management-system/actions/runs/45116869749) **PASS** (TypeScript, Vite production build and 81 Playwright tests); Backend CI [45116863949](https://github.com/TheSumitNain/school-management-system/actions/runs/45116863949) **PASS** (all migrations on ephemeral PostgreSQL, Go/PostgreSQL integration tests and `go vet`).
- Added `GET /school/staff/experience-report`, a single school-scoped aggregate endpoint with employment-type/current-role filters, bounded pagination (default 50, maximum 200) and count metadata. It includes historical records for active and inactive employees; school identity comes only from authenticated context.
- Repository authorization independently checks active same-school School Admin role, live `users.read` permission and explicit DENY overrides. Staff profile joins include both principal and school IDs. API and CSV omit free-text experience descriptions.
- Added Reports UI with employment type and current-role filters, current-page CSV export, loading/error/empty states and pagination. Added service validation, PostgreSQL tenant/filter assertions, route permission tests and Playwright acceptance for aggregate requests and safe export.
- Experience report CI verification passed on Frontend CI [45118282737](https://github.com/TheSumitNain/school-management-system/actions/runs/45118282737) and Backend CI [45118282726](https://github.com/TheSumitNain/school-management-system/actions/runs/45118282726). Frontend production build and all 82 Playwright tests passed; backend Go/PostgreSQL integration and go vet passed. No migration or persistent database change was added or run. Document upload/download remains deferred until an external storage service is purchased and approved.
- Implementation checkpoints: repository `0ea9b93` / SQL correction `0507e00`; service `5bde241`; handler `44177ee` / filter validation `495f645`; route `3305e16`; service tests `d8cae5b`; PostgreSQL integration `b1fd9b4`; route permission tests `e22bc9d`; frontend API `c60b387`; Reports UI `2559abe`; Playwright `6c71237`.

---

## Staff Management — qualifications & certifications report implementation (2026-11-23)

- Added `GET /school/staff/qualifications-report`, a single school-scoped aggregate endpoint with record-type and verification-status filters, bounded pagination (default 50, maximum 200), counts by type/status, stable ordering and active-employment scope. School ID is derived from authenticated context.
- Repository authorization independently checks active School Admin role, live `users.read` role grant and explicit DENY overrides. SQL joins records to staff profiles on both principal and school IDs. The report omits credential references, verification notes, contact details and document metadata.
- Added the Reports UI with filters, current-page CSV export, loading/error/empty states and pagination. CSV uses the shared spreadsheet-formula-safe export helper.
- Added service validation tests and PostgreSQL integration assertions for mixed record types, same-school staff identity, status/type filters, pagination, counts and cross-school denial. Frontend Playwright acceptance covers single aggregate request, filters and safe export.
- Latest CI is running/pending on the implementation checkpoint; do not mark complete until both frontend Playwright and backend PostgreSQL integration/go vet pass. No schema migration was added or run. Document upload/download remains deferred until a storage service is purchased and approved.
- Code checkpoints: backend repository `4119da2`; service `052adaa`; handler `e09dc8e`; route `e25f0ba`; repository integration `b38028e`; frontend API `7ab2e37`; UI `b400f44`; Playwright `9ee57cc` / BOM correction `788fb13`.

---

## Staff Management — Reports CI and qualification-report contract (2026-11-23)

- Frontend CI **PASS** — [run 45111164968](https://github.com/TheSumitNain/school-management-system/actions/runs/45111164968): TypeScript/Vite production build and the complete Playwright browser acceptance suite passed on checkpoint `ee1744df0f1ebe41ed1c987fceb866118cc9b9ff`.
- Backend CI **PASS** — [run 45111165045](https://github.com/TheSumitNain/school-management-system/actions/runs/45111165045): the full migration chain applied to disposable PostgreSQL, Go tests including PostgreSQL integration and `go vet` passed on the same checkpoint.
- Extended the backend contract and roadmap with the prerequisite for a school-wide qualifications/certifications report: one paginated, school-scoped aggregate endpoint; bounded SQL queries; safe report fields; filters/count metadata; live read permission; and cross-school/pagination integration tests. This endpoint is **specified only, not implemented**. Do not add N+1 frontend calls or report fake totals.
- Staff document upload/download remains disabled pending private storage and per-request school/staff authorization. No migration was run against a local or persistent database; Academic, Student Management and Settings remain untouched.
- Documentation commits: `077365a` (aggregate report contract), `1921078` (roadmap prerequisite).

---

## Staff academic assignment reporting (2026-11-23)

- Added a current-academic-year assignment report to the Reports workspace. It consolidates active teacher-subject and class-in-charge assignments from existing school-scoped APIs; revoked assignments are excluded.
- Each dataset is fetched only with its own permission (`teacher_assignments.read` or `class_incharge_assignments.read`). The CSV includes only aggregate assignment counts and staff usernames, and only includes columns for permissions held by the viewer. No student data, staff contact details, or new API/schema changes.
- Added Playwright coverage for current-year filtering, revoked-assignment exclusion and CSV export. UTF-8 BOM assertion was corrected. The latest browser CI result is pending; implementation is not yet browser-verified.
- Code checkpoints: report `53ae4e4`; CSV encoding/sanitizer correction `7e5b704`; active/permission-limited export correction `0ff6cb3`; E2E coverage `7b2cfe8`; BOM assertion correction `8de8bb7`.
---

## Staff attendance and leave reporting expansion (2026-11-23)

- Expanded the Reports workspace with month-filtered staff attendance and leave-request summaries, reusing the existing school-scoped APIs. Attendance totals distinguish present, absent, late and half days; leave totals distinguish approved, pending and rejected requests.
- Each report loads only when the viewer has its matching `staff.attendance.read` or `staff.leave.read` permission. No read permission means no request is made for that dataset. CSV exports omit attendance remarks and leave reasons, and neutralize spreadsheet formulas.
- Added Playwright coverage for report rendering, both CSV exports and permission-gated request suppression. CI/browser verification is pending; do not mark this checkpoint passed until the workflow succeeds.
- No API, backend, schema migration or persistent database changes. The reports use existing monthly attendance and date-range leave endpoints.
- Code checkpoints: workspace `443735c`; responsive styles `bde8a11`; Reports integration `0a420ad`; E2E `5320ed6`; BOM assertion correction `62e6687`; CSV sanitizer correction `a282d12`. The first integration CI attempt exposed a TypeScript regex parse error; the sanitizer was corrected and CI for `a282d12` is running.
---

## Staff summary reports workspace (2026-11-23)

- Enabled the Staff Management Reports tab for viewers with live `users.read` permission. It reuses the existing school-scoped staff directory query and shows total staff, active/inactive employment, incomplete profiles and disabled login counts.
- Added a responsive summary and a CSV export that includes only employee code, name, designation, employment status, login status and profile completeness. Mobile numbers, email, passwords and permission data are excluded.
- Added a Playwright acceptance test for summary counts and restricted export fields. The test and frontend CI are pending; this milestone is implemented but not yet browser-verified.
- No API, backend, migration or persistent database changes.
- Code checkpoint: `c0d5301`; responsive styles: `b7caf14`; E2E: `f07589d`.

---

## Staff directory CSV export — formula-injection regression hardening (2026-11-23)

- Extended the existing Staff Directory CSV browser acceptance fixture to use a staff name beginning with a tab followed by a spreadsheet formula. The assertion verifies that the exported cell is prefixed with a protective apostrophe while filtered rows remain excluded and the UTF-8 BOM is preserved.
- The existing export sanitizer already protects formula-leading values after leading whitespace; this checkpoint adds explicit regression coverage for the tab-prefixed case. No runtime code, API, database schema or persistent database changed.
- Commit: [774a74c](https://github.com/TheSumitNain/school-management-system/commit/774a74c12805a71134ae9827b80f78c9ff37ef7f).
- Frontend CI for this test-only checkpoint is not yet confirmed. Do not mark this new assertion verified until the browser suite passes.
- Follow-up workload-report CSV fixture now also covers a formula preceded by ordinary spaces (in addition to the directory tab-prefix case); commit `d165907d30941bf14171b8696aca4d7baa837c4d`. CI remains pending.

---

## Staff Attendance — core register verified (2026-11-22)

- Audited the existing student attendance module and kept it separate; staff attendance uses its own table, routes, API client and Staff Management workspace tab.
- Added V58 migration files for `staff_attendance_records`, same-school composite foreign keys, one-record-per-staff/date uniqueness, Asia/Kolkata future-date trigger, and four dedicated non-delegable `staff.attendance.*` permissions. School Admin grants are applied to existing schools through the protected nested-trigger path and to future schools after V13 role provisioning. Teacher/student attendance grants are unchanged.
- Added daily roster, monthly derived summary, mark and update repository/service/handler APIs. Writes and audit events are transactional; past dates require the dedicated correction permission; duplicate marks conflict rather than overwrite; disabled login does not erase active employment attendance eligibility.
- Added Staff Management daily/monthly UI with shared date picker, permission-aware actions, field-level status requirement, no-op update prevention, correction confirmation, loading/error/empty states and responsive table layout.
- Added migration/permission/date-trigger integration coverage, route permission tests, service validation tests, daily/monthly/audit/cross-school repository integration coverage and Playwright daily-mark/month-summary coverage.
- Frontend CI **PASS** — [run 44979930421](https://github.com/TheSumitNain/school-management-system/actions/runs/44979930421), checkpoint `32df5ead`: TypeScript/Vite production build, centralized design-token check and all **49 Playwright browser tests** passed, including staff search/status filtering, inline validation, individual marking, atomic bulk marking and monthly summary.
- Backend CI **PASS** — [run 44979930424](https://github.com/TheSumitNain/school-management-system/actions/runs/44979930424), same checkpoint `32df5ead`: complete migration chain including V58 applied to ephemeral PostgreSQL, full Go test suite with PostgreSQL integration tests (including bulk rollback and date guard), and `go vet ./...` passed.
- Phase 3 remains open only for downloadable/report views and approved leave/school-calendar integration. The verified scope includes employee search/status filtering, transactional bulk marking, individual marking/correction, monthly derived summary and audit trail.
- V58 has **not** been applied to any local or persistent database. No local migration was run. Academic, Student Management and Settings pages remain untouched.

---

## Staff Management — record edit workflow checkpoint (2026-11-21)

- Added audited PATCH operations for staff qualifications, certifications and employment experience. Each write re-checks live `users.update` authorization, derives school scope from the authenticated context, restricts the target by record + staff + school IDs, preserves verification state, and commits the update with its audit event in one transaction.
- Added matching prefilled Edit forms in the staff profile. Existing validation is applied to edits; API failures leave entered values available for correction. Playwright coverage edits all three record types and checks the updated values.
- Frontend CI **PASS** — [run 44918115850](https://github.com/TheSumitNain/school-management-system/actions/runs/44918115850): TypeScript/Vite build and all **46 browser acceptance tests** passed, including qualification, certification and experience edits. The tested frontend checkpoint is `a8c6b3e0`; later branch changes in this checkpoint were backend-only.
- Backend CI **PASS** — [run 44918463838](https://github.com/TheSumitNain/school-management-system/actions/runs/44918463838), code checkpoint `66339b2b`: full migration chain applied to disposable PostgreSQL, full Go test suite including create/edit/audit/cross-school integration tests, and `go vet ./...` passed.
- Verification actions remain pending: the permission catalogue does not currently contain the proposed dedicated `staff.qualifications.verify` permission. Do not reuse general `users.update` as verification authority. Staff Documents remain blocked pending private storage and authenticated download authorization.
- V57 was applied only to the disposable CI database; no persistent/local database migration was run. Academic, Student Management and Settings pages remain untouched.

---

## Staff Management — qualification records and wizard verification checkpoint (2026-11-21)

- Backend implementation now includes school-scoped create/list APIs for qualifications, certifications and prior experience, with request validation, same-school staff checks and audit events. PostgreSQL integration coverage verifies create/list, audit records and cross-school denial.
- Backend CI on `0175725f` passed: the complete migration chain (including V57) applied to the disposable PostgreSQL 18 CI database, `go test -count=1 -p 1 ./...` passed, and `go vet ./...` passed. This does not apply V57 to any user/local/persistent database.
- Frontend TypeScript, Vite production build and design-token checks passed on `0175725f`. Browser acceptance had 45 passing tests and one failing staff wizard date-picker scenario: after selecting Today, the wizard remained on Employment when the test attempted to continue. The latest change `a9227c8` makes Continue an explicit button action rather than a form submit; its CI run is pending.
- Qualifications & Experience UI currently supports creating/listing records; edit, verification and archive/delete workflows are not complete. Staff Documents remain blocked pending an approved private storage adapter. Staff-scoped academic assignments and History & Activity also remain pending integration.
- The one-time credential handoff is manual copy / do later only; no credentials are auto-sent and plaintext passwords are not persisted.
- Academic, Student Management and Settings pages have not been changed. No migration has been run against the user's local or persistent databases.

## Staff Management — first records API CI checkpoint (2026-11-21)

- Backend CI on `aa0fe50` passed: V57 applied successfully to the disposable CI PostgreSQL database, full `go test -count=1 -p 1 ./...` passed, and `go vet ./...` passed.
- Frontend TypeScript and Vite production build on `aa0fe50` passed, including the design-token check.
- The full browser suite on that commit had 41 passing tests and 4 failing Staff Management tests. Failures exposed stale profile-tab assertions, ambiguous Add Staff selectors, a missing directory navigation in one test, and an Add Staff wizard progression issue. These are being corrected; browser acceptance is NOT green yet.
- Added a dedicated PostgreSQL integration test source for qualification/certification/experience create-list, transactional audit and cross-school denial. It still needs to run in CI.
- The current implementation remains create/list only. Edit, verification, archive/delete and document storage are not complete. V57 has not been applied to the user's local or persistent databases.
- Academic, Student Management and Settings product pages remain untouched.

## Staff Management — Add Staff wizard and employee profile shell (2026-11-21)

- Replaced the single-step Add Employee modal flow with the roadmap's four steps: Staff Identity, Employment Details, Login & Access, and Review & Create. Step transitions validate the visible step; server-side validation remains mapped to the relevant fields on final submission.
- The wizard currently exposes only fields supported by the existing create API: full name, employee code, mobile number, optional email, designation, optional joining date, globally unique username and initial password. New records retain the backend's current Active employment default; no unsupported staff-type, department, profile-only or role-selection fields are fabricated.
- Added a final review summary using the entered values. The employee and staff login are still created together through the existing transactional endpoint.
- After successful account creation, an optional one-time credential handoff appears with an explicit Copy credentials / Do this later choice. Nothing is auto-sent; the password is held only in transient component state for this handoff and cleared when the dialog closes. No password is persisted or logged by this UI.
- Added the eight-tab employee profile shell: Overview, Personal Details, Employment, Qualifications & Experience, Documents, Academic Assignments, Account & Access, and History & Activity. Current profile and employment fields are read from the existing staff record; edit actions continue through the existing validated update endpoint. Role assignment and permission overrides reuse the existing server-authorized components.
- Qualifications, Documents, staff-scoped Academic Assignments and History & Activity are intentionally marked as pending integration. No fake saves, document uploads or fabricated event history are shown. Document upload remains blocked until private storage and resource-specific access checks exist.
- Added Playwright coverage for the four-step create flow, review values, one-time handoff, and profile tabs. Tests are committed but not executed in this environment. Latest commit has no reported GitHub status checks; frontend typecheck, production build and browser run remain pending.
- No backend changes, database migrations, local database changes or edits to Academic, Student Management or Settings were made.

## Staff Management — workspace rebuild started (2026-11-21)

- Completed a source-level Phase 0 audit and recorded the Keep / Extend / Missing / Needs verification map in [Staff Management — Existing Implementation Audit](../product/STAFF-MANAGEMENT-IMPLEMENTATION-AUDIT.md).
- Replaced the old single-table page header with a new Staff Management workspace navigation and a data-backed Overview tab. Overview counts come from the existing school staff API; while the query is loading, counts display as a neutral placeholder rather than false zeroes.
- Added the Staff Directory navigation while retaining the existing employee list, profile edit, account lifecycle, password reset, role assignment and permission-override behavior.
- Connected the Academic Assignments tab to the existing Teacher Assignments page and its existing school-scoped APIs. The tab is shown only when the viewer has teacher-assignment or class-in-charge read permission. The existing Academic Structure page and its data model were not modified.
- Attendance, Leave, Workload & Timetable and Reports remain visible as disabled Phase 1 entries; no fake screens or sample operational data were added.
- Added Playwright coverage for the overview metrics, phase-gated navigation and directory navigation. These tests are committed but have not yet been executed in CI or in the user's local browser. The latest commit has no reported status checks yet.
- This is only the first workspace-shell milestone. The four-step add-staff wizard, eight-tab staff profile, profile-only creation support, credential handoff, qualifications, documents and lifecycle history remain incomplete. No backend code or database migration was changed.

## Staff Management — shared control consistency and browser regression coverage (2026-11-21)

- Replaced the Staff Management joining-date native browser control with the shared IST-aware DatePicker, preserving the optional date-only API value.
- Replaced the employment-status native select with the shared accessible Select and retained its value in the existing form submission contract; field-level server validation remains attached to the control.
- Clarified the create action label, edit action accessible name, and staff search description so they match the actual operations and searchable fields.
- Added Playwright coverage for creating an employee with the shared date picker and editing employment status through the shared Select. This test coverage is committed but has not yet been executed in the user's local browser.
- Frontend typecheck, production build and Playwright execution are pending verification on the updated branch. No backend code, database migration or local school data was changed.

## Local database migration checkpoint — V56 applied (2026-11-21)

- Applied V56 successfully to the local test database `school_management_test` and application database `school_management`; both were independently checked at schema version `56`, `dirty=false`.
- Before applying the migration, created fresh V55 backups: `school_management_v55_20261121_133949.backup` and `school_management_test_v55_20261121_133949.backup`.
- Both backups were restore-tested in separate temporary databases; each restored to V55 with `dirty=false`. Temporary verification databases were dropped after successful checks. Original databases and backup files were not altered.
- V56 restores append-only curriculum/student subject-selection history. Keep revoked selections and soft-deactivated curriculum subjects; do not downgrade once either kind of history exists.

## Platform Admin — read-only audit history (2026-11-21)

- Added `GET /platform/audit-events?limit=50&offset=0`, protected by the live `platform.audit.read` permission and a second repository-level active Platform Admin/system-role permission check.
- The endpoint returns only `platform.*` audit actions initiated by Platform Admin principals or the system bootstrap actor. It includes actor email and school name/code where applicable, but deliberately omits raw audit metadata to avoid exposing unrelated or sensitive payload values.
- Pagination is bounded to 1–100 events per request. The Platform Admin workspace now includes an Audit history tab with loading, empty, retry, outcome, school context and previous/next states. Audit-only Platform Admin accounts can reach the workspace through permission-aware navigation.
- Backend CI **PASS** — [run 44882670480](https://github.com/TheSumitNain/school-management-system/actions/runs/44882670480): complete migration chain, Go tests including PostgreSQL integration, and `go vet`; this run includes the route-level live `platform.audit.read` permission regression test.
- Frontend CI **PASS** — [run 44882457119](https://github.com/TheSumitNain/school-management-system/actions/runs/44882457119): TypeScript/Vite production build and the complete Playwright browser suite, including Platform Admin account lifecycle, school onboarding/delegation and audit-history pagination. Frontend code was unchanged in the later backend-only test commit.
- Verified code checkpoint: `ca7feddf2f1fb04dd3dbb9b493d457c2a00e5b23`. No database migration or local school-data change was made. Authenticated local browser acceptance remains pending.

## Roles & Permissions — page verification checkpoint (2026-11-21)

- School-specific custom roles can be created with field-level validation, reviewed, and assigned only permissions covered by active Platform Admin delegations that permit role assignment.
- Permission grants show whether the grant and underlying permission remain active. Removing a grant requires explicit confirmation; failed create/grant/revoke operations remain recoverable and preserve the form context.
- Built-in system roles are protected from custom-role editing. Read-only users can review role grants but cannot create roles, grant/revoke permissions, or trigger delegation-management requests.
- Frontend CI **PASS** — [run 44871907536](https://github.com/TheSumitNain/school-management-system/actions/runs/44871907536), checkpoint `3985db10d8b7eab2d35a49e323ddf5c3fd7b4b39`: TypeScript/Vite build and all **34 Playwright browser acceptance tests** passed, including custom-role lifecycle, delegated grant/revoke recovery, delegation-load retry, and read-only access.
- Backend CI **PASS** — [run 44871612871](https://github.com/TheSumitNain/school-management-system/actions/runs/44871612871), backend code checkpoint `31bf1bc7ddf33d5c4a886393aaf48722613ac2f4`: full Go tests, PostgreSQL integration tests, and `go vet ./...` passed. No backend code changed after that checkpoint.
- Local authenticated browser acceptance remains for the user; no local database migration or school-data change was made for this page.

## Dashboard — page verification checkpoint (2026-11-21)

- Dashboard metrics are permission-scoped: staff accounts, classes, academic years, and current-year enrollments are requested only when the signed-in principal has the corresponding permissions.
- Current-year enrollment totals are loaded against the active current academic year; when no current year is configured, the dashboard explains why the metric is unavailable. Partial API failures are surfaced without hiding successful metrics.
- Dedicated Playwright coverage verifies all four metric totals and confirms that the enrollment request uses the selected current academic-year ID. Existing responsive coverage checks dashboard and workspace navigation across mobile, tablet, and desktop widths.
- Frontend CI **PASS** — [run 44871612842](https://github.com/TheSumitNain/school-management-system/actions/runs/44871612842), checkpoint `31bf1bc7ddf33d5c4a886393aaf48722613ac2f4`: TypeScript/Vite build and all **33 Playwright browser acceptance tests** passed.
- Backend CI **PASS** — [run 44871612871](https://github.com/TheSumitNain/school-management-system/actions/runs/44871612871), same code checkpoint: full Go tests, PostgreSQL integration tests, and `go vet ./...` passed.
- Local authenticated browser acceptance remains for the user; no local database migration or school-data change was made for this page.

## Settings / Appearance — page verification checkpoint (2026-11-21)

- Appearance preferences include Light, Dark, System, and Automatic schedule modes, with 15 coordinated brand palettes. Preferences are stored locally on this device; no school database setting is changed.
- Automatic scheduling validates distinct Dark/Light start times, uses the device's local timezone, and continues updating the application theme while the Settings page is closed. System mode responds to operating-system appearance changes without reloading.
- Responsive acceptance covers narrow mobile, tablet, desktop, and landscape widths; mode and palette controls remain within the viewport. The schedule form exposes inline validation and accessible error associations.
- Frontend CI **PASS** — [run 44871312360](https://github.com/TheSumitNain/school-management-system/actions/runs/44871312360), checkpoint `0f77d005b5badca9bc177d8a0832335758d8a268`: TypeScript/Vite build and all **32 Playwright browser acceptance tests** passed, including live system-mode changes and automatic schedule transition after leaving Settings.
- Backend CI **PASS** — [run 44871312315](https://github.com/TheSumitNain/school-management-system/actions/runs/44871312315), same code checkpoint: full Go tests, PostgreSQL integration tests, and `go vet ./...` passed.
- Local manual browser acceptance remains for the user. Settings changes are device-local and require no database migration.

## Student Management — page verification checkpoint (2026-11-21)

- Student directory supports search, academic-year and status filters, pagination, new admission, profile editing and safe archive/restore-after-lost-response behavior.
- Student profile workflows cover Basic Details, Parent Details / guardian relationships and shared guardian profiles, address and contact details, medical and physical details, enrollment history, and curriculum/optional-subject selections with permission-aware access.
- The Enrollments view supports year filtering, paginated enrollment records, new enrollment, and promotion while preserving prior enrollment history and recorded attendance boundaries.
- Frontend CI **PASS** — [run 44870000404](https://github.com/TheSumitNain/school-management-system/actions/runs/44870000404), checkpoint `ad383869f1af8cbfca0e069a752c8f79fa79cf07`: TypeScript/Vite build and all **32 Playwright browser acceptance tests** passed, including Parent Details draft isolation, enrollment, promotion, archive recovery, and mobile layout coverage.
- Backend CI **PASS** — [run 44870000355](https://github.com/TheSumitNain/school-management-system/actions/runs/44870000355), same code checkpoint: full Go tests, PostgreSQL integration tests, and `go vet ./...` passed.
- Local authenticated browser/API/database acceptance remains for the user to perform. No local database migration or school-data change was made in this checkpoint; verify a restorable backup before applying any pending migrations.

## Class Curriculum removal review — verified checkpoint (2026-11-21)

- Before a subject is removed from a section curriculum, the preview shows the exact affected-student count and the affected students' names and admission numbers.
- The confirmation request includes the reviewed student IDs. The backend recomputes the affected set in the save transaction and rejects a stale confirmation even when the total count is unchanged but the student membership differs.
- Explicit confirmation is required before the curriculum subject and affected students' current optional choices are removed. Cancel closes the preview without issuing a save request. The confirmed write and its audit event remain transactional; historical curriculum and selection behavior is documented separately from current selections.
- PostgreSQL integration tests cover affected-student details for optional and compulsory subjects and rejection of a same-count/different-student confirmation. Playwright coverage verifies the impact count, names, admission numbers, cancel-without-write behavior, and confirmation payload.
- Frontend CI **PASS** — [run 44870000404](https://github.com/TheSumitNain/school-management-system/actions/runs/44870000404), checkpoint `ad383869f1af8cbfca0e069a752c8f79fa79cf07`: TypeScript/Vite production build and all browser acceptance tests passed.
- Backend CI **PASS** — [run 44870000355](https://github.com/TheSumitNain/school-management-system/actions/runs/44870000355), checkpoint `ad383869f1af8cbfca0e069a752c8f79fa79cf07`: full Go tests including PostgreSQL integration and `go vet ./...` passed.
- No local database migration or live school data change was performed as part of this checkpoint. Verify the local backup and apply any pending repository migrations before manual testing.

## Academic Structure lifecycle safety — verified checkpoint (2026-11-21)

- Academic years close/archive; they are not hard-deleted. Closed years remain readable for historical records, and the current-year flag is cleared when a year is closed.
- Class, section and subject deactivation now each has a school-scoped dependency-impact preview, explicit confirmation UI, a fingerprinted confirmation request, and a transactional backend write that locks the relevant parent/dependent records, rechecks the fingerprint, rejects stale confirmations, changes only the master record's active state, and writes the audit event in the same transaction.
- Section preview includes active/historical enrollments, active section curricula, active teacher-subject and class-in-charge assignments, and affected students. Class preview includes active/inactive sections, active/historical enrollments, active curricula, active assignments and affected students with section/year context. Subject preview includes curriculum references, active teacher assignments, active/historical student selections and affected students with class/section/year context.
- Direct API attempts to deactivate active classes/sections/subjects without a reviewed fingerprint are rejected. Confirmed deactivation does not silently delete or cascade student enrollments, curriculum references, subject choices, sections or assignments.
- Subject deactivation is coordinated with curriculum and student-selection writes: inactive catalogue subjects are not offered for new curriculum/teacher-assignment use, while already assigned inactive subject choices remain visible and are preserved rather than silently cleared. The Student Profile shows the inactive-catalogue status without mobile-width overflow.
- Added PostgreSQL integration coverage for section/class/subject stale-fingerprint rejection and refreshed confirmation, retention of linked records, and transactional audit events. Added browser acceptance coverage for all three deactivation previews, cancellation without writes, explicit confirmation and the academic-year archive flow.
- Frontend CI **PASS** — [run 44863350595](https://github.com/TheSumitNain/school-management-system/actions/runs/44863350595), checkpoint `f42afc2ddbcd51aae7595c03b0f54efbc99dd1d7`: TypeScript/Vite build and all 26 Playwright browser acceptance tests passed.
- Backend CI **PASS** — [run 44863685108](https://github.com/TheSumitNain/school-management-system/actions/runs/44863685108), checkpoint `8543983c132b78818531537471bec6bea06c507e`: full Go tests including PostgreSQL integration and `go vet` passed.
- No migration or live/local database data change was made for these UI flows. The requested Class 4 A/B-only configuration has not been applied to a live school database; any existing extra section must be reviewed and deactivated through this preview/confirmation flow, not removed by an unreviewed data change.
- Timetable, Staff and Attendance pages were not modified as part of this work.

## Subject deactivation dependency preview checkpoint (2026-11-21)

- Added a school-scoped `GET /school/subjects/:subjectID/deactivation-impact` endpoint protected by the live `subjects.manage` permission.
- The preview reports curriculum reference count, active teacher-subject assignments, active and historical student subject selections, and affected students with admission number, class, section and academic year.
- The Subject editor now fetches the impact before any active-to-inactive write, shows the exact counts and affected student list, supports returning to edit without saving, and submits the reviewed fingerprint only after explicit confirmation.
- The backend blocks direct unconfirmed subject inactivation. The confirmed transaction locks the subject and its curriculum references, teacher assignments and student selections, recomputes a fingerprint, rejects stale confirmation, changes only the master subject's active state, and writes the audit event in the same transaction. No curriculum rows, assignments or student choices are silently deleted or revoked.
- Inactive master subjects cannot be added to new curriculum edits, receive new teacher-subject assignments, or be newly selected by students. New enrollment curriculum assignment is blocked while an active curriculum still contains an inactive master subject. Existing assigned students retain their current curriculum snapshots and already-selected inactive optional choices; the Student panel marks these records and allows removal, while the Curriculum editor keeps inactive referenced subjects visible for the separate student-impact confirmation flow. Curriculum edits, teacher assignment creation and student enrollment choice writes take shared locks on master subject rows to serialize them against deactivation.
- Added PostgreSQL integration coverage for preview, stale-fingerprint rejection after an assignment change, successful refreshed confirmation, curriculum-reference retention and audit persistence. Added a handler conflict test and a Playwright subject confirmation/cancel flow.
- Frontend CI **PASS** — [run 44863350595](https://github.com/TheSumitNain/school-management-system/actions/runs/44863350595), code checkpoint `f42afc2ddbcd51aae7595c03b0f54efbc99dd1d7`: TypeScript/Vite production build, design-token check and all **26 Playwright browser acceptance tests** passed.
- Backend CI **PASS** — [run 44863685108](https://github.com/TheSumitNain/school-management-system/actions/runs/44863685108), code checkpoint `8543983c132b78818531537471bec6bea06c507e`: full Go test suite, PostgreSQL 18 integration tests and `go vet ./...` passed.
- No migration or persistent local database change was made.

## Section deactivation dependency preview checkpoint (2026-11-21)

- Added a school-scoped, permission-checked API endpoint `GET /school/sections/:sectionID/deactivation-impact`.
- The preview reports active and historical enrollment totals, active section curricula, active teacher-subject assignments, active class-in-charge assignments, and the list of active students with admission numbers.
- The Academic Structure UI now fetches this preview before deactivation, shows the counts and student list in a confirmation dialog, and offers a safe return-to-edit path. It does not transfer students or revoke assignments automatically.
- Added Playwright coverage for preview-before-write, visible impact details, cancel-without-write, and explicit confirmation.
- Added focused styling for the impact review and documented the preview requirements.
- The final deactivation write now locks the section and all dependent enrollment, curriculum, teacher-assignment and class-in-charge rows, recomputes a dependency fingerprint, rejects stale confirmations, and writes the section state change plus audit event in one transaction. Direct attempts to deactivate an active section without a confirmed preview are rejected.
- PostgreSQL integration coverage verifies that a dependency added after preview invalidates the old confirmation, a refreshed preview succeeds, the enrollment is retained, and the audit event is recorded. Backend CI passed on checkpoint `71f78e0fdb3efcd215dc7185f33784b2d4e36502`; frontend build and all browser acceptance tests passed on checkpoint `58a8df4637960379d89fe2e61260ea9bf92eca64`.
- Class and subject deactivation are now also covered by their own impact previews and transaction guards; see the combined verified lifecycle checkpoint at the top of this document.

## Academic Structure management UX checkpoint (2026-11-21)

- Updated `AcademicStructurePage` so backend `field_errors` are mapped to the matching inline form fields while preserving entered values; the form-level server message and error toast remain available for recovery.
- Success notifications now identify the actual academic record and action (create/update/close/archive) rather than showing a generic “saved” message.
- Academic-year closure is presented as archive/retention, not deletion. Selecting Closed automatically clears the current-year flag; closed years remain visible for historical references and their normal edit action is disabled.
- Class, section and subject inactive-state helper text explains that the records and existing student/curriculum history are retained; no hard-delete operation was added.
- Added Playwright coverage for class creation success, subject server-field-error mapping and preserved input, and academic-year close/archive behavior.
- Added the safe academic-structure lifecycle rules to `docs/product/REQUIREMENTS.md`: no hard-delete for referenced records, dependency impact review, explicit confirmation, transactional stale-impact rechecks and audit logging are required before consequential inactivation/removal.
- Frontend CI **PASS** — [run 44859591969](https://github.com/TheSumitNain/school-management-system/actions/runs/44859591969), checkpoint `5cebd996c01986d91cfe41d5ed2e0f34d90ca182`: TypeScript/Vite production build and all 23 Playwright browser acceptance tests passed.
- Backend CI **PASS** — [run 44859592026](https://github.com/TheSumitNain/school-management-system/actions/runs/44859592026), same checkpoint: complete migration chain, Go tests including PostgreSQL integration, and `go vet` passed.
- No migration or local database changes were made in this checkpoint.
- The remaining items in this historical checkpoint were completed in the combined verified lifecycle checkpoint at the top of this document. Do not hard-delete academic years, classes, sections or subjects.

## Editable section-wise Class Curriculum (2026-11-20)

- Approved product decision: one current curriculum per Academic Year + Class + Section. The School Admin edits that same record; normal curriculum changes do not create V2/V3 versions or reassign student enrollments.
- Class 11 Art, Commerce and Science remain independent section curricula. Compulsory, standalone Optional and Optional Group subject types remain supported.
- V54 introduced safe in-place editing and soft-deactivation with retained selection history. V55 temporarily changed this to hard deletion/current-state replacement; V56 restores the safer V54 policy. Confirmed subject removals now revoke active choices and soft-deactivate curriculum subjects, retaining their linked historical rows.
- Before removal, the UI requests an impact preview. The backend counts active students who selected an optional subject, or all active students in the section who are unassigned or assigned to this curriculum for a compulsory subject. The save request must include the reviewed count; the backend recalculates it under the curriculum lock and rejects stale/missing confirmation.
- Confirmed removals revoke linked active optional selections and soft-deactivate the curriculum subject in the same transaction; historical rows and snapshots remain retained. The student remains assigned to the same curriculum record; choices for retained subjects are preserved. Removing an optional group converts its subjects to standalone optional choices and preserves their current selections; the empty group row is deleted.
- Group-limit edits are rejected if they would invalidate existing active student choices. Changing a subject's optional/group classification is rejected while students have active selections for that subject.
- Backend CI **PASS** — run [44875478815](https://github.com/TheSumitNain/school-management-system/actions/runs/44875478815). The full migration chain through V56, Go tests with PostgreSQL integration, and `go vet` passed, including append-only student-selection history, confirmed soft-deactivation, and safe optional-group cleanup.
- Frontend CI **PASS** — run [44875478781](https://github.com/TheSumitNain/school-management-system/actions/runs/44875478781). TypeScript/Vite production build and all Playwright browser acceptance tests passed, including the Class Curriculum confirmation flow and platform-school delegation onboarding/grant/revoke flow.
- Remaining: pull the verified `work` branch locally, inspect/preserve existing uncommitted changes, create and verify fresh restorable backups of both local databases, apply the pending V52–V56 migrations to test and app databases only after explicit review, restart the API, then perform authenticated local browser acceptance. Local databases remain untouched until the user runs the reviewed migration steps.

## Class curriculum subject types and editor styling (2026-11-19)

- In progress: Class Curriculum now has an explicit three-way subject type in the editor: Compulsory, standalone Optional, and Optional Group. A grouped subject is also optional; only grouped subjects participate in the group's min/max choice limits. Standalone optional subjects can be selected independently per student.
- Added additive/reversible V52 migration. Existing grouped subjects are backfilled as optional, existing ungrouped subjects remain compulsory, and the database selection guard now permits standalone optional choices while still rejecting compulsory choices. A compatibility trigger marks legacy/direct inserts with a group as optional.
- Backend curriculum read/write and enrollment-selection validation now use the explicit optional flag. Added a PostgreSQL integration scenario for standalone optional selection and adjusted Parent registration fixtures to respect V51 school-scoped guardian contact uniqueness (same mobile remains valid in different schools).
- Updated the Class Curriculum UI selector and responsive panel styling. Frontend E2E now exercises compulsory, standalone optional and grouped optional subjects.
- Backend CI **PASS** — latest checkpoint `fd5e9c85b6135fcf2e6c6ed328fe145cc3be7601`: complete migration chain through V52, Go tests including PostgreSQL integration, and `go vet`.
- Frontend TypeScript/Vite production build **PASS** at checkpoint `fd5e9c85b6135fcf2e6c6ed328fe145cc3be7601`. Playwright browser acceptance did not start because Ubuntu package mirrors returned HTTP 503 while installing Chromium system dependencies; this was an infrastructure/package-download failure, not a browser-test assertion failure.
- Updated frontend CI to configure APT retries before Playwright dependency installation. New CI run is executing on `4ef24885244afa6e59e1fa440c1d4aff4cf3a7d3`; browser tests must pass before treating the frontend work as verified.
- Follow-up UI work: Student Enrollment now displays standalone Optional subjects as individual checkboxes (previously only grouped options were rendered), with clear compulsory/optional/group sections and responsive styles. Class Curriculum now summarizes compulsory, individual optional and grouped counts and shows subject classifications in saved-version cards.
- Added/updated Playwright coverage for standalone optional selection, saving individual optional and grouped choices together, and saved curriculum subject classifications. The frontend API payload type explicitly includes `is_optional`. Latest code checkpoint `1d85e746`: Backend CI passed; Frontend TypeScript/Vite build passed, but Chromium setup failed before E2E because Ubuntu package mirrors returned HTTP 503 even after retries. Updated frontend CI to install the pinned Playwright Chromium browser without invoking apt dependency downloads; browser E2E will run on the next checkpoint.
- Next: confirm Frontend CI browser tests, then pull `work`, inspect local changes before merging, run local typecheck/build and apply V52 to the already-restored local app/test databases. Finally verify curriculum save and student-level compulsory/individual/group selection in the authenticated School Admin browser flow before entering dummy curriculum data.

## Guardian contact identity and uniqueness (2026-11-19)

- Approved rule: guardian full names may repeat; mobile number and email address are independently optional but must each be unique within the same school when supplied.
- Duplicate mobile/email saves are rejected on both create and shared-profile edit. The matching field receives an inline error: use another contact address or leave that field blank.
- Mobile comparison removes common display formatting and treats Indian 10-digit, leading-zero and +91-prefixed representations as the same number, while preserving the entered display value. Email comparison is trimmed and case-insensitive.
- PostgreSQL V51 adds school-scoped partial unique indexes and a preflight. It does not merge/delete records; if existing duplicates are found, migration stops and requires manual review. The same contact may exist in separate schools.
- Alternate mobile is not a login identifier and is excluded from the uniqueness rule.
- Future Parent Login reuses the existing guardian mobile/email; no separate contact details are collected. Contact ownership must be verified, and a future School Admin setting controls whether parent login is allowed. Parent OTP/SMS remains deferred.
- V51 migration, backend uniqueness checks, HTTP field errors, frontend create/edit inline feedback, regression tests and product/backend/frontend documentation have been committed to `work`. Do not apply V51 to a persistent local database until duplicate preflight is reviewed and a verified restorable backup exists. Backend/frontend tests and CI verification are still pending.

## Guardian relationship uniqueness and legacy duplicate handling (2026-11-19)

- Approved exactly eight relationship types: Father, Mother, Grandfather, Grandmother, Brother, Sister, Uncle and Aunt.
- Each student may have at most one active guardian link for a given relationship type. The same relationship type remains valid for different students.
- Frontend disables relationship types already active for the selected student. While editing a link, the current link is excluded from duplicate detection so its existing relationship remains selectable when it is not duplicated by another active link.
- Legacy relationship labels are compared and displayed case-insensitively after trimming whitespace (for example, `" father "` displays and behaves as `Father`). New backend writes are normalized to canonical title case.
- Backend validates the allowlist and maps database duplicate-relationship rejection to HTTP 409. The V50 trigger serializes writes on the student row and rejects a second active link of the same relationship type, including writes that bypass the repository.
- Existing duplicate active rows are deliberately retained for human review; no guardian link is automatically deleted or revoked by the application. The previously identified local dummy-data duplicate was manually reviewed: the correct Father link was retained and the duplicate link was soft-revoked by the user with an active same-school staff actor and reason, preserving revocation history. This resolves that identified pair only; any other legacy duplicates still require individual review.
- Added PostgreSQL integration coverage for duplicate inserts and edits, handler coverage for the HTTP 409 response, and Playwright coverage for legacy whitespace/case normalization, all eight choices, disabled duplicate options, and keeping the current relationship selectable in Edit.
- Backend CI **PASS** — [run 44448918406](https://github.com/TheSumitNain/school-management-system/actions/runs/44448918406), checkpoint `14972b8de6c4a96537016c5eac8592ab9d682d42`.
- Frontend CI **PASS** — [run 44448918434](https://github.com/TheSumitNain/school-management-system/actions/runs/44448918434), checkpoint `14972b8de6c4a96537016c5eac8592ab9d682d42`. The edit-mode browser assertion now checks the rendered `Father (already linked)` label while retaining the disabled and selected-state checks.

- Local app and test databases were migrated through V50 and the user verified full Go tests, `go vet`, frontend typecheck and production build. Authenticated browser acceptance against the local app remains a separate final acceptance step.

## Student Management — approved guardian relationship vocabulary (2026-11-18)

- Standardized the guardian relationship selector to exactly eight options: Father, Mother, Grandfather, Grandmother, Brother, Sister, Uncle and Aunt.
- Removed Step-father, Step-mother, Legal Guardian, Foster Parent and free-text Other from new links and relationship edits.
- Enforced the same case-insensitive allowlist in the backend service and repository; accepted values are stored in canonical title case. Unsupported API values are rejected.
- Existing guardian links and history are preserved; this change does not revoke, delete or rewrite existing records.
- Added backend unit coverage for all eight accepted values and rejected legacy/free-text values. Updated Student Management browser coverage to assert the selector contains exactly eight options.

## Student Management — system-wide school calendar timezone (2026-11-18)

- Product decision confirmed: use `Asia/Kolkata` (Indian Standard Time) as the single school calendar timezone for the current India-focused release. Haryana, Delhi, Mumbai and Kolkata share this timezone.
- Added a shared backend `schooltime` package. It embeds Go timezone data so Windows/Linux hosts do not depend on an installed OS timezone database, and includes a fixed IST fallback because India has no daylight-saving transitions.
- Date of birth (including the 130-year lower bound), physical measurement future-date validation, attendance past-date permission classification, frontend date bounds/defaults (including Attendance), and the DatePicker Today action now use the same IST calendar date. Forward migration V49 updates the attendance trigger and both DOB/physical-measurement CHECK constraints to use the explicit `Asia/Kolkata` date rather than PostgreSQL session `CURRENT_DATE`.
- Added deterministic backend and frontend timezone-boundary tests for the instant immediately before and at Indian midnight, updated date-validation integration fixtures to use IST, and asserted that the applied PostgreSQL attendance trigger plus DOB/physical-measurement constraints name `Asia/Kolkata`.
- This is a system-wide default, not a per-school setting. If schools outside India are onboarded, add an explicit per-school IANA timezone configuration before relying on local date boundaries for those schools.
- Backend CI **PASS** — [run 44266629951](https://github.com/TheSumitNain/school-management-system/actions/runs/44266629951): migration chain including V49, all Go tests including PostgreSQL integration, and `go vet ./...`.
- Frontend CI **PASS** — [run 44266398402](https://github.com/TheSumitNain/school-management-system/actions/runs/44266398402): TypeScript/Vite production build and all Student Management browser tests.
- Verified backend checkpoint: `ad322818a129d40d0fc285ab7a119a742e80fac6`; frontend checkpoint: `8fe05148e0a0bd712274737813cb502b448be7d2`.
- Migration V49 has not yet been applied to the user's local databases. Authenticated local API/PostgreSQL/browser acceptance remains outstanding; CI uses disposable databases and mocked browser APIs.

#### Student Management — guardian, health, promotion and profile follow-up audit (2026-11-17)

- Rechecked Parent Details create/edit/link/revoke validation, shared-guardian confirmation, relationship-specific primary/emergency flags, inactive/archived mutation gates, history visibility and related-student permission messaging. The form clears student-specific drafts when switching students; no confirmed defect found.
- Rechecked Medical & Physical details loading/retry, field-level limits, decimal precision, measurement-date requirements, future-date rejection, unchanged-value no-op behavior and student-switch/background-refetch draft preservation. The IST conversion exposed a date-only idempotency comparison that could append a duplicate physical measurement; the repository now compares calendar-date strings without converting either side through UTC, and the PostgreSQL integration test covers retry idempotency.
- Rechecked promotion destination-year filtering, section ownership/loading/retry, admission-number and roll-number validation, promotion-date bounds, API field-error mapping and transaction-backed history preservation. No confirmed defect found.
- Rechecked curriculum subject selection against enrollment identity, saved-choice synchronization, group minimum/maximum constraints, history display, and inactive-student/enrollment read-only behavior. No confirmed defect found.
- Rechecked profile summary and year-wise academic history for permission gating, loading/error retry, current-year enrollment status, historical admission number/date, class/section snapshots and lifecycle dates.
- This was a source-level review; it does not replace authenticated browser acceptance against the local API/database. No speculative behavior changes were made.

## Student Management — academic-year-scoped student directory (2026-11-17)

- Added an Academic Year filter to the student directory for users with `academic_years.read`. The selected year controls which enrollment admission number is displayed and searched; name and student-status filtering continue to work across the school-scoped student identity list.
- Students without an enrollment in the selected year remain visible and are clearly shown as **Not enrolled**. The directory does not borrow an admission number from another academic year or from the legacy student-level field when a specific year is selected.
- The API accepts optional `academic_year_id`, requires `academic_years.read` when a specific year is requested, rejects malformed/non-positive IDs at the handler, validates that the year belongs to the current school, and applies the same year-scoped enrollment projection to both count and page queries. Omitting the parameter preserves the existing current/preferred-enrollment behavior for clients without the year filter.
- Added PostgreSQL integration coverage for selected-year admission search, exclusion of another year's admission number, blank admission number for students without a selected-year enrollment, invalid year input, and rejection of an academic-year ID owned by another school. Added route tests for malformed/non-positive query IDs and Playwright coverage for changing the directory year and displaying **Not enrolled** for a student admitted in a different year. The filter toolbar wraps instead of overlapping other controls at narrower content widths.
- Frontend CI **PASS** — [run 44037028496](https://github.com/TheSumitNain/school-management-system/actions/runs/44037028496): TypeScript/Vite production build, design-token check, and all 12 Student Management browser tests.
- Backend CI **PASS** — [run 44037028302](https://github.com/TheSumitNain/school-management-system/actions/runs/44037028302): complete migration chain, all Go tests including PostgreSQL integration, and `go vet ./...`.
- Tested code checkpoint: `9461627067cb4b67cda85e8b871dd87a223e4766`. Authenticated acceptance against the user's local API/database/browser remains outstanding.

### Student Management — archived attendance history retention (2026-11-17)

- Strengthened the existing PostgreSQL archive lifecycle integration test to record a real attendance mark before archiving the student, then assert that the attendance row remains present after the student's active enrollment is withdrawn.
- The same test still verifies the archive retry is idempotent, the historical enrollment row remains, and any new attendance mark against the archived student is rejected.
- Backend CI **PASS** — [run 44032472405](https://github.com/TheSumitNain/school-management-system/actions/runs/44032472405): complete migration chain, all Go tests including PostgreSQL integration, and `go vet ./...`.
- Tested code checkpoint: `b00b52464376a41453de02be774ae6e1a2801989`. This uses the disposable CI PostgreSQL database; authenticated acceptance against the user's local API/database remains outstanding.

### Student Management — archive/attendance concurrency regression (2026-11-17)

- Added a real PostgreSQL two-operation race test. It holds the permanent student row lock, queues archive first, then queues an attendance mark behind it, and releases the lock. The test verifies archive commits, the waiting attendance mark rechecks the now-archived student and returns `ErrAttendanceNotFound`, the enrollment is withdrawn, and no attendance row is inserted.
- This turns the archive-versus-new-attendance lock-order guarantee from source-level reasoning into an automated concurrency regression check. Existing attendance history is not deleted by archive.
- Backend CI **PASS** — [run 44032106922](https://github.com/TheSumitNain/school-management-system/actions/runs/44032106922): complete migration chain, all Go tests including PostgreSQL integration, and `go vet ./...`.
- Tested code checkpoint: `7d8e66cc32a5f90908e331766c56db2d433c5264`. Authenticated acceptance against the user's local API/database/browser remains outstanding; CI uses an ephemeral PostgreSQL database.

### Student Management — date-picker keyboard and modal focus safety (2026-11-17)

- Extended browser acceptance for the Date of Birth picker to verify keyboard day navigation, Escape dismissal and focus restoration to the date trigger.
- The test exposed a shared DatePicker defect: its document-level Escape listener closed the calendar but allowed the same Escape event to reach the parent Modal, which closed the entire student form before focus could return to the date trigger.
- DatePicker now handles Escape in the document capture phase and stops the event before the parent modal's keyboard handler. The calendar closes, focus returns to its trigger, and the surrounding form remains open.
- Frontend CI **PASS** — [run 44031469376](https://github.com/TheSumitNain/school-management-system/actions/runs/44031469376): TypeScript/Vite production build and all 12 Playwright tests passed, including the new DatePicker keyboard and focus assertions.
- Backend CI **PASS** — [run 44031469470](https://github.com/TheSumitNain/school-management-system/actions/runs/44031469470): complete migration chain, Go tests including PostgreSQL integration, and `go vet ./...`.
- Tested code checkpoint: `8b777ae1d9656d2c6a6d082ec5244326d4e371c1`. CI browser tests use mocked API responses; authenticated acceptance against the user's local API/database/browser remains outstanding.

### Student Management — field-help keyboard accessibility (2026-11-17)

- Extended the Student Management browser acceptance journey to verify that contextual field help opens by click/tap, can be opened by keyboard activation, and closes with Escape.
- The new browser test exposed a real dialog interaction defect: Escape from an open field-help tooltip bubbled to the parent modal and closed the entire Basic Details dialog. The field-help handler now prevents default Escape handling and stops propagation, so Escape dismisses only the tooltip while preserving the form and its unsaved state.
- Frontend CI **PASS** — [run 44030621918](https://github.com/TheSumitNain/school-management-system/actions/runs/44030621918): TypeScript/Vite production build and all Student Management Playwright acceptance tests.
- Backend CI **PASS** — [run 44030621916](https://github.com/TheSumitNain/school-management-system/actions/runs/44030621916): complete migration chain, Go tests including PostgreSQL integration, and `go vet ./...`.
- Tested code checkpoint: `68c7b3ac7d89897b5b0738b3aef189752efc3b10`. CI browser tests use mocked API responses; authenticated acceptance against the user's local API/database/browser remains outstanding.

### Student Management — combined admission and enrollment audit (2026-11-17)

- Rechecked the combined admission handler, service contract and PostgreSQL repository transaction. A new student identity and first academic-year enrollment are committed together; authorization, active academic-year validation, school/year-scoped active section validation, roll-number allocation, both audit events and the enrollment insert all occur in the same transaction. A failure before commit rolls back the combined operation.
- Confirmed the permanent student row deliberately keeps its legacy admission-number column NULL; the admission number is stored on the first year-specific enrollment and projected into the returned student/profile representation. This preserves the approved one-student-identity / one-enrollment-per-academic-year model.
- Verified server-side Unicode character limits for student name (200), year-specific admission number (50) and optional roll number (30), including maximum-length Hindi test values. The first enrollment date is parsed as strict YYYY-MM-DD and checked against the selected active academic year's date range.
- Confirmed duplicate admission-number and active section roll-number conflicts map to their corresponding field-level API errors. No confirmed defect was found in this pass; no speculative code change was made.
- This source/test audit does not replace authenticated local API/database/browser acceptance, which remains outstanding. The `Asia/Kolkata` policy is now implemented for date-boundary validation; authenticated local acceptance remains outstanding.

### Student Management — attendance authorization and date-boundary audit (2026-11-17)

- Reviewed attendance repository and route authorization: list requires `attendance.read`; marking accepts `attendance.mark` or `attendance.correct_past` according to the attendance date; updates accept `attendance.update_same_day` or `attendance.correct_past`. Repository checks additionally restrict records to the caller's school and authorized School Admin / assigned Teacher section scope.
- Attendance writes lock the student row before checking the enrollment and inserting a mark, and audit events are written in the same transaction. Updates lock the attendance row and audit the correction transactionally. Attendance status and remarks are validated server-side; remarks are limited to 500 Unicode characters.
- Resolution (2026-11-18): the system-wide `Asia/Kolkata` policy is implemented. Attendance mark/correction permission checks use the shared school-local date, and migration V49 updates the database attendance trigger to reject future dates against the same IST calendar day. Backend CI and PostgreSQL integration tests pass; local authenticated acceptance remains pending.
- No new confirmed tenant-isolation or permission defect found in this pass. Authenticated local API/database/browser acceptance remains pending.

### Student Management — archived-profile and directory behavior audit (2026-11-17)

- Reviewed the student directory's status/search/pagination contract against the repository query: status is restricted to active/inactive/archived, search is bounded to 100 Unicode characters and matches student name plus the selected/current enrollment admission number, results are school-scoped and deterministically ordered, and page size is bounded to 1–100. The frontend sends a 20-row page and resets the offset when search/status filters change.
- Reviewed archived-profile navigation and mutation gates: archived students remain viewable; Basic Details, Address, Medical/Physical and Parent Details management controls are disabled by the active-status checks, while guardian history remains readable when the caller has guardian-read permission. Guardian relationship/profile mutation controls are gated separately by active student status and guardian-manage permission.
- Archive mutation invalidates the student query namespace, refreshing directory and enrollment data. Existing archive transaction/idempotency and history-retention integration coverage remains the authoritative backend check.
- No new defect demonstrated in this pass; no speculative code change made. Local authenticated browser acceptance remains pending.

# Project Status

## Staff Management — qualifications/documents contract checkpoint (2026-11-21)
- Migration-order correction: project database documentation already describes curriculum migrations through V56. An initially drafted V31 migration pair was removed immediately after detecting the conflict; neither migration was applied to any database. Before adding schema files, verify the exact migration directory head and use the next available version.

- Source review confirms the existing `staff_profiles` foundation and transactional/audited staff account/profile patterns. No staff qualification/certification/experience schema or API was found.
- Added `docs/backend/STAFF-QUALIFICATIONS-DOCUMENTS.md` defining school-scoped education, certification and experience records; proposed API and permission contracts; tenant-isolation, verification and audit invariants.
- Document uploads remain blocked pending a private storage adapter and authorized streaming-download design. No public URLs, web-root uploads or fake upload flows.
- This is a design/documentation checkpoint only: no migration, backend/frontend runtime code, or local/persistent database was changed. Academic, Student Management and Settings remain untouched.



### Student Management — location parent lifecycle locking (2026-11-17)

- Audit found that the V34 hierarchy trigger used `FOR KEY SHARE` when validating a parent location. That lock is compatible with the `NO KEY UPDATE` lock taken when a parent is deactivated by changing only `is_active`, leaving a concurrency window between child creation and parent deactivation.
- Migration V47 changes the parent validation lock to `FOR SHARE`. This serializes child creation against parent deactivation while preserving the existing hierarchy, school-ownership and historical-address rules. The down migration restores the V34 lock mode.
- Added PostgreSQL integration coverage that verifies the applied hierarchy trigger uses `FOR SHARE` and no longer uses `FOR KEY SHARE`.
- Added a two-transaction concurrency regression test: child creation holds the parent `FOR SHARE` lock while parent deactivation attempts its update; after the child commits, deactivation must resume, observe the active child and fail without deactivating the parent. Test fixtures are deactivated during cleanup.
- Backend CI **PASS** — [run 44024624805](https://github.com/TheSumitNain/school-management-system/actions/runs/44024624805): all migrations, Go tests including the concurrent PostgreSQL integration test, and `go vet ./...`.
- Verified code checkpoint: `08158bd53c03a73d1090d759f1efdee3447bf4ae`. Authenticated local API/database/browser acceptance remains outstanding.


### Guardian-link concurrency hardening (2026-11-17)

- The guardian-link transaction now rechecks the guardian's active status under a FOR SHARE row lock after it has serialized on the owning student row. This closes a time-of-check/time-of-use race where a guardian could be deactivated after the initial active check but before a link was inserted.
- Added PostgreSQL integration coverage proving an inactive guardian cannot be linked. The lock also keeps the active status stable through link commit; guardian profile updates wait rather than racing the link.
- The first backend CI run [44011948819](https://github.com/TheSumitNain/school-management-system/actions/runs/44011948819) exposed a stale aggregate guardian-contact audit expectation after the new deactivate/reactivate fixture added two profile audit events. Corrected the expected total to seven in commit `a7c424b1ad06477dba7aa1b87e62013427000030`; backend CI **PASS** — [run 44012966481](https://github.com/TheSumitNain/school-management-system/actions/runs/44012966481). Authenticated live acceptance remains outstanding.

## Active handover — Student Management (2026-11-15)

**Current focus:** finish Student Management only. Parent OTP/SMS/login remains deferred until after the school dashboard; Parent Details in the student record remain required.

### New cross-student profile acceptance coverage — verified (2026-11-15)

- Added a two-student Playwright journey covering unsaved drafts and field-validation errors in Address, Contact, Medical and Physical sections. The test switches from Student A to Student B and verifies that Student B's persisted values load without Student A's drafts or errors.
- Final test commit: `c215c1f52eddc947033bef630f4ecbbbaaff563f` (includes the initial test addition, navigation correction, and assertions that no unintended profile writes or browser errors occur).
- Frontend CI **PASS** — [run 43717701638](https://github.com/TheSumitNain/school-management-system/actions/runs/43717701638): Vite production build succeeded and all 11 Playwright tests passed. The new four-section cross-student test passed in 5.4 seconds; it verified student-specific saved values, cleared drafts/errors, no unintended profile PUTs, and no browser page errors.
- Backend CI **PASS** — [run 43717701635](https://github.com/TheSumitNain/school-management-system/actions/runs/43717701635): complete migration chain, Go tests including PostgreSQL integration, and `go vet ./...` all succeeded.
- This remains mocked browser coverage. Authenticated live acceptance against the local API/database is still separate and pending.

### Parent Details full-browser-reload acceptance — verified (2026-11-15)

- Extended the guardian create/link/edit journey to perform a complete browser reload, sign in again, reopen the student profile, and verify that the updated shared guardian name/contact/profile fields and student-specific relationship flags are restored from the mocked API state.
- Test commit: `ae1e9a3007eddfcb5c2f10f10ddcb6814cc478ca`.
- Frontend CI **PASS** — [run 43718345623](https://github.com/TheSumitNain/school-management-system/actions/runs/43718345623): production build and all 11 Playwright tests passed. The full browser-reload guardian workflow passed in 5.3 seconds; the complete browser suite passed in 48.5 seconds.
- Backend CI **PASS** — [run 43718345636](https://github.com/TheSumitNain/school-management-system/actions/runs/43718345636): all migrations applied to ephemeral PostgreSQL, all Go tests including PostgreSQL integration passed, and `go vet ./...` passed.
- This is mocked browser persistence plus ephemeral-database CI, not authenticated live acceptance against the user's local API/database.

### Optional curriculum subject-selection limits — verified (2026-11-15)

- Extended the student academic-history browser journey to assert that an optional subject group cannot be saved below its minimum or above its maximum, and that correcting the selection re-enables save.
- Test commit: `743970d82dc655e7c63d5a72c1097531ba2cb2dc`.
- Frontend CI [run 43719477558](https://github.com/TheSumitNain/school-management-system/actions/runs/43719477558) reached the new boundary assertions but failed because the expected validation text used `Language` while the fixture group is named `Second language`; the actual UI correctly rendered `Second language`. Corrected the assertion in `9c7dce3feaef57ead8771c7a8c2773f3a3d7ed20`. Backend CI for the original test commit passed in [run 43719477590](https://github.com/TheSumitNain/school-management-system/actions/runs/43719477590). The final component/test commit `2b7e6c38f34f1ba28ca38dd3f3e527392b77fd26` improves fixed-size group guidance to “Select exactly 1 subject” (instead of the grammatically incorrect “between 1 and 1 subjects”). Frontend CI [run 43719842826](https://github.com/TheSumitNain/school-management-system/actions/runs/43719842826) **PASS**: production build and all 11 Playwright tests passed, including optional subject minimum/maximum boundaries and exact-one-subject guidance. Backend CI [run 43719842838](https://github.com/TheSumitNain/school-management-system/actions/runs/43719842838) **PASS**: complete migration chain, PostgreSQL integration suite and `go vet ./...` passed. The final full-stack verified Student Management test checkpoint is now `2b7e6c38f34f1ba28ca38dd3f3e527392b77fd26`.

### Shared guardian profile across linked students — verified (2026-11-15)

- Extended the Parent Details browser journey with a second active student linked to the same guardian. The test verifies that editing the shared guardian profile updates the contact/profile shown under both students, while the second student's own relationship type and primary/emergency flags remain unchanged.
- Final test commit: `cdfb455ec2aa4451d8a94f421ea022ed23cece09`. The initial test addition was `033cd9ee1d7ee45b2009114aaa26c76e76811adf`; CI caught and the follow-up commits corrected the route-matcher regex and dialog-scoped locator.
- Frontend CI **PASS** — [run 43718944849](https://github.com/TheSumitNain/school-management-system/actions/runs/43718944849): production build and all 11 Playwright tests passed in 51.8 seconds. The shared-guardian journey passed in 6.1 seconds, including a full browser reload and verification across both linked students.
- Backend CI **PASS** — [run 43718944872](https://github.com/TheSumitNain/school-management-system/actions/runs/43718944872): full migration chain, PostgreSQL integration tests and `go vet ./...` all passed.
- Browser API responses are mocked; CI PostgreSQL is ephemeral. Authenticated live acceptance against the user's local API/database remains outstanding.

### Latest verified code and CI

- Active branch: `work`; latest frontend/browser and backend verification checkpoint is `77aec36840f4bf4282e516b97679c84609c2704e` (Frontend CI run 44016765201 PASS; Backend CI run 44016765225 PASS).
- Latest Student Management browser/test checkpoint: `77aec36840f4bf4282e516b97679c84609c2704e`. Frontend CI **PASS** — [run 44016765201](https://github.com/TheSumitNain/school-management-system/actions/runs/44016765201): production build and all 11 Playwright tests passed, including SQL `DATE` midnight-UTC rendering in `America/Los_Angeles` across enrollment directory, profile admission/enrollment history and physical measurement history; archived-student Basic Details/Address/Medical/Physical/Parent Details read-only behavior; cross-student profile isolation, retry/preservation and curriculum subject-selection journeys.
- Backend CI **PASS** — [run 44016765225](https://github.com/TheSumitNain/school-management-system/actions/runs/44016765225) on `77aec36840f4bf4282e516b97679c84609c2704e`: complete migration chain, PostgreSQL integration suite and `go vet ./...`. Coverage includes cross-school read/write denial for student identity, Basic Details, Contact, Address, Medical and Physical data; enrollment history/create/promotion; promotion rejection before recorded attendance with field-specific `admission_date` response; guardian email and student-contact email field-error contracts; location directory tenant boundaries; sensitive profile/enrollment/location route permissions; guardian ownership and relationship isolation; cross-school guardian-link revoke denial; archived-student attendance rejection; independent `guardians.read` plus `students.read_basic` enforcement on related-students routes; and attendance route permission alternatives for read, mark, same-day update and past-date correction.
- Earlier frontend implementation fixes include guardian form validation, student-specific state reset, enrollment curriculum identity, Basic Details empty-state cleanup, Address/Health transient-state cleanup and shared profile feedback handling. The latest green checkpoint includes these commits.
- Background-refetch draft preservation is covered for Basic Details, Parent Details, Address, Contact, Medical, Physical and enrollment subject choices. Cross-student browser journeys for Basic Details, Parent Details, Address, Contact, Medical and Physical are all Frontend-CI-verified at `2b7e6c38f34f1ba28ca38dd3f3e527392b77fd26`.
- Authenticated live acceptance remains pending. CI uses mocked browser APIs and an ephemeral PostgreSQL database; it does not verify the user's local API/database.

### Student profile state isolation correction (2026-11-15)

- Added the current `student.id` to the synchronization effect dependencies for Basic Details, Address, Contact, Medical and Physical forms.
- This ensures that switching the active student rehydrates each section from that student's persisted query data even when two students happen to have identical field-value snapshots; unsaved values from the previously selected student must not carry over.
- Code commits: `295faa89cca2ca33cb673a43c1d95b0db2c655f8`, `19c7f5d763823996d2557a9672efc9b55d5cc130`, `f2bee9b6161f2c3d725d8753abd319c54e77d422`.
- These frontend source changes are included in the passing Frontend CI checkpoint `eaed7705bcf14f156a423a157f5f2adebfc5181c` ([run 43712030788](https://github.com/TheSumitNain/school-management-system/actions/runs/43712030788)); authenticated live acceptance remains pending.

### Student form state isolation — active student switch (2026-11-15)

- Basic Details, Address, Contact, Medical and Physical synchronization now includes `student.id`; equal field snapshots across two students no longer prevent the new student's values from loading.
- Parent Details / Guardian management now clears relationship, shared-guardian edit, create, revoke, history-filter and validation drafts when the active student changes. Guardian records themselves remain shared entities; only the student-specific form state is reset.
- Frontend commits: `295faa89cca2ca33cb673a43c1d95b0db2c655f8`, `19c7f5d763823996d2557a9672efc9b55d5cc130`, `f2bee9b6161f2c3d725d8753abd319c54e77d422`, `ba6f03548ac91ccee979d6775d9cc7d583ae2295`.
- The changes are included in the passing Frontend CI checkpoint `eaed7705bcf14f156a423a157f5f2adebfc5181c` ([run 43712030788](https://github.com/TheSumitNain/school-management-system/actions/runs/43712030788)). Background-refetch draft preservation is separately covered by the same suite; authenticated live acceptance remains pending.

### Enrollment curriculum form identity guard (2026-11-15)

- Added `enrollmentID` to the subject-choice synchronization effect in `StudentEnrollmentSubjectsPanel`. If the panel is reused for a different enrollment whose saved curriculum snapshot happens to match, local optional-subject selections and curriculum target are now rehydrated for the new enrollment instead of carrying over the prior enrollment's draft.
- Frontend code commit: `8f0ded6f42e9c0c9ea9595b5fe57e33463b03b41`.
- Verified by Frontend CI on checkpoint `433461bec48f502765b97464ba6e188a9324d687` ([run 43715113384](https://github.com/TheSumitNain/school-management-system/actions/runs/43715113384)); the latest 10-test checkpoint `b6d14c6ed4030724857838ef8cebc131041219ae` also includes it.

### Basic-details empty-state isolation correction (2026-11-15)

- Fixed a student-switch edge case in `StudentBasicDetailsSection`: when the newly selected student has no saved basic-details row, the form now resets to the empty state and clears field errors instead of retaining the previous student's values.
- Frontend code commit: `1df5e2d0b8c1ee67d21b34e88c2572f281889661`.
- Included in the passing Frontend CI checkpoints `433461bec48f502765b97464ba6e188a9324d687` ([run 43715113384](https://github.com/TheSumitNain/school-management-system/actions/runs/43715113384)) and `b6d14c6ed4030724857838ef8cebc131041219ae` ([run 43716057611]); authenticated live browser acceptance remains pending.

### Student-switch feedback cleanup (2026-11-15)

- Basic Details now also clears stale name-save and section feedback when the selected student changes, so validation/success messages from one student's edit are not shown against another student.
- Frontend code commit: `860bf218dc73b5926079a55b318776afbc24c689`.
- Included in the passing Frontend CI checkpoint `b6d14c6ed4030724857838ef8cebc131041219ae` ([run 43716057611]); authenticated browser acceptance against the real API/database remains pending.

### Student-switch stale feedback and transient-state cleanup (2026-11-15)

- Address & Communication now clears stale contact/address field errors, save feedback, location-creator drafts, pending deactivation confirmation and location-search drafts when the active student changes. The new student's persisted address/contact values continue to be loaded by the existing value-snapshot synchronization effects.
- Medical & Physical now clears stale save feedback and validation errors when the active student changes; its existing snapshot synchronization continues to load the selected student's persisted medical/measurement values.
- Frontend commits: `b302d3761b8ddd4f8e65724234eced9eae9dea6f` (Address & Communication), `6b3355f7d7d5b520fd2ca3bf06028c9b09485e11` (Medical & Physical).
- Included in the passing Frontend CI checkpoint `b6d14c6ed4030724857838ef8cebc131041219ae` ([run 43716057611]); authenticated browser acceptance against the real API/database remains pending.

### Editable profile background-refetch draft regression coverage (2026-11-15)

- Extended the main Student Management Playwright journey to trigger a real TanStack Query window-focus refetch and assert that in-progress Basic Details, Address, Contact, Medical and Physical drafts remain unchanged when the server returns the same persisted snapshot.
- Basic Details, Address, Contact and Parent Details wait beyond their 15-second stale window before the focus refetch; Medical and Physical use their configured immediate-stale behavior.
- Test commits: `2f22369bf41901e7efea80227fc36d483ae77754` (Medical and Physical) and `70f24c208f6705021c21f1e4e03ea6df9aa04044` plus `d81947170aeea9fc2f3082bd6fc8bef335ab2277` (Basic Details, Address and Contact, including explicit stale-window waits and timeout protection); Parent Details relationship draft coverage is added in `ce21411d7ea1a52d5c4633a3c57e317f7f268965` with a 120-second timeout for the full journey.
- The initial frontend run on `2f22369bf41901e7efea80227fc36d483ae77754` exposed the name-save feedback race documented below; the run failed for that assertion, and its concurrent backend run was cancelled by the next push. The expanded test and fix are now committed; verify the workflow on the latest branch head. These are mocked browser tests and do not replace authenticated live acceptance.

### Basic Details name-save feedback regression (2026-11-15)

- The first browser run exposed a real UI race: saving a student's name updates the parent student object, which changed the synchronization effect dependency and immediately cleared the success message before it could be observed.
- Restricted the name-form reset effect to the active student identity. Saving a new name for the same student no longer triggers the student-switch reset; switching to a different student still clears stale form feedback.
- Fix commit: `2419d61299a878669392f69f44549a8e45f7ff9a`. Verify the new frontend CI run before treating it as resolved.

### Student profile query refresh and draft-preservation behavior (2026-11-15)

- The shared QueryClient intentionally disables window-focus refetch globally. Synthetic browser focus events did not reliably trigger React Query in CI, so the regression uses the app's real QueryClient to invalidate the appropriate active query family. This exercises the background-refetch path used by successful student/guardian mutations without changing the app-wide focus policy.
- A per-query `refetchOnWindowFocus` override was attempted and then reverted in `eaed7705bcf14f156a423a157f5f2adebfc5181c`. No new network-on-focus behavior is enabled by that experiment.
- The final mocked Playwright suite verifies preservation of in-progress drafts when the relevant active queries are invalidated/refetched; the final cross-student journey also verifies that changing student identity loads that student's saved values and clears prior drafts/errors. Both frontend and backend CI passed on `c215c1f52eddc947033bef630f4ecbbbaaff563f`.

### Root causes fixed

1. Guardian form length errors were not appearing because HTML `maxLength` blocked over-limit input before app validation. Removed those truncating attributes; explicit field-level validation remains. Frontend CI now passes.
2. Guardian revocation was audited twice: V12's database trigger already inserted the audit event, and Go repository code inserted another. Migration V45 now adds only a boolean `has_revocation_reason` to trigger metadata; repository relies on the trigger as the single audit writer. Free-text revocation reason is never copied into audit metadata. Backend integration tests and `go vet` now pass.

### Implemented Student Management scope

Student profile/basic details; address and contact; Parent/Guardian create/edit/link/revoke/history; medical and physical details/history; academic-year admission/enrollment and promotion; class/year curriculum and optional-subject assignment/history; guardian permission and audit boundaries. Implementation does not mean every live workflow has been accepted.

### Remaining before completion

- Complete authenticated browser/live acceptance against the local API for admission, profile edit/reload, Parent Details load/edit/save/reload, address/contact, medical/physical history, enrollment/promotion/curriculum and permissions. Mocked Playwright CI now covers inactive/archived read-only boundaries, including archived Basic Details, Address, Medical/Physical and Parent Details; repeat these checks against the live local API before sign-off.
- Basic Details, Parent Details, Address, Contact, Medical and Physical cross-student draft/error isolation are now explicitly covered by passing Playwright tests.
- Record exact live acceptance results and any remaining defect; only then mark Student Management complete.
- Background-refetch draft preservation is already covered by the mocked Playwright journey for basic details, Parent Details, address, contact, medical, physical, and enrollment curriculum/subject choices; it is not a substitute for authenticated live acceptance.
- Current Playwright acceptance tests use mocked APIs; passing CI does not replace live authenticated acceptance.
- Location master-data follow-up remains. - The official [LGD Download Directory](https://lgdirectory.gov.in/downloadDirectory.do) exposes a state-wise export workflow with options for all districts, all sub-districts, all villages, all Development Blocks and Development Blocks with covered villages, plus date-scoped modification reports. It offers PDF/HTML/XLS/ODT output and requires a human CAPTCHA; the report-generation form is verified, but no actual export has yet been generated/downloaded or its headers inspected. The official [OGD India LGD catalog](https://www.data.gov.in/catalog/local-government-directory-lgd) showed an Updated On date of 2026-11-13 and exposes a ZIP Download action plus a Catalog API entry; the browser lookup did not resolve the ZIP action to an actual archive, so its contents and schema remain unverified. The portal landing-page summary observed on 2026-11-15 reports 790 districts, 7,112 sub-districts, 7,328 Development Blocks and 677,660 villages. The current `backend/cmd/lgdvalidate` normalized CSV schema covers State → District → Sub-District → locality only; it does **not** model the independent Development Block dimension or village-to-block mapping, so it must not be used to approve a full LGD import yet. Next: obtain the official state-wise exports through the portal UI without bypassing CAPTCHA, preserve untouched bytes/checksums and download metadata, inspect actual XLS/other report schemas, then extend the read-only validator to represent District → Development Block and Village ↔ Development Block mappings separately from Sub-District. Review counts, duplicate codes, cross-district mappings and unmapped entities before designing a separately approved import. Do not use third-party derived datasets as authoritative or write location data to the persistent DB during preparation.
- Persistent database migration/acceptance writes are approval-gated. Do not touch the user's persistent `school_management` database without explicit approval and a verified restorable backup.

### Work-session rule

At every new session, reconcile this file, Student Management design docs, backend/frontend testing docs, current branch tip and latest Actions before editing. Continue from the recorded next task; do not restart completed work. After meaningful code changes, record exact commit, tests, CI run and result. Never claim PASS before the exact check finishes. Keep the repository free of temporary clutter.

**Source of truth:** this section is the first document to reconcile at the start of every new work session. Read this file, the Student Management design, relevant backend/frontend testing docs, and the latest GitHub Actions runs before changing code. Do not restart an already completed audit or treat an earlier green run as proof for a newer commit.

**Last reconciled:** 2026-11-17  
**Repository:** `TheSumitNain/school-management-system`  
**Reviewed branch:** `work`  
**Branch:** `work`.  
**Latest frontend/browser checkpoint:** `77aec36840f4bf4282e516b97679c84609c2704e`. Frontend CI run `44016765201` PASS (production build and all 11 Playwright tests, including negative-offset SQL DATE rendering for enrollment and physical measurement history, plus archived-student read-only coverage across profile sections).  
**Latest backend security-test checkpoint:** `77aec36840f4bf4282e516b97679c84609c2704e`. Backend CI run `44016765225` PASS (full migration chain, PostgreSQL integration tests and `go vet ./...`), including cross-school student identity/basic/contact/address/medical/physical data, enrollment history/create/promotion, location directory operations, guardian ownership/relationship isolation, cross-school guardian-revoke denial, archived-student attendance rejection, independent guardian/student-basic permission checks for related-student routes, and attendance route permission alternatives. 
**Latest Student Management acceptance:** 11 mocked Playwright tests pass, covering cross-student draft/error isolation for Basic Details, Parent Details, Address, Contact, Medical and Physical; background-refetch draft preservation; guardian lifecycle and relationship history; academic-year enrollment, promotion and versioned curriculum choices; date-only calendar display under `Asia/Kolkata`; and archived-student read-only behavior across profile sections. The Playwright API is mocked and CI PostgreSQL is ephemeral, so authenticated live acceptance against the user's local API/database remains outstanding.  
**Location master data:** V40/V42 provide the State/UT baseline and source-reference history. The all-India LGD hierarchy is not imported; `backend/cmd/lgdvalidate` remains a read-only normalized-CSV validator. No persistent database writes or migrations are authorized by this status update.

## Student Management — profile form refetch resilience (2026-11-15)

- Address & Communication now synchronizes its address and contact drafts using stable persisted-field snapshots rather than response-object identity. A background refetch returning unchanged values therefore does not reset unsaved user input.
- Basic Details uses the same value-based synchronization for its editable profile fields.
- Medical and Physical sections likewise compare the persisted field values, preventing automatic remount/refetch behavior from erasing an in-progress medical or measurement draft.
- Frontend CI run `43695705443` passed the production build and all 8 Playwright tests; backend CI run `43695705432` passed the complete ephemeral PostgreSQL migration chain, backend tests including PostgreSQL integration, and `go vet`.
- This CI does not replace authenticated browser acceptance against the user's local API/database. Persistent database migration remains approval-gated.

## Student Management — curriculum edit-state resilience (2026-11-15)

- The enrollment subject-choice panel compares saved optional subject IDs by value rather than array reference when synchronizing query data into form state.
- An explicit Refresh action refetches the current assignment and available curriculum without discarding an in-progress checkbox draft when the server's saved selections have not changed.
- Class curriculum editor controls are disabled while a curriculum save is pending, preventing a year/class switch or a new draft from being silently cleared by the previous save's success handler.
- Historical V44 wording; current Playwright coverage verifies current subject-choice save and preservation of an unsaved choice during explicit refresh, with no selection-history UI. Frontend CI run `43694724225` passed the production build and all 8 browser tests, including the Student Management curriculum and Academic Structure editor scenarios.

## Student Management — V44 curriculum repository verification added (2026-11-15)

- Added a PostgreSQL integration journey through the production repository for the active student enrollment: create version 1 with compulsory and optional subjects, read the available curriculum before assignment, save an optional choice, and verify read-after-write state.
- Historical V44 test scenario; superseded by the current one-record-per-section curriculum model and V55 current-choice-only behavior. No V2/V3 curriculum versions or revoked subject-choice history are part of the current workflow.
- This is committed test coverage, not a test-pass claim. Run the full backend integration suite against the disposable `school_management_test` database and verify the exact commit's CI before marking this workflow complete.
- Browser acceptance must verify curriculum setup/editing, first student assignment, selection-limit errors, confirmed subject/group removal, inactive-student read-only behavior, and Parent Details load/edit/save/reload. Student subject-choice history is not displayed or retained. Parent OTP remains deferred.

## Administrator access correction — School Admin guardian permissions (V39; local verification pending)

- Root cause of the missing Parent/Sibling area: the guardian UI and APIs existed, but the School Admin system-role bundle and its runtime allowlist omitted `guardians.read` and `guardians.manage`.
- V39 adds both school-scoped permissions to every existing School Admin system role and updates the school-creation provisioning function so newly onboarded schools receive the same bundle. The immutable system-role protection trigger is removed only around the reviewed migration insert and is recreated immediately.
- Teacher permissions remain unchanged; Teacher system roles receive neither guardian permission. The School Admin runtime permission allowlist and provisioning integration expectations now include both keys.
- Added PostgreSQL integration coverage for existing-school grants, Teacher exclusion and restoration of the system-role immutability trigger. Newly created-school provisioning coverage also expects the updated 53-permission School Admin bundle.
- No guardian/student records are modified. No frontend permission check or backend authorization middleware is bypassed.
- **V39 has been committed to `work` but has not been run against any local database.** Verify it only on the disposable `school_management_test` database first. Do not apply it to the persistent `school_management` database without separate explicit approval and a verified backup.
- **Platform Admin cross-school business operations remain an explicit architecture gap:** Platform Admin is a platform-scoped principal, while current school business APIs require a school-scoped staff context. Do not impersonate a School Admin or bypass tenant checks. Implement a reviewed selected-school administrative context with explicit target-school authorization and audit before exposing Platform Admin to school business records.

## Student profile UI and guardian relationship verification (2026-11-14)

- The guardian relationship edit regression test was corrected to assert that the previously selected primary contact is cleared, while the newly selected primary contact remains selected. The backend implementation clears the previous primary only within the same student's active guardian links.
- The full backend CI run on commit `3fd23690` passed: complete migrations on ephemeral PostgreSQL, backend tests including PostgreSQL integration, and `go vet`.
- The database engineering standards in [DATABASE.md](../backend/DATABASE.md) now cover immutable versioned migrations, integrity and tenant constraints, transaction/concurrency rules, query/index performance, fresh-install and upgrade verification, and backup/restore safety.
- Address & Communication and Medical & Physical reuse the `.student-address-tabs` class. Its missing styles have now been added with active, hover, keyboard-focus and narrow-screen states. The frontend production build passed on commit `d4fcf7e0`; backend CI for that exact commit is still pending.
- Source review confirms the Basic Details and Address/Contact save actions intentionally remain unavailable while their initial read request is loading or has failed. This prevents saving blank/default form state over data that could not be loaded. The UI exposes the read error and retry action. The precise cause of the previously reported disabled Save buttons has not been established without a live authenticated browser session; do not remove these safeguards or claim the issue resolved until browser acceptance verifies the read endpoints and permissions.
- Browser acceptance remains pending: verify view/edit permissions, load and retry behavior, successful save and reload persistence for Basic Details, current/permanent address, contact details, and Parent Details. Parent OTP/authentication remains deferred.

## Student Management — approved yearly admission model (V31–V38 schema; application cutover in progress)

- Product decisions are recorded in [Student Management — Domain and Database Design](../product/STUDENT-MANAGEMENT-DESIGN.md): one permanent school-scoped student identity, one enrollment/admission number per academic year, combined initial admission, and independently editable profile sections.
- V31 adds nullable `admission_number` and `admission_date` to `student_enrollments`, a paired-nullability check, a non-empty/length check, and a normalized unique index scoped to school + academic year. Historical enrollments may remain NULL/NULL when their original identity cannot be proven.
- V32 decouples permanent student identity from the legacy school-wide admission number: `students.admission_number` becomes nullable, its school-wide unique index is replaced with a non-unique legacy lookup index, and existing values remain untouched. Its down migration refuses rollback if null or duplicate legacy identities exist.
- The enrollment repository read model now exposes year-specific admission number/date. Attendance projections now read admission number from the enrollment and return an empty value for historical NULL rows. Student-profile reads safely tolerate a NULL legacy number.
- New enrollment and promotion repository writes now require an admission number and admission date, validate both dates against the selected academic year, and write those values with audit metadata. Promotion preserves the prior enrollment and creates the destination-year identity.
- V33 extends the existing enrollment-history trigger so admission number/date are immutable from the moment an enrollment is created, including while active. The existing active-to-terminal transition remains allowed without rewriting identity; a dedicated PostgreSQL integration test covers both rules.
- New student creation now has one transactional repository operation that creates the permanent student identity (legacy admission number NULL), its first year-specific enrollment, and both audit events. The `POST /school/students` route now uses this combined operation; an enrollment uniqueness conflict rolls back the student insert.
- Student directory/profile reads now display and search the current academic year's enrollment admission number. If a student has a current-year enrollment with unknown legacy admission identity, the directory deliberately shows no number rather than incorrectly carrying forward an unverified old-year value. Attendance and enrollment lists also expose the enrollment-level number.
- The Student Management page now uses a guided first-admission form (student name, admission number, academic year, section, optional roll number and admission date) and requires year-specific admission number/date when enrolling an existing student.
- Admission/enrollment conflict handling now identifies the exact V31 year-scoped admission-number unique index and V17 active-section roll-number unique index instead of treating every PostgreSQL unique violation as the same field error. The API returns structured `field_errors.admission_number` / `field_errors.roll_number` responses; the frontend preserves entered values and displays each conflict directly beneath its field for first admission, subsequent enrollment and promotion. Focused backend tests ensure unrelated unique constraints remain generic, and the mocked browser journey verifies both conflicts → inline feedback → successful retry without creating a partial student.
- Admission conflict coverage now also exercises the HTTP handler contract directly: duplicate admission and roll constraints return HTTP 409 with exactly one matching `field_errors` key, while unrelated academic conflicts remain generic and do not claim a field. The browser journey additionally verifies that correcting either field clears its inline server error. Backend CI passed the full ephemeral PostgreSQL migration chain, all backend tests and `go vet` at `6ceb467`; frontend CI passed typecheck/build and all 6 Student Management Playwright tests at `5f70401`.
- The student directory now opens a profile detail view showing the permanent student identity and year-wise enrollment history, including each year's admission number/date, class/section, roll number and enrollment lifecycle dates. Address & Communication and Parents & Siblings are launched as separate profile-section actions; the directory row no longer carries redundant section shortcuts.
- V34 adds tenant-aware hierarchical locations and separate current/permanent student address records. Backend APIs support location search/add/deactivate and address read/update; the frontend now has an independently editable Address & Communication section with dependent State → District → Block/Tehsil → Village/City selectors and school-owned additions. At V34, no guessed national geography catalogue was seeded; V40 later adds only the verified national State/UT reference list.
- V35 adds optional primary phone, alternate phone and email contact details with live read/update permissions, audit metadata that excludes PII values, and a Contact Details tab in the same independently editable profile section. Phone/email values are intentionally non-unique.
- The Parents & Siblings section now reuses the existing V11 guardian model: staff can create guardian contacts, link multiple guardians with relationship/primary/emergency flags, and revoke links with reasons while retaining history. Existing V12 partial uniqueness allows a revoked relationship to be re-established as a new history row. A related-student list is derived from active shared guardian links and explicitly does not claim biological sibling status. Parent OTP/login remains deferred.
- V36 adds optional Medical and Physical profile sections. Medical data includes blood group, allergies, known conditions, ongoing medication notes and emergency medical notes; every edit preserves the previous snapshot in append-only version history. Physical data is a dated append-only measurement history for height/weight and optional vision/physical notes; new measurements never overwrite old ones.
- V37 adds an optional one-to-one Basic Details profile section for date/place of birth, gender, nationality, religion, social category, EWS status and school registration number. It is not required during admission; reads require `students.read_sensitive`, writes require `students.update`, and audit metadata records field-presence flags rather than demographic values. Aadhaar is intentionally excluded. The section is linked from Student Profile and supports view-only access.
- V38 extends school-owned guardian contacts with optional alternate mobile, occupation, education and workplace/organization fields. These details belong to the guardian identity and are shared across linked students; relationship type and primary/emergency flags remain per-student relationship data. Existing guardian rows remain valid with NULL optional fields. Student address remains managed in the separate Address & Communication section; no duplicate guardian address is stored. The user locally verified the V38 migration, full backend test suite, `go vet`, frontend typecheck and production build on 2026-11-14. The V38 down migration refuses rollback once optional guardian profile data exists, preventing silent data loss.
- Medical/physical reads use `students.read_sensitive` and are audited; updates use `students.update` and are audited with version/presence metadata only. Health values and notes are excluded from audit metadata, Teacher access is denied, and sensitive query caching is disabled on the frontend. Documents remain deferred until private storage and document-specific access controls are designed.
- **User-reported local verification (2026-11-14, after pull through `2a5da95`):** with `DB_NAME=school_management_test` and `RUN_POSTGRES_INTEGRATION_TESTS=1`, `go run ./cmd/migrate` applied the full migration chain successfully through V37; `go test -count=1 -p 1 ./...` passed across all backend packages; and the chained `go vet ./...` completed without an error. `GOTMPDIR=D:\\go-test-tmp` was used to avoid Windows temporary test-executable cleanup conflicts. This verifies the disposable test database and backend code only; it does not verify the frontend in a browser.
- **GitHub Actions verification (2026-11-14):** backend CI passed on commit `429985b`, including all migrations on an ephemeral PostgreSQL database, full backend integration tests, and `go vet`; frontend CI passed on commit `7599c3c`, including dependency installation, design-token checks, TypeScript and production build. The V34 backend migration/API passed GitHub CI on commit `13d1a4d` (PostgreSQL migrations/integration tests and `go vet`); the V34 Address & Communication UI passed frontend CI on commit `4900836` (design-token checks, TypeScript and production build). V35 contact-details backend passed GitHub CI on commit `e2e0cac` (migrations, PostgreSQL integration tests and `go vet`); its frontend tab passed on `3375631` (design-token checks, TypeScript and production build). Parents & Siblings backend, shared-guardian query, revocation/re-link history integration tests passed backend CI on `610a6ee`; the complete frontend section passed design-token, TypeScript and production-build CI on `1a86c88`. V36 revised schema and repository passed backend CI on `853b3f8`, including the full migration chain, PostgreSQL integration tests and `go vet`; coverage includes medical version snapshots, append-only physical measurements, audit metadata privacy, database constraints and Teacher access denial. The profile and health frontend passed design-token, TypeScript and production-build CI on `17508c4`, including the version/measurement history UI and duplicate-save protection. User-local V32–V37 migration and backend test verification passed on 2026-11-14; frontend/browser acceptance remains pending.
- V37 Basic Details schema, repository, API routes and UI passed GitHub CI: backend on `def28e6` (full migration chain on ephemeral PostgreSQL, all backend/integration tests and `go vet`), frontend on `f4d53ce` (design-token checks, TypeScript and production build). The V37 integration test verifies optional profile persistence, same-school authorization, normalized registration-number uniqueness, immutable creator/identity, deletion protection and audit metadata that excludes demographic values. User-local V32–V37 migration and backend test verification passed on 2026-11-14; frontend/browser acceptance remains pending.
- **Application cutover remains in verification:** V32–V38 migrations and backend integration tests have passed in the user's local disposable `school_management_test` database; `go vet`, frontend typecheck and production build also passed for commit `9c07309`. Existing guardian profile editing has since been added through the existing `PATCH /school/guardians/:guardianID` route; that latest edit workflow and its follow-up status-preservation changes await a fresh local verification. The end-to-end browser workflow, role-by-role acceptance and document profile sections remain pending. The combined-admission and profile APIs are implemented and covered by backend tests, but the end-to-end browser workflow, frontend production build after this pull, and role-by-role acceptance remain pending. Document profile sections remain future implementation work.
- The persistent `school_management` application database has not been migrated by this work. Do not apply V32 or any pending migration to it without explicit approval and a verified backup.

## Staff Management — employee profile workflow implemented

- V28 adds the separate `staff_profiles` table. Full name, employee code, designation and one mobile number are required; email and joining date are optional. Employee codes are case-insensitively unique within each school.
- V29 makes employee inactivation disable the canonical staff principal, increment its token version and revoke active refresh sessions. V30 prevents any staff-login reactivation unless a complete employee profile exists with Active employment status.
- New staff creation requires employee details and creates the login account plus profile in one database transaction. Employee-code conflicts and profile failures cannot leave orphan login accounts.
- Staff listing includes employee details and a `profile_complete` indicator. Existing staff accounts remain intact and are shown as incomplete without fabricated profile data.
- Employee profiles can be edited independently of login credentials. Inactive employment disables login; returning employment to Active does not automatically enable the account. Explicit enablement with a temporary password requires a complete Active profile.
- The Staff Management UI provides the employee form, field-level validation, employee/profile listing, separate employment/login statuses, and hides login enablement for incomplete or inactive profiles.
- Profile changes do not delete academic assignments, attendance, timetable records or other history. No staff profile deletion operation is provided.
- Backend CI (fresh PostgreSQL migrations, full Go tests including PostgreSQL integration, and `go vet`) and frontend CI (TypeScript and Vite production build) are verified on the latest implementation commit. CI uses an ephemeral database; no persistent local database has been migrated by this work.

This file is the current implementation-status reference. Older checkpoint notes must not override it. Verification statements below distinguish repository inspection, user-reported local checks and real browser/database operations.

## Latest academic UI correction — section medium and date selection

- The shared date-picker parser now correctly recognizes ISO dates selected from the calendar, so selected academic-year start/end dates render visibly in the field. This fix is in commit `40a3d70506c6c1e07e181c40adedf0de5b5d45d2`.
- Migration V27 adds nullable section medium metadata restricted to `hindi` or `english`. Section names remain independently customizable. The section create/edit form exposes an optional Medium of instruction field, and the section list displays it.
- Backend persistence, validation, audit metadata, API handling and frontend form support have been updated. Frontend CI passed on the initial implementation commit; backend CI verification for the latest commits must be checked before local acceptance.
- Section-optional student enrollment/default-group behavior and stream metadata are design decisions still requiring implementation and verification. Do not treat those as delivered yet.

## Delivery scope and current priority

- **Phase 1:** Complete web product for Platform Admin, School Admin and school staff.
- **Immediate priority:** Complete the School Admin workspace and verify its end-to-end operational workflows.
- **Phase 2:** Parent and Driver experiences only after Phase 1 school web delivery.
- **Parent OTP/SMS:** Explicitly deferred. Do not implement parent OTP login, SMS delivery or parent-facing authentication now. Preserve existing guardian/parent relationship foundations without expanding this workstream until Phase 2 is approved.
- **Scale target:** 25–30 schools and 400–500 students per school; capacity is not yet load-tested.

## Current verification task — persistent authenticated sessions (implementation pushed; local acceptance pending)

The persistent-session/MFA policy has been implemented on this branch and pushed to GitHub. Backend GitHub Actions passed on code/test commit `b3af5904bd6e862aa261ee519a22effcacf2377a`, including application of all migrations to an ephemeral PostgreSQL database, backend tests with PostgreSQL integration, and `go vet`. Frontend CI passed on commit `6541584154c554e6ea662bdb9c78ac1ce27206a1`.

The frontend already restores a session at app startup by calling the refresh endpoint with the same-origin HttpOnly cookie; this was verified by source inspection, not by a fresh browser close/reopen test. Do not mark the task fully accepted until the user has reviewed and explicitly approved applying the pending migrations (V25–V30 at the time of this reconciliation) to the intended local database after a verified backup, and manually verified browser restart/session restoration, fresh-login MFA, background refresh, cross-tab account/logout behavior and security revocation. Disposable CI migrations do not change the user's local database.

- The refresh cookie is persistent with a 400-day Max-Age and is renewed on each successful refresh. Browser close/reopen and laptop restart restore the session while the browser retains the cookie; browser-enforced retention limits still apply.
- Platform Admin and School Admin must complete mandatory MFA on every fresh login. MFA must not be repeated during background access-token refresh or restoration of an existing valid session.
- The 30-minute administrative idle timeout and server-side absolute refresh-session expiry have been removed. Protected requests and refresh continue to validate the active session family.
- A session remains valid until the user manually logs out or a security/account event requires revocation (for example, password/security reset, account disablement or confirmed compromise).
- Manual logout must revoke the session family. Preserve opaque refresh-token rotation, replay detection/family revocation, transaction/concurrency protections, HttpOnly + Secure cookie policy, cross-tab logout synchronization, principal token-version checks and live database-backed RBAC authorization.
- Backend session lifecycle, persistent-cookie policy, regression/integration tests and backend/frontend security documentation have been updated. Automated browser close/reopen and interactive MFA acceptance remain pending locally.
- Continue development on the agreed `work` branch; keep `main` stable and merge only a completed, verified feature.

## Future product direction (documented, not current implementation scope)

- **Self-service school registration is deferred until the School Admin dashboard and the Phase 1 school web experience are complete and stable.** Do not build public registration, email-verification onboarding, or self-service tenant creation during the current workstream.
- The current supported school-creation path remains Platform Admin-assisted onboarding. Complete and verify that path first, including its real PostgreSQL transaction and failure handling.
- When the deferred self-service phase is approved, schools should be able to register and create their own initial School Admin account without manual Platform Admin intervention. Email ownership verification will be required, but email verification alone must not be treated as proof that an institution is genuine. Abuse controls and any school-authenticity review policy must be designed before release.
- Platform Admin-assisted onboarding must remain available for assisted/special-case onboarding.
- Both onboarding entry points must call one shared, server-authoritative school-onboarding service so tenant creation, initial role provisioning, transaction boundaries, validation and audit behavior remain consistent.
- The public school website is also a future product capability and should use the same product domain (school-specific paths such as `/s/{school-slug}`); do not introduce a separate domain per school as a requirement.
- Record this direction in the roadmap only. Do not create placeholder registration routes, forms, mock flows or database changes before the deferred phase is explicitly started.

## Repository reality

- Backend: Go + Gin, PostgreSQL + pgx/pgxpool.
- Frontend: React + TypeScript + Vite. A working frontend source tree exists, including the shared application shell, session-aware login/MFA flow, theme support, Platform Admin screens and School Admin feature pages.
- Deployment: production deployment architecture and operational controls are not yet complete.

## Implemented backend capabilities

### Identity and session security
- Principal-aware staff and Platform Admin authentication.
- JWT access tokens with database-backed principal/token-version checks.
- Opaque refresh tokens, rotation, replay/family revocation, transaction-lock concurrency protections, and protected-request refresh-family validation.
- Mandatory TOTP MFA for Platform Admin and School Admin, recovery-code workflows, attempt lockout/auditing, and versioned TOTP encryption-key rotation.
- Staff and Platform Admin password lifecycle, temporary-password enforcement, token-version invalidation and session revocation.
- Login lockout, IP rate limiting and breached-password checks.

### RBAC and platform administration
- Live database-backed permission resolution on protected requests.
- System/custom roles, scoped delegation, exact-delegation-bound grants, user ALLOW/DENY overrides and audit events.
- Route-level permission middleware and repository/database guards against self-escalation.
- Platform Admin lifecycle and transactional school onboarding with school system-role provisioning.
- `GET /auth/me` returns current effective permission keys for Staff and Platform Admin principals as a frontend navigation hint; server authorization remains authoritative.

### Selected school workflows
- School-scoped staff account lifecycle and password reset.
- School-scoped system/custom role management, permission delegation and staff permission overrides.
- Academic years, classes, sections, subjects, teacher-subject assignments and class-in-charge assignments.
- Student records, enrollment, promotion/history and teacher roster restrictions.
- Attendance APIs with targeted permission and scope checks.
- Timetable current-year lookup, period definitions and weekly section schedules, including active teacher-assignment validation, period-overlap prevention, class/teacher double-booking constraints, Teacher-scoped reads and atomic audit writes.
- School-scoped guardian management APIs and parent/guardian eligibility foundations.

## Frontend implementation present on the reviewed branch

- Shared login and authenticated application shell with role/permission-aware navigation.
- Platform Admin account list and school onboarding form.
- School Admin pages for staff accounts, roles/permissions, academic structure (including teacher-subject and class-in-charge assignment management), students/enrollments, attendance and timetable period/schedule management. Teacher accounts with `timetable.read` can view their own entries for the current academic year without being granted broad `academic_years.read` access.
- Separate page CSS, shared design tokens and Light/Dark theme foundations.
- Typed API modules and TanStack Query-based server state for school administration.
- Student profile summary is read-only; permanent student name editing is placed in the Basic Details section alongside date of birth, gender and other optional personal details. The former standalone “Edit student name” profile action has been removed; this UI adjustment awaits fresh local verification.

The presence of a page or API client does not mean its full browser workflow has been accepted. Continue testing against the real local API and verify every permission boundary. Do not present mock data or frontend-only checks as completed backend workflows.

## Recent verification evidence

### Timetable backend — implementation pushed; frontend pending
- Migration V26 adds school/academic-year-scoped timetable periods and weekly section entries. Composite foreign keys prevent cross-school/year mismatches; database triggers require an active teacher-subject assignment and reject break-period scheduling.
- Database safeguards prevent overlapping period definitions, duplicate section slots and teacher double-booking. A teacher assignment cannot be revoked while timetable entries still depend on it.
- Timetable period and entry APIs enforce live `timetable.read` / `timetable.manage` permissions, restrict Teacher reads to their own scheduled entries, and write audit records atomically with mutations.
- PostgreSQL integration tests verify the V26 schema and overlapping-period rejection. GitHub Actions backend run for `b52513d51c2bc8ba26d54f13c914ddac78bc371b` passed migration application, the full backend test suite including PostgreSQL integration, and `go vet` on commit `b52513d51c2bc8ba26d54f13c914ddac78bc371b`. The timetable current-year endpoint and frontend workspace have since been added; frontend TypeScript/Vite CI passed on commit `f448a871b574a60a6cc8da810adf9d2e648a3495`. The latest backend CI for the current-year endpoint is still running. Manual browser/role acceptance remains pending.


### User-reported local checks
- Full backend: `go test -count=1 -p 1 ./...` passed.
- Backend static analysis: `go vet ./...` passed.
- School onboarding handler tests: `go test -count=1 ./internal/handlers` passed after the latest pull. Windows printed a temporary test executable cleanup warning (`go: unlinkat ... handlers.test.exe`); the test package itself passed.
- Frontend production build passed after the latest pull, including the student-search enrollment updates (Vite 7.3.7; 1,657 modules transformed).
- School onboarding UI required-field checks were manually exercised for school name, school code minimum length, username minimum length and password minimum length.
- Student enrollment selection now uses server-side search (name/admission number) instead of loading only the first 100 students; a student must be selected before submission. The user pulled these changes and confirmed the production build passes.
- Platform Admin login and MFA verification succeeded against the user's `school_management` database.

### Scope and limitations of that verification
- No school was created during onboarding UI validation. A successful real onboarding transaction and live duplicate-code/username checks have not been demonstrated in this workflow.
- The onboarding handler/service tests cover success/error mapping and validation paths, but do not by themselves prove a real database transaction in the user's persistent database.
- The initial Platform Admin list request returned one HTTP 500 followed by HTTP 200; the page subsequently loaded, but the first response's cause has not been established.
- These checks do not prove production readiness, exhaustive authorization coverage or load capacity.
- Never infer the migration version or contents of the user's persistent databases from disposable CI environments.

## Not yet complete

- End-to-end browser verification of all School Admin workflows, including staff creation/role assignment, academic setup, student enrollment and attendance.
- Full browser verification of Platform Admin onboarding, lifecycle and delegation workflows.
- Complete tenant/resource/assignment/field-level authorization coverage across every business module and route.
- Timetable implementation exists; real-data browser and role acceptance remains pending. Examinations and results have no delivered schema, API routes or frontend workflow yet; see [Examinations and Results — Domain Design Proposal](../product/EXAMINATIONS-RESULTS-DESIGN.md).
- Teacher/staff-specific operational screens and assignment-limited browser workflows beyond the new School Admin assignment-management screen.
- Exhaustive HTTP coverage with real JWT signature validation for every protected route.
- Production deployment hardening, least-privilege database grants, monitoring/alerting, backup/restore drills, penetration testing and load/capacity testing.
- Parent OTP/SMS delivery and Parent/Driver Phase 2 interfaces remain deferred and are not current work.

## Safe next sequence

Follow the mandatory [Phase 1 School Operations task-by-task build order](../product/PHASE1-WORKFLOW-ORDER.md). The immediate operational sequence is: verify school/academic foundations → complete/verify subject catalogue → create teacher/staff accounts → assign teachers to subjects/classes/sections → create students and enroll them → finish timetable acceptance using real data → complete attendance → design and implement examinations/results → notices and dashboard integration.

This sequence does not imply that existing modules must be rebuilt. Inspect current code and close missing implementation or acceptance gaps in place. Subject management already belongs to Academic Structure; do not create a duplicate subject module. Timetable implementation already exists and must be preserved while its real-data browser/role acceptance is completed. Student and teacher profile creation may be prepared in parallel after academic foundations, but downstream workflows must respect the dependency gates in the roadmap.

Before production acceptance, complete the pending persistent-session/MFA browser verification and local database adoption only after explicit approval. For each new business module, reconcile authorization against actual routes/repositories and record browser, responsive, accessibility, theme and session acceptance. Parent OTP/SMS and Parent/Driver Phase 2 work remain deferred until Phase 1 school web completion and explicit reprioritization.

## Git and database safety

- Develop on the single ongoing `work` branch. Keep `main` stable; merge from `work` only after feature completion and verification, then synchronize `work` from `main`.
- Do not stage unrelated helper files or commit secrets.
- Do not run migrations against persistent databases without explicit approval.
- Keep `.env`, passwords, JWT secrets, TOTP encryption keys and real student data out of Git.


## Student profile screen corrections — local verification pending

- The directory Edit action now opens the section-based Student Profile workflow; the legacy name-only edit modal has been removed from the page.
- Address reads now include the saved State, District and Block/Tehsil names in addition to hierarchy IDs. The UI can keep previously selected inactive locations visible instead of rendering an empty lower-level selector.
- Added PostgreSQL integration coverage for full address hierarchy read-back after locality deactivation.
- The design document now records the acceptance checklist and confirms Aadhaar remains intentionally excluded from the default profile; document upload/download remains deferred pending secure private storage and dedicated access controls.
- These changes are committed on `work`; run backend PostgreSQL integration tests, `go vet`, frontend typecheck and production build locally before browser acceptance. Do not apply migrations to the persistent application database for this work.


## Student Basic Details sensitive-read audit — 2026-11-14
- Follow-up audit found Address and Contact Detail GET methods were permission-protected but did not create read-audit events. Both now perform permission check, tenant-scoped read and section-only audit insert in one transaction. User ran both targeted PostgreSQL integration tests, the full backend test suite and go vet ./... against school_management_test; all passed. Windows emitted a post-test temporary executable unlink warning, but the targeted and full test commands returned success.

- Basic Details GET now runs its authorization, student lookup, sensitive-profile read and audit insert in one transaction. A successful read records `school.student.basic_details.read` with the student reference and section name only; profile values are never copied into read-audit metadata.
- Added PostgreSQL integration assertions for the read audit event and for absence of personal values in its metadata. User ran `go test -count=1 -p 1 ./internal/repository -run TestStudentBasicDetailsV37PostgresIntegration`, the full `go test -count=1 -p 1 ./...`, and `go vet ./...` against `school_management_test`; all passed.
- Contact Details and Address now have verified transactional read-audit coverage alongside Basic Details. Medical and Physical detail GET methods already use transactional section-only read audits, with PostgreSQL integration assertions for audit counts and absence of health values. Parents & Siblings guardian/list/link/related-student read-audit changes have now passed the user's targeted PostgreSQL integration test, full backend test suite and go vet ./... against school_management_test.
- Aadhaar remains excluded from the UI/API until its dedicated encryption/key-rotation implementation is complete.

## Student Management reference inventory update — 2026-11-14

- Recorded the complete November 13 MySmartSchool reference field inventory: combined admission/enrollment fields; Basic/Personal (including optional Aadhaar number and SR number); Address & Communication; Parents & Siblings; Medical; Physical; Class & Subject; Transport; App Permissions; Documents.
- Aadhaar card image/PDF and other document uploads remain deferred. Aadhaar number itself is intended as an optional field only; implementation is blocked until dedicated application-level encryption/key rotation, masked responses, least-privilege access and audit behavior are implemented. Never store or return the full number in plaintext; Aadhaar must not be mandatory for admission.
- Fixed the stale `updateStudent` reference in StudentManagementPage's busy state after removal of the legacy name-only edit modal. Local frontend typecheck/build must be rerun after pulling this fix.


## Student Parents & Siblings read-audit follow-up — 2026-11-14

- Review confirmed the Parents & Siblings repository read methods were permission-protected and school-scoped but did not create read-audit events.
- Added transactional read audits for guardian directory lists, individual guardian reads, a student's guardian links/history, and students sharing a guardian. Audit metadata contains only section and result count; it excludes guardian names, phone numbers, email addresses and relationship/contact values.
- Added PostgreSQL integration assertions to verify the four read-action families and that guardian contact values do not appear in audit metadata.
- User ran TestGuardianRepositoryPostgresIntegration, the full backend test suite and go vet ./... against school_management_test; all passed. Windows emitted a temporary executable unlink warning after the targeted test, but the test command itself returned success.


## Student directory/profile read-audit follow-up — 2026-11-14

- Review found ListStudents and GetStudent were school-scoped and permission-protected but did not emit read-audit events.
- Added transactional audit events for student directory reads (section and result count only) and individual student profile reads (section only). The list count query, result query, authorization and audit insert share one transaction.
- Added PostgreSQL integration assertions that both read actions are recorded and that student names/admission numbers do not appear in read-audit metadata.
- User verified `TestStudentProfileRepositoryPostgresIntegration`, the full backend test suite (`go test -count=1 -p 1 ./...`) and `go vet ./...` against `school_management_test`; all passed. A Windows temporary executable unlink warning appeared after the targeted test, but the test itself returned success.

## Student create-event audit data minimization — targeted verification passed

- Review found that the student-created audit event stored the raw admission number in JSON metadata. Changed it to record only the boolean `has_admission_number`; the student ID remains the audit resource reference.
- Added a PostgreSQL integration assertion that the create event exists, records the presence flag, and contains neither the student's name nor admission number.
- User pulled commit `69bf4d7` and ran `go test -count=1 -p 1 ./internal/repository -run "^TestStudentProfileRepositoryPostgresIntegration$"` against `school_management_test`; the test passed. Windows emitted a post-test temporary executable unlink warning, but the test command itself returned success.
- **Follow-up full verification (user-reported, 2026-11-14):** after pulling through the create-audit argument fix and status update, the user ran `go test -count=1 -p 1 ./...` with `DB_NAME=school_management_test` and `RUN_POSTGRES_INTEGRATION_TESTS=1`; every backend package passed, including repository and services. `go vet ./...` also completed without errors. Windows printed a post-test `services.test.exe` unlink warning, but the full test command returned success. This verifies the disposable test database and backend code only; it does not verify browser workflows or migrate the persistent `school_management` database.


## Student profile UI review — 2026-11-14

- Confirmed backend automatic roll-number allocation is implemented for combined admission, returning-student enrollment and promotion. Blank values are allocated transactionally after locking the destination section; manual roll-number overrides remain supported. The academic foundation PostgreSQL integration test includes assertions for automatic assignment and manual override, and the user-reported targeted test passed on 2026-11-14.
- Confirmed the promotion API and backend route exist, but the Student Management frontend does not yet expose a promotion action/workflow. This remains a frontend gap; do not treat promotion as end-to-end complete.
- Moved student address/medical profile tab styling into the shared modal stylesheet with explicit selected, hover, focus-visible and mobile states. Removed the duplicate page-level tab rules so styles are owned by the shared modal shell. This is a source-level styling correction only; browser rendering and crash-free interaction still require local browser acceptance.
- User's latest local frontend production build passed before this CSS-only follow-up. Re-run the production build after pulling the new commits; do not claim browser acceptance until manually exercised.


## Student promotion UI and modal tab styling follow-up — 2026-11-14

- Added a promotion action to active enrollment rows for users who have student-update, academic-year-read and class-read permissions. The dialog requires a destination active academic year, destination section, new admission number and date; roll number may be left blank for transactional automatic assignment or entered manually.
- Promotion calls the existing school-scoped backend route. On success, the student enrollment list/history query family is invalidated and the UI reports that the previous academic history is preserved.
- Student address and medical/physical profile tab styles now live in the shared modal stylesheet, with explicit active/pressed, hover, keyboard-focus and mobile layouts. Duplicate feature-page tab rules were removed. This keeps styling with the modal shell used by the profile editors.
- Review also found promotion audit metadata was storing the raw destination admission number and date. It now stores presence flags only, and the PostgreSQL integration test asserts that the raw values are absent.
- These frontend/backend follow-ups have been committed to the work branch. The user's earlier build/test output predates these changes. Run the targeted academic integration test, full backend tests, go vet and frontend production build after pulling; then manually test promotion, profile tabs, edit/view modals, permissions, responsive layout and refresh persistence. No browser acceptance or crash-free claim is made yet.

## Student Management end-to-end audit — 2026-11-14

- User-reported issues: Basic Details and Contact Details Save controls remain inactive after entry; required fields are not consistently identified; the State → District → Block/Tehsil → Village/City location selectors do not load expected data; profile tabs need consistent styling and the full Student Management workflow has not received browser acceptance.
- Source review confirms Basic Details and Contact Details Save controls are disabled while their prerequisite GET query is loading or has failed. Their input controls are not consistently disabled on query failure, so a user can enter values while Save remains disabled. Add explicit loading/error/retry states and prevent editing until existing values are safely loaded; do not bypass the query guard.
- The current status record says V32–V38 were verified in disposable school_management_test, while the persistent school_management application database was not migrated. Basic, contact, medical and address APIs depend on tables introduced by V34–V37. A stale application schema is therefore a strong candidate cause of the failed prerequisite reads and inactive Save controls; confirm the actual application migration version before making a definitive runtime diagnosis. Do not migrate the persistent database until a verified backup and explicit approval are in place.
- V40 now adds source_system/source_code metadata and seeds all 36 India State/UT entries from the Government of India's IGOD State/UT directory (checked 2026-11-14); the migration and its PostgreSQL integration test passed Backend CI. The frontend reads this data from the database rather than hard-coding it. District, Block/Tehsil and Village/City rows remain unseeded; the UI now explains when a reference level is empty and allows authorized school-owned additions. A versioned bulk import from the Ministry of Panchayati Raj LGD is still needed for the full national hierarchy. Do not invent district/locality data or add a runtime dependency on an unverified mirror.
- New UX acceptance rule: every Student Management field visibly says Required or Optional; conditional requirements state their condition; non-obvious fields may show accessible info icons explaining purpose, format, allowed values and restrictions. Help must work with hover, focus and touch. Field errors remain directly beneath their controls. The rule is recorded in the Student Management design and Frontend Architecture documents.
- Scope boundary: this audit/rebuild is limited to Student Management. Preserve Auth, RBAC, academic years, classes, sections and subjects; do not rewrite their migrations or APIs. Preserve student/enrollment/attendance/guardian history. Schema corrections must use additive forward migrations, not edits to applied migration history.
- Code changes are now committed on work: reusable Required/Optional/Required-when-used field labels, contextual help icons, loading/error/retry states for Basic, Contact, Address, Medical, Guardian, academic-year/section and history reads, location empty-state guidance, and V40 State/UT reference data. Frontend CI passed through commit 1ee4eecb. Backend CI passed V40 migration/integration at 0fa6fe5d and the gofmt-only test commit 58dba9fa; the latest frontend-only commit's Backend CI is still running. Browser acceptance and the persistent application-database migration are still pending. Do not apply V40 to school_management until a verified backup and explicit approval are in place.


## Student Management — latest verification (2026-11-14; commit aa8dc03b)

- V40 adds the 36 India State/UT entries from the Government of India IGOD directory as shared canonical location rows, with stable source-system/source-code identifiers and uniqueness constraints. The migration deliberately does not fabricate district, block/tehsil or village/city data; schools can add missing entries through the existing school-owned location workflow.
- V40 has a PostgreSQL integration test that verifies all 36 source-code/name pairs. GitHub Backend CI on `aa8dc03b` completed successfully, including the migration chain, PostgreSQL integration tests and `go vet`; Frontend CI on the same commit completed successfully, including TypeScript and the Vite production build.
- The latest student-profile safety fixes prevent Basic Details and Contact Details values from being edited or saved when their initial profile read fails. Retry controls remain available so the user can recover without accidentally overwriting existing values with empty defaults.
- Guardian management is school-scoped and uses live `guardians.read` / `guardians.manage` permission evaluation in the repository, in addition to route authentication. Guardian profile edits are shared identity updates and intentionally affect every linked student; the UI explicitly warns staff before/after this operation. Relationship type, primary-contact and emergency-contact flags are stored per student relationship. Revocation requires a reason and preserves history.
- Current branch head: `aa8dc03bfb14854184f0bf7a3efaf824fca04ee0`. Auth, RBAC, Class, Section and Subject modules were not changed by this Student Management UI safety pass.
- **Local V39–V40 migration application and browser-level acceptance remain pending.** CI success does not establish that the user's local persistent `school_management` database has these migrations. Do not migrate that database without explicit approval and a verified backup; use only `school_management_test` for local integration verification.

## Shared guardian update confirmation — 2026-11-14

- Added an explicit confirmation step before saving edits to a shared guardian profile. The confirmation explains that the guardian's contact/profile values are shared by every linked student, and the action label makes the multi-record scope clear.
- Validation still runs before confirmation; the update mutation remains protected by the existing live guardian-management permission and invalidates guardian/student query families after success. Relationship-specific values (relationship type, primary contact and emergency contact) remain on each student-guardian link, not on the shared guardian profile.
- Historical verification note: the shared-profile confirmation workflow is now covered by frontend CI run `43692374206`, which passed all 7 Student Management Playwright tests and the production build.

## Student Basic Details date-range alignment — 2026-11-14

- The Date of birth picker now enforces both ends of the same range as the backend: no future date and no date earlier than 130 years before today. This prevents users from selecting values that the save API will reject and makes the field guidance actionable at entry time.
- Historical verification note: the date-range alignment is included in the frontend code checkpoint whose TypeScript/Vite build and 7 Student Management Playwright tests passed in CI run `43692374206`. Live acceptance against the user's persistent database remains pending.

## Student Parents & Siblings editability audit — 2026-11-14

- The student profile exposes Parents & Siblings as a dedicated section in the same student-record workflow. It loads guardian relationships and related students, supports creating/linking guardians, editing shared guardian profile fields with an all-linked-students confirmation, and revoking links with a required reason while preserving history. Parent OTP/login remains out of scope.
- At the time of this audit, the remaining gap was student-specific relationship editing. It was subsequently closed by the authorized `PATCH /school/student-guardian-links/:linkID` operation and the UI below; the active Parent Details workflow now edits shared guardian fields and per-student relationship/contact flags separately. Do not work around relationship edits by changing the shared profile or revoking/recreating links.
- This was a historical implementation note; relationship editing was delivered in the following section and the complete mocked Parent Details workflow later passed all 7 Student Management Playwright tests in CI run `43692374206`.

## Student-specific guardian relationship editing implemented — 2026-11-14

- Added `PATCH /school/student-guardian-links/:linkID`, protected by the existing live `guardians.manage` permission and school-scoped repository authorization.
- Staff can now edit Relationship Type, Primary Contact and Emergency Contact on an active student–guardian link without changing the shared guardian profile or revoking/recreating the relationship.
- Primary-contact selection is serialized by locking the owning student row; choosing a new primary clears the previous active primary only for that same student. Other students linked to the same guardian remain unchanged.
- The update is transactional, restricted to active students and active links, and writes an append-only audit event with before/after relationship values and contact flags. Revoked links cannot be edited; relationship history remains intact.
- Guardian relationship edit forms and action controls wrap responsively inside each guardian card on narrow screens.
- Frontend includes field-level relationship validation, per-student labels/help text, loading/error/success feedback and query invalidation. Backend handler/route tests and PostgreSQL integration coverage include permission enforcement, audit evidence, primary-contact exclusivity and isolation from another student's link.
- The original backend/frontend implementation was subsequently verified by backend CI run `43692087083` and frontend CI run `43692374206`. The browser suite uses mocked APIs; live acceptance against the user's persistent database remains pending.

## Student guardian relationship database editability correction — 2026-11-14

- Backend CI exposed a schema/application mismatch: V12's relationship-history trigger treated `relationship_type` as immutable, so the new authorized relationship-edit repository operation was rejected by PostgreSQL even though its application validation allowed the change.
- Added forward migration V41 to permit edits to the relationship label while keeping student ID, guardian ID, school ownership, row identity, creation time and revoked-history fields immutable. The existing 1–40 character database constraint remains in force.
- V41 retains the same actor/school checks for revocation. The down migration restores the original V12 trigger behavior.
- Backend CI run `43692087083` subsequently passed the full migration chain, PostgreSQL integration suite and `go vet`, including relationship-type changes, primary-contact exclusivity, cross-student isolation, revoked-link immutability, inactive-student restrictions and audit logging.
- This is an additive migration; do not edit V12 or apply V41 to the persistent `school_management` database without the user's explicit approval and a verified restorable backup.


## Student Management verification update — 2026-11-14

- Backend CI for commit 98c10e62 completed successfully: the full migration chain applied to an ephemeral PostgreSQL database, all backend tests including PostgreSQL integration tests passed, and go vet passed. The earlier V41 status entry above is therefore verified; its CI-pending wording is historical.
- The guardian relationship integration test now asserts primary-contact exclusivity against active links only. The include-history query verifies history visibility/count; it is not a historical snapshot of previous field values. A redundant second active-link read was removed.
- The frontend source audit confirms Basic Details and Contact Details Save controls intentionally remain disabled when the prerequisite sensitive-profile GET fails. Do not remove this guard or permit editing against empty fallback values. Retry must recover the read first.
- GET access for Basic Details, Contact Details and Address requires the existing students.read_sensitive permission; corresponding writes require students.update. Keep these existing live permission boundaries unchanged. If the UI still reports a failed read after the local database is current, capture the API error and diagnose the specific endpoint rather than weakening authorization.
- The known local adoption gap remains: the user's persistent school_management database was last reported at migration V24, while student address, contact, medical/physical and basic-details tables are introduced in V34–V37, guardian profile extensions in V38, State/UT reference data in V40 and relationship editability in V41. This is a likely explanation for failed profile reads on that database, not proof of its current version. Do not migrate it without explicit approval and a verified restorable backup.
- Current Student Management gaps: authenticated live browser/API acceptance against the user's persistent database and persistent migration adoption remain pending; the national District → Block/Tehsil → Village/City reference hierarchy still needs an authoritative LGD import. State/UT rows are seeded by V40, but lower-level rows are deliberately not fabricated. Mocked browser create/view/edit/save acceptance is covered by frontend CI; ephemeral PostgreSQL migration/integration acceptance is covered by backend CI.
- Current work remains scoped to Student Management. Auth, RBAC, Class, Section and Subject are unchanged.


## Read-only database adoption preflight — 2026-11-14

- Added `backend/cmd/dbstatus`, a read-only command that reports the configured database name, golang-migrate version and dirty flag. It performs no schema or data writes and exits with an error for dirty or malformed migration state.
- Documented the command in the backend database guide. Use it to establish the actual persistent database version before discussing an upgrade; it does not replace a backup/restore rehearsal or the user's explicit approval.
- The new command is awaiting Backend CI verification. Do not run `go run ./cmd/migrate` against the persistent `school_management` database as part of this preflight.


## Address hierarchy terminology correction — 2026-11-14

- Corrected Student Address labels and help text: the database's `subdistrict` level is now presented as **Sub-District / Tehsil**, not Block / Tehsil. This avoids conflating a revenue sub-district (Tehsil/Taluk/Mandal) with a Development Block, which is a distinct LGD administrative entity.
- The current address path remains State/UT → District → Sub-District/Tehsil → Village/City. A future Development Block field, if required by school workflows, must be a separate optional reference relationship and must not be inserted into the revenue hierarchy.
- Documented official Ministry of Panchayati Raj / OGD LGD entry points for District, Sub-District and Village datasets and the requirement to verify actual official export schema before writing an importer. Community mirrors remain untrusted for production ingestion.
- The read-only `backend/cmd/dbstatus` command and its documentation passed Backend CI on commits a7ea3c3c / 22733318 (migration chain, PostgreSQL integration suite and go vet).
- The terminology change passed Frontend CI on commit 46fe22fe. The follow-up label-only correction and subsequent documentation commits are awaiting their own CI runs. Browser acceptance and the persistent database upgrade remain pending.


## LGD snapshot pre-import validation — 2026-11-14

- Added `backend/cmd/lgdvalidate`, a read-only standard-library CSV validator for a normalized all-India State → District → Sub-District → Village/City snapshot.
- The validator checks exact headers, required values, source-code/name limits, duplicate and conflicting hierarchy mappings, parent relationships, locality types, one-to-one two-character IGOD State/UT crosswalks, and minimum coverage counts. Leading-zero source codes are preserved as strings.
- It does not connect to PostgreSQL and cannot mutate data. The raw official OGD/LGD export schema has not yet been verified; the exact downloaded source file must be preserved and transformed to the documented normalized contract before validation. No community mirror is used as a production import dependency.
- Added unit tests for valid hierarchy parsing, malformed headers/crosswalks, duplicate or conflicting codes/parents, missing hierarchy consistency, and unsupported locality types. Backend CI is pending for the new command and tests.
- No LGD location rows have been imported. A database importer remains gated on a verified official snapshot, reviewed IGOD↔LGD State/UT crosswalk, validation report, and explicit apply mode.

- During source inspection on 2026-11-14, the OGD resource pages were returning sandbox/maintenance or no-result content in the page view, so the live raw export schema could not be independently inspected there. Dataset metadata pages still identify Ministry of Panchayati Raj as owner and describe monthly refreshes, but this is not sufficient to claim the current downloadable file schema is verified. Keep the normalized validator contract separate from raw-export parsing until an actual official file is obtained and inspected.


## Backend CI efficiency and validator test corrections — 2026-11-14

- Backend CI now skips documentation-only changes and uses a branch-scoped concurrency group with cancel-in-progress, preventing stale runs from consuming PostgreSQL runner capacity after new code is pushed.
- The first LGD validator CI run exposed test-fixture mistakes (short header, impossible missing-parent expectations in a denormalized ancestor-row format). The tests were corrected to check the actual contract: exact ten-column header, conflicting source-code/parent mappings, duplicate IGOD crosswalks, and BOM/leading-zero preservation.
- The corrected validator commits are undergoing Backend CI. Do not mark the tool verified until the latest branch-head run completes.

## LGD validator verification — 2026-11-14

- The corrected read-only validator and its test suite passed Backend CI on code commit `98c6acfb72` (workflow run `43593036081`). The ephemeral PostgreSQL migration chain, complete backend tests including PostgreSQL integration, and `go vet` all passed.
- The branch documentation-only HEAD is `ede9692470`; the CI workflow intentionally skips documentation-only changes, so the successful code commit remains the relevant verification target.
- This verifies the normalized CSV validator only. It does **not** verify a parser for the raw OGD/LGD export, import any locations, migrate the persistent local database, or replace browser acceptance.
- Next data gate: obtain and preserve an actual official LGD snapshot, verify its raw schema and source checksum, review the IGOD↔LGD crosswalk and row-count drift, then implement a staged importer with dry-run/report mode before any explicit database apply.

## Guardian directory least-privilege query — 2026-11-14

- Source review found that opening a read-only Parents & Siblings profile also fetched the full active guardian directory, even though the guardian picker is only used by users with `guardians.manage`.
- The directory query is now enabled only when the current user has `guardians.manage`. Read-only staff continue to load the student's linked guardian details through the existing `guardians.read` permission, without requesting unrelated guardian-directory records.
- This is a frontend least-privilege/data-minimization correction; it does not change backend permissions or allow/deny rules. Frontend CI passed on commit `bd9cec3b0f` (TypeScript/design-token checks and Vite production build). Backend CI for the same commit is running; the frontend build is verified, while browser-level role acceptance remains pending. Browser-level role acceptance remains pending.

## Guardian relationship concurrency hardening — 2026-11-14

- Guardian relationship revocation now resolves the owning student and locks that student row inside the same transaction before revoking the active link.
- This uses the same per-student serialization point as link creation and relationship edits, preventing revocation from racing with primary-contact selection.
- The lock intentionally does not require the student to remain active, preserving the existing ability to revoke a relationship for an inactive student.
- Added a PostgreSQL integration regression case that links a guardian, deactivates the student, revokes the relationship, and verifies the revoked relationship remains visible in history.
- Backend CI for commit `f902940b68` is running; the final result will determine whether this concurrency hardening is verified.


## Guardian relationship database invariants — 2026-11-14

- Backend CI for revocation serialization commit `f902940b68` passed: full migration chain, PostgreSQL integration tests (including inactive-student revocation/history), and `go vet`.
- Audit found that the application serialized primary-contact changes but PostgreSQL did not independently enforce the one-active-primary-per-student rule.
- Added V43 partial unique index `ux_student_guardians_active_primary_per_student`; migration preflights existing active primary duplicates and fails rather than silently changing records.
- Added PostgreSQL integration coverage proving a direct duplicate-primary insert is rejected, while existing repository behavior can safely transfer primary status.
- Multiple emergency contacts remain allowed intentionally. The V43 down migration drops only the index and preserves all relationship data.
- V43 migration and new constraint test are awaiting Backend CI. Persistent databases have not been migrated.


## Shared guardian profile propagation regression — 2026-11-14

- Added PostgreSQL integration coverage that edits a guardian's shared name, mobile and occupation after that guardian is linked to two students.
- The test verifies both students immediately read the updated shared profile while their independent relationship type, primary-contact and emergency-contact values remain unchanged.
- This complements existing tests for cross-school isolation, relationship edits, primary-contact uniqueness, revocation and history.
- Backend CI for commit `0efba97f51` is pending. No persistent database has been migrated.

## Student profile repository regression coverage — 2026-11-14

- Backend CI for commit `3f51290f2906262e85f4513525ad76c76dafbc46` (workflow run `43597056423`) passed: full migration chain on ephemeral PostgreSQL, all backend tests including PostgreSQL integration, and `go vet`.
- Added address save round-trip coverage that verifies updated current-address fields, preserves the independent permanent-address `same_as_current` setting, and checks the address-update audit event.
- Added contact save round-trip coverage that verifies primary phone, alternate phone and email persistence and checks the contact-update audit event.
- Existing V36 integration coverage verifies medical profile version snapshots, append-only physical measurement history, invalid measurement rejection, cross-school read denial, teacher health-data denial, and audit metadata that excludes private health values.
- Existing V37 integration coverage verifies basic-profile save/read, registration-number normalization/uniqueness, immutable identity/creator fields, cross-school read denial, and value-free audit metadata.
- Source review confirms address/contact/basic/medical/physical saves are separate transactional operations; all writes require live `students.update`, sensitive reads require `students.read_sensitive`, and each write locks the owning student row before mutation. Existing tenant and sensitive-data boundaries remain unchanged.
- No persistent database was migrated. Browser-level create/view/edit/save acceptance remains pending; do not claim full UI acceptance based on repository tests alone.

## Student Management view-switcher accessibility — 2026-11-14

- Student Directory / Enrollments switcher now uses a labelled button group with `aria-pressed`, matching its actual interaction model. It no longer advertises an incomplete ARIA tablist without tabpanel and keyboard-roving-focus behavior.
- Existing visual styling, permission-based visibility, and view-switching callbacks are unchanged.
- Frontend CI for commit `233fa27595dd2336edc23f21b7765a701152dbf2` (workflow run `43597474039`) passed: design-token/style checks, TypeScript project build, and Vite production build.
- Backend CI for the same commit (workflow run `43597474026`) was still running when this status entry was written.
- Browser-level Student Management acceptance remains pending; no claim of end-to-end browser verification is made.

## Student profile edit navigation — 2026-11-14

- Closing Basic Details, Address & Communication, Parents & Siblings, or Medical & Physical section now returns to the same student's profile instead of dropping the user back to the directory.
- This avoids repeated student searches when completing multiple profile sections in one session. Existing modal close/pending guards and permission checks are unchanged.
- Frontend CI for commit `478af7360832d5210d5a387e573f4839cde7d642` (workflow run `43597540743`) passed: `npm ci`, design-token/style checks, TypeScript project build, and Vite production build.
- Backend CI for this commit is queued/pending; no backend source changes were made.

## Student Management browser acceptance baseline — 2026-11-14

- Added a Playwright Chromium browser test and CI execution on Ubuntu 24.04 LTS. The runner is pinned to Playwright `1.56.1`; it is installed ephemerally in CI so the production dependency lockfile remains unchanged.
- Browser acceptance workflow run `43599136283` passed for commit `9a1d4f8b545a`: frontend style-token checks, TypeScript/Vite production build, Chromium installation, and the Student Management browser test.
- The browser test signs in with a test-only mocked staff session, admits a student with a blank roll number (automatic assignment path), verifies directory refresh and academic history, opens/closes Basic Details, opens Parents & Siblings, and checks that the same student profile remains available after closing each section. It also fails on uncaught browser exceptions.
- All `/api` calls in this browser test are intercepted with in-memory fixtures. It does not connect to or mutate the local/persistent school database; backend PostgreSQL integration tests remain the source of truth for persistence, tenant isolation and audit behavior.
- Failure screenshots and traces are retained as a seven-day GitHub Actions artifact. No generated test output is committed to the repository.
- Browser coverage is now in CI; manual acceptance against the user's configured local API/database remains a separate final verification step.

### Parent relationship browser coverage follow-up

- Expanded the Playwright test to return an existing linked guardian and verify the guardian name, relationship, primary-contact and emergency-contact labels render.
- The test edits the relationship from `Father` to `Legal Guardian`, verifies the PATCH payload updates only that student's relationship record, and confirms the updated label renders after query refresh.
- Frontend CI run `43599397403` passed for commit `43ea1aef0f5663053b806a393c2f3aec811cfcba`, including the expanded parent relationship browser flow.
- Guardian profile shared-field editing (which affects every linked student) remains separately protected by its confirmation flow; this smoke test deliberately does not mutate shared guardian details.

### Address, contact and physical-details browser coverage follow-up

- Expanded the same Chromium acceptance test to open Address & Communication, save a primary contact phone number, and verify the saved value in the mocked API state.
- Expanded Medical & Physical Details coverage: the test checks the restricted-health privacy notice, switches to Physical Details, confirms invalid height and missing measurement date errors appear together, then saves a valid height with a measurement date.
- Frontend CI run `43599830202` passed for commit `6732d1c8a5cfe42b44a0fd37b7b3cbc473d65d85`, including all expanded browser flows.
- These remain frontend-only mocked API checks. PostgreSQL integration tests separately verify persistence, tenant boundaries, permissions, history and audit behavior.


## Student Management address and medical browser coverage — 2026-11-14

- Expanded the Playwright Chromium workflow to exercise the Current Address location chain using test fixtures: Haryana → Ambala district → Ambala Sub-District/Tehsil → Naraingarh locality. The test verifies the saved locality and resolved State, District and Sub-District IDs in the mocked API state.
- Added Permanent Address coverage for the explicit “same as current” option and verifies the saved same_as_current flag.
- Added Medical Details save coverage for Blood Group, Allergies and Known Conditions, including the returned profile version increment. Existing physical-measurement range/date validation and save coverage remains in the same browser journey.
- The test still intercepts every API request and uses in-memory fixtures. It verifies frontend interaction and request/response handling only; it does not prove live database persistence or replace backend PostgreSQL integration tests.
- Frontend CI passed for commit f0267654b18c904359c12b2cdaf0ff45ba8f57d7 (workflow run 43600789669), including design-token checks, TypeScript, production build and Playwright Chromium.
- Backend CI for the same commit was still running at the time of this entry. Persistent database migration/adoption and manual browser acceptance against the configured local API remain pending.

## Student Management guardian permissions and promotion browser coverage — 2026-11-14

- Expanded guardian browser coverage for shared-profile editing: invalid email is rejected without saving; valid edits require explicit confirmation because contact/profile data affect all linked students; student-specific relationship, primary-contact and emergency-contact flags remain unchanged.
- Added guardian revocation browser coverage: a reason is mandatory, the active relationship disappears after revocation, and the revoked relationship remains available in history.
- Added view-only permission coverage: staff with student read and guardian read permissions but without update/archive/guardian-management permissions can view the student and linked guardian, but cannot see edit, archive, link or revoke actions. The test verifies no write request is sent.
- Added promotion browser coverage for required admission number validation, destination academic year/section selection, blank roll-number auto-assignment path, and preservation of the prior enrollment with promoted status alongside the new enrollment.
- Frontend CI passed for commit `e8b907abbb20` (run `43602032049`), including shared guardian update and revocation/history coverage.
- Frontend and Backend CI passed for commit `288a70a25440` (runs `43602633101` and `43602632967`), including student and guardian view-only permission coverage.
- Frontend and Backend CI passed for commit `1d739fcb0169` (runs `43603172771` and `43603172772`), including promotion validation and preserved enrollment history.
- Browser tests intercept all API requests and use in-memory fixtures; they do not write to the local or persistent school database. Backend PostgreSQL integration tests run separately against the ephemeral CI database. No persistent database migration was run.

## Student Management archive and guardian create/link browser coverage — 2026-11-14

- Added archive browser acceptance coverage: cancelling confirmation sends no request; a server conflict keeps the confirmation open and the student visible; retry success refreshes the directory to archived status.
- Added guardian create/link browser acceptance coverage: invalid email is rejected before create; a valid guardian contact is created, then linked to the student with a relationship and primary/emergency contact flags.
- Frontend CI passed for commit `5c555459a6f8` (run `43603791131`), including archive cancel/conflict/retry and archived directory refresh.
- Frontend CI passed for commit `196f3e41af15` (run `43603948048`), including guardian create/link validation and relationship flags.
- Backend CI passed for commit `5c555459a6f8` (run `43603791165`); the guardian create/link commit changes only frontend browser tests.
- Browser API requests are mocked and use in-memory fixtures; they do not mutate a real school database. Parent OTP/login remains deferred. No persistent database migration was run.

## Student name edit/profile state consistency — 2026-11-14

- Fixed a stale profile-state issue: after saving a student's name in Basic Details, the parent Student Management state now receives the updated name, so closing Basic Details returns to a profile showing the new name rather than the previous value.
- Preserved the successful name-save feedback while synchronizing the updated student prop.
- Added a browser assertion for the name update, success feedback, and profile description after returning from Basic Details.
- Frontend CI passed for commit `f5b9a2ff7396` (run `43604393646`).
- Browser test uses mocked API fixtures; this is not yet a live local-PostgreSQL/browser acceptance test.


## Latest branch reconciliation — 2026-11-14

- Reconciled this status document with the current `work` branch tip `32a8af14777ecabcfd5daaf3d5d2dce002778411`; the previous header stopped at `d4fcf7e0` and was stale.
- Branch history since the previous status checkpoint includes `3dcbb84e` (staff, timetable, attendance and teacher-assignment workflows plus backend foundations), followed by Student Management and Academic Structure UI refinements through `32a8af14`.
- Source review of the current Student Management page confirms the combined admission payload includes the academic year, section, admission number/date and optional roll number; profile sections continue to keep Basic Details, Parent Details, Address/Contact and Health separate. Parent OTP remains deferred.
- Source review of Academic Structure confirms section medium is optional, section year/class are immutable during section edit, and status values are submitted through controlled hidden inputs. No confirmed regression was found in these paths during this read-only review.
- The current browser suite remains explicitly mocked at the API boundary. It must not be described as live local-API or persistent-PostgreSQL browser acceptance.
- CI status for the latest branch tip was not available from the checks inspected during this reconciliation; do not infer a pass from earlier commits. Run/inspect the exact tip's frontend and backend workflows before marking it verified.
- No source code, database migration, local database, or backup was modified as part of this reconciliation. The persistent `school_management` database must remain untouched unless separately approved with a verified backup.
- Remaining acceptance work: verify Staff, Teacher Assignments, Timetable and Attendance flows end-to-end; expand browser tests beyond Student Management; run fresh-database and upgrade-path integration checks for migrations V25 onward in a disposable PostgreSQL database; then perform live local API/browser acceptance.


## Student Management integration-test audit and CI reconciliation — 2026-11-15

- Backend CI for exact branch tip `ab8993413af53eb67a2b40ca955e37bc8e2de78b` passed (workflow run `43611122792`): ephemeral PostgreSQL containers initialized, the complete migration chain applied, all backend tests including PostgreSQL integration passed, and `go vet` passed.
- The backend CI failure on earlier commit `0d76f272` was traced to expected PostgreSQL constraint/trigger failures aborting the surrounding test transaction. Savepoint recovery was added to the V42 location-source and guardian-schema integration tests in `e9fb7761` and `ab899341`; the latest exact-tip CI now passes.
- Source audit confirmed rollback-scoped fixture transactions in the V12 parent/guardian authorization, V31–V33 admission identity, V34 address/location, V35 contact, V36 medical/physical, V37 basic-details, guardian repository, and student-profile integration tests. Read-only schema/reference queries outside those transactions are intentional. The shared Platform Admin lifecycle actor helper in the V36 test remains an intentional reusable fixture, not an accidental per-test data leak.
- Expected database rejections in the reviewed V12, V31, V33–V37 and V42 tests are isolated with savepoints where later assertions reuse the transaction. No additional persistent-fixture leak was identified in this targeted review.
- Frontend CI run `43610711016` passed for `dfeb4bd7`, including the expanded mocked Playwright Student Management journey. Subsequent `e9fb7761` and `ab899341` commits changed backend integration tests only; this remains the latest relevant frontend verification.
- Live acceptance is still pending: Playwright API calls remain mocked, no local persistent database was migrated, and authenticated browser verification of actual load/save/reload behavior and role permissions remains outstanding. Keep `school_management` untouched until explicit approval and a verified backup.


## Guardian contact validation and cross-layer review — 2026-11-15

- Guardian email is now normalized and validated on the backend repository write path using Go's `net/mail.ParseAddress`; blank optional values become NULL, values over 254 bytes are rejected, and display-name/multiple-address input is not accepted as a single email field.
- Unit coverage includes valid and whitespace-trimmed addresses, nil/blank optional values, missing local/domain portions, display-name and multiple-address input, and over-length values.
- Latest backend CI for exact commit `05b9caa8ef9236417817c50353bac9325faba856` passed: complete ephemeral PostgreSQL migration chain, backend unit and PostgreSQL integration tests, and `go vet` (run `43669081600`).
- Cross-layer review confirmed the Parents & Siblings UI already validates email fields inline before submit, preserves shared guardian profile semantics, keeps per-student relationship flags separate, and refreshes related query data after writes. Existing Playwright coverage exercises invalid email rejection and guardian create/link/edit/revoke flows using mocked APIs.
- Database-triggered guardian revocation audit is already implemented in V12 and asserted by repository integration coverage; no duplicate application-level audit insert was added.
- Remaining acceptance is unchanged: run authenticated browser checks against a migrated disposable/local test environment to prove real backend read/write/reload and role-based behavior. Do not apply outstanding migrations to persistent `school_management` without explicit approval and a verified restorable backup.


## Guardian history privacy correction — 2026-11-15

- The Parents & Siblings UI previously requested `include_history=true` on every open, even while the “Show revoked history” checkbox was off. The screen hid revoked rows, but the backend still returned their guardian contact fields.
- The query now keys and fetches by the checkbox state: default reads omit `include_history` and return active links only; enabling history issues a separate `include_history=true` read. This reduces unnecessary access to revoked relationship/contact data and preserves history-on-demand behavior.
- Playwright coverage now checks the initial active-only request and verifies that enabling the checkbox requests history. It tolerates legitimate React Query refetches after mutations rather than assuming exactly one request.
- Latest exact-tip verification on `06d2325a5e7700bf493f1d8bf21f07d19c9d5fe6`: Frontend CI run `43669467828` passed production build and all 5 Playwright tests; Backend CI run `43669467831` passed all migrations on ephemeral PostgreSQL, backend unit/integration tests, and `go vet`.
- Playwright uses mocked API responses; it is not proof of persistence against the user's local database. Live authenticated browser acceptance and local V39+ migration remain outstanding. Do not modify persistent `school_management` without explicit approval and a verified restorable backup.


## LGD reference-data source review — 2026-11-15

- Rechecked the official Ministry of Panchayati Raj download page on 2026-11-15: <https://lgdirectory.gov.in/downloadDirectory.do>. Its Download Directory workflow offers “one entity at a time”, “all entities of State” and “only modifications”; entity choices include all districts, all sub-districts, all villages, separate development blocks and urban local bodies. Report formats shown are PDF, HTML, XLS and ODT; report generation requires the portal's CAPTCHA. Do not automate around the CAPTCHA.
- The OGD LGD catalog is published by the Ministry of Panchayati Raj and showed catalog metadata updated on 2026-11-13: <https://www.data.gov.in/catalog/local-government-directory-lgd>. Resource-level dates are not a single common snapshot (the district resource showed 2026-10-27 while the indexed village resource showed 2025-11-17); the Catalog API link returned HTTP 503 during this review. Treat OGD metadata as discovery only until a complete, date-consistent official export set is actually obtained and verified.
- For any human-procured download, record the exact download date, selected entity/state, report format and source URL for each original file. Preserve each original file unchanged and calculate its SHA-256 before any deterministic XLS-to-normalized-CSV conversion.
- The existing `lgdvalidate` command is a read-only validator for a normalized hierarchy CSV. It is not an XLS parser or database importer. Any XLS-to-CSV normalization must be documented and deterministic, preserve all LGD codes as strings (including leading zeroes), and retain the original downloaded files and checksums for review before import.
- The validator currently expects one flattened state → district → sub-district → locality row per locality and a reviewed one-to-one IGOD State/UT crosswalk. It restricts IGOD codes to the 36-code V40 crosswalk, detects conflicting source-code/name/parent/locality-type mappings within each entity namespace, duplicate locality rows, verifies parent consistency and supported locality types, preserves leading-zero source codes, applies PostgreSQL-compatible Unicode character limits, and enforces configurable minimum coverage. Identical code strings across different entity classes are allowed because V42 source_system namespaces are entity-specific (LGD_STATE, LGD_DISTRICT, LGD_SUBDISTRICT, LGD_VILLAGE). It remains read-only and must run before any import.
- Important hierarchy distinction: LGD exports villages, development blocks and urban local bodies as separate entity types. Do not silently map development blocks to revenue sub-districts or urban local bodies to villages. The current student address hierarchy is state → district → subdistrict → locality; a reviewed mapping policy is still needed for urban cities/towns and any locality that does not have a direct revenue sub-district parent.
- **No LGD district/sub-district/village snapshot has been imported.** The official portal download is manual/CAPTCHA-gated, and the city/town crosswalk is unresolved. The import remains blocked until source files, checksums, date, field mapping and hierarchy reconciliation are reviewed. No database was changed during this source audit.

## Student Management readiness checkpoint — 2026-11-15

**Code and CI state:** Student Management workflows on `work` include admission and yearly enrollment/promotion, identity/basic details, address/location, contact, medical/physical details, guardian contact profiles, student-specific guardian relationships, related-student lookup, history/revocation, live permissions and audit behavior. Class Curriculum is section-scoped and has one editable current record per academic year/class/section. V54+V55 preserve the same curriculum and student assignment identities while supporting confirmed permanent subject removal; removed subjects and linked current student choices are deleted, and saving changed choices replaces the current choice rows. Curriculum edits do not create V2/V3 versions or edit history, and Student Management no longer exposes student subject-selection history. Compulsory subjects, standalone optional subjects and configurable optional groups remain supported. Parent Details remains staff-managed; Parent OTP/SMS/login is deferred. Inactive/archived student records retain read-only family access while writes are blocked at both UI and repository layers.

**Latest automated verification:** Frontend CI run `43694724225` passed the design-token check, TypeScript/Vite production build and all 8 Playwright tests (7 Student Management journeys plus the Academic Structure curriculum editor journey). Backend CI run `43693986179` passed the complete migration chain on ephemeral PostgreSQL, backend unit/integration tests and `go vet` on backend code commit `938573ca866a73f71e8645f7ec7076f2ccea4b2a`; the subsequent backend change only clarified a code comment. These are automated CI results, not a live test of the user's local installation.

**Still required before calling this section fully accepted:**

1. Verify the user's configured API against a disposable local PostgreSQL database with migrations V25–V44. The persistent `school_management` database must not be migrated without explicit approval and a verified restorable backup. Its current version must be checked rather than assumed; the last reported local application-database version was V24.
2. Run authenticated browser acceptance against that local API/database: admission, profile load, Basic Details, current/permanent address, contact, Parent Details, medical/physical details, promotion, role restrictions, save/reopen/reload persistence and error/retry behavior. The 8 Playwright tests use mocked APIs and do not prove persistence against the user's database.
3. Complete the authoritative LGD District → Sub-District/Tehsil → Village/City reference-data import. V40 seeds State/UT values; lower levels are intentionally not fabricated. The official LGD portal requires a human CAPTCHA download; no verified common snapshot or reviewed urban-locality crosswalk is available yet.

Parent OTP/SMS and Parent login remain deferred. Aadhaar and document upload remain excluded until their dedicated security/storage controls are designed. No persistent database was modified during this review.


## Student Management Unicode validation hardening — 2026-11-15

- Student full-name, address-line and location-name limits now count Unicode code points, matching PostgreSQL VARCHAR(n) character semantics instead of Go UTF-8 byte length.
- The same rule is applied to combined admission, standalone enrollment and promotion paths, including year-scoped admission numbers and optional roll numbers; standalone legacy student create/update paths use the same student-name and legacy admission-number limits.
- Rollback-scoped PostgreSQL integration coverage now exercises maximum-length Hindi-script student names, admission numbers, roll numbers, location names and address lines, plus rejection immediately above each limit.
- The Basic Details frontend now uses Unicode code-point counting for student name and optional text fields; the student-name input no longer relies on the browser's UTF-16 `maxLength` behavior. Mocked Playwright coverage checks 200 Hindi characters are accepted and 201 are rejected without sending a save request.
- Guardian mobile and email limits also use Unicode code-point counts; rollback-scoped PostgreSQL integration coverage rejects over-limit Hindi-script contact values.
- Backend CI run `43693986179` passed the full migration chain, Go integration/unit tests and `go vet`, including the Unicode validation integration coverage. Frontend CI run `43694724225` passed all 8 Playwright tests, including the Hindi-script boundary checks. The persistent school database was not migrated or modified.

## Student Management Unicode input consistency — 2026-11-15

- Removed native HTML `maxLength` caps from admission, enrollment and guardian/relationship inputs whose server-side limits are measured in Unicode code points. Browser `maxLength` counts UTF-16 code units, so it could reject valid supplementary-plane characters before the API's PostgreSQL-compatible character validation ran.
- Backend repository validation remains authoritative for the documented limits; this change does not weaken server validation or change database schemas.
- Frontend CI run `43694724225` passed the TypeScript/Vite production build and all 8 Playwright tests on the current frontend checkpoint. Mocked Playwright coverage and live authenticated browser acceptance remain separate checks. No database migration or persistent data change was performed.

## Student address/contact Unicode input consistency — 2026-11-15

- Student contact phone length validation now counts Unicode code points, matching the backend's PostgreSQL character-limit semantics.
- Removed browser-native UTF-16 `maxLength` caps from student phone/email, address text, postal code and school-added location-name inputs. These controls no longer reject otherwise valid Unicode input based on UTF-16 code-unit counts; server-side validation remains authoritative.
- Backend CI run `43693986179` passed the migration/integration suite and `go vet`; frontend CI run `43694724225` passed the production build and all 8 Playwright tests. These are CI checks, not authenticated acceptance against the user's persistent database; no database schema or persistent data was changed by this input-behavior correction.


## Student health text validation consistency — 2026-11-15

- Removed browser-native UTF-16 maxLength enforcement from medical and physical note fields. The backend already enforces the corresponding 2,000-character and 1,000-character limits using the shared Unicode-aware repository text normalizer.
- Added frontend code-point validation for all medical notes, vision notes and physical notes. Every over-limit field now receives its own inline error and accessible description; errors clear as the user edits the affected field.
- Extended the mocked Student Management browser journey to verify that 2,001 Hindi characters are rejected and 2,000 accepted for a medical note, and that 1,001 Hindi characters are rejected and 1,000 accepted for vision notes. These are frontend interaction checks, not live database persistence tests.
- Updated the Student Management design standard so the Unicode code-point rule and prohibition on UTF-16-based native caps apply to health fields as well as identity, address, contact and guardian fields.
- No schema, migration, local database or persistent school data was changed. Exact-tip CI and authenticated browser acceptance against a real API/database remain unverified.


## Student text-limit audit across profile workflows — 2026-11-15

- Extended the Unicode input audit beyond the health section. Removed UTF-16-based native maxLength caps from Basic Details and Promotion fields; the existing Basic Details code-point checks remain in place, and promotion now validates destination admission numbers (50 characters) and optional roll numbers (30 characters) before sending the request.
- Added field-level validation for guardian relationship text (40 characters) on create/edit and guardian revocation reasons (500 characters). Removed the revocation reason's browser-native UTF-16 cap; backend repository validation already enforces the same Unicode character limit.
- Expanded the mocked browser journey to reject 121 Hindi characters in Place of Birth, 51 in a promotion admission number, 31 in a manual roll number and 501 in a guardian revocation reason before any write is sent. Existing valid workflows continue after correcting the values.
- Audited the Student Management page and Basic Details, Address, Family, Health and Promotion components for native maxLength attributes. The only remaining native cap is the two-character ISO country code, whose allowed input is ASCII uppercase by design.
- These changes are frontend validation/input behavior only. No schema or database migration was made and no persistent database was modified. CI for the exact current branch tip and live authenticated API/database browser acceptance remain unverified.


## Student address field-level validation — 2026-11-15

- Added Unicode code-point length checks to the Current/Permanent Address form for House / Street (200), Address line 2 (200), Area / Mohalla (120), Landmark (120) and PIN / Postal Code (20). All applicable errors are shown together directly beneath their fields with accessible invalid-state descriptions; editing a field clears its own error.
- Added the matching 120-character code-point check and inline error to school-created location names. Existing backend repository checks remain authoritative, and the location hierarchy validation remains a separate form-level error because it concerns the combined State → District → Sub-District → Locality path.
- Associated primary and alternate phone errors with their controls using aria-invalid and aria-describedby, matching the existing contact email accessibility behavior.
- Extended the mocked browser journey to submit all five over-limit Hindi address values together, verify every field error appears and confirm no address write occurs before correcting the values.
- No database or schema change was made. These browser checks remain mocked; exact-tip CI and live authenticated API/database acceptance are still outstanding.


## Student contact field-level validation — 2026-11-15

- Student contact email now receives a frontend 254-character Unicode code-point check before syntax validation; the error is shown beneath the email field and the backend's normalized email parser/length validation remains authoritative.
- Expanded the mocked browser journey to submit over-limit primary phone, alternate phone and email values together, verify all three field errors, and confirm no write occurs until corrected. The existing invalid-email and valid-save checks remain in the same flow.
- No database or schema changes were made. CI for the exact current branch tip and live authenticated API/database acceptance remain unverified.


## Guardian profile field-level validation — 2026-11-15

- Guardian create and shared-profile edit now validate all repository text limits before opening the shared-update confirmation or sending a write: full name 200, mobile/alternate mobile 30, email 254, occupation/education 120 and workplace 160 Unicode characters.
- Added field-specific inline errors and accessible invalid-state descriptions for every guardian profile field. Email validation checks the character limit before email syntax; the backend's normalized parser and repository character limits remain authoritative.
- Extended mocked browser coverage to submit all over-limit Hindi guardian-create values together, verify each error and no create request, then continue through invalid-email and successful create/link. Shared guardian edit now also verifies that an over-limit phone is rejected before the cross-student confirmation.
- No database or schema changes were made. Exact-tip CI and live authenticated API/database acceptance remain unverified.


## Student admission and enrollment field validation — 2026-11-15

- Combined first admission now validates student full name (200), year-scoped admission number (50) and optional manual roll number (30) using Unicode code-point counts before the create request. Each error is shown beneath its field.
- Standalone academic-year enrollment applies the same 50-character admission-number and 30-character optional roll-number checks, with field-level accessible errors. Blank roll numbers remain valid and continue to request backend auto-assignment.
- Extended the mocked admission browser journey to submit over-limit Hindi student name, admission number and roll number values together, verify all three inline errors and confirm no admission request is sent before correction.
- Backend repository validation remains authoritative. No database or schema changes were made; exact-tip CI and live authenticated API/database acceptance remain unverified.


## Guardian profile and admission input validation follow-up — 2026-11-15

- Guardian create/edit forms now validate every shared guardian profile field against the repository's Unicode character limits (name, mobile, email, alternate mobile, occupation, education and workplace) before saving. Each field has its own accessible inline error; closing/reopening forms clears stale field errors.
- Student first admission and standalone enrollment now validate the student name, admission number and optional roll number in code points before requests. The admission Playwright flow now verifies simultaneous over-limit name/admission/roll errors and no write before correction. The standalone enrollment validation is implemented but does not yet have a dedicated mocked browser scenario.
- Guardian Playwright coverage now verifies all over-limit fields together on create and an over-limit mobile number on shared-profile edit before the confirmation step.
- All these browser scenarios use mocked APIs. No local/persistent database was changed; exact-tip CI and authenticated browser acceptance against a real API/database remain outstanding.


## Student location country-code validation — 2026-11-15

- Tightened school-created State/UT location validation: country codes must now be exactly two ASCII uppercase letters after normalization. A two-byte non-ASCII character or arbitrary punctuation/digit pair can no longer pass the previous byte-length-only check.
- Added rollback-scoped PostgreSQL integration assertions for invalid non-ASCII and non-letter country codes alongside the existing valid `IN` location hierarchy and Unicode location-name/address tests.
- This is repository validation/test coverage only; no migration or persistent database change. Exact-tip backend CI remains unverified.


## Verified Student Management validation checkpoint — 2026-11-15

- Exact code checkpoint `6e3085218c6615b154d67edc6518c598b9d7ddf9` passed Frontend CI (`43673900145`): centralized design-token check, `tsc -b`, Vite production build and 5 Playwright Student Management scenarios.
- The same code checkpoint passed Backend CI (`43673900042`): all migrations applied to ephemeral PostgreSQL, complete backend tests including PostgreSQL integration, and `go vet`.
- The Playwright scenarios are API-mocked browser tests. They verify UI validation and interactions but do not prove persistence against the user's local database. Real authenticated admission/profile/Parent Details/address/contact/health/promotion save-reopen-reload acceptance remains outstanding.
- No persistent `school_management` database was accessed or migrated during this work.


## Official LGD acquisition path documented — 2026-11-15

- Verified the Ministry of Panchayati Raj's official LGD portal and its Download Directory workflow. It exposes state-wide/entity-level downloads for districts, sub-districts, villages and development blocks, plus date-scoped modifications; report generation is CAPTCHA-gated and offers PDF/HTML/XLS/ODT output.
- Documented a human-downloaded, immutable source snapshot workflow with retrieval metadata/checksum, reviewed field crosswalk, parent/code reconciliation, dry-run validation and versioned delta imports. CAPTCHA must not be automated or bypassed.
- Clarified that LGD Development Blocks and Sub-Districts/Tehsils are distinct levels; a village's block coverage must not be silently flattened into the sub-district parent chain used by the address selector.
- Official LGD download page: https://lgdirectory.gov.in/downloadDirectory.do. OGD catalog discovery: https://data.gov.in/catalog/local-government-directory-lgd. No LGD data file has been downloaded or imported; actual bulk import remains blocked until a human-procured official snapshot is available and its headers/hierarchy are reviewed.


## Standalone enrollment browser coverage and verified checkpoint — 2026-11-15

- Added a dedicated mocked browser journey for enrolling an existing student into an academic year. It verifies that 51-character admission numbers and 31-character roll numbers are rejected together with field-level errors and no POST, then confirms a valid enrollment is submitted with a blank roll number preserved as `null` for backend auto-assignment.
- Exact code checkpoint `02f5b1f5ea1bc9000a55e93da399a6abb9d06f72` passed Frontend CI (`43674731005`): centralized design-token check, TypeScript/Vite production build, and all 6 Student Management Playwright scenarios.
- The same checkpoint passed Backend CI (`43674731037`): full migrations on ephemeral PostgreSQL, backend unit/integration tests, and `go vet`.
- The browser scenarios still mock APIs; they do not prove data persistence against the user's local database. Live authenticated API/database acceptance remains pending. No persistent `school_management` database was accessed or migrated.


## Health-note Unicode boundary integration checkpoint — 2026-11-15

- Extended rollback-scoped V36 PostgreSQL integration coverage for all four medical note fields at exactly 2,000 Hindi Unicode characters and rejection at 2,001; also covered physical vision notes at 1,000/1,001 and physical notes at 2,000/2,001.
- Exact code checkpoint `f5b41c6de228997eaddbe93271718f5c5183a980` passed Backend CI (`43675249107`): full migration chain on ephemeral PostgreSQL, backend unit/integration tests, and `go vet`.
- Existing frontend browser coverage already verifies the matching health-field Unicode boundaries, inline errors, and reload of saved health details. No frontend code changed in this checkpoint.
- No persistent `school_management` database was accessed or migrated. Real local API/database browser acceptance remains outstanding.


## LGD pre-import validator and location terminology hardening — 2026-11-15

- Corrected the V34 location integration fixture and current design documentation to name the database `subdistrict` level **Sub-District / Tehsil**, not Block/Tehsil. The current address path is State/UT → District → Sub-District/Tehsil → Village/City. Development Blocks are distinct and are not currently representable in `student_locations`; any future Block data needs a separate reviewed reference relationship/crosswalk, not substitution into the revenue hierarchy.
- Audited the read-only `backend/cmd/lgdvalidate` contract against V42. Removed an incorrect global cross-level source-code collision check: V42 deliberately uses entity-specific `source_system` namespaces (`LGD_STATE`, `LGD_DISTRICT`, `LGD_SUBDISTRICT`, `LGD_VILLAGE`), so identical code strings in different entity classes are valid. Duplicate/conflicting codes remain rejected within each entity's namespace.
- Hardened normalized snapshot validation to reject invalid UTF-8 and NUL bytes that PostgreSQL text columns cannot store. Added optional `-source-file` checksum-only input so the validator reports both the normalized CSV SHA-256 and the untouched official export SHA-256 without parsing or modifying the original file.
- Added unit tests for entity-namespace code reuse, invalid UTF-8, NUL bytes and raw-file checksum calculation. Exact code checkpoint `0598d160a9e69749813f4298bb321c00897f5ccb` passed Backend CI (`43676041876`): complete migration chain on ephemeral PostgreSQL, backend unit/integration tests, and `go vet`. The earlier terminology fixture correction passed Backend CI (`43675472024`).
- The validator remains read-only. No official LGD snapshot has been obtained, normalized, or imported; raw-export schema, urban-locality mapping and any Block relationship still require review against a human-downloaded official source file. No persistent school database was accessed or migrated.
- Refreshed OGD source discovery on 2026-11-15: the catalog page showed an update date of 2026-10-28 and identifies Ministry of Panchayati Raj; the District resource showed 2026-10-27, while the indexed Village resource showed 2025-11-17 and the Sub-District resource did not expose a reliable current update date. These are portal metadata only, not a verified common export snapshot. Obtain the exact official exports together and reconcile their embedded dates, headers, codes, parent fields and counts before writing an importer; do not fill stale/incomplete data from community mirrors.


## Basic Details Unicode boundary verification — 2026-11-15

- Added rollback-scoped PostgreSQL integration coverage for the Basic Details text fields: Place of birth accepts exactly 120 Hindi Unicode characters and rejects 121; Nationality and Religion accept 80 and reject 81; School registration number accepts 50 and rejects 51. Repository validation and PostgreSQL storage are checked together.
- Extended the Student Management Playwright workflow to assert all three 80/50-character field errors appear together under their own fields and that no invalid form is submitted. The earlier place-of-birth over-limit check remains in the same workflow.
- Frontend CI run `43676902824` passed all 6 Student Management Playwright tests and the TypeScript/Vite production build on `0bb83f06ed1b7923a8b9bc3eb92ea94471110515`. Backend CI run `43676936136` passed all migrations, backend unit/integration tests (including the new V37 Unicode boundaries), and `go vet` on `fbbe1a6107623de1788458c697e747899d1e9b40`.
- This verifies the code and mocked browser workflow plus ephemeral PostgreSQL integration; it does not replace authenticated browser acceptance against the user's local API/database. No persistent school database was accessed or migrated.


## Basic Details registration conflict feedback — 2026-11-15

- School registration-number uniqueness conflicts returned by the API are now mapped to an inline field error beneath School registration number, rather than a generic form-level error. The field's `aria-describedby` and `aria-invalid` state carry the error to assistive technology; changing the field clears the error.
- The Playwright workflow now simulates an API 409 conflict, verifies the field-level message, verifies the existing profile value is not overwritten, then retries successfully after the conflict is cleared.
- Backend CI `43677196532` and Frontend CI `43677196535` both passed on `8a2c32e15deb8464c58b40d0d89fe0ae5187f1a5`. Frontend includes all 6 Student Management Playwright tests; backend includes the full ephemeral PostgreSQL migration chain, integration tests and `go vet`.
- These checks do not replace authenticated browser acceptance against the local API/database. No persistent school database was accessed or migrated.


## Guardian-link conflict feedback — 2026-11-15

- A duplicate active guardian-link conflict (HTTP 409) is now mapped to an inline error beside the Guardian selector in Parents & Siblings. The selected guardian and relationship form values are retained so staff can review existing links and retry; other unexpected errors remain in form-level feedback.
- Extended the guardian workflow Playwright test to simulate the conflict, assert that no link is created, verify the inline message, and then retry successfully. Existing relationship type validation and primary/emergency flags remain covered.
- Frontend CI run `43677649489` and Backend CI run `43677649516` passed code checkpoint `58b255d2c16a755e0cc39ad86c96675267f1482b`. This includes all 6 Student Management Playwright tests, TypeScript/Vite build, full migrations on ephemeral PostgreSQL, backend unit/integration tests, and `go vet`.
- No persistent school database was accessed or migrated. Authenticated browser acceptance against the local API/database remains pending.


## Archived student Parent Details view-only browser coverage — 2026-11-15

- Extended the archive/retry Student Management browser journey to reopen an archived student's Parents & Siblings section when the operator has `guardians.read` but the student is archived.
- The test verifies that existing guardian name, relationship, primary/emergency flags, mobile/email, occupation, education and workplace details remain visible after archival, while relationship editing, shared guardian editing, revocation, linking and new guardian creation controls are absent.
- This protects the distinction between retaining historical student/guardian information for read access and preventing further edits to an archived student. Parent OTP/login remains deferred.
- Extended assertions: `76bbd02b742579bf603c444c649d80fdf16d4125` also checks that mobile/email and occupation/education/workplace values are preserved in the archived read-only view. Frontend CI run `43692374206` passed all 7 Student Management Playwright tests and the production build, including this archived Parent Details read-only scenario. No backend, migration or database changes were made for this browser assertion.


## Inactive / archived student guardian-revocation boundary — 2026-11-15

- Closed a backend authorization/business-rule gap: guardian relationship revocation now locks the owning student only when its status is `active`, matching the existing link-creation and relationship-edit rules. Direct API calls can no longer revoke a relationship belonging to an inactive or archived student merely because the frontend hides the control.
- Added PostgreSQL integration coverage for both inactive and archived student states: relationship editing/revocation return the not-found boundary, and the guardian link remains unrevoked in history.
- Code commits on `work`: `3ac8d275d39de264560086a67c42df62012689c8` and `7c56040a64f9ee39c04384662f3a30bd59379ac8` and archived-state follow-up test `a8ae00df0a19b22c935ff1a2f93715f36fe0bd13`. Backend CI run `43692087083` passed the full migration chain, PostgreSQL integration tests and `go vet`, including the inactive/archived guardian-history boundary. No persistent database changes were made.


## Inactive student Parent Details read-only enforcement — 2026-11-15

- Student Management now enables guardian create/link/edit/revoke controls only when the selected student is `active` and the operator has `guardians.manage`. Inactive and archived students continue to expose their existing Parent Details to users with `guardians.read`, but the entire family workflow remains read-only.
- Aligned Basic Details and Address & Communication edit controls with the backend's existing active-student write boundary. Previously, inactive students could see edit controls because the frontend excluded only archived records, while the repository rejected writes for every non-active status. Medical & Physical was already restricted to active students.
- Removed the misleading directory-level Edit profile shortcut for inactive students. They retain the separate View profile action, while active students retain the edit shortcut. This keeps the directory affordance consistent with the read-only profile sections.
- Closed the matching backend gap in `UpdateStudent`: the repository previously rejected archived names but still accepted direct name updates for inactive students. The write now requires `status='active'`, and the PostgreSQL integration test marks a student inactive, verifies the direct update returns `ErrAcademicNotFound`, then restores the fixture before continuing archive assertions.
- Updated the read-only explanation so it states both requirements: active student status and guardian management permission.
- Added a Playwright browser acceptance scenario for an inactive student where the operator deliberately has `guardians.manage`; the test asserts that existing guardian identity, relationship, mobile/email, occupation, education and workplace remain visible while all mutation controls are absent. Updated the archived-student scenario to assert the same guidance. The same inactive-student scenario now also verifies Basic Details and Address & Communication are view-only even when the operator has `students.update`.
- Commits on `work`: `91811d836a26d8163cd55eaa5e4f048fbd7e39d2`, `27da307e470bc5db1222903281fdb1004dde9528`, `8b8d2198a94e16b26bb66bf17fd0d4f530adb831`, `20ad91248cef8ae4a108315f790f141f3d31dc67`, `67658bec214c984523423786ca8e6d3ea13be6ed`, `d60bcc0b545069aed4c77772ac471a9d01ecb24c`, assertion correction `048dbb4c9945e1a17d0222d35b1d3796e8bc886d`, least-privilege fixture correction `20023ccd7896f0cf675589361d96302f2272cf90`, update-permission coverage `25be81dda97dd4ef9d27fb425e930116bf358413`, directory edit-action fix `061b44d8c06429b75c04cb8316a7bd06100da371`, its browser assertion `d23e001ad51111e5156b7fa05c915fd99d1c2ecb`, backend active-only name update `347bcdf6f0dade4aa7fddc9367d91df935995a0d`, and PostgreSQL integration coverage `eb24c2523c1bfd017d816374863e2475c244fbf6`. Active-student edit-shortcut regression assertion `1c1ad7b71dcc3da4bf4e237d5892fbb79689b1ba`. Frontend CI run `43692374206` passed all 7 Student Management Playwright tests, including the inactive-student Parent Details view-only scenario. No local Playwright execution occurred in this session.


## Student archive closes active enrollment and blocks new attendance — 2026-11-15

- Closed a lifecycle gap: archiving a student now transitions any active academic-year enrollment to `withdrawn` in the same transaction, with an end date no earlier than the enrollment start date. Enrollment rows and existing attendance history are retained; no historical record is deleted or rewritten.
- Attendance marking now requires and locks the owning student record as active. This blocks direct API attendance writes for inactive/archived students and serializes a concurrent mark against archive; historical attendance reads remain preserved.
- Promotion now locks the permanent student row before the enrollment row, matching the archive/create lock order; inactive students cannot be promoted through a direct API request. A PostgreSQL integration regression test confirms the source enrollment remains active after a rejected promotion.
- Enrollment-list responses now include the owning student's status for authorized full roster views; the Student Management UI shows Promote only when both the enrollment and student are active. Subject-only teachers continue to receive only the approved four-field minimal roster.
- Added PostgreSQL integration coverage for archive → withdrawn enrollment, retained enrollment history, and rejection of new attendance marks for archived students.
- Backend CI run `43692087083` and frontend CI run `43692374206` passed the archive/enrollment/attendance lifecycle regression coverage. The checks used an ephemeral PostgreSQL database and mocked browser APIs; no local database was migrated or modified.


## Curriculum and enrollment subject-selection foundation — 2026-11-15

- Added V44 schema for versioned class/year curricula, compulsory subjects, named optional-subject groups with min/max selection rules, per-enrollment curriculum assignments, and append-only optional-subject selection history.
- Added database guards for immutable curriculum identity, no curriculum-child edits after assignment, active-student/active-enrollment assignment, optional-only subject selection, and history-preserving replacement/revocation.
- Added repository workflows to list/save class curriculum versions, read enrollment curriculum and subject history, and validate/save optional choices transactionally with school scoping, live permission checks and audit events.
- Added service methods, HTTP handlers and routes: `GET/POST /school/class-curricula`, `GET /school/enrollments/:enrollmentID/curriculum`, and `PUT /school/enrollments/:enrollmentID/subjects`.
- Added student-profile enrollment UI to display compulsory subjects, optional groups, selection limits, saved choices and previous choice history; active students/enrollments with both `students.update` and `subjects.read` can save choices. Inactive records remain view-only.
- Added route permission-gate tests for curriculum setup/read and enrollment subject-choice endpoints.
- Completed: class/year curriculum setup UI, versioned enrollment assignments, compulsory/optional choice validation, append-only history, repository and database guards, PostgreSQL integration coverage, and browser acceptance for first assignment/save/refresh/history. Backend CI run `43693986179` passed migrations, integration tests and `go vet`; frontend CI run `43693753551` passed the production build and all 7 Student Management Playwright tests.

## Remaining approved Student Management scope — curriculum and subject selection

- The Academic Year + Class + Section curriculum and enrollment-specific subject-choice workflow is implemented. Each section has one editable current curriculum record; edits do not create new versions or reassign students. Compulsory subjects are inherited from the curriculum; standalone optional subjects and optional groups carry configured student-choice rules. Student choices are current state only. Confirmed subject removal permanently deletes the subject and linked current choices after exact impact confirmation; removing a group makes its subjects standalone optional and preserves their current choices.
- Repository integration tests verify first assignment, read-after-write, current-choice replacement, confirmed subject removal, optional-group removal, invalid selection rejection and tenant isolation. Legacy V44 version/history behavior is superseded.
- Student transport, app-permission and document-upload submodules remain outside this immediate completion target; secure document upload is deferred. Parent OTP/SMS/login remains deferred.

## First curriculum assignment guidance — 2026-11-15

- Historical V44 selector behavior; current UI identifies the student's current assignment and the current section curriculum without offering curriculum versions.
- Current guidance distinguishes a first assignment from switching to the current section curriculum; changed subject choices replace the prior current rows and no history is retained.
- Frontend fix: `cc1340616fa1e73913a6280354a4b00cfa50327d`. Frontend CI run `43692374206` passed the Student Management browser suite and production build, including first-assignment guidance.

## First student curriculum assignment messaging — 2026-11-15

- Student Enrollment Subjects explains first assignment and switching to the current section curriculum. The panel does not refer to newer versions or preserved subject-choice history.
- Code commit: `9b4ce26355f76a212a3abe5af87c6ebc268977af`. Frontend CI run `43692374206` passed all 7 Student Management Playwright tests, including the first-assignment guidance.

## Student Management — curriculum cache coherence after class revisions (2026-11-15)

- Fixed a stale-profile edge case: saving a class/year curriculum previously refreshed the class-curriculum list but did not invalidate already-open student enrollment curriculum queries. A profile could therefore continue showing the previous available/assigned curriculum until its query became stale or the profile was reopened.
- Class curriculum saves now invalidate both the matching class/year curriculum list and the enrollment-curriculum query family, so open student profiles refetch and expose the latest version state. Student-specific subject saves continue to invalidate only the affected enrollment curriculum.
- Code commit: `b2d3d225fa50b0800c8ed76e66869c561897cb5c`. Frontend CI run `43692374206` passed the production build and Student Management browser suite; the curriculum cache invalidation behavior is included in the reviewed frontend code.

## Student Management — enrollment curriculum browser journey (2026-11-15)

- Historical V44 test description; the current test asserts compulsory/optional choice behavior, current selection persistence and no previous-choice history.
- The test uses stateful mocked API responses so the post-save refetch returns the saved assignment and choices instead of resetting to the initial unassigned fixture. It also verifies that an explicit curriculum refresh does not overwrite a different unsaved optional-subject choice.
- Repository integration coverage rejects missing required optional choices, compulsory-subject IDs and duplicate selected IDs without creating an assignment; rejects cross-school curriculum reads/writes; and prevents reverting an enrollment to a retired curriculum version after replacement while preserving the active version and history.
- Test commits include `152e0bc044137c1ec07310cf284fcd76d6f4c554`, refresh regression `fec014334c1cf91f8042b4f0e670dbf8de514e30`, invalid-choice checks `b3ea8f92e2c2d55b6038d1516b983b71ca3f2c25`, tenant-isolation checks `1f17c7f6e5baa82fe08ae4029126c90c708bddf1`, retired-version protection `39c9ce1f3cd58e394fa9223009e0c90aa83c1f00`, and final browser locator correction `64adf774ed1f2e94618b0ce8d0ae37ee247e6554`. Frontend CI run `43694724225` passed all 8 Playwright tests, including the new academic-structure curriculum editor scenario; backend CI run `43693986179` passed PostgreSQL integration and `go vet` on backend commit `938573ca866a73f71e8645f7ec7076f2ccea4b2a`. Browser coverage is mocked, not live database acceptance.

## Student Management — CI regression follow-up (2026-11-15)

- The first CI run for the new curriculum browser coverage exposed a test-only assertion issue: subject-choice history is intentionally inside a collapsed disclosure. The Playwright test now opens the history disclosure before asserting its saved entry.
- The backend integration run exposed a stale guardian-repository assertion that still expected inactive-student guardian revocation to succeed. This conflicts with the current Student Management rule that inactive and archived student family records are view-only. The integration test now expects `ErrGuardianNotFound` and verifies the existing guardian history remains unrevoked and unchanged.
- Fix commits: `5bc2c0033277511cd344259a2f0c1dbf52fc5738` (browser history disclosure) and `3fc629db3fa8045ecae1619b6a0df9e3a5a6bc73` plus `76a67a9e2b4446b6f68ee6264651bac44357be04` (inactive/archived guardian history and active-fixture restoration). Backend CI run `43692087083` passed PostgreSQL integration and `go vet`; frontend CI run `43692374206` passed all 7 Playwright tests.

## Student Management — Parent Details edit, validation and reload acceptance (2026-11-15)

- Expanded the active-student family workflow browser test to verify that existing guardian mobile/email values load into the edit form, all contact/profile fields validate together at their documented limits, and a confirmed shared guardian profile update saves name, mobile, email, alternate mobile, occupation, education and workplace.
- The same browser journey edits the student-specific relationship and contact flags, then closes and reopens Parents & Siblings to verify the saved guardian details and relationship are loaded again.
- This is staff-managed Parent Details only. Parent OTP, parent authentication and paid SMS remain deferred; no parent login is created by this workflow.
- Frontend CI run `43692374206` passed the expanded browser journey as part of all 7 Student Management Playwright tests. The test uses mocked API responses; live persistent-database/browser acceptance remains a separate pending verification.

## Student Management — V44 curriculum validation and tenant-isolation hardening (2026-11-15)

- Repository integration tests now prove invalid subject selections (missing required optional choice, selecting a compulsory subject as optional, and duplicate IDs) return `ErrInvalidAcademicInput` without creating an enrollment curriculum assignment.
- Cross-school reads and writes for enrollment curriculum, enrollment subject choices and class curriculum management are rejected with `ErrAcademicAccessDenied`.
- Once a student enrollment has moved from curriculum v1 to v2, attempting to assign the retired v1 again returns `ErrAcademicNotFound`; the active v2 selection and append-only history remain unchanged.
- Backend CI run `43693986179` passed migrations, Go unit/integration tests and `go vet` for commit `938573ca866a73f71e8645f7ec7076f2ccea4b2a`. The integration database was ephemeral; the persistent school database was not changed.

## Student Management — curriculum authorization and save/readback consistency (2026-11-15)

- The enrollment curriculum GET route now requires both `subjects.read` and `students.read_basic`, matching the repository's live authorization checks and enrollment visibility rules.
- Saving subject choices requires `students.update`, `subjects.read` and `students.read_basic`. The repository checks all three before beginning the write so a caller cannot commit a choice and then receive a 403 when the response reloads the enrollment curriculum.
- The Student Management profile only renders the curriculum panel when the operator has both student basic-read and subject-read permissions; the save controls additionally require student update permission.
- Route tests verify that each required permission is independently enforced. Backend CI run `43693986179` passed the full migration chain, Go unit/integration tests and `go vet`.

## Student Management — curriculum editor pending-save protection (2026-11-15)

- Academic year/class selectors and curriculum group/subject controls are disabled while a curriculum save is in flight. This prevents switching the editor context or changing its draft while the success handler is about to clear the completed form.
- Optional-group validation now places name, minimum, maximum and subject-assignment errors beside the corresponding control/group. Dependent errors clear when the group name, selection limits or subject membership changes. Group-name normalization uses locale-independent lowercase to match the Go backend's comparison.
- Added `frontend/e2e/academic-structure.spec.ts` to exercise group-level subject assignment validation, minimum/maximum field errors, a successful version save, and disabled editor controls while the save is pending.
- Frontend CI run `43694724225` passed design-token checks, TypeScript/Vite production build and all 8 Playwright tests.

## Student Management — class curriculum editor validation and pending-save acceptance (2026-11-15)

- Optional-group name errors are displayed below the group-name field; minimum and maximum bounds are reported below their own number inputs; missing group membership is reported at the affected optional group. Editing a dependent field clears its stale validation message.
- Optional group name matching is locale-independent and consistent with backend normalization, avoiding client/server duplicate-name disagreement on devices using a non-English locale.
- The new Academic Structure Playwright test verifies required group membership, minimum-versus-maximum validation, saving a version, and that year/class/group/subject controls remain disabled until the pending save completes.
- Frontend CI run `43694724225` passed the production build and all 8 Playwright tests. No backend schema or persistent database was changed by this frontend validation improvement.


## Student Management — sensitive profile write authorization and physical measurement dates (2026-11-15)

- Student address, basic details, contact details, medical details and physical details write routes now require both `students.update` and `students.read_sensitive`. The repository methods repeat both live-permission checks inside their transactions so direct repository calls cannot bypass the route policy.
- Student route regression tests cover each of the five write endpoints and verify that every required permission is independently necessary; a caller missing either permission is denied.
- Physical measurement dates are limited to today or earlier in the editor and repository validation. PostgreSQL integration coverage verifies that a future measurement date is rejected; measurement history remains append-only.
- Backend CI run `43696751599` passed the full migration chain, Go tests including PostgreSQL integration, and `go vet`. Frontend CI run `43696751608` passed the TypeScript/Vite production build and all Student Management Playwright tests.
- These runs use ephemeral CI databases and mocked browser APIs. Local authenticated acceptance remains pending; persistent database migration remains approval-gated.


## Student Management — promotion date bounds (2026-11-15)

- The frontend academic-year type now exposes the existing backend `starts_on` and `ends_on` values to Student Management forms.
- Student promotion date selection is constrained to the destination academic year and cannot precede the source enrollment date. The initial date is adjusted into the valid range when the destination year is selected; an impossible date window is reported and submission is blocked.
- The promotion browser fixture now includes real academic-year date bounds. Frontend CI run `43697071621` passed the production build and all 8 Playwright tests; backend CI run `43697071585` passed the full migration chain, Go tests including PostgreSQL integration, and `go vet` for code checkpoint `094e80b37b48481567a3ccde943534c461b58141`.
- CI uses mocked browser APIs and an ephemeral PostgreSQL database; local authenticated browser/database acceptance remains pending.


## Student Management — admission and enrollment date bounds (2026-11-15)

- The Student Management academic-year API type now requires the existing `starts_on` and `ends_on` values returned by the backend.
- New student admission and standalone enrollment forms constrain their admission date pickers to the selected academic-year range, validate the range before submit, and adjust the initial date into the selected year when necessary.
- Promotion uses the same academic-year boundaries plus the source enrollment date as its minimum. Its date picker and submit validation prevent dates outside the destination year or earlier than the source enrollment.
- Shared admission E2E fixtures now include academic-year date bounds. Frontend CI run `43697440509` passed the production build and all 8 Playwright tests; backend CI run `43697440503` passed the full migration chain, PostgreSQL integration tests and `go vet` for code checkpoint `1d4b998fe05bae4162b03edabef9201df818cea6`.
- Local authenticated browser/database acceptance remains pending; persistent database migration remains approval-gated.


## Student Management — future-year admission identity and Unicode directory search (2026-11-15)

- Student directory and profile reads now select the admission number from the preferred active enrollment: current academic year first, then the most recent active enrollment when a student is pre-admitted into a future year. This avoids blank admission numbers before the destination year becomes current while preserving the current-year number when one exists.
- Student directory search limits now count Unicode code points rather than UTF-8 bytes, so valid Indian-language admission-number searches within the 100-character limit are accepted.
- PostgreSQL integration coverage verifies directory search and profile loading for a student admitted only into a non-current active academic year, and rejects searches exceeding 100 Unicode characters. It also verifies read-audit metadata remains free of student names and admission numbers.
- Backend CI run `43698230677` passed the full migration chain, Go tests including PostgreSQL integration, and `go vet` for code checkpoint `7b3268a2beb14afe63638964c70c06032f4f303d`. Persistent school database remains unchanged.


## Student Management — Unicode location search validation (2026-11-15)

- The hierarchical student-location search now enforces its 100-character limit by Unicode code points, matching student directory search and the PostgreSQL-compatible field validation rules. Valid Hindi-script searches are no longer rejected merely because their UTF-8 representation uses multiple bytes per character.
- Integration coverage searches a 50-character Hindi location name successfully and rejects 101 Unicode characters. Backend CI run `43698497479` passed the full migration chain, Go tests including PostgreSQL integration, and `go vet` for code checkpoint `8485e909a9de75b9f775e8ff9e5b0268fcbe0740`.


## Student Management — enrollment history read auditing (2026-11-15)

- Student academic enrollment history reads now write an append-only audit event in the same database transaction as the authorized query. If the audit write fails, the read does not return as a successful unaudited operation.
- The event records the section, result count and whether an academic-year filter was applied. It does not copy student names, admission numbers or other personal details into audit metadata; a single-student history read uses the student resource reference.
- PostgreSQL integration coverage verifies that the history read produces exactly one event with the expected metadata and no student-name/admission-number leakage.
- Backend CI run `43701689198` passed the full migration chain, Go tests including PostgreSQL integration, and `go vet` for code checkpoint `82f9f7a3cca25841ea0377053745020e06079fab`. The CI database was ephemeral; the persistent school database was not changed.


## Student Management — enrollment and curriculum read auditing (2026-11-15)

- Student enrollment history collection and single-student reads write append-only audit events in the same transaction as the authorized query. Metadata contains result counts and filter context, not student names or admission numbers.
- Student enrollment curriculum reads emit a dedicated `school.student.enrollment_curriculum.read` event after validating both `students.read_basic` and `subjects.read`. Audit metadata records the current selected-option count and curriculum presence, without subject names or student choice history. The read is not returned if the audit write fails.
- PostgreSQL integration coverage verifies single-student enrollment history auditing, teacher-scoped collection auditing, and current curriculum-selection audit metadata.
- Backend CI run `43702682493` passed the complete migration chain, Go tests including PostgreSQL integration, and `go vet` for code checkpoint `f549674007ff64c79dbb0bcdcc3d27708b1f0baa`. The CI database was ephemeral; the persistent school database was not changed.


## Student Management — final CI checkpoint (2026-11-15)

- Enrollment history and enrollment curriculum read-audit coverage is included in the verified backend checkpoint.
- Backend CI run `43703198391` passed the complete migration chain, Go tests including PostgreSQL integration, and `go vet` for `1391a23594c75eed58e281acef6515aa3aa418b2`.
- Frontend CI run `43703198426` passed design-token checks, TypeScript/Vite production build, and the Student Management Playwright acceptance suite for the same checkpoint.
- CI databases and browser APIs are ephemeral/mocked. Local authenticated browser acceptance against the user's database remains outstanding; do not migrate the persistent database without explicit approval and a verified restorable backup.


## Student Management — search input bounds (2026-11-15)

- Student directory and active-student enrollment search fields now cap input at 100 characters, matching backend search validation.
- State/UT, district, sub-district/tehsil and village/city location search inputs also cap at 100 characters, avoiding requests that the location repository would reject.
- Backend CI run `43703502100` passed the full migration chain, Go tests including PostgreSQL integration, and `go vet`; frontend CI run `43703502092` passed design-token checks, TypeScript/Vite production build, and the Student Management Playwright acceptance suite for checkpoint `d4680a19b8a5e899ee535fb92ad950b1d84c0fd7`.


## Student Management — shared Unicode text normalization unit coverage (2026-11-15)

- Added focused backend unit tests for the shared text normalizer used by student Basic Details, Address, Contact and Health persistence: nil values, whitespace-only values, trimming before counting, exact Hindi Unicode-code-point boundaries, and one-code-point-over rejection.
- Test commits: `7644776e2392d7bd28468d80b4bed2460332755e` (shared Unicode normalizer unit boundaries) and `5a031c694f839338d4e766f5f6a72fcaf525dbea` (PostgreSQL contact repository rejects a 31-code-point phone value and a display-name email address).
- Backend CI **PASS** for exact test commit `5a031c694f839338d4e766f5f6a72fcaf525dbea` — [run 43712579620](https://github.com/TheSumitNain/school-management-system/actions/runs/43712579620), including full migrations, PostgreSQL integration tests and `go vet ./...`. The contact validation assertions run before any database write; no persistent school database or school data was changed.


## Student Management — guardian full-name edit regression coverage (2026-11-15)

- Extended the active Parent Details browser journey to validate the guardian full-name 200-Unicode-character limit, save a changed guardian name through the shared guardian profile endpoint, and verify the new name after closing and reopening Parent Details.
- Corrected the mocked PATCH response to return the guardian profile shape and update the linked guardian's displayed name, so the reload assertion checks the actual shared-profile read path rather than an unrelated stale fixture field.
- Test commits: `bc869769b2a22e43548266f4ea6bcfabea449c4a` (full-name edit/validation) and `fc43c199b48a26b08c15a33e86ff28115c8b244c` (renamed name is retained in revoked-history assertions). Frontend CI **PASS** on exact test checkpoint `fc43c199b48a26b08c15a33e86ff28115c8b244c` — [run 43712924033](https://github.com/TheSumitNain/school-management-system/actions/runs/43712924033): production build and all 8 Playwright tests passed, including guardian full-name validation, save, revoke-history display and reload. This is mocked browser coverage, not live local-database acceptance.


## Student Management — complete shared guardian profile edit coverage (2026-11-15)

- Extended the same Parent Details browser journey to validate mobile, alternate mobile, occupation, education and workplace limits together, then save changed values for all of those fields plus guardian full name, email and alternate contact.
- The test now checks the persisted shared-profile response and verifies all edited values after closing and reopening Parent Details. The fixture models the returned guardian profile separately from the student-guardian relationship and keeps both views coherent.
- Test commit: `7e78fd01bc88277d420b276b3ecb82f42eba1753`. Frontend CI **PASS** on exact test checkpoint `7e78fd01bc88277d420b276b3ecb82f42eba1753` — [run 43713194822](https://github.com/TheSumitNain/school-management-system/actions/runs/43713194822): production build and all 8 Playwright tests passed, including field-level validation and save/reload of the full shared guardian profile. Authenticated live acceptance against the local API/database remains outstanding.


## Student Management — guardian relationship field-level regression (2026-11-15)

- Extended the Parent Details Playwright journey to reject a 41-code-point Hindi relationship label at the 40-character boundary without sending a PATCH request.
- The same journey now edits the student-specific relationship label and clears both Primary contact and Emergency contact flags, verifies the exact PATCH payload, and confirms the changed flags remain cleared after the shared guardian profile update and Parent Details reload.
- This protects the distinction between shared guardian profile fields and per-student relationship fields. Existing backend PostgreSQL integration coverage continues to verify relationship authorization, school/student scope, primary-contact behavior, and append-only update audit metadata.
- Test commit: `c4a221ad24048333bafc2dda2f52d9c9cc8542eb`. Frontend CI **PASS** — [run 43713791921](https://github.com/TheSumitNain/school-management-system/actions/runs/43713791921): production build and all 8 Playwright tests passed, including the new 41-code-point rejection and per-student contact-flag updates. Backend CI **PASS** — [run 43713791860](https://github.com/TheSumitNain/school-management-system/actions/runs/43713791860): full migration chain, PostgreSQL integration suite and `go vet ./...` passed on the same test checkpoint. Authenticated local API/database acceptance remains outstanding.


## Student Management — cross-student draft isolation browser coverage (2026-11-15)

- Added a two-student browser journey that opens Student A's Basic Details, enters an unsaved draft and a field-level validation error, closes that section/profile, then opens Student B.
- Verified Student B receives its own saved basic details and neither Student A's unsaved value nor Student A's validation error appears.
- Test commit: `433461bec48f502765b97464ba6e188a9324d687`. Frontend CI **PASS** — [run 43715113384](https://github.com/TheSumitNain/school-management-system/actions/runs/43715113384), production build and all 9 Playwright tests passed. Backend CI **PASS** — [run 43715113361](https://github.com/TheSumitNain/school-management-system/actions/runs/43715113361): full migrations, PostgreSQL integration tests and `go vet ./...` passed on the same checkpoint. This is mocked browser coverage; authenticated local API/database acceptance remains outstanding.


## Student Management — cross-student Parent Details draft isolation (2026-11-15)

- Added a second two-student browser journey for Parent Details. Student A's new-guardian form is opened, populated with an over-limit Unicode name and a relationship draft, and submitted to create a field-level validation error.
- After closing Student A's Parent Details and profile, the test opens Student B's Parent Details and verifies the new-guardian form starts empty and Student A's validation error is absent.
- Latest test checkpoint: `b6d14c6ed4030724857838ef8cebc131041219ae`. Frontend CI **PASS** — [run 43716057611](https://github.com/TheSumitNain/school-management-system/actions/runs/43716057611), production build and all 10 Playwright tests passed. Backend CI **PASS** — [run 43716057614](https://github.com/TheSumitNain/school-management-system/actions/runs/43716057614), full migration chain, PostgreSQL integration tests and `go vet ./...` passed. These are mocked browser and ephemeral-DB CI checks; authenticated local API/database acceptance remains outstanding.


## Student Management — Parent Details cross-student regression test selector correction (2026-11-15)

- The first CI attempt exposed a case-sensitive test locator and the follow-up edit exposed a duplicate regex flag in pre-existing Parent Details selectors. Corrected the selectors; no application source change was required.
- Final test checkpoint: `b6d14c6ed4030724857838ef8cebc131041219ae`. Frontend CI **PASS** — [run 43716057611](https://github.com/TheSumitNain/school-management-system/actions/runs/43716057611), production build and all 10 Playwright tests passed, including both Basic Details and Parent Details cross-student draft-isolation journeys. Backend CI **PASS** — [run 43716057614](https://github.com/TheSumitNain/school-management-system/actions/runs/43716057614), full migrations, PostgreSQL integration tests and `go vet ./...` passed. Authenticated local API/database acceptance remains outstanding.

## Student Management — guardian email validation regression coverage (2026-11-15)

- Backend PostgreSQL integration coverage now rejects malformed guardian email values, including a display-name address and a comma-separated multiple-address value, in addition to the existing over-limit Unicode email and malformed single-address cases. The repository rejects these inputs before issuing a database write.
- Parent Details browser coverage exercises the same invalid email categories in both shared guardian profile editing and new guardian creation, verifies field-level errors, and confirms no profile/create request changes persisted data for invalid input.
- Test checkpoint: `da85edc9f020c7db2d0b474c4855e3be7249bf80`. Frontend CI **PASS** — [run 43724412256](https://github.com/TheSumitNain/school-management-system/actions/runs/43724412256): production build and all 11 Playwright tests passed. Backend CI **PASS** — [run 43724412200](https://github.com/TheSumitNain/school-management-system/actions/runs/43724412200): full migration chain, PostgreSQL integration tests and `go vet ./...` passed. These remain CI/mocked-browser checks; authenticated acceptance against the user's local API/database remains outstanding.


## Student Management — promotion preserves recorded attendance boundaries (2026-11-16)

- Promotion now checks the source enrollment's existing attendance before shortening its end date. A promotion date earlier than any already-recorded attendance is rejected, preventing historical attendance from becoming inconsistent with the enrollment period.
- PostgreSQL integration coverage creates an attendance record, attempts an otherwise date-valid promotion before that attendance, and verifies the source enrollment remains active with no destination enrollment created.
- Backend CI **PASS** on checkpoint `60674df6b419a5504d4d11813f7354ecbe3058ae` — [run 43794753873](https://github.com/TheSumitNain/school-management-system/actions/runs/43794753873): full migration chain, PostgreSQL integration tests and `go vet ./...` passed. Authenticated acceptance against the user's local API/database remains outstanding.


## Student Management — promotion attendance validation and field-level recovery (2026-11-16)

- The backend rejects a promotion date earlier than attendance already recorded for the source enrollment. The check runs while the permanent student row is locked, using the same lock order as attendance marking, so a concurrent attendance write cannot bypass the boundary.
- The API returns a specific `admission_date` field error. The promotion dialog displays it directly beneath the date picker, preserves the rest of the form, clears the error when the date changes, and allows a retry.
- PostgreSQL integration coverage verifies that a rejected promotion leaves the source enrollment active and creates no destination enrollment. Playwright coverage verifies the field-level server error, correction and successful retry.
- Final checkpoint `ec6a9d4a9d4204674feb3c24d03c95862a453e46`: Backend CI **PASS** — [run 43795365553](https://github.com/TheSumitNain/school-management-system/actions/runs/43795365553), full migrations, PostgreSQL integration and `go vet ./...`; Frontend CI **PASS** — [run 43795365580](https://github.com/TheSumitNain/school-management-system/actions/runs/43795365580), production build and all 11 Playwright tests. Authenticated acceptance against the user's local API/database remains outstanding.


## Student Management — guardian email field-level server validation (2026-11-16)

- Guardian email normalization now returns a dedicated `ErrInvalidGuardianEmail` sentinel for malformed, multi-address, display-name, and over-254-character email values. Other guardian validation failures retain their existing generic validation classification.
- The guardian API returns an `email_address` field error. Both create and shared-profile edit forms display that server error beneath the email input, preserve the other entered guardian details, and allow correction/retry.
- Repository integration tests cover malformed email rejection for both create and update. Handler tests assert the field-specific response; Playwright verifies server-side rejection, inline display, correction and successful create.
- Checkpoint `947f6f2c37ab8c5d2edfe3ac50530010cbaf446e`: Backend CI **PASS** — [run 43796041256](https://github.com/TheSumitNain/school-management-system/actions/runs/43796041256), full migrations, PostgreSQL integration and `go vet ./...`; Frontend CI **PASS** — [run 43796041255](https://github.com/TheSumitNain/school-management-system/actions/runs/43796041255), production build and all 11 Playwright tests. Authenticated local API/database acceptance remains outstanding.


## Student Management — guardian email server-error regression verified (2026-11-16)

- Guardian create and shared-profile update now expose malformed email as the specific `email_address` field error; the frontend maps the API field error beneath the email input and preserves other entered values.
- Corrected the Playwright assertion to track the actual shared-profile update request collection. The earlier frontend failure was a test variable-name error; no product-code rollback was needed.
- Verified checkpoint `42e25772be3aa3f9f75690b99fd7459f8203e5a2`: Frontend CI **PASS** — [run 43796919939](https://github.com/TheSumitNain/school-management-system/actions/runs/43796919939), production build and all 11 Playwright tests; Backend CI **PASS** — [run 43796919839](https://github.com/TheSumitNain/school-management-system/actions/runs/43796919839), full migration chain, PostgreSQL integration tests and `go vet ./...`. These are CI checks; authenticated acceptance against the user's local API/database remains outstanding.


## Student Management — guardian email server errors in create and shared edit (2026-11-16)

- Guardian email validation uses a dedicated repository sentinel and the API returns `field_errors.email_address`, separately from other guardian validation failures.
- The create form and shared guardian profile edit form both render server email errors directly beneath the email input. The forms preserve other typed values; failed updates do not mutate the shared guardian profile. Correcting the email clears the field error and permits retry.
- Repository integration tests verify malformed and over-limit email rejection on create and update. Handler tests verify field-level API responses for both POST and PATCH. Playwright verifies the create and shared-edit flows, including no persisted mutation on rejection and successful retry.
- Verified checkpoint `42e25772be3aa3f9f75690b99fd7459f8203e5a2`: Backend CI **PASS** — [run 43796919839](https://github.com/TheSumitNain/school-management-system/actions/runs/43796919839), full migrations, PostgreSQL integration and `go vet ./...`; Frontend CI **PASS** — [run 43796919939](https://github.com/TheSumitNain/school-management-system/actions/runs/43796919939), production build and all 11 Playwright tests. Authenticated local API/database acceptance remains outstanding.


## Student Management — student contact email field-level validation (2026-11-16)

- Student contact email validation now has a dedicated `ErrInvalidStudentContactEmail` classification. The API maps it to `field_errors.email_address`; the Address & Communication form displays the server error directly below Email and preserves the entered values for correction and retry.
- Backend integration and handler tests cover the specific validation contract. The Playwright acceptance journey simulates a server-side email rejection, verifies inline feedback and confirms no contact data was persisted before a corrected retry.
- Verified checkpoint `52d945d9ea067430aea094464e54580d48f0da33`: Backend CI **PASS** — [run 43797770850](https://github.com/TheSumitNain/school-management-system/actions/runs/43797770850), full migrations, PostgreSQL integration tests and `go vet ./...`. Frontend CI **PASS** — [run 43797513589](https://github.com/TheSumitNain/school-management-system/actions/runs/43797513589), production build and all 11 Playwright tests on frontend checkpoint `4634742e7fb3c231a0e6ef3b5a1b0697a8ac3e23`. Authenticated acceptance against the user's local API/database remains outstanding.


## Student Management — basic-details and physical-measurement boundary tests (2026-11-16)

- Extended PostgreSQL integration coverage for Basic Details to verify that a future date of birth is rejected by repository validation before persistence.
- Extended Physical Details integration coverage for invalid weight, missing measurement date and future measurement date, in addition to the existing height/precision and empty-measurement checks.
- Backend CI **PASS** on exact checkpoint `c5f0f4107e653fcd76d7bc5b2afcd2107cbe0f99` — [run 43798404680](https://github.com/TheSumitNain/school-management-system/actions/runs/43798404680): full migration chain, PostgreSQL integration tests and `go vet ./...` passed.
- These are backend CI checks. Authenticated acceptance against the user's local API/database remains outstanding.


## Student Management — school registration number server-side field validation (2026-11-16)

- Duplicate school registration numbers now have a dedicated `ErrStudentRegistrationNumberConflict` classification based on the named PostgreSQL unique index. The API returns a specific `field_errors.school_registration_number` response instead of a generic academic conflict.
- Basic Details maps the API field error directly beneath School registration number using the shared `ApiError` contract. The form preserves other entered values and supports correction/retry.
- PostgreSQL integration coverage verifies duplicate registration rejection through the repository API; handler tests verify the field-error response; Playwright exercises the actual server field-error payload and confirms no duplicate value is persisted.
- Verified checkpoint `63c8d98fd70615a62d139028a5ad0060171496c5`: Backend CI **PASS** — [run 43799163105](https://github.com/TheSumitNain/school-management-system/actions/runs/43799163105), full migrations, PostgreSQL integration tests and `go vet ./...`; Frontend CI **PASS** — [run 43799163073](https://github.com/TheSumitNain/school-management-system/actions/runs/43799163073), production build and all Student Management Playwright tests. Authenticated local API/database acceptance remains outstanding.

## Student Management — date-only timezone acceptance risk (2026-11-16)

- Audit identified a calendar-date consistency risk in Date of Birth and Physical Details measurement dates: the browser date picker uses the user's local calendar date, while backend future-date checks compare UTC calendar dates. In timezones ahead of UTC, a valid local “today” can be interpreted as a future UTC date during the local early-morning window.
- Resolution (2026-11-18): the product selected `Asia/Kolkata` as the system-wide school calendar timezone. The implementation and regression coverage are recorded in the current timezone section at the top of this document.
- Authenticated local API/database and browser acceptance remains outstanding; passing CI does not replace that verification.

## Student Management — admission and enrollment date ordering (2026-11-16)

- Repository validation now rejects an admission date later than the enrollment start date, while allowing the same date or an earlier admission date within the selected academic year.
- Migration V46 adds a NOT VALID database CHECK constraint so new and updated enrollment rows enforce the same rule without blocking deployment on legacy rows that may need separate review.
- Added unit coverage for same-day, earlier-admission, later-admission and out-of-year cases, plus PostgreSQL integration coverage for the named database constraint.
- The repository returns a dedicated admission-date ordering error and the API maps it to `field_errors.admission_date`, so callers receive a precise field-level correction instead of a generic academic validation response.
- Backend CI **PASS** on code commit `1f1147d6e4914d0e8fd02f8eea7a8b7f882c3676` — [run 43804202314](https://github.com/TheSumitNain/school-management-system/actions/runs/43804202314): complete migration chain including V46, all Go tests including PostgreSQL integration, and `go vet ./...` passed. Latest branch HEAD at this documentation update is `3bcd5bbe15873141522cd714d92ce6ee2a6c097e` (docs-only after the tested code commit). Authenticated local API/database/browser acceptance remains outstanding.

## Student Management — enrollment date field-error mapping (2026-11-16)

- The enrollment form exposes one date control (enrolled_at) while the backend's admission/enrollment ordering validation identifies the same field as admission_date. The frontend now maps that API field error to the visible enrollment date control, preserving inline field-level feedback.
- Added Playwright coverage that returns the API error shape (field_errors.admission_date), verifies the message appears at the enrollment date field, and retries successfully without losing the form values.
- Backend CI **PASS** — [run 43807314486](https://github.com/TheSumitNain/school-management-system/actions/runs/43807314486): full migration chain, PostgreSQL integration tests, Go tests and go vet ./...
- Frontend CI **PASS** — [run 43807314407](https://github.com/TheSumitNain/school-management-system/actions/runs/43807314407): production build and Student Management Playwright browser acceptance tests.
- Both workflows tested code commit 8b968c6c95da9d5d9f1e4ccb0b10efa857c5b9ab. Authenticated local API/database/browser acceptance on the developer's local environment remains outstanding.

## Student Management — unchanged medical profile save (2026-11-16)

- Audit found that submitting an unchanged Medical Details form created another version of the current medical profile and copied the same prior values into immutable history, even though no medical data had changed.
- The repository now compares normalized values while holding the student/current-profile locks. An unchanged save returns the existing current profile and history without creating a new history row, incrementing the version, or writing a medical-update audit event. Actual changes retain the existing append-only history behavior.
- Added PostgreSQL integration coverage that saves the exact same medical values after a real update and verifies the version remains 2 with exactly one prior history entry. Existing audit-count assertions also verify the no-op did not create another update event.
- Backend CI **PASS** on test commit `2b1d9935ceb532133d7ff54f51ce6b6ad606a2d6` — [run 43808235755](https://github.com/TheSumitNain/school-management-system/actions/runs/43808235755): full migration chain, Go tests including PostgreSQL integration, and `go vet ./...` passed.
- Authenticated local API/database/browser acceptance remains outstanding; CI used an ephemeral database.

## Student Management — physical measurement retry safety (2026-11-16)

- The physical-details API now treats a repeated save of the latest measurement with the same date and values as an idempotent retry. It returns the existing measurement without appending a duplicate history row or creating another `school.student.physical_details.recorded` audit event. A changed measurement remains a new immutable history entry.
- Added PostgreSQL integration coverage for repeating both the initial measurement and the latest updated measurement; assertions verify that the measurement ID and history length remain unchanged. The existing audit-count assertion confirms only actual measurements are recorded.
- Backend CI **PASS** on code commit `79136223528e4a472ee101c2dac7f87cabfc4fac` — [run 43808861512](https://github.com/TheSumitNain/school-management-system/actions/runs/43808861512): full migration chain, Go tests including PostgreSQL integration, and `go vet ./...` passed.
- Latest branch HEAD before this documentation update: `79136223528e4a472ee101c2dac7f87cabfc4fac`. Authenticated local API/database/browser acceptance remains outstanding.

## Student Management — cross-school directory and family-read isolation (2026-11-16)

- Added PostgreSQL integration assertions that a School Admin cannot list the student directory using another school's scope; the repository must return `ErrAcademicAccessDenied` with no rows and a zero total.
- Added family/guardian isolation assertions for listing a foreign school's student-guardian links and related-student records, plus attempting to list the guardian directory under another school's scope. Foreign student reads must return not-found within the authorized school, while a foreign school scope must be denied.
- Verified checkpoint `98205a858a12bd5eb3b508167bbfa3b2d61bd67f`: Backend CI **PASS** — [run 43810025268](https://github.com/TheSumitNain/school-management-system/actions/runs/43810025268), full migration chain, Go tests including PostgreSQL integration, and `go vet ./...` passed.
- Existing integration tests were also reviewed for cross-school read/write isolation in Basic Details, Contact Details, Address/Locations and Medical/Physical Details; no additional defect was confirmed in this pass.
- Authenticated local API/database/browser acceptance remains outstanding. CI uses an ephemeral database and does not replace local acceptance.

## Student Management — safe archive retry after a lost response (2026-11-16)

- Audit of the archive confirmation flow identified a retry edge case: the database could commit an archive while the HTTP response was lost. Retrying then returned not-found because the student was already archived, leaving the UI unable to confirm the completed operation.
- `ArchiveStudent` is now idempotent. When the authorized school-scoped student is already archived, the repository returns the existing archived profile without changing enrollment history or writing a duplicate archive audit event. First-time archive behavior remains transactional: archive the student, withdraw active enrollment(s), preserve history, and write one audit event.
- PostgreSQL integration coverage archives a student, retries the same operation, verifies the archived profile is returned, checks that exactly one archive audit event exists, and confirms enrollment history remains preserved.
- Playwright now simulates the server committing the archive while the response is lost, then retries and verifies the UI completes successfully and refreshes the archived status.
- Backend CI **PASS** — [run 43810799396](https://github.com/TheSumitNain/school-management-system/actions/runs/43810799396): full migration chain, Go tests including PostgreSQL integration, and `go vet ./...`.
- Frontend CI **PASS** — [run 43810799453](https://github.com/TheSumitNain/school-management-system/actions/runs/43810799453): TypeScript/Vite production build and Student Management Playwright browser acceptance tests.
- Tested code checkpoint: `b6d06783d848078f11db2101dc40b9cecd934e1d`. Authenticated acceptance against the user's local API/database remains outstanding.

## Student Management — enrollment history school isolation (2026-11-16)

- Added PostgreSQL integration coverage with a real foreign-school student and enrollment record. A caller scoped to its own school cannot retrieve that foreign student's enrollment history; the repository returns not-found with no rows. Supplying the other school's scope is rejected with access-denied and no data.
- Backend CI **PASS** — [run 43811188398](https://github.com/TheSumitNain/school-management-system/actions/runs/43811188398): full migration chain, Go tests including PostgreSQL integration, and `go vet ./...`.
- Tested code checkpoint: `c8436ea635a4727ea41023908f4778cae0dbb369`. Authenticated local API/database/browser acceptance remains outstanding.

## Student Management — curriculum school isolation and scoped writes (2026-11-16)

- Added explicit `school_id` predicates to selected-subject reads, selection-history revocations, and curriculum-assignment replacement writes. These operations now consistently constrain both the enrollment-assignment identifier and tenant scope.
- Added PostgreSQL integration assertions that cross-school requests cannot read a student's selected curriculum, update subject selections, list class curricula, or save a class curriculum using another school's scope.
- Backend CI **PASS** — [run 43811590860](https://github.com/TheSumitNain/school-management-system/actions/runs/43811590860): full migration chain, Go tests including PostgreSQL integration, and `go vet ./...`.
- Tested code checkpoint: `3aa23a8a8a2110094bfc4a6de935c0650057e4b8`. Authenticated local API/database/browser acceptance remains outstanding.

 
## Student Management — basic-details save retry safety (2026-11-17)

- Updating a student's Basic Details with the exact same normalized name now returns the existing school-scoped active profile without changing `updated_at` or inserting another `school.student.updated` audit event. Real changes continue to update the record and create one audit event.
- Added PostgreSQL integration coverage that performs a real name update, retries the identical payload, and verifies the student ID/name remain stable, the timestamp does not advance, and the audit count remains exactly one.
- Backend CI **PASS** — [run 44007420006](https://github.com/TheSumitNain/school-management-system/actions/runs/44007420006): full migrations, Go tests including PostgreSQL integration, and `go vet ./...`.
- Tested code checkpoint: `522f2c6a378a1ff1f052fbd8436200e98aadd2e4`. Authenticated acceptance against the user's local API/database/browser remains outstanding.

 
## Student Management — guardian relationship save retry safety (2026-11-17)

- Re-saving an unchanged active student–guardian relationship now returns the existing school-scoped link without advancing its timestamp or inserting a duplicate relationship-update audit event. When a relationship genuinely changes, primary-contact serialization and the existing audit behavior are preserved.
- PostgreSQL integration coverage repeats an identical relationship update and verifies the link, timestamp and audit count remain unchanged.
- Backend CI **PASS** — [run 44007696968](https://github.com/TheSumitNain/school-management-system/actions/runs/44007696968): full migrations, Go tests including PostgreSQL integration, and `go vet ./...`.
- Tested code checkpoint: `709dd194e16d7c5e2215bdcca6c2b1473a2318f6`. Authenticated local API/database/browser acceptance remains outstanding.

 
## Student Management — basic profile-details retry safety (2026-11-17)

- An unchanged Basic Details save now skips the upsert update, timestamp mutation and duplicate sensitive-profile audit event. Actual field changes continue to update the profile and record one audit event.
- PostgreSQL integration coverage retries the exact normalized payload and checks the original profile timestamp and single audit event are preserved.
- Backend CI **PASS** — [run 44008388337](https://github.com/TheSumitNain/school-management-system/actions/runs/44008388337): full migrations, Go tests including PostgreSQL integration, and `go vet ./...`.
- Tested code checkpoint: `b7ccc9106f4e8183faf5c65985429dfc7eac5607`. Local authenticated API/database/browser acceptance remains outstanding.

 
## Student Management — guardian-link creation retry safety (2026-11-17)

- Repeating the exact same active student–guardian link request now returns the existing link instead of surfacing a duplicate-pair conflict. It does not clear/rewrite the primary contact or emit another creation audit event. A conflicting payload for an already-active pair remains a conflict.
- PostgreSQL integration coverage retries the exact same link and verifies stable identity, timestamp and single creation audit event.
- Backend CI **PASS** — [run 44008653061](https://github.com/TheSumitNain/school-management-system/actions/runs/44008653061): full migrations, Go tests including PostgreSQL integration, and `go vet ./...`.
- Tested code checkpoint: `844c53d13650f30fb9abab22dad4ff2523246f67`. Local authenticated API/database/browser acceptance remains outstanding.

 
## Student Management — date-of-birth field validation (2026-11-17)

- Invalid or out-of-range dates of birth now return a dedicated API field error, and the Basic Details form displays that error directly beneath the date picker with invalid-state accessibility attributes. Other generic academic validation errors remain separate.
- Added repository and handler regression coverage plus a Playwright case for the server-returned date-of-birth error.
- Backend CI **PASS** — [run 44009150470](https://github.com/TheSumitNain/school-management-system/actions/runs/44009150470): full migrations, Go tests including PostgreSQL integration, and `go vet ./...`.
- Frontend CI **PASS** — [run 44009150439](https://github.com/TheSumitNain/school-management-system/actions/runs/44009150439): TypeScript/Vite production build and Student Management Playwright browser acceptance.
- Tested code checkpoint: `16b2b3fd6daf057a38d524a954f4dae5098d7050`. Local authenticated API/database/browser acceptance remains outstanding.

 
## Student Management — physical measurement date field validation (2026-11-17)

- Invalid or missing physical measurement dates now return a dedicated API field error. The Physical Details form displays the message directly beneath the measurement date picker and marks the control invalid.
- Added repository and handler regression coverage and a Playwright case for a server-returned measurement-date validation error.
- Backend CI **PASS** — [run 44009887924](https://github.com/TheSumitNain/school-management-system/actions/runs/44009887924): full migrations, Go tests including PostgreSQL integration, and `go vet ./...`.
- Frontend CI **PASS** — [run 44009644248](https://github.com/TheSumitNain/school-management-system/actions/runs/44009644248): TypeScript/Vite production build and Student Management Playwright browser acceptance.
- Tested code checkpoint: `7774dcd77fa1917923d3198f9b5b0b17e6e613b9`. Local authenticated API/database/browser acceptance remains outstanding.

## Student Management — date-only API calendar rendering (2026-11-17)

- PostgreSQL DATE fields represented by Go time.Time can reach the frontend as midnight timestamps. Formatting those values as instants can shift the displayed calendar day in browsers west of UTC.
- Student academic history, the enrollment directory, and physical-measurement history now explicitly format date-only fields as calendar dates. Actual timestamps such as record creation and medical-history change times continue to use timezone-aware instant formatting.
- Playwright now runs the Student Management suite in America/Los_Angeles and uses midnight-UTC timestamp fixtures matching the API shape. Coverage verifies the enrollment directory, student academic history, and historical physical-measurement date.
- Frontend CI **PASS** — [run 44016765201](https://github.com/TheSumitNain/school-management-system/actions/runs/44016765201): TypeScript/Vite production build and Student Management Playwright browser acceptance.
- Backend CI **PASS** — [run 44016765225](https://github.com/TheSumitNain/school-management-system/actions/runs/44016765225): full migrations, Go tests including PostgreSQL integration, and `go vet ./...`.
- The strict enrollment-date parser now has handler regression coverage for valid dates, leap days, whitespace, impossible dates, and rejection of timestamps/locale-formatted values.
- Archived student profile browser coverage now verifies the historical enrollment `ended_at` calendar date in the America/Los_Angeles timezone, alongside the existing enrollment and physical-history date checks.
- Frontend CI **PASS** — [run 44018618470](https://github.com/TheSumitNain/school-management-system/actions/runs/44018618470): TypeScript/Vite production build and Student Management Playwright browser acceptance.
- Backend CI **PASS** — [run 44018618455](https://github.com/TheSumitNain/school-management-system/actions/runs/44018618455): full migrations, Go tests including PostgreSQL integration, and `go vet ./...`.
- Tested code checkpoint: 90f314c6dce921be40c555103dc362c3a3416c83. Authenticated acceptance against the user's local API/database/browser remains outstanding. The separate school-timezone policy was subsequently resolved as `Asia/Kolkata` and implemented; this change addresses display only.

## Student Management — Basic Details API/UI contract audit (2026-11-17)

- Reviewed the Basic Details repository, handler and edit form together. The backend normalizes and enforces the documented Unicode-character limits (place of birth 120, nationality 80, religion 80, school registration number 50), restricts gender/social-category values, validates date of birth, and enforces school-scoped registration-number uniqueness.
- The form validates text lengths before submission and maps the server's date-of-birth and duplicate-registration-number field errors directly beneath their respective controls. Failed profile reads disable the profile save flow rather than submitting against an unknown baseline; successful unchanged saves remain idempotent and do not create duplicate audit events.
- Sensitive reads and writes retain the existing permission checks and privacy-safe audit metadata. No confirmed regression was found in this pass; no speculative code change was made.
- Follow-up hardening: Basic Details now maps every supported server-returned field error from the API error payload to its matching field control, rather than maintaining a two-field special case. The current backend emits date-of-birth and school-registration-number errors; both remain covered by the existing Playwright inline-error/recovery assertions. This keeps the form aligned if another supported field-level validation is added later.
- Frontend CI **PASS** — [run 44027107826](https://github.com/TheSumitNain/school-management-system/actions/runs/44027107826): TypeScript/Vite production build and Student Management Playwright browser acceptance.
- Backend CI **PASS** — [run 44027107816](https://github.com/TheSumitNain/school-management-system/actions/runs/44027107816): complete migration chain, Go tests including PostgreSQL integration, and `go vet ./...`.
- Tested code checkpoint: `cb72cd96d5dc477225d1ad59c0fb80336eb50428`. These are CI/mocked-browser results; authenticated acceptance against the user's local API/database/browser remains outstanding.

- This is a code-level contract review, not authenticated local API/database/browser acceptance. The school-wide `Asia/Kolkata` policy now governs date-of-birth future-date validation.

## Student Management — medical and physical read-retry coverage (2026-11-17)

- Extended the Student Management Playwright profile-state scenario to simulate temporary server failures when loading restricted Medical Details and Physical Details.
- The test holds each failure through the query client's configured automatic retry, verifies the visible error/retry state, then explicitly retries and confirms the form becomes available. This checks the user-facing recovery action rather than allowing an automatic retry to mask it.
- Code checkpoint: `c4f7ff5523709be0c68ed44039d3b05156ca6ef9`. Frontend CI passed (TypeScript/Vite production build and Student Management Playwright browser acceptance): https://github.com/TheSumitNain/school-management-system/actions/runs/44051159786. Backend CI passed (full PostgreSQL migration chain, Go tests including PostgreSQL integration, and `go vet ./...`): https://github.com/TheSumitNain/school-management-system/actions/runs/44051159743.
- Authenticated acceptance against the user's local API/database/browser remains outstanding.

## Student Management — promotion form save-state locking (2026-11-17)

- Audit found the destination class/section selector remained interactive while a promotion request was pending, even though the other promotion fields and modal close action were locked. This could let the visible destination differ from the submitted destination while the request was in flight.
- Updated the selector to disable during the mutation. Extended the promotion Playwright scenario to hold a successful promotion response and assert that the academic-year selector, section selector, admission/roll fields, and promotion date control all remain disabled until the request completes.
- Code checkpoint: `b1ea5d9e3de2551650e42b52bbb84e19e6f922ef`. Frontend CI **PASS** — [run 44052042190](https://github.com/TheSumitNain/school-management-system/actions/runs/44052042190): TypeScript/Vite production build and Student Management Playwright browser acceptance. Backend CI **PASS** — [run 44052042241](https://github.com/TheSumitNain/school-management-system/actions/runs/44052042241): complete PostgreSQL migration chain, Go tests including PostgreSQL integration, and `go vet ./...`.
- Authenticated acceptance against the user's local API/database/browser remains outstanding.

## Student Management — directory pagination and filter reset coverage (2026-11-17)

- Added focused Playwright coverage for the student directory's 20-row pagination, search/status/academic-year filter resets, and recovery when archiving the only student on the final page reduces the total. The directory now clamps an out-of-range offset to the last valid page after refreshed results arrive, avoiding an invalid range such as `41–40 of 40`. Added PostgreSQL integration assertions that filtered totals remain stable beyond the last result and invalid status, limit, and offset values are rejected.
- Code checkpoint: `a5a1d0ab002660042b6fe81839fcaafd087d8aac`. Frontend CI **PASS** — [run 44055551562](https://github.com/TheSumitNain/school-management-system/actions/runs/44055551562): TypeScript/Vite production build and all Student Management Playwright browser acceptance tests. Backend CI **PASS** — [run 44055551417](https://github.com/TheSumitNain/school-management-system/actions/runs/44055551417): complete PostgreSQL migration chain, Go tests including PostgreSQL integration, and `go vet ./...`.
- This is mocked-browser regression coverage. Authenticated acceptance against the user's local API/database/browser remains outstanding.

## Student Management — literal directory search matching (2026-11-17)

- Hardened student directory search so user-entered `%`, `_` and backslash characters are treated as literal characters instead of `ILIKE` wildcard syntax. This prevents a typed search from unexpectedly broadening to unrelated student/admission records. The same escaped search pattern is used for both the filtered total and the returned page.
- Added PostgreSQL integration coverage confirming that literal percent, underscore and backslash characters do not act as wildcards, and that 100 literal wildcard characters remain within the documented input limit.
- Code checkpoint: `57d97ea2390ee02964594706bd57c13ed7d1c07e`. The search-length limit is checked against the original user input before wildcard escaping; integration coverage includes 100 literal wildcard characters at the limit. Backend CI **PASS** — [run 44057479897](https://github.com/TheSumitNain/school-management-system/actions/runs/44057479897): complete PostgreSQL migration chain, Go tests including the expanded literal percent/underscore/backslash integration matrix, and `go vet ./...`.

## Student Management — enrollment directory scalability review (2026-11-17)

- Source review found that the School Admin enrollment tab currently loads every visible enrollment in one response when no academic-year filter is selected. The query is tenant- and teacher-scope constrained, but it has no page-size/offset bound; historical enrollment growth can therefore increase response size and browser rendering work over time.
- This is a scalability follow-up, not a demonstrated correctness or authorization defect. Student profile enrollment history remains a separate per-student view and should retain its complete history semantics.
- Follow-up implementation should add bounded pagination and a total count to the enrollment directory endpoint/UI, preserve the existing year filter and teacher roster privacy projection, and leave the per-student academic history endpoint unchanged. No behavior was changed in this review.

## Student Management — bounded enrollment directory pagination (2026-11-17)

- Added a separate paginated enrollment-directory repository/service path with a default page size of 20, a maximum page size of 100, total-count metadata, stable newest-enrollment-first ordering, and offset support. The existing complete per-student enrollment-history method and endpoint are unchanged.
- Reused the existing school-admin and teacher class-incharge/subject-assignment visibility predicates and the existing minimal roster JSON projection. Directory reads have a distinct audit action and record page size, offset, returned count, total count, and academic-year filter state.
- Added PostgreSQL integration assertions for teacher visibility, count stability on an out-of-range page, and invalid page bounds. Frontend query keys include year, page size and offset; the directory year filter has independent state from admission/enrollment forms and changing it resets to the first page.
- Backend CI **PASS** — full PostgreSQL migration chain, Go tests including the teacher-scope/pagination integration assertions, and `go vet ./...` ([run 44066066228](https://github.com/TheSumitNain/school-management-system/actions/runs/44066066228)). Frontend CI **PASS** — TypeScript/Vite production build and Student Management Playwright browser acceptance, including enrollment-directory page navigation and academic-year filter reset ([run 44066066361](https://github.com/TheSumitNain/school-management-system/actions/runs/44066066361)). Local authenticated API/database/browser acceptance remains outstanding.

## Student Management — enrollment directory ordering indexes (2026-11-17)

- Added two reversible PostgreSQL indexes for the paginated enrollment directory's stable `enrolled_at DESC, id DESC` ordering: one scoped by school for the all-years view, and one scoped by school plus academic year for the filtered view. This avoids relying on the section-oriented enrollment index or sorting the entire school history for these access patterns.
- Added a PostgreSQL integration assertion that both indexes are present after the full migration chain. No API response, authorization predicate, or student-history behavior changed.
- Backend CI **PASS** — full migration chain (including V48), PostgreSQL integration tests including the new index-presence assertion, and `go vet ./...` ([run 44066803600](https://github.com/TheSumitNain/school-management-system/actions/runs/44066803600)).
## Future Student Profile print/export — planned, not implemented

- Add a **Print Complete Profile** action from the existing Student Profile; do not create a duplicate student data-entry page.
- The printable report should assemble the student's already-recorded information into clear sections: identity/basic details, current and historical academic enrollment, parents/guardians and sibling relationships, contact/address, and medical/physical information only when the viewer is explicitly authorized.
- Include school identity and student identifiers where available, clear missing/not-recorded states, readable page breaks, print preview, page numbering, and browser Print / Save as PDF.
- Allow a complete report or selected sections only if the permission model authorizes every selected section. Never let print/export bypass backend tenant, assignment, role, field-level or sensitive-data checks.
- School Admin access remains school-scoped. Class In-charge and other teachers must receive only records and fields permitted for their exact class/section/subject assignments; medical, guardian-contact and other sensitive fields remain separately permission-controlled.
- This is a future enhancement only. Do not build a new route, report endpoint, print UI or schema/migration until Student Management is accepted and the print work is explicitly started. Parent OTP remains deferred.

## School Admin role and staff permission controls — current capability and gaps

- The School Admin workspace includes a Roles & Permissions page for creating school-specific custom roles and managing permission grants that the Platform Admin has actively delegated to that school. Built-in system roles, including Teacher, are protected and cannot be edited directly from this page.
- Staff Management includes role assignment and individual permission override workflows. ALLOW/DENY overrides require the relevant permission and an active exact delegation; DENY precedence and backend authorization remain authoritative.
- Teacher and Class In-charge visibility is not determined by role labels alone. Effective access is the combination of live permissions, school ownership, active class/section/subject assignments, and field-level restrictions. A class-in-charge assignment does not grant access outside its assigned class/section.
- The current UI is not yet a complete, easy-to-understand access matrix for comparing Teacher vs Class In-charge or configuring every module's view/create/edit/delete rights in one place. Treat a consolidated permission matrix and role preview as a future usability improvement, not an already-delivered feature.
- Do not grant broad student-profile, guardian-contact, medical, document or other sensitive permissions merely to make a roster or class-in-charge workflow function. Verify each module's backend enforcement and positive/negative role tests before claiming a role can access or edit it.


## Student Management — curriculum edit history simplification (2026-11-20)

- Curriculum remains one editable record per academic year/class/section; no V2/V3 versions or curriculum edit history are created.
- Confirmed subject removal now permanently deletes the current curriculum subject and all linked student optional-choice rows in the same transaction. Saving a student's changed optional choices also replaces prior choice rows instead of retaining revoked history. Removing an optional group converts its subjects to standalone optional choices, preserves current student choices and deletes the empty group row. The existing impact preview and exact affected-student confirmation remain mandatory; stale counts abort the save.
- Student enrollment curriculum responses and the frontend API contract no longer include selection history; the Student Management panel no longer renders previous-choice history. Saving choices replaces current rows, while the standard security audit event records only curriculum scope and removed-subject count (not removed subject IDs or student choice details).
- Added reversible migration V55 to allow only this confirmed current-state deletion while retaining selection insert validation and one-way assignment-replacement revocation protections.
- Backend integration assertions and frontend fixtures were updated. Backend CI **PASS** — [run 44870000355](https://github.com/TheSumitNain/school-management-system/actions/runs/44870000355); Frontend CI **PASS** — [run 44870000404](https://github.com/TheSumitNain/school-management-system/actions/runs/44870000404). V54/V55 have not been applied to the user's local database; verify a restorable backup before applying them for local manual acceptance.


## Curriculum history policy correction (2026-11-21)

- The earlier V55 current-state-only policy is superseded. V56 restores append-only student subject-selection history and the V54 soft-deactivation behavior for removed curriculum subjects.
- Student choice edits now set `revoked_at` on prior active selection rows and insert the replacement current choices. Confirmed curriculum removals revoke affected active choices and set `class_curriculum_subjects.is_active=FALSE`; neither historical row is deleted.
- The School Admin confirmation continues to show the exact affected-student list and count before any write. The backend recomputes the exact student set under transaction locks, rejects stale confirmations, and writes the audit event in the same transaction.
- The new PostgreSQL integration assertions verify selection history remains after replacement and removed curriculum subject rows remain stored but inactive. V56 was subsequently applied successfully to both local databases on 2026-11-21. Both `school_management` and `school_management_test` were verified at `56|false`. Before migration, fresh V55 backups were created and independently restored into temporary databases; both restores reported `55|false`. The original databases and backup files were left intact.

## Student Management — address location validation accessibility (2026-11-21)

- The address form now associates an incomplete State → District → Sub-District / Tehsil → Village / City path error with the first missing location selector, marks that selector invalid, and renders the error directly below it. Choosing the missing level clears the error and invalid state.
- Added browser acceptance assertions for `aria-invalid`, `aria-describedby`, the inline alert, and clearing the error after the missing district is selected.
- Frontend CI **PASS** — [run 44865807238](https://github.com/TheSumitNain/school-management-system/actions/runs/44865807238): TypeScript/Vite production build and all **31 Student Management browser acceptance tests** passed. No backend or database changes were made.

## Staff Leave & Holiday Management — source audit and backend contract (2026-11-22)

- Audited the latest `work` source checkpoint. No leave/holiday schema, API, permissions, frontend workspace or reusable school holiday calendar exists yet.
- Confirmed current staff attendance stores only present/absent/late/half-day. Approved leave and holidays must remain separate calendar context; they must not silently create, overwrite or delete attendance rows.
- Added [Staff Leave & Holiday Backend Contract](../backend/STAFF-LEAVE-HOLIDAYS.md) covering school-scoped data model, leave request lifecycle, overlap/concurrency safeguards, holiday calendar, dedicated non-delegable permissions, API routes, audit requirements and verification gates.
- No leave quotas, accrual, carry-forward, encashment, payroll deductions or statutory entitlements are assumed. Balances remain unavailable until a school policy is explicitly configured and separately implemented.
- This is a design/audit checkpoint only. No migration or application code has been added for leave/holidays, and no persistent database was changed. Next implementation work is the additive backend migration, permission provisioning, repository/service/handler/routes and PostgreSQL integration tests, followed by the frontend workspace.
- Attendance Phase 3 remains open for downloadable/report views and leave/calendar integration. Academic, Student Management and Settings pages remain untouched.

## Staff Leave & Holiday — initial backend/frontend workflow implemented (2026-11-22)

- Added V59 school-scoped leave type, leave request and school holiday tables. Six dedicated non-delegable permissions are granted to existing and future School Admin system roles and included in the live permission allowlist.
- Backend endpoints support leave type create/list/update; leave request create/list/approve/reject/cancel; and holiday create/list/update. Request creation validates active same-school staff and leave type, dates, duration and reason; pending/approved overlaps conflict under a per-school/staff transaction advisory lock. Decisions are pending-only, use authenticated actor/time, require a rejection comment and deny applicant self-approval. Mutations write transactional audit events.
- Staff Management now exposes a permission-gated Leave & Holidays workspace with leave request list/filters, create request form, leave type create/list, holiday calendar add/edit/deactivate and approve/reject/cancel flows. The request UI always starts at Pending; a leave type with approval flag off does not silently bypass review.
- Backend CI [44982323577](https://github.com/TheSumitNain/school-management-system/actions/runs/44982323577) **PASS** — complete migration chain on disposable PostgreSQL, full Go/PostgreSQL integration suite and `go vet`.
- Frontend CI [44982323582](https://github.com/TheSumitNain/school-management-system/actions/runs/44982323582) **PASS** — TypeScript/Vite production build and all 50 Playwright browser acceptance tests, including the new Leave & Holidays workspace approval/calendar flow.
- CI-tested code checkpoint: `816ee99511d4a7ed0e393dda9a04dc758f954202`. V59 was applied only to disposable CI PostgreSQL. No persistent/local database migration was run.
- Phase 4 remains **partially implemented**, not complete. Remaining: dedicated PostgreSQL behavior tests for overlap/concurrent submissions, authorization, transaction rollback and audit; leave-type edit/deactivation UI and approved school policy; approved leave/holiday contextual integration in staff attendance. No leave balances, accrual, carry-forward, statutory entitlement, payroll effects, document upload or automatic attendance mutation.
- Attendance records remain separate and are not silently created/overwritten/deleted by leave or holiday operations. Academic, Student Management and Settings pages remain untouched.

## Staff Leave & Holiday — backend validation hardening verified (2026-11-22)

- Backend code checkpoint: `8c163b5b35a644cf08a13e280c0c44f238a80037`.
- Backend CI [44984389499](https://github.com/TheSumitNain/school-management-system/actions/runs/44984389499) **PASS** at this exact SHA: full migration chain on disposable PostgreSQL, Go tests (including new service validation tests) and `go vet`.
- Added service validation for ordered leave dates, full/half-day shape, required reason, and holiday date/name/description. Added repository-level input guards for cancellation and holiday date-range reads; strengthened the per-school/staff overlap advisory lock.
- Frontend UI checkpoint `36ab57484de809c30849c030187f0190dab43a60`; Frontend CI [44982936799](https://github.com/TheSumitNain/school-management-system/actions/runs/44982936799) **PASS**. Staff Attendance now shows approved leave and active holiday as informational context only; attendance records are never silently changed.
- Phase 4 remains partially implemented. Dedicated PostgreSQL behavior tests for concurrency/overlap, decision authorization, rollback and audit are still required; leave-type edit/deactivation UI and approved school policy are pending.
- V59 has only run in disposable CI PostgreSQL. No persistent/local database migration was applied. Academic, Student Management and Settings remain untouched.

## Staff Leave & Holiday — leave type controls and browser acceptance (2026-11-22)

- Staff Management leave type configuration now supports editing, reactivation and confirmed deactivation. Existing requests/history remain intact; inactive leave types cannot be selected for new requests.
- Added Playwright coverage for leave type edit/deactivation.
- Frontend CI [44984794710](https://github.com/TheSumitNain/school-management-system/actions/runs/44984794710) **PASS** at checkpoint `f1b71d4e2999f868f62910ee878f78eee1460a8b`: production build and all 51 browser tests.
- Backend CI [44984794698](https://github.com/TheSumitNain/school-management-system/actions/runs/44984794698) **PASS** at the same checkpoint: full migration chain on disposable PostgreSQL, Go tests and `go vet`.
- Phase 4 is still partially implemented pending dedicated PostgreSQL behavior tests for concurrency/overlap, authorization, rollback and audit, plus school policy decisions for balances. V59 has only been applied in disposable CI PostgreSQL. Persistent/local DBs remain untouched.

## Staff Leave & Holiday — PostgreSQL workflow verification (2026-11-22)

- Added real PostgreSQL tests for concurrent overlap serialization, unauthorized decision denial, self-approval prevention, approval/rejection audit persistence, audit-failure transaction rollback, rejection reason validation and cross-school cancellation denial.
- Fixed advisory lock parameter typing after the new concurrency test caught an integer-to-text pgx encoding issue.
- Backend CI [44985769667](https://github.com/TheSumitNain/school-management-system/actions/runs/44985769667) **PASS** at code checkpoint `e028baffd2485afeee792f98b068f89e2ce1ae07`: full migration chain on disposable PostgreSQL, Go test suite and `go vet ./...`.
- No persistent/local database migration applied. Phase 4 still needs further frontend workflow acceptance, attendance reporting integration and school-approved leave policy/balance decisions.

## Staff Attendance / Leave reporting follow-up (2026-11-22)

- Daily attendance status filter now applies even without a search term.
- Monthly attendance report shows approved leave and active holidays in a distinct, permission-gated calendar context; neither is counted as attendance.
- Leave list API supports validated inclusive month-overlap date ranges. Added PostgreSQL integration coverage for in-range vs out-of-range requests.
- Backend CI [44986574096](https://github.com/TheSumitNain/school-management-system/actions/runs/44986574096) **PASS** at `a01514119b0d395b106accd990f59b2f7a5e992f` including migrations, Go tests and vet. Frontend build passes; Playwright run is pending after an E2E mock routing correction.
- No persistent/local DB migrations. No changes to Academic, Student Management or Settings pages.

## Staff Leave & Holiday — holiday reactivation and local acceptance (2026-11-22)

- School holiday listing defaults to active entries. Users with `staff.holidays.manage` can request inactive entries; that expanded listing requires the manage permission, including for manager-only accounts without a separate holiday-read grant.
- Inactive holidays have an explicit Reactivate action and confirmation. Editing an inactive holiday preserves its inactive state; only the separate reactivation action activates it. Deactivation also remains explicitly confirmed.
- Added PostgreSQL integration coverage for active-only default listing, manager-only inactive listing and denial when a non-manager requests inactive entries.
- Local verification at `48c4aef32ff2e92d2cd4dde8b8a0e7bf5645ee63`: `npm run typecheck` **PASS**; `npm run test:e2e -- staff-management.spec.ts` **PASS (14/14)**; `npm run build` **PASS**.
- Backend CI [44990112117](https://github.com/TheSumitNain/school-management-system/actions/runs/44990112117) **PASS** at the same commit: full migration chain on disposable PostgreSQL, backend tests including PostgreSQL integration, and `go vet`. Frontend CI [44990112138](https://github.com/TheSumitNain/school-management-system/actions/runs/44990112138) **PASS**: TypeScript/Vite production build and the full Playwright browser acceptance suite (the workflow runs all specs in `frontend/e2e`, including Staff and Student Management). Staff-specific 14-test browser acceptance was separately verified locally.
- No persistent/local database migration was applied. Phase 4 remains partially implemented; approved school leave policy/balance rules and remaining end-to-end workflow review are still outstanding. Academic, Student Management and Settings implementation was not changed by this Staff follow-up.

## Staff Leave & Holiday — holiday write-path integrity tests (2026-11-22)

- Added PostgreSQL integration tests for normalized duplicate holiday creation, conflicting holiday updates, unchanged state/audit on conflict, cross-school holiday write denial, and transactional rollback when the holiday audit insert fails.
- Backend CI [44990622671](https://github.com/TheSumitNain/school-management-system/actions/runs/44990622671) **PASS** at exact checkpoint 92a307cb62abbab902d8f5441deb55219e4ea374: complete migration chain on disposable PostgreSQL, full Go/PostgreSQL integration suite and go vet.
- No persistent/local DB migration was applied. Staff Leave & Holiday Phase 4 remains partially implemented pending remaining browser workflow review and explicit school leave-policy decisions. Academic, Student Management and Settings remain out of scope for this work.

## Staff Leave & Holiday — form error isolation (2026-11-22)

- Split request, leave-type and holiday server-error state so failures remain attached to their own form across pane navigation. Added an E2E regression test for leave-type conflict errors persisting only in the leave-type pane.
- Code checkpoint `2e6c73678798189a689d8b3223cb797872e6de22`: Frontend CI [44991137384](https://github.com/TheSumitNain/school-management-system/actions/runs/44991137384) **PASS** (TypeScript/design-token checks, Vite build, full Playwright suite: **57 passed**); Backend CI [44991137364](https://github.com/TheSumitNain/school-management-system/actions/runs/44991137364) **PASS** (complete disposable-PostgreSQL migration chain, Go/PostgreSQL integration suite and `go vet`).
- No persistent/local DB migration. Staff Leave & Holiday Phase 4 remains partially implemented pending remaining workflow acceptance and approved school leave-policy decisions. Academic, Student Management and Settings were not changed by this follow-up.


## Staff Leave & Holiday — read-permission navigation acceptance (2026-11-22)

- Added a Playwright regression test for a School Admin with leave write/decision permissions but without `staff.leave.read`. The Leave & Holidays workspace remains unavailable and the restricted navigation item explains that read permission is required; write permissions alone do not expose list views.
- Latest verified code checkpoint: `5b1162b4a53207f73f5f422a12f5cb84ddc244b6`.
- Backend CI [44991408484](https://github.com/TheSumitNain/school-management-system/actions/runs/44991408484) **PASS**: complete migration chain on ephemeral PostgreSQL, Go tests including PostgreSQL integration, and `go vet`.
- Frontend CI [44991408480](https://github.com/TheSumitNain/school-management-system/actions/runs/44991408480) **PASS**: TypeScript/Vite production build and the complete Playwright browser acceptance suite.
- No persistent/local database migration was applied. Leave balances/accrual remain undefined pending explicit school policy approval; Staff Leave & Holiday Phase 4 remains open for remaining workflow review.

 
## Staff Leave & Holiday — accessible field validation acceptance (2026-11-22)

- Fixed the shared date picker label-activation regression: selecting a calendar day no longer bubbles into the surrounding form label and reopens the calendar. The browser test explicitly verifies the dialog closes after selection.
- Leave request fields (staff member, leave type, start/end dates, duration and reason), leave-type name, and holiday name/date now expose field-level validation through aria-invalid and associated aria-describedby messages; errors are announced with alert semantics where applicable.
- Added browser acceptance checks for accessible leave request validation and holiday date/name validation, including immediate error clearing after valid corrections.
- Extended leave-request validation to re-check related end-date and half-day duration rules whenever either date or duration changes; browser tests cover invalid date order, half-day single-date requirements, and immediate error clearing after correction.
- Rejection-comment validation is now associated directly with its textarea (`aria-invalid` / `aria-describedby`), clears when corrected, and is kept separate from server/decision errors.
- Shared DatePicker now restores focus to the active day after month/year selection; keyboard acceptance covers arrow navigation, month/year selection and focus restoration.
- Holiday calendar rows wrap long names and row actions at narrow widths; responsive acceptance covers 320, 360, 390, 768, 1024 and 1440px.
- Holiday edit state remains synchronized when an edited holiday is deactivated or reactivated from its calendar row; browser acceptance saves after both transitions.
- Added PostgreSQL integration coverage proving a cancellation audit-insert failure rolls the leave request back to `pending`; the success path records exactly one cancellation event, and a second cancellation is rejected without duplicate audit.
- Added service-level regression checks proving malformed/reversed/incomplete leave report date filters and unknown status values are rejected before reaching the repository/database.
- Exact verified code checkpoint: `23aadac0bacd148954e32cc8c3592afc47b764a7`.
- Frontend CI [44997624558](https://github.com/TheSumitNain/school-management-system/actions/runs/44997624558) **PASS** at frontend checkpoint `b956238d0315d1fe53eaa5e5efcd47e5fc57a86d`: TypeScript/design-token checks, Vite production build and complete Playwright browser acceptance suite; no frontend code changed after that checkpoint.
- Backend CI [44998516116](https://github.com/TheSumitNain/school-management-system/actions/runs/44998516116) **PASS** at the latest code checkpoint: complete migration chain on disposable PostgreSQL, Go tests including PostgreSQL integration, and go vet.
- No persistent/local database migration was applied. Leave & Holidays Phase 4 remains open; balances/accrual/carry-forward remain undefined pending explicit school policy approval. Academic, Student Management and Settings remain out of scope.

## Staff Leave & Holiday — successful half-day request submission (2026-11-22)

- Added Playwright coverage for the successful staff leave-request path: a valid half-day Casual Leave request with the second-half session is submitted, its API payload is checked, and its pending application card is verified.
- The test interacts with the custom half-day session listbox and scopes the pending assertion to the submitted card, so pre-existing pending requests do not make the test ambiguous.
- Exact code checkpoint `9aeba0546f2497be09f1284320662ad4b59fd35e` passed Frontend CI [45000676706](https://github.com/TheSumitNain/school-management-system/actions/runs/45000676706) (TypeScript/design-token checks, Vite build and complete Playwright suite) and Backend CI [45000676702](https://github.com/TheSumitNain/school-management-system/actions/runs/45000676702) (disposable PostgreSQL migration chain, Go/PostgreSQL tests and `go vet`).
- Test-only change: no persistent/local DB migration, leave-balance policy, or attendance mutation. Phase 4 remains open for the remaining workflow review and explicit school-approved leave policy decisions.

## Staff Management — leave filters and shared dashboard UI alignment (2026-11-22)

- Added Playwright coverage for Leave & Holidays filtering: selected application status and selected staff scope are asserted against the actual list API request.
- Updated Staff Management's page heading and section navigation to follow the same visual language as Student Management: consistent eyebrow/title/description hierarchy, underline-style active tabs, spacing and mobile horizontal scrolling. Existing staff forms, tables and workflow behavior were not redesigned by this styling change.
- Filter-test checkpoint `71d08ce57241710cae1fb22bd5bb868e048bf973`: Frontend CI [45001034865](https://github.com/TheSumitNain/school-management-system/actions/runs/45001034865) and Backend CI [45001034866](https://github.com/TheSumitNain/school-management-system/actions/runs/45001034866) both **PASS**.
- Visual-alignment checkpoint `7643906373fded3a3fe3d7e6f09465a1c9cead24`: Frontend CI [45001556205](https://github.com/TheSumitNain/school-management-system/actions/runs/45001556205) and Backend CI [45001556190](https://github.com/TheSumitNain/school-management-system/actions/runs/45001556190) both **PASS**. Frontend CI includes the full Playwright browser acceptance suite.
- No database migration or persistent DB change was required. Staff Management acceptance remains open until all remaining permission-specific, holiday and responsive checks are reviewed; no completion claim is made here.
## Staff Management — read-only holiday calendar permission verification (2026-11-22)

- Added browser coverage for a user with `staff.holidays.read` but without `staff.holidays.manage`: the calendar remains viewable, inactive holidays are not requested, and all holiday mutation controls remain hidden.
- Exact checkpoint `eaaea2f2f0f4a3665221a3fe0d1807f404eac6a7`: Frontend CI [45001889888](https://github.com/TheSumitNain/school-management-system/actions/runs/45001889888) and Backend CI [45001889885](https://github.com/TheSumitNain/school-management-system/actions/runs/45001889885) both **PASS**. Frontend run includes the full Playwright suite; backend run includes PostgreSQL integration tests and `go vet`.
- No runtime feature, API contract or database change; acceptance-test-only update.
## Staff Management — Account & Access permission acceptance (2026-11-22)

- Added Playwright coverage for a staff profile viewer with roles.read but without roles.assign or permissions.override.
- Verified the assigned role is visible, role assignment/removal controls are not rendered, and the page does not fetch permission catalogue, delegation or individual override data without the corresponding permissions.
- Code checkpoint 15d74d324de85425a94039c45c715478d153cae9: Frontend CI [45002264200](https://github.com/TheSumitNain/school-management-system/actions/runs/45002264200) and Backend CI [45002264188](https://github.com/TheSumitNain/school-management-system/actions/runs/45002264188) both **PASS**. The frontend run includes the full Playwright suite; backend includes PostgreSQL integration tests and go vet.
- No runtime feature or database migration was added by this acceptance test.

## Staff Management — role assignment/removal confirmation acceptance (2026-11-22)

- Added a positive-permission staff Account & Access browser workflow: assign a custom role, cancel a removal confirmation and prove no DELETE occurs, then explicitly confirm removal and verify the updated UI.
- Exact checkpoint `6ca0fb6e8ffe3b80c86446d2dfc9d8cc6521bd7d`: Frontend CI [45002546475](https://github.com/TheSumitNain/school-management-system/actions/runs/45002546475) and Backend CI [45002546411](https://github.com/TheSumitNain/school-management-system/actions/runs/45002546411) both **PASS**. Frontend includes the complete Playwright browser suite; backend includes PostgreSQL integration tests and `go vet`.
- Acceptance-test-only change; no database migration or runtime feature change.


## Staff Management — individual permission override acceptance (2026-11-22)

- Added browser acceptance coverage for delegated individual permission overrides: reason is mandatory, payload carries the correct delegation, and removal requires explicit confirmation (cancel sends no DELETE).
- Checkpoint `d3d00fdd578e42dd9bcc89d0826afb9b9a471368`: Frontend CI [45003372900](https://github.com/TheSumitNain/school-management-system/actions/runs/45003372900) **PASS** with all 66 Playwright tests; Backend CI [45003372918](https://github.com/TheSumitNain/school-management-system/actions/runs/45003372918) **PASS** with PostgreSQL integration and `go vet`.


## Staff Management — override-only authorization compatibility (2026-11-22)

- Fixed the Staff Permission Overrides read path so a School Admin with `permissions.override` can load permission catalogue and delegation metadata without also needing `permissions.read` or `permissions.assign`. Repository authorization still requires an active same-school School Admin with either `permissions.assign` or `permissions.override`, and respects DENY overrides.
- Browser acceptance fixture now exercises `permissions.override` without role-read or permission-assignment grants. Frontend CI [45003723942](https://github.com/TheSumitNain/school-management-system/actions/runs/45003723942) **PASS**; Backend CI [45003754631](https://github.com/TheSumitNain/school-management-system/actions/runs/45003754631) **PASS**, including PostgreSQL integration and `go vet`.
- Frontend acceptance commit `4599533c0d59bf9e3a5f7da6a0ce22a14fea64a4`; backend checkpoint `f8f1b8764635762089414334028855f92f510403`. No migration required.


## Staff Management — disable account confirmation acceptance (2026-11-22)

- Verified that disabling a staff account requires explicit confirmation: cancellation sends no DELETE, confirmation sends exactly one request, and the directory refreshes to disabled status with the disable action removed.
- Checkpoint `7c77bef8f752557a049fd4a05471b2881a2f2b79`: Frontend CI [45004040475](https://github.com/TheSumitNain/school-management-system/actions/runs/45004040475) **PASS** (67 Playwright tests); Backend CI [45004040409](https://github.com/TheSumitNain/school-management-system/actions/runs/45004040409) **PASS** (PostgreSQL integration and `go vet`).


## Staff Management — password reset acceptance (2026-11-22)

- Verified password reset rejects a temporary password shorter than 12 characters without sending a request, then submits a valid password once and clearly requires a change at next sign-in.
- Checkpoint `90d7969babd87e60db19cebb57f702ef93f75ed0`: Frontend CI [45004357985](https://github.com/TheSumitNain/school-management-system/actions/runs/45004357985) **PASS** (68 Playwright tests); Backend CI [45004358053](https://github.com/TheSumitNain/school-management-system/actions/runs/45004358053) **PASS** (PostgreSQL integration and `go vet`).


## Staff Management — account enable acceptance (2026-11-22)

- Verified re-enabling a disabled staff login requires a valid 12+ character temporary password, updates the directory status, and enforces a password change at next sign-in.
- Checkpoint `247686b29c6e30d0b6de2b542b74be9faa42fc7d`: Frontend CI [45004695381](https://github.com/TheSumitNain/school-management-system/actions/runs/45004695381) **PASS** (69 Playwright tests); Backend CI [45004695364](https://github.com/TheSumitNain/school-management-system/actions/runs/45004695364) **PASS** (PostgreSQL integration and `go vet`).


## Staff Management — leave request PostgreSQL validation coverage (2026-11-22)

- Added database-backed tests for invalid date/duration/reason/half-day shapes, approved-overlap protection, reapplication after cancellation, inactive leave types/staff, and cross-school target rejection.
- Backend checkpoint `062d9a2d9acba4d939985c1d6a0cdb2907cd247b`: CI [45005336749](https://github.com/TheSumitNain/school-management-system/actions/runs/45005336749) **PASS** with Go tests, PostgreSQL integration and `go vet`. No schema migration.


## Staff Leave & Holidays — PostgreSQL behavior coverage reconciliation (2026-11-22)

This update supersedes older status bullets that listed the following database-backed behavior tests as outstanding:

- PostgreSQL integration now covers concurrent overlapping submissions (only one succeeds), invalid/reversed dates, invalid half-day shapes, blank reasons, inactive leave types/staff, cross-school targets, approved-leave overlap protection, and reapplication after cancellation.
- Existing integration coverage also verifies decision authorization, self-approval denial, rejection comments, audit persistence, audit-failure rollback, cancellation rollback/audit, cross-school cancellation and holiday duplicate/inactive-list behavior.
- Frontend acceptance already covers request filters, full/half-day submission, rejection comment, cancellation confirmation, leave-type edit/deactivation/reactivation, holiday lifecycle confirmations, error recovery, approved-leave/holiday attendance context and CSV reporting.
- Phase 4 remains partially implemented only where explicit school policy and end-to-end operational acceptance are still required. Do not add balances, quotas, accrual, carry-forward, statutory entitlement, payroll effects, automatic approval or automatic attendance mutation without approved school policy. No migration was applied to the user's persistent database.
- Backend CI checkpoint `062d9a2d9acba4d939985c1d6a0cdb2907cd247b`: [45005336749](https://github.com/TheSumitNain/school-management-system/actions/runs/45005336749) **PASS** (Go tests, PostgreSQL integration and `go vet`).


## Staff Management — overview and readiness metric acceptance (2026-11-22)

- Expanded browser acceptance to distinguish total staff, active employment, enabled logins, incomplete profiles and account-readiness counts using mixed active/inactive and profile/account states.
- Checkpoint `176ce3e85fa8cb4d621066e88207c63b35c9c740`: Frontend CI [45005957248](https://github.com/TheSumitNain/school-management-system/actions/runs/45005957248) **PASS** (TypeScript, production build and complete Playwright suite); Backend CI [45005957357](https://github.com/TheSumitNain/school-management-system/actions/runs/45005957357) **PASS** (Go tests, ephemeral PostgreSQL integration/migrations and `go vet`).
- No runtime feature or persistent database migration was introduced.


## Staff Management — independent directory filters (2026-11-22)

- Staff Directory now combines search with independent employment, login-account and profile-completeness filters; the browser fixture verifies an active employee can still have an incomplete profile.
- Checkpoint `674133cf169619a236bf88184bb971b53471f86d`: Frontend CI [45007749959](https://github.com/TheSumitNain/school-management-system/actions/runs/45007749959) **PASS** (TypeScript, production build, complete Playwright suite); Backend CI [45007750034](https://github.com/TheSumitNain/school-management-system/actions/runs/45007750034) **PASS** (Go tests, ephemeral PostgreSQL integration/migrations, `go vet`).
- No persistent database migration or backend runtime change.


## Staff Management — weekly workload report acceptance (2026-11-22)

- Verified the teacher profile workload report: weekday scheduled periods, distinct sections and subjects, first/last scheduled period, busiest day, and weekly totals are derived only from actual timetable entries. The UI clearly states that unscheduled slots do not establish availability and that approved leave/substitute coverage are not included.
- Checkpoint `dd126cd939e1bdad8e817a9ccaf458db4b632b38`: Frontend CI [45012140676](https://github.com/TheSumitNain/school-management-system/actions/runs/45012140676) **PASS** (TypeScript, production build and full Playwright browser suite); Backend CI [45012140670](https://github.com/TheSumitNain/school-management-system/actions/runs/45012140670) **PASS** (Go tests, ephemeral PostgreSQL integration and `go vet`).
- No persistent database migration or schema change was applied. Substitute-teacher workflow remains planned; its additive migration will be exercised only on ephemeral CI databases until explicit approval is given for any persistent local database migration.


## Staff Management — substitute-teacher coverage acceptance (2026-11-22)

- Added additive migration V60 and backend routes for dated substitute coverage without rewriting recurring timetable entries. PostgreSQL validates same-school active staff, enabled substitute login, active matching subject/class assignment, matching weekday, no recurring teacher clash, duplicate class coverage and substitute period/date overlap. Transaction-scoped advisory locks serialize timetable/substitution writes.
- Substitution rows preserve immutable snapshots of original/substitute names, class, section, subject, period and room. Cancellation is audited and history is append-only; active future coverage protects staff employment, canonical principal login and matching substitute assignment lifecycle. A timetable entry with substitution history cannot be hard-deleted.
- Added Staff Management Substitutions workspace with inline validation, date/weekday check, optional approved full-day leave reference, coverage listing and explicit cancellation confirmation. Parent OTP remains out of scope.
- Backend checkpoint 8c68684ef2566bc8b5285eed1cbe2ac0352b6d20: Backend CI [45016169600](https://github.com/TheSumitNain/school-management-system/actions/runs/45016169600) **PASS** (Go tests, ephemeral PostgreSQL integration and go vet). Frontend checkpoint 1cdbc59dfef59f8d4a8e98d114bc4b3f80de2da0: Frontend CI [45015865422](https://github.com/TheSumitNain/school-management-system/actions/runs/45015865422) **PASS** (TypeScript, production build and full Playwright suite including substitution assignment, weekday validation and cancellation).
- Migration V60 was applied only to ephemeral CI PostgreSQL. No persistent local/user database migration was applied or approved.


## Staff Management — school-wide workload report (2026-11-22)

- Added GET /school/timetable/workload-report?academic_year_id=... with live timetable permission checks, authenticated-school filtering and Teacher self-only scope. The PostgreSQL query returns daily scheduled-period counts, distinct sections/subjects and first/last period; teachers without lessons receive a zero-count row.
- Added Staff Management Workload Report tab with school-wide weekly totals, busiest day, staff employment/login status, search and employment filtering, plus expandable daily breakdowns. It does not infer working days, availability, free periods or workload limits.
- Backend checkpoint b858f1ad782ea254b8589fb5b474bdec9d90fd1: Backend CI [45017634124](https://github.com/TheSumitNain/school-management-system/actions/runs/45017634124) **PASS** (Go tests, PostgreSQL integration including Teacher self-only scope, and go vet). Frontend checkpoint a022ceb5be1e8c1f41bb2c70d84a35195b477d12: Frontend CI [45017345426](https://github.com/TheSumitNain/school-management-system/actions/runs/45017345426) **PASS** (TypeScript, production build and Playwright workload report acceptance).
- No database migration or persistent database change was introduced.


## Staff Management — substitution concurrency and completed-history hardening (2026-11-23)

- Added V61 row-lock-first serialization: substitute creation locks its recurring timetable entry, then acquires the shared teacher/weekday/period advisory lock before conflict validation. This closes the concurrent substitution-vs-timetable-write race while preserving a consistent lock order.
- Added V62 validation and row locking of canonical `auth_principals`; a disabled principal cannot be selected as a substitute even if the compatibility `users.status` value is stale.
- Added V63 lifecycle correction: current/future active covers still block recurring schedule changes and weekly-slot reuse; past completed covers remain in history, permit later timetable edits, and continue to prevent hard deletion of their referenced timetable entry.
- Expanded PostgreSQL integration coverage for past-cover schedule edits, retained history, canonical disabled-principal rejection and the V61/V62 database guards. Expanded Playwright acceptance to verify completed cover records remain visible without a cancellation action.
- Code checkpoint `08c136d11a641e082db1f1be8b1d8ea82782058b`: Backend CI [45104388491](https://github.com/TheSumitNain/school-management-system/actions/runs/45104388491) **PASS** (all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration suite and `go vet`); Frontend CI [45104388370](https://github.com/TheSumitNain/school-management-system/actions/runs/45104388370) **PASS** (TypeScript, Vite production build and full Playwright suite: 75 passed).
- Migrations V60–V63 were exercised only on ephemeral CI PostgreSQL. No migration was applied to the persistent local/user database; explicit approval and verified backup/restore remain mandatory before any such migration.

## Timetable — school-wide conflict preview and cross-section validation (2026-11-23)

- The School Admin timetable view now loads the complete current-year school schedule for conflict checks; the class/section filter only changes the displayed grid and no longer narrows the teacher-conflict dataset. Repository authorization continues to enforce the Teacher self-only boundary.
- Add Class now previews the selected teacher's and section's existing weekday schedule, highlights an occupied teacher or section slot before submission, and lists other scheduled lessons for context. Empty slots are explicitly not treated as staff availability; database unique-slot constraints and HTTP 409 responses remain authoritative for concurrent writes.
- Fixed the shared Select interaction so choosing an option closes its popup and prevents the click from reopening the parent labelled control.
- Added Playwright acceptance for a teacher already scheduled in another section while a section filter is active, section-slot conflicts, and no write request when a local conflict is detected. Full suite: 76 passed.
- Code checkpoint `82596d2b5a4e7a76345e5fe5bb65e34b3032253b`: Frontend CI [45107027353](https://github.com/TheSumitNain/school-management-system/actions/runs/45107027353) **PASS** (TypeScript, Vite production build, 76 Playwright tests); Backend CI [45107027221](https://github.com/TheSumitNain/school-management-system/actions/runs/45107027221) **PASS** (Go tests, ephemeral PostgreSQL integration and `go vet`).
- No database migration or persistent database change was introduced.


## Staff Management — reports acceptance and next-phase contract review (2026-11-23)

- Latest Staff Management checkpoint: `ee1744df0f1ebe41ed1c987fceb866118cc9b9ff` ([commit](https://github.com/TheSumitNain/school-management-system/commit/ee1744df0f1ebe41ed1c987fceb866118cc9b9ff)). Frontend CI [45111164968](https://github.com/TheSumitNain/school-management-system/actions/runs/45111164968) **PASS**: TypeScript/Vite production build and full Playwright browser acceptance suite. Backend CI [45111165045](https://github.com/TheSumitNain/school-management-system/actions/runs/45111165045) **PASS**: ephemeral PostgreSQL initialization, all migrations, Go tests including PostgreSQL integration, and `go vet`.
- The corrected Reports acceptance assertions are now verified; the report workspace includes staff readiness, monthly attendance, leave requests and active current-year academic assignments. Each sensitive dataset remains independently permission-gated, and exports retain restricted fields/formula-injection protections.
- Qualification/certification and experience reporting are now implemented through separate school-scoped aggregate endpoints (`GET /school/staff/qualifications-report` and `GET /school/staff/experience-report`), each using bounded paginated queries and live `users.read` authorization. The Reports workspace uses these aggregate endpoints rather than per-employee requests (no N+1 fan-out), supports filters/pagination and exports only approved fields. Playwright acceptance verifies aggregate endpoint usage, pagination/filter behavior and safe CSV fields. The older profile-scoped record APIs remain for an individual employee profile.
- Staff document upload/download and verification remain gated. The existing contract requires private storage outside the web root, opaque storage keys, content/signature and size validation, live permission + same-school/staff checks on every download, audit/retention handling, and a documented no-cost storage decision. Do not add a public URL, mock upload, or migration until this gate is satisfied and reviewed.
- No persistent/local database was migrated or changed by this checkpoint; CI migrations ran only against ephemeral PostgreSQL. Student Management, Academic Management and Settings were not changed by the report acceptance correction.


## 2026-11-23 — Staff Management directory and profile permission checkpoint

- Staff Directory now treats only an explicit `profile_complete === true` as complete; false and missing/unknown values remain incomplete. Account re-enable actions require both a complete profile and active employment, matching the backend guard.
- Staff profile edit actions in Overview, Personal Details and Employment, plus directory row editing, are hidden without live `users.update` permission. Qualification, certification and experience add/edit actions remain separately gated by the same permission. A read-only regression test covers the profile edit surfaces.
- Added Staff Directory filter responsive acceptance coverage at 390px, 768px and 1280px, including bounds/overflow checks and a mobile filter interaction. The filter-completeness test now resets its filters within the same authenticated page; do not reload because the E2E mock session is intentionally in-memory.
- Code checkpoints: profile edit permission gate `f686857`; read-only regression coverage `6049464`. Frontend build and Playwright for this exact combined checkpoint still require a fresh CI result; the earlier run on `7fa70e1` failed because its test reloaded and lost the mocked authenticated session. Do not report the current checkpoint as fully green until rerun passes.
- No persistent database migration or data change was made. Staff document upload remains deferred until an external storage service is selected/purchased and explicitly approved. Bulk import/profile-only onboarding remain blocked on the reviewed identity-schema gate; no credential placeholders or schema migration were introduced.


- Follow-up permission audit: the employee Academic Assignments profile panel exposed an “Manage assignments” navigation action even when the viewer had neither subject-assignment nor class-in-charge read permission. The action is now hidden unless at least one corresponding read permission exists, and the read-only profile E2E asserts the denied state and absence of navigation. Commits: `b2c4655` (fix), `76b9880` (regression test). Fresh CI remains required for the latest combined branch head.

- Attendance CSV privacy follow-up: the Attendance workspace’s separate monthly export previously included free-text attendance remarks. Removed the remarks column/value; the export now contains attendance status/counts and approved leave/holiday context only. Extended Playwright fixtures with unique private attendance and leave reason strings and assert neither appears in the downloaded monthly CSV. Commits: `9800956` (initial privacy change), `bfc813e` and `41e92b7` (CSV row alignment corrections), `a6e9684` (regression test). Fresh CI remains required; do not mark this change verified until the full suite passes.


## 2026-11-23 — Staff Management verification follow-up

- Staff substitution create/cancel now evaluates `staff.substitutions.manage` through the same transaction handle used for the database mutation, rather than evaluating through the pool before opening the write transaction. This keeps the authorization read in the mutation's transaction context; it is not a claim of serializable isolation or a lock against every concurrent permission change.
- Frontend CI for `41e92b7` built successfully and ran 83 passing Playwright tests, but two assertions failed: the attendance CSV BOM assertion compared against a literal escaped string, and a formula-injection assertion depended on a free-text remarks field that the privacy fix correctly removed from export.
- Corrected the BOM assertion to check the actual U+FEFF character. Moved formula-injection coverage to an exported staff-name field, retaining the CSV formula-sanitization assertion without reintroducing remarks into the export. Test commits: `f64296f` and `78eac8f`.
- Latest code checkpoint: `78eac8f`. Frontend and backend CI for this exact head were still running at documentation time; do not claim green until both complete successfully. No local test execution is claimed.
- No migration or persistent database change was made. Staff document upload remains deferred pending external storage purchase and explicit approval; Bulk Import remains blocked on the identity-schema approval gate.


- Staff History & Activity privacy follow-up: raw audit-event metadata is no longer selected or scanned as result data and is not returned in the JSON response. Metadata may still be referenced in SQL predicates to identify relevant events. The response contains only safe event fields (action, resource type, outcome, actor username and timestamp). Added a serialization regression test. Commits: `59430b1` and `80847f6` (remove metadata from response/result projection), `0b967c5`, `70ff326` and `6f5cc96` (serialization regression test), and `f1be661` (remove unused import). Backend CI [45131300374](https://github.com/TheSumitNain/school-management-system/actions/runs/45131300374) **PASS**: all migrations on ephemeral PostgreSQL, Go tests including PostgreSQL integration, and `go vet`.

- Staff record read authorization was reviewed against the permission catalogue: `users.read` is explicitly non-delegable in migration `000004`. Keep qualifications/certifications/experience and staff activity reads restricted to the active same-school system School Admin role, with DENY override precedence; custom roles and ALLOW overrides must not be treated as valid grants for this permission. The attempted custom-role integration fixture was invalid and was removed. No permission catalogue change or migration was made.

## 2026-11-23 — Staff Management records handler reliability

- Qualifications, certifications, experience, staff activity and aggregate report handlers now return a consistent 503 response when the handler/service dependency is unavailable, rather than risking a nil-pointer panic. Table-driven tests cover nil receiver and nil service cases for all 12 methods.
- Backend CI [45133291269](https://github.com/TheSumitNain/school-management-system/actions/runs/45133291269) **PASS** on `b2fa865e`: all migrations applied to ephemeral PostgreSQL, Go tests including PostgreSQL integration, and `go vet`.
- No persistent database migration/data change. Documents remain deferred pending external storage selection/purchase and explicit approval; Bulk Import remains blocked on identity-schema review and approval. Staff Management is not yet declared complete: final browser acceptance and remaining permission/security regression review are still required.


## 2026-11-23 — Staff account and leave handler reliability

- Added fail-closed dependency guards and regression coverage for Staff Leave/Holiday handler actions, including nil receiver and nil service cases. Added the same nil receiver/service regression coverage for staff account create, list, disable, update and re-enable handlers. Unavailable dependencies return HTTP 503 instead of risking nil-pointer panics.
- Backend CI [45134091085](https://github.com/TheSumitNain/school-management-system/actions/runs/45134091085) **PASS** on `566ce3df`: ephemeral PostgreSQL migrations, Go tests including PostgreSQL integration, and `go vet`. Frontend CI [45133733286](https://github.com/TheSumitNain/school-management-system/actions/runs/45133733286) **PASS** on `bb659f1c`: Vite production build and Playwright browser acceptance suite.
- No persistent database migration/data change. Documents remain deferred pending external storage selection/purchase and explicit approval; Bulk Import remains blocked on identity-schema review and approval. Staff Management is not yet declared complete; final end-to-end acceptance and remaining permission/security review are still required.


## 2026-11-23 — Staff attendance and substitution handler reliability

- Added regression coverage for all attendance and substitution handler actions with nil receivers and unavailable services. The handlers return HTTP 503 instead of risking nil-pointer panics; authorization and domain checks remain unchanged for available services.
- Backend CI [45134503749](https://github.com/TheSumitNain/school-management-system/actions/runs/45134503749) **PASS** on `afcd762e`: all migrations applied to ephemeral PostgreSQL, Go tests including PostgreSQL integration, and `go vet`.
- No persistent database migration or data change. Staff document upload remains deferred pending external storage selection/purchase and explicit approval; Bulk Import remains blocked on identity-schema review and approval. Staff Management is not yet declared complete; full end-to-end acceptance and remaining permission/security review are still required.


## 2026-11-23 — Staff leave handler response reliability

- Fixed the shared leave-handler actor path to avoid writing duplicate HTTP error responses when staff authentication context is unavailable. Strengthened nil-receiver/service tests to validate the actual JSON error response across all leave and holiday actions.
- Backend CI [45135360996](https://github.com/TheSumitNain/school-management-system/actions/runs/45135360996) **PASS** on `5f3935bb`: migrations, Go tests including PostgreSQL integration, and `go vet`.
- No persistent schema or data change.


## 2026-11-23 — Staff permission allowlist and route regression coverage

- Fixed the runtime School Admin permission allowlist so the existing database-provisioned `staff.substitutions.read` and `staff.substitutions.manage` grants are not filtered out. Added a PostgreSQL effective-permissions assertion for both keys.
- Added route-level denial/grant coverage across staff leave, holidays, substitutions, qualifications, certifications, experience, reports and audit history. Unauthorized requests are asserted to stop with 403 before handler execution.
- Backend CI [45137329371](https://github.com/TheSumitNain/school-management-system/actions/runs/45137329371) **PASS** on `20814d1f`: ephemeral PostgreSQL migration application, full Go test suite including PostgreSQL integration, and `go vet`.
- Integration fixture usernames now use collision-resistant random suffixes that respect the database's maximum username length. No persistent DB migration or data change.


## 2026-11-23 — Staff timetable/workload permission coverage

- Added positive/negative route tests for timetable current-year, workload report, periods and entries. Read operations require `timetable.read`; timetable mutations require `timetable.manage`; missing permissions are denied before handler execution.
- Backend CI [45137945323](https://github.com/TheSumitNain/school-management-system/actions/runs/45137945323) **PASS** on `cc94c773`: migrations on ephemeral PostgreSQL, full Go/PostgreSQL integration suite and `go vet`.
- No persistent database change.


## 2026-11-23 — Timetable write authorization boundary

- Moved timetable period and entry mutation authorization into the same transaction context as each write and its audit event. The permission check remains first, before request validation or mutation.
- This is transaction-context consistency, not a claim of serializable isolation or complete serialization against every concurrent permission revocation.
- Backend CI [45138373886](https://github.com/TheSumitNain/school-management-system/actions/runs/45138373886) **PASS** on `04590b9d`: migrations on ephemeral PostgreSQL, full Go/PostgreSQL integration tests and `go vet`.
- No persistent DB migration or data change.


## 2026-11-23 — Permission override browser fixture alignment

- The permission-override Playwright test now uses `students.read_basic`, which is actually delegable in the permission catalogue, rather than the non-delegable `staff.attendance.read`. Application behavior is unchanged.
- Frontend CI [45138964793](https://github.com/TheSumitNain/school-management-system/actions/runs/45138964793) **PASS**: production build and 86 Playwright tests.
- Backend CI [45138964862](https://github.com/TheSumitNain/school-management-system/actions/runs/45138964862) **PASS**: migrations, Go/PostgreSQL integration and `go vet`.
- Both workflows passed on code checkpoint `4ddcf02c`; no persistent database change.


## 2026-11-23 — School Admin timetable effective-permission verification

- The PostgreSQL role integration test now asserts that School Admin effective permissions include `timetable.read` and `timetable.manage`, alongside `staff.substitutions.read/manage`. This verifies actual provisioned role grants and the live runtime allowlist.
- Backend CI [45139554701](https://github.com/TheSumitNain/school-management-system/actions/runs/45139554701) **PASS** on `2ad43a9c`: ephemeral migrations, full Go/PostgreSQL integration suite and `go vet`.
- No persistent DB change.


## 2026-11-23 — Full School Admin staff permission bundle verified

- PostgreSQL integration now asserts all School Admin staff/timetable permissions: attendance read/mark/update/correction, leave read/type/request/decision, holiday read/manage, substitution read/manage and timetable read/manage.
- Backend CI [45139881590](https://github.com/TheSumitNain/school-management-system/actions/runs/45139881590) **PASS** on `ecefdaf4`: ephemeral migrations, full Go/PostgreSQL integration suite and `go vet`.
- No persistent DB change.


## 2026-11-23 — Staff attendance target authorization order

- Attendance marking now checks the live mark/correct-past permission inside the write transaction before resolving the target staff profile, preventing unauthorized target-existence disclosure.
- Added a PostgreSQL integration regression test for an unprivileged actor attempting to mark a non-existent staff principal.
- Backend CI [45140616380](https://github.com/TheSumitNain/school-management-system/actions/runs/45140616380) **PASS** on `cbb64f3f`: ephemeral migrations, Go/PostgreSQL integration suite and `go vet`.
- No persistent schema or data changes.


## 2026-11-23 — Staff attendance update authorization

- Attendance update now checks the live same-day and past-correction permissions before loading the requested record. Unauthorized callers cannot distinguish missing record IDs from existing records they are not allowed to update.
- Added PostgreSQL integration regression coverage for unauthorized attendance mark and update target enumeration.
- Backend CI [45141655488](https://github.com/TheSumitNain/school-management-system/actions/runs/45141655488) **PASS** on code checkpoint `f340fbe0`: ephemeral migrations, Go/PostgreSQL integration and `go vet`.
- No persistent schema or data changes.


## 2026-11-23 — Staff handler authentication ordering

- Attendance, staff-record and leave/holiday handlers now authenticate the staff principal/school context before returning service-unavailable responses. Unauthenticated callers consistently receive 401 without learning internal dependency availability; authenticated nil-service cases retain 503.
- Added regression tests across affected handlers. Backend CI [45142232011](https://github.com/TheSumitNain/school-management-system/actions/runs/45142232011) **PASS** on `36f278e5`: migrations, Go/PostgreSQL integration and `go vet`.
- No persistent schema or data changes.


## 58. Staff leave and holiday read-permission browser acceptance (2026-11-23)

- Added a negative-permission Playwright scenario for a staff account with `staff.leave.manage_requests` and `staff.holidays.read`, but without `staff.leave.read`. It verifies that the holiday calendar remains available while Leave Requests, Applications and New Leave Request UI are absent, and that the browser makes no leave-request API calls.
- The test fixture was aligned with the actual `/api/school/staff-leave/requests` route in commit `965e5d2`.
- Frontend CI [45143798048](https://github.com/TheSumitNain/school-management-system/actions/runs/45143798048) **PASS** (production build and Playwright suite); Backend CI [45143798043](https://github.com/TheSumitNain/school-management-system/actions/runs/45143798043) **PASS** (ephemeral PostgreSQL migrations, Go/PostgreSQL integration suite and `go vet`).
- No persistent database migration or data change. Staff Management remains subject to the consolidated final browser acceptance and remaining security review. Bulk Import and document upload remain deferred under their existing approval constraints.

## 2026-11-23 implementation checkpoint — staff attendance responsive acceptance

- Added a Playwright browser acceptance test for the Staff Attendance workspace at 390px mobile, 768px tablet and 1280px desktop. It verifies no page-level horizontal overflow, that search/status controls and attendance actions remain available, that the data table stays within its own horizontal-scroll container, and that employee search continues to work.
- Frontend CI [45145808505](https://github.com/TheSumitNain/school-management-system/actions/runs/45145808505) **PASS** (TypeScript, production build and full Playwright browser suite) and Backend CI [45145808565](https://github.com/TheSumitNain/school-management-system/actions/runs/45145808565) **PASS** (ephemeral PostgreSQL migrations, Go/PostgreSQL integration suite and go vet) on commit `e7ce7a33`.
- No persistent database migration or data change. Staff Management remains subject to the consolidated final browser acceptance and remaining security review. Bulk Import and staff document storage remain deferred under their existing approval constraints.

## 2026-11-23 implementation checkpoint — monthly attendance responsive acceptance

- Added a separate Playwright browser acceptance scenario for the Staff Attendance monthly summary at 390px mobile, 768px tablet and 1280px desktop. It verifies no page-level horizontal overflow, the month selector and CSV action remain visible, and the table uses contained horizontal scrolling only where the viewport requires it.
- Frontend CI [45146424378](https://github.com/TheSumitNain/school-management-system/actions/runs/45146424378) **PASS** (TypeScript, production build and full Playwright browser suite) and Backend CI [45146424383](https://github.com/TheSumitNain/school-management-system/actions/runs/45146424383) **PASS** (ephemeral PostgreSQL migrations, Go/PostgreSQL integration suite and go vet) on commit `91807957`.
- No persistent database migration or data change. Staff Management remains subject to the consolidated final browser acceptance and remaining security review. Bulk Import and staff document storage remain deferred under their existing approval constraints.

## 2026-11-23 implementation checkpoint — strict leave and holiday date validation

- Centralized staff leave/holiday date parsing: strict canonical `YYYY-MM-DD`, valid calendar dates only, and rejection of year zero (which Go can parse but PostgreSQL `date` does not represent). Applied it to leave request creation, leave request date filters, holiday range reads and holiday creation/updates.
- Moved live permission checks ahead of user-supplied date/field validation for leave request creation and holiday reads/writes, preserving school-scoped transaction behavior for mutations. Added regression coverage for year-zero and non-canonical dates.
- Backend CI [45147539725](https://github.com/TheSumitNain/school-management-system/actions/runs/45147539725) **PASS** (ephemeral PostgreSQL migrations, full Go/PostgreSQL integration suite and go vet) on commit `b8da3ede`.
- No persistent database migration or data change. Staff Management remains subject to the consolidated final browser acceptance and remaining security review. Bulk Import and staff document storage remain deferred under their existing approval constraints.

## 2026-11-23 implementation checkpoint — responsive staff profile navigation

- Added browser acceptance for the employee profile dialog and its eight permission-visible sections at 390px mobile, 768px tablet and 1280px desktop. It verifies the dialog remains inside the viewport, the page has no horizontal overflow, narrow layouts contain section navigation in its own horizontal scroller, and Personal Details remains reachable.
- Frontend CI [45148105892](https://github.com/TheSumitNain/school-management-system/actions/runs/45148105892) **PASS** (TypeScript, production build and full Playwright browser suite) and Backend CI [45148105810](https://github.com/TheSumitNain/school-management-system/actions/runs/45148105810) **PASS** (ephemeral PostgreSQL migrations, full Go/PostgreSQL integration suite and go vet) on commit `d3d613be`.
- No persistent database migration or data change. Staff Management remains subject to the consolidated final browser acceptance and remaining security review. Bulk Import and staff document storage remain deferred under their existing approval constraints.

## 2026-11-23 — Staff leave and substitution validation and permission acceptance

- Added strict date-filter validation for leave requests and substitution coverage, including invalid calendar dates, missing range endpoints, reversed ranges and year-zero rejection. Substitution creation validates canonical dates.
- Preserved authorization-first behavior and added PostgreSQL integration tests proving unauthorized substitution list/create callers are denied before input validation.
- Added substitution read-only browser acceptance and Leave & Holidays responsive acceptance at mobile, tablet and desktop sizes.
- Frontend CI [45168421521](https://github.com/TheSumitNain/school-management-system/actions/runs/45168421521) **PASS** (92 Playwright tests); Backend CI [45169195285](https://github.com/TheSumitNain/school-management-system/actions/runs/45169195285) **PASS** (PostgreSQL migrations/integration and `go vet`).
- No persistent database migration/data changes. Staff Management final acceptance remains in progress; Bulk Import and staff document storage remain deferred.

## 2026-11-23 — Staff attendance read-only browser acceptance

- Added a negative-permission Playwright test for attendance readers without mark/update permissions. Individual status/remarks controls and bulk save controls remain disabled, and no attendance write request is sent.
- Frontend CI [45169926822](https://github.com/TheSumitNain/school-management-system/actions/runs/45169926822) **PASS** (production build and full Playwright suite). Backend joining-date validation changes are being verified separately.

## 2026-11-23 — Staff record and attendance date validation; responsive report acceptance

- Certification and previous-employment create/update services now validate canonical calendar dates, reject year zero and invalid dates before SQL date casts, and compare optional/required date ranges correctly. Valid year-one dates are supported without treating `0001-01-01` as an omitted value.
- Attendance handlers reject year-zero/non-canonical dates and months; attendance service/repository validation now consistently supports valid year-one calendar values. Staff profile create/update use matching joining-date bounds (year 1 or later, at most one year ahead).
- Added mobile/tablet/desktop browser acceptance for Substitutions and the school-wide Workload Report; retained read-only attendance and substitution permission regression coverage.
- Frontend CI [45171132153](https://github.com/TheSumitNain/school-management-system/actions/runs/45171132153) **PASS**; Backend CI [45172378554](https://github.com/TheSumitNain/school-management-system/actions/runs/45172378554) **PASS** (ephemeral PostgreSQL migrations, Go/PostgreSQL integration and `go vet`) on `617c235e`.
- No persistent schema or data changes. Profile-only onboarding/Bulk Import remain blocked pending identity-schema approval; staff document upload remains deferred until external storage is selected/purchased and explicitly approved. Final Staff Management acceptance is still in progress.

## 2026-11-23 — Teacher profile timetable responsive acceptance

- Added 390px, 768px and 1280px browser acceptance for the teacher-specific Workload & Timetable profile tab, including no page-level horizontal overflow and contained scrolling for both timetable tables.
- Frontend CI [45172972979](https://github.com/TheSumitNain/school-management-system/actions/runs/45172972979) **PASS**; Backend CI [45172973009](https://github.com/TheSumitNain/school-management-system/actions/runs/45172973009) **PASS** (ephemeral PostgreSQL migrations, Go/PostgreSQL integration and `go vet`) on `93da54e6`.
- No persistent DB changes. Final Staff Management scope review remains open for schema-bound profile fields and approved deferrals.



## 2026-11-23 — Independent Staff Identity schema design gate

- Added [Staff Identity and Profile Schema Design](../backend/STAFF-IDENTITY-SCHEMA-DESIGN.md), grounded in the current V28, V17, V26, V57–V63 schema. It maps employee-subject references separately from actor principal IDs and defines the proposed stable `staff_id`, optional same-school login association, department master, personal-details privacy boundary, and expand/contract migration sequence.
- Documents the migration dependencies for qualifications, certifications, experience, attendance, leave, academic assignments, timetable and substitutions. Historical rows and actor identities are explicitly preserved.
- This is a design-only checkpoint. No migration file, application write path, local database or persistent database was changed. Profile-only onboarding/Bulk Import remain blocked pending explicit product/schema approval; staff documents and photographs remain deferred pending external storage selection/purchase and separate approval.

## 2026-11-23 — Staff qualification score validation hardening

- Qualification score validation now rejects non-finite values and values outside the PostgreSQL `NUMERIC(8,3)` range; percentage scores are additionally capped at 100. The staff profile form applies the same limits and displays field-level errors before submitting.
- Added service regression coverage for NaN, positive/negative infinity, over-100 percentage values, numeric precision overflow and the valid 100% boundary.
- Backend CI [45194637168](https://github.com/TheSumitNain/school-management-system/actions/runs/45194637168) **PASS** (ephemeral PostgreSQL migrations, full Go/PostgreSQL integration suite and `go vet`). Frontend CI [45194637188](https://github.com/TheSumitNain/school-management-system/actions/runs/45194637188) **PASS** (TypeScript, production build and full Playwright browser acceptance suite) on commit `1cc629fe`.
- No persistent database migration or data change. `main` remains untouched; Staff Management final acceptance and the previously documented identity/storage approval gates remain open.


## 2026-11-23 — Staff qualification score boundary acceptance

- Qualification scores now enforce finite numeric values within PostgreSQL `NUMERIC(8,3)` storage bounds, with the additional percentage ceiling of 100 in both service and staff profile form validation.
- Added backend coverage for the maximum representable stored score and a Playwright regression proving a percentage above 100 is rejected inline before a valid qualification can be saved.
- Backend CI [45195475990](https://github.com/TheSumitNain/school-management-system/actions/runs/45195475990) **PASS** (ephemeral PostgreSQL migrations, full Go/PostgreSQL integration suite and `go vet`). Frontend CI [45195476061](https://github.com/TheSumitNain/school-management-system/actions/runs/45195476061) **PASS** (TypeScript, production build and full Playwright browser acceptance suite) on commit `d10b360c`.
- Staff document upload/download and profile photographs are explicitly deferred until the project is live and the external storage approach is selected and approved. No document storage implementation or database migration was introduced. Profile-only onboarding/Bulk Import remain blocked pending identity-schema approval; final Staff Management acceptance remains in progress.


## 2026-11-24 — Staff Management credential handoff and date-stable acceptance

- The one-time staff credential handoff is now explicitly cleared from in-memory UI state after either successful clipboard copy or choosing **Do this later**. Playwright acceptance creates staff accounts through both paths and verifies the handoff closes in each case.
- Replaced hard-coded calendar dates in staff substitution, leave validation/half-day application and holiday browser scenarios with dates derived from the current IST school date. The substitution PostgreSQL guard integration fixture now chooses the next Monday in IST, so it continues to exercise future-cover protections after midnight/day changes.
- Backend CI [45315575893](https://github.com/TheSumitNain/school-management-system/actions/runs/45315575893) **PASS** (ephemeral PostgreSQL migrations, full Go/PostgreSQL integration suite and go vet). Frontend CI [45315575878](https://github.com/TheSumitNain/school-management-system/actions/runs/45315575878) **PASS** (TypeScript, production build, design-token check and 93 Playwright browser tests) on commit 3c9b6d57.
- No persistent database migration or data change. main remains untouched. Staff Management is not declared complete: the final consolidated scope/security acceptance remains open; profile-only onboarding/Bulk Import remain gated on explicit identity-schema approval; document upload/download and profile photos remain deferred until the project is live and external storage is selected and approved.


## 2026-11-24 — Staff identity proposal and import safety contract refinement

- Refined the proposal-only identity schema with school-scoped designation/department master references and historical display snapshots. Master renames/deactivation do not silently rewrite existing employee labels; explicit reassignment updates the snapshot.
- Clarified migration-only `unclassified` handling, the operational teaching/non-teaching Staff Type boundary and the exact Employment Type value set.
- Strengthened the future CSV import contract with read-only preview, expiring preview-bound confirmation, server-side revalidation, transactional duplicate checks, all-or-nothing writes, idempotent batch keys and bounded safe parsing.
- No application code, migration, local database or persistent database was changed. Profile-only onboarding/Bulk Import remain blocked pending explicit approval; staff document upload/download and photographs remain deferred until the project is live and external storage is selected and approved.


## 2026-11-24 — Staff workspace permission-scoped navigation and query acceptance

- Staff navigation now supports users granted staff-specific workspace read permissions without requiring `users.read`. The page selects an accessible starting workspace and hides staff directory, overview metrics, reports and ID cards unless the user has `users.read`.
- Staff account listing is not requested when `users.read` is absent. Added browser regression coverage for attendance-only access, verifying that the Staff workspace is reachable, attendance loads, and no staff-directory request or directory controls appear.
- Frontend CI [45318837352](https://github.com/TheSumitNain/school-management-system/actions/runs/45318837352) **PASS** (TypeScript, design-token check, production build and 94 Playwright tests). Backend CI [45318837314](https://github.com/TheSumitNain/school-management-system/actions/runs/45318837314) **PASS** (ephemeral PostgreSQL migrations, Go/PostgreSQL integration tests and `go vet`).
- No persistent database migration/data changes. `main` remains untouched. Staff identity onboarding/Bulk Import remain behind explicit schema/product approval; staff document upload/download and profile photos remain deferred until go-live and approved private storage.


## 2026-11-24 — Leave-only workspace and staff-data isolation acceptance

- Added leave-only Staff workspace browser acceptance. `staff.leave.read` users can open the leave application workspace without `users.read`; the UI does not expose Staff Directory/overview or issue a staff account-list request.
- Staff list query execution, cached staff records and directory error messages are now gated by live `users.read` permission. Substitution management tab visibility also requires staff-list access unless the user has substitution read permission.
- Frontend CI [45319733688](https://github.com/TheSumitNain/school-management-system/actions/runs/45319733688) **PASS** (TypeScript, design-token check, Vite production build and 95 Playwright tests). Backend CI [45319733387](https://github.com/TheSumitNain/school-management-system/actions/runs/45319733387) **PASS** (ephemeral PostgreSQL migrations, Go/PostgreSQL integration tests and `go vet`).
- No persistent database changes. `main` remains untouched; identity-schema/Bulk Import approval gates and the go-live document/photo deferral remain unchanged.


## 2026-11-24 — Staff report date and CSV download hardening

- Standardized Staff Attendance CSV object-URL cleanup to preserve the browser download handoff, and replaced the operational report's hard-coded month fallback with the shared IST school-date helper.
- Frontend CI [45320435562](https://github.com/TheSumitNain/school-management-system/actions/runs/45320435562) **PASS** (TypeScript, design-token check, production build and 95 Playwright tests). Backend CI [45320435534](https://github.com/TheSumitNain/school-management-system/actions/runs/45320435534) **PASS** (ephemeral PostgreSQL migrations, Go/PostgreSQL integration and `go vet`).
- No persistent database changes; `main` remains untouched.


## 2026-11-24 — Staff Management consolidated browser and backend acceptance

- Staff Management's currently approved implementation scope is browser-verified on commit `59b7a82f3a81ba1ca89db753dbc8794d9b5318f2`: Frontend CI [45323508729](https://github.com/TheSumitNain/school-management-system/actions/runs/45323508729) **PASS** with TypeScript, Vite production build and **98 Playwright tests**; Backend CI [45323508810](https://github.com/TheSumitNain/school-management-system/actions/runs/45323508810) **PASS** with full Go tests, ephemeral PostgreSQL integration and `go vet`.
- Latest leave acceptance verifies staff-directory permission gating, active + explicitly complete employee eligibility and the no-eligible-staff empty state. The previous false empty-state failure was corrected by opening the Leave & Holidays workspace in the test.
- Updated the Staff Management roadmap and implementation audit to reflect the 98-test checkpoint and separate implemented scope from approval-gated capabilities.
- Phase 4 remains partial pending school-specific leave-policy approval. Phase 6 remains partial because Bulk Import requires explicit identity-schema/product approval. Staff profile-only onboarding, document/photo storage, sensitive personal fields and Payroll remain deferred under existing decisions.
- No persistent database migration or data change. `main` remains untouched; work continues on `work`.


## 2026-11-24 — Staff Management final browser acceptance follow-up

- Re-ran the full frontend acceptance suite after fixing the ID-card print-width assertion to target each of the two rendered cards independently. Frontend CI [45349696996](https://github.com/TheSumitNain/school-management-system/actions/runs/45349696996) **PASS** on `027716641cd385ca0ee6e2ddc890b6e845ea5ca3`: TypeScript, Vite production build and **111 Playwright browser tests**.
- Backend CI [45349696946](https://github.com/TheSumitNain/school-management-system/actions/runs/45349696946) **PASS** on the same commit: full Go tests, ephemeral PostgreSQL integration suite and `go vet`.
- The preceding frontend run [45349180670](https://github.com/TheSumitNain/school-management-system/actions/runs/45349180670) exposed a test-only strict-mode failure because a print-width assertion evaluated a locator matching both ID cards. The assertion now checks each card separately; the rerun passes. No application behavior change was needed for this correction.
- No persistent database migration or data change. `main` remains untouched; current work stays on `work`. Existing identity-schema/product approval gates, external document/photo storage deferral, sensitive personal-field review and postponed Payroll/leave-balance policy remain in force. This verifies the currently implemented scope and does not declare all Staff Management roadmap items complete.


## 2026-11-25 — Staff qualifications and experience reports browser acceptance

- Added a dedicated Playwright browser scenario for the school-wide Qualifications & Certifications and Experience History reports. It verifies 50-row pagination (including the page-2 offset), certification + pending filters, experience current-only filtering, and visibility of historical experience for an inactive employee.
- Frontend CI [45533775269](https://github.com/TheSumitNain/school-management-system/actions/runs/45533775269) **PASS** on `d34a7c3ccf50626463e5e99ef012b9a61c9bdd7c`: TypeScript, Vite production build and full Playwright browser acceptance suite. Backend CI [45533775348](https://github.com/TheSumitNain/school-management-system/actions/runs/45533775348) **PASS** on the same commit: migrations, full Go/PostgreSQL integration tests and `go vet`.
- Browser test uses mocked HTTP responses for UI/request-contract coverage; PostgreSQL integration tests independently cover repository filters, pagination and tenant isolation. No persistent database migration or data change. `main` remains untouched; work continues on `work`.


## 2026-11-25 — Staff profile validation and credential-response regression

- Aligned Staff Profile Edit validation with the existing Asia/Kolkata calendar-date rule used during Add Staff. The same one-year-ahead boundary and leap-day handling now apply to both create and update; no schema change was required. Code commit: 7af9c226bb02f8d0d5beba5ab6a3a47dbc8ae9ac.
- Strengthened handler tests by seeding a fake password hash and asserting neither staff creation nor staff directory responses expose that hash marker or password field. Test commit: eb863eb2bbf888a08f9ac53fc4f166c2ac13e3dc.
- Backend CI [45534647049](https://github.com/TheSumitNain/school-management-system/actions/runs/45534647049) **PASS** on eb863eb2bbf888a08f9ac53fc4f166c2ac13e3dc: all migrations, full Go tests including PostgreSQL integration, and go vet.
- No persistent database migration or data change. main remains untouched; current work remains on work. Document upload/photo storage remains excluded from this Staff Management acceptance scope.

## 2026-11-25 — Staff Profile Update HTTP contract regression

- Added direct handler tests for the Edit Staff profile PATCH path. The valid case verifies authenticated actor/school/target IDs and every profile field (including parsed joining date and employment status) reach the profile-update service intact; the malformed calendar date case is rejected before any service call.
- Backend CI [45535081221](https://github.com/TheSumitNain/school-management-system/actions/runs/45535081221) **PASS** on `9eb6150429718d559f88933c04c7487181af78d9`: migrations, full Go tests including PostgreSQL integration, and `go vet`.
- No schema migration or persistent database/data change. `main` remains untouched; work continues on `work`.

## 2026-11-25 — Staff account lifecycle transactional acceptance

- PostgreSQL integration coverage now verifies atomic rollback when audit writes fail during staff profile update, username update, password reset, account disable and account re-enable. Assertions cover unchanged employee/account state, token versions, password state, active refresh sessions and absence of false success audit events.
- Added cross-school mutation rejection coverage for profile and account lifecycle operations, duplicate employee-code atomicity coverage, and a guard preventing login re-enable while the employee profile is inactive. Handler tests cover HTTP 409 for incomplete/inactive employee profiles; nil dependency checks protect password-related service paths from panics.
- Fixed a malformed SQL dollar-quote delimiter in the staff-profile audit-trigger test. Final Backend CI [45537146943](https://github.com/TheSumitNain/school-management-system/actions/runs/45537146943) **PASS** on `c4345e9f2d01ed2bc7115d2606c6c3f0792b4c20`: migrations, full Go/PostgreSQL integration suite and `go vet`.
- No schema migration or persistent database change. `main` remains untouched; work continues on `work`. Staff document/photo storage remains deferred and excluded from the Staff Management completion estimate.


## 2026-11-25 — Staff account lifecycle regression acceptance

- Backend CI [45537784441](https://github.com/TheSumitNain/school-management-system/actions/runs/45537784441) **PASS** on `a254525b22b00594aea358b76e05f2c8aee70064`: full migration chain, Go tests including PostgreSQL integration and `go vet`.
- Added PostgreSQL assertions that an inactive employee profile returns `ErrStaffInactive` during authentication lookup, and that changing employment back to active does not restore sign-in before the explicit account re-enable workflow. Existing trigger and account-status enforcement were already present; this commit hardens regression coverage rather than fixing a newly discovered production bypass.
- Frontend CI [45537542153](https://github.com/TheSumitNain/school-management-system/actions/runs/45537542153) **PASS** on `3340a97ef8971894f5be109acb54dd5166397fab`: TypeScript, Vite production build and full Playwright browser suite. The new browser test verifies that inactive-employee login re-enable is rejected with HTTP 409 and no false success UI.
- No migration or persistent database change. `main` remains untouched; work continues on `work`. Document/photo storage remains deferred and excluded from Staff Management completion estimates.


## 2026-11-25 — Staff qualification/certification verification-state regression

- Added PostgreSQL integration assertions that forged client-supplied `verified` status is ignored on qualification and certification creation, and that update requests cannot change the existing verification status.
- Backend CI [45540370935](https://github.com/TheSumitNain/school-management-system/actions/runs/45540370935) **PASS** on `6f21d439daa010cd997ee0dc60e90d380d87e66a`: migrations, full Go/PostgreSQL integration tests and `go vet`.
- No production code, schema migration or persistent data change. Verification authorization and archive/retention policy remain approval-gated; `main` remains untouched and work continues on `work`.

## 2026-11-25 — Staff credential Unicode length validation and final CI acceptance

- Credential Reference and Credential ID inputs now enforce the existing 120-character contract by Unicode code points in the client, matching backend rune-count validation. Native HTML `maxLength` was removed because browsers count UTF-16 code units and would incorrectly truncate supplementary-plane characters such as emoji.
- Playwright regression fills 121 emoji and verifies the input retains exactly 120 code points for both fields. TypeScript/Vite production build and the complete browser acceptance suite pass.
- Frontend CI [45541856053](https://github.com/TheSumitNain/school-management-system/actions/runs/45541856053) **PASS** and Backend CI [45541856057](https://github.com/TheSumitNain/school-management-system/actions/runs/45541856057) **PASS** on `bfe587984dbc645fbd93ee80584bd82561b5c6fc`.
- No production database migration or persistent data change. `main` remains untouched; work continues on `work`. Document/photo storage remains deferred and excluded from the Staff Management completion estimate.


## 2026-11-25 — Staff Leave API validation and error-contract verification

- Added holiday-calendar service boundary tests: exactly 366 days accepted; longer, reversed, malformed, missing and year-zero date ranges rejected before repository calls; valid school ID, date bounds and inactive-record filter are forwarded correctly.
- Added handler tests for permission denial (403), missing records (404), overlap conflicts (409), validation errors (400), and generic internal errors (500) without exposing database details.
- Backend CI [45601046350](https://github.com/TheSumitNain/school-management-system/actions/runs/45601046350) **PASS** on `53a31c317a72af379b10d71fe6beb7672f842bf5`: ephemeral PostgreSQL migration chain, full Go/PostgreSQL integration suite and `go vet`.
- No production schema migration or persistent school data change. Leave entitlement policy remains approval-gated; document/photo storage remains deferred and excluded from Staff Management completion estimates. `main` remains untouched.


## 2026-11-25 — Staff Leave API edge-case and holiday permission fixes

- Leave decision handlers now parse chunked/unknown-length request bodies; regression coverage verifies an approval comment is forwarded instead of being silently ignored.
- Holiday calendar GET now accepts either `staff.holidays.read` or `staff.holidays.manage`, matching the frontend's manage-only calendar flow. Repository-level checks still require `staff.holidays.manage` when inactive holiday records are requested. Added a route authorization regression for a manage-only account.
- Backend CI [45602173749](https://github.com/TheSumitNain/school-management-system/actions/runs/45602173749) **PASS** on `42ca6cf7709a742dd53029c284cae5c25d671a7c`: ephemeral PostgreSQL migration chain, complete Go/PostgreSQL integration suite and `go vet`.
- No schema migration or persistent school data change. `main` remains untouched; document/photo storage remains deferred and excluded from Staff Management completion estimates.


## 2026-11-25 — Staff audit-history lifecycle coverage and live refresh

- Expanded PostgreSQL audit-history integration fixtures and Playwright rendering coverage for account disable/enable, username update, password reset/change, role assignment/revocation and permission-override set/removal events. The integration fixture now mirrors production account-enable metadata and resolves staff-user events through the target-user join.
- Staff account/profile/credential mutations, qualification/certification/experience record mutations, role changes and permission-override changes now invalidate the selected employee's audit-history query so an open History & Activity panel reloads the latest events. Added Playwright checks for refresh after role and override changes.
- Frontend CI [45617925032](https://github.com/TheSumitNain/school-management-system/actions/runs/45617925032) **PASS** on `6d417e76a4f0df1734932c48ee13a5e763e63e79`: TypeScript, Vite production build and full Playwright browser acceptance suite.
- Backend CI [45618359896](https://github.com/TheSumitNain/school-management-system/actions/runs/45618359896) **PASS** on `e716c44a6b0f991f3918d338a4c31d19894f509d`: full migration chain, Go tests including PostgreSQL integration and `go vet`. An initial test run caught an integer-to-text pgx fixture encoding mismatch; the fixture now passes the resource ID as text and the complete suite passes.
- No schema migration or persistent school-data change. `main` remains untouched; work continues on `work`. Leave entitlement policy, identity-schema redesign and qualification/certification approval/retention policy remain approval-gated. Document/photo storage remains deferred and excluded from Staff Management completion estimates.


## 2026-11-25 — Staff leave decisions refresh employee audit history

- Leave request creation, approval/rejection and cancellation now invalidate staff audit-history queries after successful writes. This prevents a recently viewed employee History & Activity panel from showing stale leave events when the profile is reopened.
- Added a Playwright regression that loads an employee's audit history, approves that employee's pending leave request, reopens the profile and verifies a fresh audit-history read.
- Backend CI [45619016333](https://github.com/TheSumitNain/school-management-system/actions/runs/45619016333) **PASS** on `13252cc13af9763dc18d7238f33622683673077c`: full migration chain, Go/PostgreSQL integration tests and `go vet`. Frontend CI [45619016246](https://github.com/TheSumitNain/school-management-system/actions/runs/45619016246) **PASS** on the same commit: TypeScript, Vite production build and full Playwright browser acceptance suite.
- No schema migration or persistent school-data change. Leave entitlement policy and other product approval gates remain unchanged; document/photo storage remains deferred and excluded from the Staff Management completion estimate. `main` remains untouched.


## 2026-11-25 — Staff record audit-failure rollback regression

- Added a PostgreSQL integration regression that forces audit inserts to fail independently across qualification, certification and experience create/update operations. It verifies all six writes return errors, failed creates leave no partial rows, and failed updates preserve the previously committed record values.
- Backend CI [45627964262](https://github.com/TheSumitNain/school-management-system/actions/runs/45627964262) **PASS** on `4c07ed148cd939add6dffca03635c67f8fb6a53e`: full migration chain, Go tests including PostgreSQL integration and `go vet`.
- Regression-test change only; no production behavior change, schema migration or persistent school-data change. Qualification/certification verification and archive/retention policy remain approval-gated; document/photo storage remains deferred and excluded from the Staff Management completion estimate. `main` remains untouched.


## 2026-11-25 — Staff leave request creation audit rollback

- Added a PostgreSQL integration regression that forces the `staff.leave.requested` audit insert to fail during request creation, then verifies both the leave-request row and its audit event are absent. This confirms request creation is atomic, complementing existing decision, cancellation and holiday audit-failure rollback coverage.
- Backend CI [45630342631](https://github.com/TheSumitNain/school-management-system/actions/runs/45630342631) **PASS** on `c9ee6e8671b0fcf3faa76fa2ec0aa02fb58a68af`: full migration chain, Go tests including PostgreSQL integration and `go vet`.
- Regression-test change only; no production behavior change, schema migration or persistent school-data change. Leave entitlement policy remains approval-gated; `main` remains untouched.


## 2026-11-25 — Staff leave-type audit rollback coverage

- Added PostgreSQL failure-injection coverage for leave-type create and update operations. When the matching `staff.leave_type.created` or `staff.leave_type.updated` audit insert fails, no new leave type remains, the existing type retains its original name, and no false audit event is committed.
- Backend CI [45631108229](https://github.com/TheSumitNain/school-management-system/actions/runs/45631108229) **PASS** on `67267c6a7c2b5f9c4fc240d6df34fe0c0148b85c`: full migration chain, complete Go/PostgreSQL integration tests and `go vet`.
- Regression-test changes only; no production behavior, schema migration or persistent school data changed. `main` remains untouched.


## 2026-11-25 — Individual staff attendance correction audit rollback

- Added a PostgreSQL failure-injection regression for `StaffAttendanceRepository.Update`. If the `school.staff_attendance.updated` audit insert fails, the transaction preserves the previously committed attendance status and does not add a false update audit event. Existing coverage separately verifies single-mark and bulk-mark rollback.
- Backend CI [45632375019](https://github.com/TheSumitNain/school-management-system/actions/runs/45632375019) **PASS** on `236eac8c11764f9e12a3057ab3c08e29c2d629f1`: full migration chain, complete Go/PostgreSQL integration tests and `go vet`.
- Regression-test change only; no production code, schema migration or persistent school-data change. `main` remains untouched.


## 2026-11-25 — School holiday update audit rollback

- Extended PostgreSQL failure-injection coverage to holiday updates as well as creation. If `school.holiday.updated` audit insertion fails, the existing holiday date/name remain unchanged and no additional audit event commits; create rollback continues to verify no partial row or event remains.
- Backend CI [45633050577](https://github.com/TheSumitNain/school-management-system/actions/runs/45633050577) **PASS** on `27bea4e68dbdf6bb2e4c5997d9f602d3b3523dbc`: full migration chain, Go/PostgreSQL integration suite and `go vet`.
- Regression-test change only; no production code, schema migration or persistent school data changed. `main` remains untouched.


## 2026-11-25 — Staff leave create/cancel audit-history browser acceptance

- Added a Playwright scenario that opens an employee's History & Activity panel, creates a leave request, reopens the profile and verifies a fresh audit-history read; it then cancels the pending request and verifies another fresh read. This complements the existing approval/rejection refresh coverage.
- Backend CI [45634722560](https://github.com/TheSumitNain/school-management-system/actions/runs/45634722560) **PASS** and Frontend CI [45634722478](https://github.com/TheSumitNain/school-management-system/actions/runs/45634722478) **PASS** on `117b25a6ec0820d0371fdf7c7cafda79b305c5c0`. Backend verification includes migrations, full Go/PostgreSQL integration suite and `go vet`; frontend verification includes TypeScript, Vite production build and the full Playwright suite.
- Test-only hardening; no production behavior or schema change. `main` remains untouched; current work remains on `work`.


## 2026-11-25 — Staff Directory server-side pagination verified

- Replaced the Staff Directory's unbounded client-only search/filter/paging behavior with a school-scoped PostgreSQL page query. The directory now supports case-insensitive search across username, employee name, employee code, designation and mobile, plus employment, login-account and profile-completeness filters; results have stable employee-name/username ordering with ID tie-breaker and return `total`, `limit` and `offset` metadata.
- The UI displays 50 records per page with Previous/Next controls, resets to the first page when filters change, and exports the complete filtered result across all server pages rather than only the visible page. Existing unfiltered staff listing remains for overview/report/ID-card consumers.
- Added service boundary tests, handler query/metadata tests and PostgreSQL integration coverage for page boundaries, stable ordering, search, all three filter families and School Admin-only school-scoped access. Added Playwright browser coverage for page navigation, totals and server-side search.
- Backend CI [45641156564](https://github.com/TheSumitNain/school-management-system/actions/runs/45641156564) **PASS** and Frontend CI [45641156148](https://github.com/TheSumitNain/school-management-system/actions/runs/45641156148) **PASS** on `d896f8b28b2de81c94ff4d243f91c045093b6a00`. Backend verification includes the full migration chain, complete Go/PostgreSQL integration suite and `go vet`; frontend verification includes TypeScript, Vite production build and **130 Playwright tests**.
- No database migration or persistent school-data change. Current `work` branch contains the implementation; `main` remains untouched.


## 2026-11-25 — Staff Directory aggregate summary and lazy full-list loading verified

- Added the school-scoped `GET /school/staff/summary` endpoint. It returns only aggregate counts for total staff, active employment, login-enabled accounts, incomplete profiles, active employees with disabled login, required password changes and inactive employment; repository authorization rechecks active same-school School Admin status and live `users.read` permission.
- The Staff Management overview now uses the aggregate response rather than downloading all staff rows. Directory browsing uses bounded server-side pages and does not request the legacy full-list endpoint. The full list is lazy-loaded only when a workspace currently needs row-level staff options or full report/ID-card output (Reports, Leave, Substitutions and ID Cards). Staff account/profile mutations invalidate the summary cache.
- The main Dashboard staff metric was also migrated from `GET /school/staff` to the aggregate summary endpoint; this removed the hidden unbounded staff fetch that still occurred before opening Staff Management. Added backend service/handler/route-permission/PostgreSQL count-consistency tests and Playwright coverage asserting overview and directory do not issue unbounded list requests.
- Backend CI [45644907855](https://github.com/TheSumitNain/school-management-system/actions/runs/45644907855) **PASS** and Frontend CI [45644907743](https://github.com/TheSumitNain/school-management-system/actions/runs/45644907743) **PASS** on `5c3584666626115c76983cf933e52c9936edfb34`. Backend verification includes full ephemeral migration chain, Go/PostgreSQL integration tests and `go vet`; frontend verification includes TypeScript, Vite production build and **130 Playwright tests**.
- No schema migration or persistent school-data change. Legacy full-list consumers remain available but are no longer invoked by Dashboard, overview or paginated Directory. `main` remains untouched.



## 2026-11-26 — Staff read-only workspaces and substitution tenant isolation

- Added permission-specific Playwright coverage for users who have only `staff.leave.read` or `staff.holidays.read`. These users can open the relevant read-only workspace, do not load the Staff Directory APIs, and do not see create/approve/reject or holiday mutation controls.
- Frontend CI [45745435651](https://github.com/TheSumitNain/school-management-system/actions/runs/45745435651) **PASS**: TypeScript, Vite production build and the complete Playwright suite. Backend CI [45745435658](https://github.com/TheSumitNain/school-management-system/actions/runs/45745435658) **PASS** on the same frontend-test checkpoint.
- Added PostgreSQL regressions proving a School Admin with substitution permissions in their own school cannot create, cancel or list substitutions by supplying a different school ID. Added a focused foreign-school authorization-order regression as well.
- Backend CI [45746067897](https://github.com/TheSumitNain/school-management-system/actions/runs/45746067897) **PASS** on `48bafd0ce56777d207725a9a047471cb832c2b1d`: full migration chain, complete Go/PostgreSQL integration suite and `go vet`.
- Test-only hardening; no production behavior, schema migration or persistent school-data change. Current work remains on `work`; `main` remains untouched.



## 2026-11-26 — Staff record and attendance write tenant-isolation regressions

- Expanded PostgreSQL regression coverage across staff Qualifications, Certifications and Experience. A School Admin's home-school permissions cannot be reused with a forged foreign school ID for record reads, creates or updates; rejected writes are verified not to change record counts.
- Backend CI [45746562607](https://github.com/TheSumitNain/school-management-system/actions/runs/45746562607) **PASS** on `5acd850fa98d0d11df1022daaad4a2667df13c96`: full migration chain, Go/PostgreSQL integration suite and `go vet`.
- Extended attendance isolation coverage beyond daily/monthly reads: single mark, bulk mark and attendance correction/update reject a foreign school ID; rejected bulk writes leave no attendance rows.
- Backend CI [45746893796](https://github.com/TheSumitNain/school-management-system/actions/runs/45746893796) **PASS** on `b563c161aade7f185c8476d07f73fcd65ae657b0`: full migration chain, Go/PostgreSQL integration suite and `go vet`.
- Regression-test-only changes; no production behavior, schema migration or persistent school-data change. Current work remains on `work`; `main` remains untouched.

## 2026-11-26 — Timetable staff eligibility and workload report acceptance

- Teacher-specific timetable reads now require the selected same-school staff profile to be explicitly Teaching and active, preventing legacy timetable entries from being surfaced for Non-teaching, Unclassified or inactive staff.
- Preserved the School Admin workload-report contract: the school-wide report includes every same-school staff profile, including Non-teaching, Unclassified and inactive employees. Teacher-role workload reads remain self-only and require an active Teaching profile.
- Extended PostgreSQL integration fixtures to cover Non-teaching, Unclassified and inactive Teaching employees; the School Admin report assertion verifies all five same-school profiles while the Teacher self-only assertion remains in place.
- Added a Workload Report Playwright regression covering all employee types, active-only filtering and filtered CSV export, including spreadsheet-formula escaping. Corrected a Leave handler test so it sends a valid date-filter combination instead of expecting success for mutually exclusive filters.
- Backend CI [45803817474](https://github.com/TheSumitNain/school-management-system/actions/runs/45803817474) **PASS** and Frontend CI [45803817695](https://github.com/TheSumitNain/school-management-system/actions/runs/45803817695) **PASS** on commit `71f64e6637c3280efc8f9fe33c3f53f37a57d946`. Backend verification includes the full ephemeral migration chain, Go/PostgreSQL integration suite and `go vet`; frontend verification includes TypeScript, Vite production build and the complete Playwright browser acceptance suite.
- Clarified the integration-test fixture comment to match the verified role-specific workload contract (School Admin school-wide visibility versus Teacher self-only active Teaching access). Follow-up Backend CI [45804863849](https://github.com/TheSumitNain/school-management-system/actions/runs/45804863849) **PASS** on `2e3e677e33a5631ec82fc837bbde2f770d132b2a`, including migrations, Go/PostgreSQL integration and `go vet`.
- No database migration or persistent school-data change. Current work remains on `work`; `main` remains untouched.


## 2026-11-26 — Staff substitution login guard uses school-local date

- Database review found one remaining calendar-boundary inconsistency: the V60 guard against disabling a substitute's login compared cover dates with PostgreSQL session `CURRENT_DATE`, while related staff attendance/substitution lifecycle rules use the Asia/Kolkata school date.
- Added forward migration V67 to make the login-disable guard use `(CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date`; added a rollback migration restoring the previous V60 function definition.
- Added PostgreSQL integration coverage that inspects the installed trigger function and rejects regressions to session-dependent `CURRENT_DATE`.
- V67 migration and its PostgreSQL integration regression are verified by Backend CI [45809288242](https://github.com/TheSumitNain/school-management-system/actions/runs/45809288242) **PASS**. No existing attendance, leave or substitution records are rewritten. Current work remains on `work`; `main` remains untouched.

- V67 verification completed: Backend CI [45809288242](https://github.com/TheSumitNain/school-management-system/actions/runs/45809288242) **PASS** on `fe6c7ae67d96e1767471b1af9282d3f3b16946c0`; the ephemeral database applied the full migration chain, PostgreSQL integration tests passed (including the new V67 guard-definition regression), and `go vet` passed.


## 2026-11-26 — Staff profile inactivation and refresh-session serialization

- V68 adds the shared `refresh-principal:{principal_id}` transaction lock to the database trigger that disables a staff login when the profile becomes inactive. The profile lifecycle integration test now also verifies token-version increment and revocation of an existing refresh session.
- Concurrency review identified a second-order lock-order hazard for direct SQL profile updates: the profile row is already held when its AFTER trigger runs. V69 therefore uses `pg_try_advisory_xact_lock`; if another authentication lifecycle operation owns the principal lock, the profile update fails atomically with retryable SQLSTATE `40001` instead of waiting while holding the profile row.
- Added a real PostgreSQL regression that holds the refresh-principal lock in one transaction, attempts profile inactivation in another, and verifies the update fails fast without changing either employment or login state. The V68 lock-contract test was aligned to the final V69 non-blocking lock.
- Backend CI [45811037214](https://github.com/TheSumitNain/school-management-system/actions/runs/45811037214) **PASS** on `87de3be8f5110ebfaa4d78fb72c76b3a23ef9a18`: V68/V69 full migration chain, complete Go/PostgreSQL integration suite and `go vet`.
- No existing school data is rewritten. Current work remains on `work`; `main` remains untouched.


## 2026-11-26 — Staff create-handler profile forwarding regression

- Strengthened `TestStaffHandlerCreateSuccessDoesNotExposePassword`: the fake service now captures the exact `StaffProfile` passed by the HTTP handler, and the test asserts Staff Type, employee code, full name, designation, mobile, optional email/joining date and active employment status are forwarded correctly. It continues to assert that neither plaintext password nor password hash is exposed in the response.
- Backend CI [45811766096](https://github.com/TheSumitNain/school-management-system/actions/runs/45811766096) **PASS** on `4762ec3a471525084898bd05db3e0a6959cba3ac`: complete migration chain, Go/PostgreSQL integration suite and `go vet`.
- This is a test-strengthening change only; no production behavior or database schema changed. Add Staff's mandatory-login/profile-only and role-at-creation gaps remain approval-gated as documented in the Staff Identity design. `main` remains untouched.


## 2026-11-27 — Staff Profile pending-save lifecycle verified

- Code checkpoint: `73e954afa24d4a8bad330b9145bbc8297e1ae605` (`work`). Backend CI [45930688479](https://github.com/TheSumitNain/school-management-system/actions/runs/45930688479) **PASS**; Frontend CI [45930688713](https://github.com/TheSumitNain/school-management-system/actions/runs/45930688713) **PASS**, including TypeScript, Vite production build and the complete Playwright browser acceptance suite.
- Staff qualification/certification/experience record forms now become inert while a create/update request is pending; profile-tab navigation, add/edit record actions, both Cancel controls and modal close are disabled until settlement. Escape/backdrop closure is prevented, and duplicate programmatic form submission remains guarded.
- The browser regression verifies pending-state controls, Escape/backdrop behavior, duplicate `requestSubmit()` suppression, successful mock persistence/refetch and re-enabled close after completion. The E2E fixture was corrected to persist the created record before the refetch assertion.
- No schema migration or persistent school-data change. Secure document storage remains deferred; profile-only onboarding/role-at-creation, leave entitlement policy and authenticated School Admin sign-off remain separate gates. Current work remains on `work`; `main` remains untouched.

## 2026-11-27 — Add Staff retry and credential handoff acceptance

- Code checkpoint: `348dd0a2dd3b47ce8b53a949b79bf8ef2627fa51` on `work`.
- Backend CI [45932817055](https://github.com/TheSumitNain/school-management-system/actions/runs/45932817055) **PASS**: full migration chain, Go/PostgreSQL integration tests and `go vet`.
- Frontend CI [45932816994](https://github.com/TheSumitNain/school-management-system/actions/runs/45932816994) **PASS**: TypeScript, Vite production build and complete Playwright browser acceptance suite.
- Add Staff server field errors now return the wizard to the correct step for employee-code/username conflicts, compromised-password rejection and password-safety verification outage. Entered values remain available for correction and retry; the regression verifies the successful retry payload and credential handoff.
- Credential handoff browser coverage verifies explicit copy, clipboard permission denial without false success, retention of the handoff for a safe alternate action, and the “Do this later” dismissal. No credentials are automatically sent by email or SMS.
- Role assignment and permission override backend restrictions were reviewed: school scoping, protected School Admin restrictions, self-escalation prevention, audit history and transaction rollback remain enforced by the backend integration coverage. UI duplicate-submit hardening and remaining authenticated School Admin acceptance are separate open checks; this checkpoint does not declare Staff Profile or Staff Management 100% complete.
- No schema migration or persistent school-data change. Document upload remains deferred pending the private storage service decision; profile-only onboarding and leave-policy/product approvals remain open. Current work remains on `work`; `main` remains untouched.


## 2026-11-27 — Account & Access duplicate-submit safeguards verified

- Verified code checkpoint `c0d08e078200e72a0d4500f14cd4deaf92506660` on `work`.
- Frontend CI [45933605769](https://github.com/TheSumitNain/school-management-system/actions/runs/45933605769) **PASS**: TypeScript, Vite production build and complete Playwright browser acceptance suite.
- Backend CI [45933605721](https://github.com/TheSumitNain/school-management-system/actions/runs/45933605721) **PASS**: full migration chain, Go/PostgreSQL integration tests and `go vet`.
- Staff Role Assignment and Permission Override forms now synchronously block duplicate submissions while their mutations are in flight. Deferred-request Playwright regressions issue a programmatic second `requestSubmit()` and assert exactly one POST, then verify the successful result.
- This verifies the Account & Access duplicate-submit slice, not the full Staff Profile or Staff Management module. Authenticated School Admin sign-off and documented product/identity/leave-policy gates remain open; document upload remains deferred. No schema migration or persistent school-data change. `main` remains untouched.


## 2026-11-27 — Attendance duplicate-write protection

- Verified code checkpoint: `bf8afa8caf1da613dd378e5e113e986952951c14` on `work`.
- Frontend CI [45937271014](https://github.com/TheSumitNain/school-management-system/actions/runs/45937271014) **PASS**: TypeScript, Vite production build and complete Playwright browser acceptance suite.
- Backend CI [45937271059](https://github.com/TheSumitNain/school-management-system/actions/runs/45937271059) **PASS**: migration chain, PostgreSQL integration tests and `go vet`.
- Staff attendance now shares a synchronous in-flight write guard across individual marks, same-day updates/historical corrections and bulk marking. Deferred-request Playwright coverage verifies that repeated individual and bulk submit events produce exactly one request.
- Remaining Attendance acceptance gap: explicit browser flows for updating an existing same-day record, confirming a historical correction, and retry after a failed write still need dedicated regression coverage. Therefore the Attendance page is **not** declared 100% complete.
- No schema migration or persistent school-data change. Document upload remains deferred; current work stays on `work`, and `main` remains untouched.


## 2026-11-27 — Attendance lifecycle and narrow-viewport acceptance verified

- Verified implementation checkpoint: `88607972d5b8e547bd551176d17e6c4f28b523da` on `work`.
- Frontend CI [45939039578](https://github.com/TheSumitNain/school-management-system/actions/runs/45939039578) **PASS**: TypeScript/Vite production build and **172 Playwright tests passed**.
- Backend CI [45939039547](https://github.com/TheSumitNain/school-management-system/actions/runs/45939039547) **PASS**: complete migration chain, PostgreSQL integration suite and `go vet`.
- Attendance browser regressions now cover existing-record updates, retry after a failed write, one-time historical correction confirmation, and duplicate individual/bulk submissions while requests are pending. Daily and Monthly Attendance responsive coverage includes 320, 360, 390, 768 and 1280px viewports; mobile table scrolling is verified without page-level horizontal overflow. Staff Directory narrow-phone responsive coverage also includes 320/360px.
- This verifies the listed Attendance implementation and browser-regression slices; it does **not** certify the entire Attendance page, Staff Profile or Staff Management as 100% complete. Remaining manual authenticated-school sign-off and broader Staff Management acceptance criteria still need review. Document upload remains deferred.
- No schema migration or persistent school-data change in this test-fix batch. Changes remain on `work`; `main` remains untouched.


## 2026-11-27 — Leave & Holidays duplicate-submit acceptance verified

- Verified implementation checkpoint `5e4e866b6f1bee56db79d2fae9342f37d539d007` on `work`.
- Frontend CI [45940558979](https://github.com/TheSumitNain/school-management-system/actions/runs/45940558979) **PASS**: TypeScript, Vite production build and **177 Playwright tests passed**.
- Backend CI [45940558964](https://github.com/TheSumitNain/school-management-system/actions/runs/45940558964) **PASS**: complete migration chain, PostgreSQL integration tests and `go vet`.
- Leave request creation, approval/rejection decision, cancellation, leave-type creation and school-holiday creation now have deferred-request browser regressions proving repeated submit/confirm events issue only one mutation. The decision regression dispatches duplicate clicks synchronously before React can render its pending state.
- Existing Leave & Holidays browser coverage also passed for required-field and half-day validation, rejection comments, explicit cancellation/deactivation/reactivation confirmations, read/write permission boundaries, date filters, bounded request pagination, complete CSV export integrity, and 320px/mobile, tablet and desktop layout without page-level horizontal overflow.
- This closes the identified duplicate-submit regression slice and verifies the listed browser cases; it does **not** declare the entire Leave & Holidays page or Staff Management 100% complete. Authenticated-school sign-off and any remaining product/policy approval gates remain outstanding. Document upload remains deferred; no schema migration or persistent school-data change. `main` remains untouched.


## 2026-11-27 — Substitute Teacher Coverage regression verification

- Frontend CI [45942707460](https://github.com/TheSumitNain/school-management-system/actions/runs/45942707460) **PASS** on `550d9dd44d4a065624663672eaa55c17ea1e9d02`: TypeScript, Vite production build and 180 Playwright tests passed. Substitution responsive layout passed at 320px, 360px and 844×390 landscape; duplicate create/cancel requests are suppressed.
- V71 adds bidirectional database protection between approved leave and substitute coverage. The initial V71 guards covered both conflict directions sequentially, but did not yet prove concurrent serialization. A later audit found the leave-side lock differed from the V60 substitution slot lock; V72 below corrects this and adds a real PostgreSQL race test. Full Backend CI [45943122223](https://github.com/TheSumitNain/school-management-system/actions/runs/45943122223) **PASS** on `be038afa9c314770c62f57026c711a2811262132`, including all migrations, PostgreSQL integration and `go vet`.
- No existing school data was rewritten. Substitute Teacher Coverage is not declared 100%: authenticated School Admin real-school sign-off and remaining policy/product gates are still open. Document upload remains deferred. All work remains on `work`; `main` is untouched.


## 2026-11-27 — V72 closes leave/substitution concurrency race

- V71's sequential conflict guards were not sufficient for simultaneous writes because the leave-side advisory lock did not match V60's substitution slot lock. This was identified in follow-up review and the earlier shared-lock statement above has been corrected.
- V72 now takes the same `school:teacher:ISO-weekday:period` advisory keys as substitution assignment for each timetable period and weekday in the leave range, in deterministic order.
- Added a real PostgreSQL concurrency test: hold the V60 slot lock, start leave approval and substitute assignment together, release the lock, and assert exactly one operation commits and the final state has no overlap.
- Backend CI [45944248099](https://github.com/TheSumitNain/school-management-system/actions/runs/45944248099) **PASS** on `67d130760772ed84c9b09f8a7759dfd091c2a4ea`, including migrations, Go/PostgreSQL integration and `go vet`.
- Substitute Teacher Coverage is still not 100%: authenticated School Admin real-school sign-off and remaining product/policy approvals are open. Document upload remains deferred. `main` remains untouched.


## 2026-11-27 — Conflict messaging and final technical CI checkpoint

- Substitution conflict responses now explicitly explain that approved leave can make a teacher unavailable; the shared leave conflict response also mentions active substitute coverage while remaining generic enough for duplicate school-record conflicts. Handler tests cover both response messages.
- Backend CI [45944728147](https://github.com/TheSumitNain/school-management-system/actions/runs/45944728147) **PASS** on `f26e635e8cb776902325fe16868cee90e7ec451e`: migration chain, Go unit/integration tests including the V72 real concurrent leave/assignment race, and `go vet`.
- Remaining page exit gate is a real authenticated School Admin sign-off. Execute against a test timetable in the target school: (1) assign cover for a lesson on the matching weekday inside the active academic year; (2) verify only active Teaching staff with the matching class/subject assignment are eligible; (3) verify an approved-leave substitute is rejected with a clear message; (4) verify overlapping leave approval is rejected and remains pending; (5) cancel a future cover and confirm the cancelled history remains; (6) confirm completed coverage cannot be cancelled; (7) verify read-only access exposes history but no management controls; (8) verify mobile/landscape layout, filters, pagination and CSV export.
- Do not mark Substitute Teacher Coverage or Staff Management 100% until that sign-off and the outstanding product/policy approvals are recorded. Document upload remains deferred; `main` remains untouched.

## 2026-11-28 — Staff Management access map and continuation checkpoint

- **Source of truth:** docs/product/STAFF-MANAGEMENT-ACCESS-MATRIX.md for role/page visibility, exact permission gates, grant/revoke screens, employment/login lifecycle, gaps and batch history; docs/product/STAFF-MANAGEMENT-ROADMAP.md for ordered delivery.
- **Current code checkpoint:** fbcfd8c76895cb193c92f5d6aa6dd567c89cdf44 on branch work. Never update main.
- **Default page map:** School Admin → Staff workspace; Teacher → My Workload only inside Staff; new Non-teaching account with no role → Dashboard/Settings; Platform Admin → Platform Admin workspace, not school Staff.
- **Permission control path:** Platform Admin delegates exact permission keys/capabilities; School Admin builds custom roles in Roles & permissions; employee-specific role and ALLOW/DENY changes live in Staff Profile → Account & Access.
- **Employment and login are separate:** employment Active/Inactive is edited in the employee profile; login Disable/Enable is a separate Directory action. Inactive employment disables login and revokes sessions; reactivating employment alone does not re-enable login.
- **Batch 4 code changes:** Account & Access/lifecycle test selectors and assertions corrected; workload-only Teacher test aligned to My Workload; Academic Assignment create actions disabled when assignment lists fail to load.
- **CI:** Backend CI [46114885133](https://github.com/TheSumitNain/school-management-system/actions/runs/46114885133) PASS. Frontend CI [46114885123](https://github.com/TheSumitNain/school-management-system/actions/runs/46114885123) was in progress at this checkpoint; check final result before claiming frontend acceptance.
- **Next:** inspect final Frontend CI result; run the focused Windows command below; complete authenticated School Admin acceptance of Account & Access before moving to the next page.

```cmd
cd /d D:\school-management-system && git pull --ff-only origin work && cd /d D:\school-management-system\frontend && npm run typecheck && npm run build && npx playwright test e2e/staff-management.spec.ts --grep "disabling a staff account|enabling a disabled staff account|staff account re-enable|staff account access|protected peer School Admin|staff role assignment and removal|staff permission overrides|Teacher role is not offered" && npx playwright test e2e/staff-reports.spec.ts --grep "workload-only permission" && npx playwright test e2e/teacher-assignments.spec.ts --grep "failed assignment refresh" && npx playwright test e2e/role-management.spec.ts
```

- Do not declare Staff Management 100% from automated tests alone. Document upload remains deferred and excluded. Preserve existing page-level acceptance records; do not invent an overall percentage.

- **Permission dictionary:** docs/product/STAFF-MANAGEMENT-PERMISSION-DICTIONARY.md now records each Staff Management permission's meaning, UI gate, delegability and granting screen. Read it together with the Access Matrix before changing permissions.

- **Open access-policy decisions:** ACCESS-22 records that no delegated HR/Staff Manager role exists; ACCESS-23 records that Teacher self-service staff attendance/leave is not implemented. Do not make Staff Directory or staff.* permissions delegable as a shortcut.

- **Latest code checkpoint:** 9506a04ef00a63848d04d2781ee9f1841cbe94e8 on work; latest docs checkpoint cd9013544951610f0fda8e41caf5b58bba360810. main remains untouched.
- **CI:** Backend CI 46115928661 PASS. Frontend CI 46115928660 was in progress after build and Chromium setup; inspect its final result before claiming acceptance.
- **Current batch:** Staff Account & Access, employment/login lifecycle, Teacher My Workload visibility and permission-control navigation. The current page is not yet manually accepted.


## 2026-11-28 — Local backend/build verification and Frontend CI reconciliation

- User pulled branch `work` at documentation commit `8ad794d70c260050d774d63c3360fd1628efbd82` (code parent `cd9013544951610f0fda8e41caf5b58bba360810`; implementation checkpoint remains `9506a04ef00a63848d04d2781ee9f1841cbe94e8`).
- User-run local checks on Windows: full Go/PostgreSQL integration suite `go test -count=1 -p 1 ./...` **PASS**; `go vet ./...` **PASS**; frontend design-token check, TypeScript typecheck and Vite production build **PASS**.
- Reconciled Frontend CI [46115928660](https://github.com/TheSumitNain/school-management-system/actions/runs/46115928660): **FAIL** overall, but the TypeScript/Vite build and Chromium setup passed. Playwright reported **185 passed, 5 failed and 3 flaky**; all eight affected cases are in Student Management and fail because the broad `Students` button locator matches both the sidebar item and dashboard shortcut. No Staff Management test failure appeared in the job log. Backend CI [46115928661](https://github.com/TheSumitNain/school-management-system/actions/runs/46115928661) **PASS**.
- This is not a green full-frontend CI result. The local focused Account & Access/lifecycle Playwright run and authenticated School Admin acceptance are still outstanding. Do not close Account & Access or move to the next page yet.
- Next single local browser batch: run the focused Staff Account & Access/lifecycle, workload-only Teacher, failed Teacher Assignment refresh, Role Management and Platform Admin Playwright groups. Keep all work on `work`; `main` untouched. Document upload remains deferred and excluded.


## 2026-11-28 — Account & Access focused browser batch PASS

- User ran the combined local Windows Playwright batch at work head after pulling the documentation update.
- Results: staff-management.spec.ts Account & Access group **8/8 PASS**; workload-only Teacher report **1/1 PASS**; failed Teacher Assignment refresh **1/1 PASS**; Role Management **3/3 PASS**; Platform Admin **3/3 PASS**. Total **16/16 PASS**, zero failures.
- Covered account disable/enable and temporary password flow, inactive-employee re-enable conflict, role assignment visibility/delegation, protected peer School Admin, Teacher eligibility, permission overrides, workload-only report isolation, failed assignment refresh, custom role delegation/revocation, retryable permission loading, and Platform Admin account/school onboarding/audit history.
- Account & Access remains open pending authenticated School Admin manual acceptance (including visible page behavior/role scope). Do not claim the page 100% or advance to another Staff Management page until that acceptance is recorded. Full Frontend CI remains red for Student Management locator conflicts as recorded above; local backend/typecheck/build and Backend CI results remain separate. main untouched; document upload deferred/excluded.


## 2026-11-28 — Tablet icon-rail navigation applied (verification pending)

- Shared authenticated workspace navigation now has three responsive modes: full 250px labeled sidebar at 901px+, persistent 64px icon-only rail at 521–900px, and hamburger/off-canvas drawer at 520px and below.
- Tablet rail keeps every permitted destination visible as an icon, with the full accessible name and native hover title on each navigation control; active page styling remains visible. Brand mark and signed-in user avatar remain available.
- Main content offsets by the 64px rail on tablet; mobile drawer retains zero content offset. No permission or route visibility rules were changed.
- Added responsive Playwright assertions for 521px, 768px and 900px tablet widths, plus 390px mobile and 901px desktop. Local typecheck/build/Playwright and CI are pending; do not mark Account & Access complete until these checks and authenticated manual acceptance pass.
- Code is on `work`; `main` untouched. Document upload remains deferred and excluded from Staff Management completion.

- 2026-11-28 follow-up: local user verification confirms tablet appearance is correct; typecheck and Vite production build pass. The first local responsive Playwright run stopped on a strict-mode assertion that incorrectly applied `toBeHidden()` to the collection of eight nav labels. Updated the test to assert every label's computed display state. Re-run responsive and Staff Management suites after pulling `6b54b87`; do not treat this test correction as completed verification until the rerun passes.

- 2026-11-28 responsive regression follow-up: the desktop sidebar assertion also treated the 8 `.nav-item-label` elements as a single locator. Updated it to assert that every desktop navigation label is rendered and visible, matching the tablet assertion's collection-safe approach. Awaiting local responsive and Staff Management Playwright rerun; Account & Access is not yet marked complete.


## 2026-11-28 — Responsive and Staff Management regression rerun

- User-run local Playwright: `workspace-responsive.spec.ts` **1/1 PASS** after the collection-safe sidebar assertions.
- Full `staff-management.spec.ts`: **144/145 PASS**. All Account & Access checks in this run passed, including delegated role assignment, protected School Admin read-only behavior, Teacher eligibility, permission override gating and audit-history visibility.
- The sole failure was a stale mobile Staff Directory test expecting a standalone `View profile for …` button. The current mobile UX intentionally places row actions behind the accessible three-dot menu; the menu exposes `View profile`, and a separate test already verifies the menu behavior. Updated the failing test to open the mobile actions menu and select its `View profile` menu item, then verify the profile-detail API request and loaded profile. This is a test/UI-contract alignment, not a change to production behavior.
- Re-run the focused test and full Staff Management suite after pulling the test correction. Account & Access remains open until the full suite, CI and remaining acceptance gates are reconciled; do not advance to another page or claim 100%. `main` untouched; document upload remains deferred and excluded.

## 2026-11-28 — History & Activity test-coverage batch started

- Previous Account & Access local acceptance was completed: user-run Staff Management Playwright **145/145 PASS**, workspace responsive **1/1 PASS**, frontend typecheck/build PASS, full backend PostgreSQL suite PASS and go vet ./... PASS. User manually confirmed responsive mobile/tablet behaviour and no-delegation Effect control lock. Account & Access is functionally verified; this is not a 100% claim for the entire Staff Profile or Staff Management module.
- Current one-page focus: Staff Profile → **History & Activity**.
- Reviewed StaffHistoryActivityPanel: school.audit.read gates the query; page size is 50; pagination uses offset + has_more; refresh and retry are available; rendered fields are action label, actor username, outcome and IST timestamp.
- Added three E2E cases in frontend/e2e/staff-management.spec.ts at commit 20a704be5d5fbd8afb4e3e20817f053f7429db69: permission-denied requests are not sent; 50-event pagination and safe-summary rendering; retry after 503. **Pending:** run focused tests and full Staff Management suite locally, then inspect latest Frontend/Backend CI.
- **Still to audit:** backend audit-events route/handler/service/repository for permission middleware, target-school isolation, response allowlist (no metadata/secrets), pagination bounds, stable ordering and has_more correctness. Do not infer backend safety from the frontend TypeScript type.
- Next batch remains History & Activity backend authorization/data contract audit. Work on work only; never touch main. Document upload remains deferred and excluded.

- 2026-11-28 backend source audit follow-up for History & Activity: route middleware requires school.audit.read; handler and repository both validate permission; repository verifies same-school staff target including legacy profiles, scopes audit rows to the school, selects only safe summary fields (no metadata), orders by created_at DESC then id DESC, bounds limit to 1–100 and offset to 0–1,000,000, and calculates has_more using limit+1. Source review complete; PostgreSQL test execution/coverage confirmation remains pending.

### Retry regression test update (2026-11-28)

- The prior fixture allowed a successful response to arrive before the error-state assertion, as confirmed by the captured Playwright snapshot. That was a test-fixture determinism problem; no production component defect has been established.
- The E2E test now keeps the audit endpoint at HTTP 503 until the user explicitly clicks **Try again**. It waits for the visible error state, then enables the successful response and verifies that the manual retry recovers. It does not assume a fixed number of background requests.
- The updated test is committed on work; local focused test, full Staff suite, PostgreSQL integration tests and go vet are still pending. History & Activity remains incomplete until those checks pass.


## 2026-11-28 — History & Activity closed; Qualifications & Experience audit opened

- User-run Windows verification after pulling `work` commit `6ceff1e45390de6be88a88b442a54d893cd9ed57`: frontend typecheck/design-token check/production build **PASS**; focused History & Activity Playwright **3/3 PASS**; full Staff Management Playwright **148/148 PASS**; PostgreSQL-backed `go test -count=1 -p 1 ./...` **PASS**; `go vet ./...` **PASS**. This supersedes earlier pending History & Activity notes above.
- History & Activity is now verified for its permission gate, safe summary rendering, bounded pagination and manual retry recovery. Do not interpret this as whole Staff Management completion.
- Opened the next single-page audit: Staff Profile → Qualifications & Experience.
- Source review confirms read routes use `users.read`, write routes use `users.update`, repository operations re-check live permissions and same-school target ownership, and create/update plus audit insertion are transactional.
- Gap: no delete/archive routes or UI actions; qualification/certification verification state is not editable through normal update; no dedicated verification endpoint/permission exists; experience model does not expose verification status. Existing E2E coverage includes create/edit, field/date validation, retry, no-op unchanged edits and duplicate-submit suppression.
- **Approval gate:** verification authority and permission are undefined in the current permission dictionary. Do not reuse/broaden `users.update` or add a permission/migration without explicit product/security approval. Do not add deletion/archive until retention and audit semantics are defined. Document upload remains deferred/excluded.
- No code or schema change in this audit batch. Documentation updated in `docs/product/STAFF-MANAGEMENT-ROADMAP.md` (commit `cb00a4f257d973c351665fad094affe0228c8890`) and this status file. Work only on `work`; `main` untouched.


## 2026-11-28 — Qualifications & Experience verification policy approved

- User delegated the usability/security decision. Final V1 design: separate non-delegable `staff.credentials.verify` permission, automatically included in the School Admin system role for existing and future schools by migration. No manual school setup or custom-role configuration.
- This corrects the immediately preceding assistant proposal to reuse `users.update`; the backend contract explicitly keeps verification separate from ordinary record editing.
- Verify/reject education qualifications and professional certifications only. Experience stays self-reported. Rejection requires a short reason; verification allows an optional note. Show status and verifier/time.
- Editing credential facts after approval resets status to Pending and clears verifier metadata in the same audited transaction. Verification/rejection and edits are tenant-scoped and audit-transactional.
- No hard delete; archive/retention policy remains separate. Document upload is deferred and excluded.
- Implementation is not yet complete. Pending: migration/down migration; approved permission allowlist and system-role exact-bundle integration tests; repository/service/handler verification and rollback tests; UI actions and status/reason presentation; Playwright permission, tenant isolation, audit rollback, edit-reset and responsive coverage; then CI and local verification. No production code or database changed in this policy/documentation batch. Work only on `work`; `main` untouched.

## 2026-11-29 — Qualifications & Experience credential action UI polish

- User manually confirmed qualification add/edit/Verify/Reject flows work; mobile/tablet modal layout is acceptable.
- Polished the Verify, Reject, Edit and rejection-form action buttons within qualification/certification cards to share one font size, weight, line-height, minimum height, padding, border, focus treatment and vertical alignment. Kept the existing responsive modal unchanged.
- Added Playwright computed-style and bounding-box assertions for Verify/Reject/Edit alignment. Existing Playwright coverage already verifies that accounts with `users.read` + `users.update` but without `staff.credentials.verify` see no Verify/Reject controls; the authorized-permission test covers the visible controls and decisions.
- Code commits on `work`: CSS `88908673c499d5ec7d87e697e850b993dac770f1`; E2E `115a6d9ac381d1c63b37895fe2f3e8e01f6f06f5`. `main` untouched.
- **Pending:** local typecheck/build, focused credential-verification Playwright tests, and full Staff Management suite/CI. Do not mark Qualifications & Experience 100% until these pass and role/responsive acceptance is complete. Document upload remains deferred/excluded.
- Local user verification (2026-11-29): permission-denied Playwright test passed; typecheck, design-token check and production build passed. The initial authorized-flow test exposed an over-strict test assertion comparing Edit's vertical position with Verify/Reject even though Edit belongs to a separate card content column. Updated the assertion to require Verify/Reject alignment while checking consistent dimensions/typography across all three actions. Retest pending.
- Credential verification action alignment regression check now verifies that Verify and Reject are direct controls in the same centered flex row, while Edit shares their dimensions and typography; raw screen-coordinate equality was removed because it was producing a false failure despite the shared action-row structure. Local rerun pending.

- Staff credential verification action-row CSS fix: the card's generic direct-child `display:grid` rule had higher specificity than the verification-row selector. The verification row now uses `.staff-record-card>.staff-record-verification-actions` so Verify/Reject render as a centered horizontal flex row. Modal/responsive modal styling unchanged; local Playwright rerun pending (commit `dcbd5e2`).


- Staff Leave validation E2E follow-up (2026-11-29): the full Staff Management run reached 149/150; the only failure was a test locator timeout when selecting 1 December from a calendar still displaying November (and the reverse-month selection later in the same test had the same latent issue). Updated `staff-management.spec.ts` with a month-aware calendar selection helper and applied it to all date selections in that validation test. Commit: `4e353b2b445f56afc528594fddc6bcf0ddd6ae6c` on `work`. This is a test reliability fix, not a confirmed application defect. Local rerun of the focused test, full Staff Management suite, and responsive suite is still pending; do not mark the page complete until they pass.


## 2026-11-29 — Qualifications & Experience regression and migration verification

- User-reported local frontend verification: design-token check and TypeScript typecheck PASS; Vite production build PASS; `e2e/staff-management.spec.ts` **150/150 PASS**; `e2e/staff-responsive.spec.ts` **1/1 PASS**.
- User-reported local backend verification against `school_management_test`: `go test -count=1 -p 1 ./...` PASS across all packages, including PostgreSQL integration tests; `go vet ./...` PASS.
- User-reported migration execution: `go run ./cmd/migrate` completed successfully for both `school_management` and `school_management_test`.
- The leave-request field-validation test's cross-month date-picker navigation fix is confirmed locally by the full 150-test Staff Management suite.
- Local working tree review: the only tracked diff shown was npm lockfile entry reordering; dependency versions and integrity values were unchanged. It is a local-only generated ordering change and is not part of the GitHub branch. The untracked `frontend/test-results/` directory is local Playwright output. Root ignore rules are extended to cover frontend Playwright output so it will not keep appearing as an untracked item after pulling.
- Current page remains Staff Profile → Qualifications & Experience. Automated regression, responsive, backend and migration checks are green. Final role-wise authenticated manual acceptance remains distinct from automated coverage; do not claim 100% until the acceptance checklist is explicitly closed. Document upload remains deferred/excluded.
- Branch policy: `work` only; `main` untouched. Preserve unrelated local changes; the reviewed lockfile reordering may be restored locally, but do not reset the working tree.


## 2026-11-29 — Qualifications & Experience page closed; Account & Access next

- Qualifications & Experience: COMPLETE for the approved scope. User manually accepted Add/Edit/Verify/Reject and the existing mobile/tablet modal. Document upload/storage/download remains deferred and excluded.
- Local user-reported evidence: frontend typecheck/design-token check PASS; production build PASS; staff-management.spec.ts 150/150 PASS; staff-responsive.spec.ts 1/1 PASS; backend go test -count=1 -p 1 ./... PASS with PostgreSQL integration enabled; go vet ./... PASS; migrations completed successfully on school_management and school_management_test.
- The manual no-verification-permission account was unavailable. The negative permission case is covered by Playwright: users.update without staff.credentials.verify does not expose Verify/Reject. Do not misrepresent this as manual acceptance.
- Audit rollback, school isolation, factual-edit reset and no-op preservation are included in the passing backend test coverage. Verify/reject audit and UI display are included in the passing frontend suite.
- Current branch remains work; main untouched. Local working tree was clean after pulling commit 1fd84fad and restoring the reviewed package-lock ordering.
- Next page: Staff Profile → Account & Access. Start with code + permission matrix reconciliation; cover roles, individual overrides, protected School Admin targets, self-escalation, live permission refresh and mobile/tablet/desktop directory access controls. Do not widen existing permission policy without explicit product approval.


## 2026-11-29 — Account & Access batch 1 implementation pending verification

- Qualifications & Experience is closed for approved scope (see acceptance entry above); document upload remains deferred.
- Began next page: Staff Profile → Account & Access. Reviewed frontend role assignment/override panels, API routes, backend role repository and PostgreSQL integration tests.
- Backend review confirms role assignment/revocation checks active same-school School Admin + roles.assign, blocks self-target and reserved School Admin mutation, and requires active Teaching profile/login for Teacher role. Individual overrides require permissions.override, exact active override delegation, same-school active staff target and required reason; self-target and protected School Admin target are blocked.
- Existing integration tests cover transactional audit rollback for role/override changes, protected peer admin, self-escalation, cross-school denial, exact delegation revocation and audit history. Existing Playwright covers role/override permission gating, protected admin, confirm flows, delegation-required form and reopen/refetch.
- Fixed one no-op UX gap: identical override re-save (same permission, effect, trimmed reason and delegation ID) now emits “No changes to save.” and skips POST/audit duplication. Added E2E regression asserting no extra POST.
- Code commit 4578b5cb16e79893b6c9a6c534c7d3adb425de39; E2E commit 833fccd1e5080b9ae29a8502464b1e91c292fd50. Local verification and CI pending. Account & Access remains open.
- `main` untouched; continue on `work` only. No role bundle/delegation policy was widened.


## 2026-11-29 — Account & Access batch 1 frontend verification PASS

- User-run local Windows output after pulling `2b279d1d7fbf6a90f0d6391e7976a3789a45b70f`: `npm run typecheck` PASS (including centralized design-token check); `npm run build` PASS; `npx playwright test e2e/staff-management.spec.ts --workers=1` **150/150 PASS**; `npx playwright test e2e/staff-responsive.spec.ts --workers=1` **1/1 PASS**.
- The full suite confirms the permission-override identical-save no-op regression and all existing Staff Management scenarios remain green. Responsive suite confirms mobile/tablet/desktop/landscape navigation and page containment.
- No backend source or migration changed after the previously user-reported PostgreSQL-backed `go test -count=1 -p 1 ./...` and `go vet ./...` PASS at `1fd84fad`; commit comparison from that baseline to `2b279d1d` contains only documentation, frontend component and E2E test changes. Existing backend verification remains valid for this batch.
- GitHub status/workflow lookup for `2b279d1d` returned no status checks or PR-triggered workflow runs; CI is not newly confirmed.
- Account & Access is NOT closed yet. Remaining: final authenticated School Admin acceptance of the account/role/override flows and close-out review. Do not mark 100% or move to another Staff Profile page until acceptance is recorded. `main` untouched; document upload deferred/excluded.


## 2026-11-29 — Account & Access manual override lifecycle verified

- User authenticated as School Admin and confirmed the Platform Admin delegation prerequisite. The test delegated only `attendance.mark` for individual user overrides; the custom-role delegation checkbox remained unchecked.
- Created an ALLOW override for `test.rahul27` with a required reason. The UI displayed the override and success toast; History & Activity recorded **Individual permission override saved**, actor `abcadmin`, outcome Successful (09:43 IST).
- Removed the override through the confirmation dialog. The UI showed no configured individual overrides and the removal success message; History & Activity recorded **Individual permission override removed**, actor `abcadmin`, outcome Successful (09:52 IST).
- Individual override create/remove UI and both corresponding audit-history events: **manual acceptance PASS**.
- Account & Access is still open: this evidence closes the individual override lifecycle test only. Keep role assignment/removal and remaining acceptance/close-out review distinct; do not mark the entire page 100% yet. No code changed in this manual test. `main` remains untouched; document upload remains deferred/excluded.


## 2026-11-29 — Account & Access manual role lifecycle PASS

- School Admin manually removed Teacher from `test.rahul27`: Access roles showed no additional roles, UI confirmed **Role removed**, and History & Activity recorded **Role removed** by `abcadmin`, Successful (09:54 IST).
- School Admin reassigned Teacher: Access roles showed the Teacher system role, UI confirmed **Role assigned**, and History & Activity recorded **Role assigned** by `abcadmin`, Successful (09:56 IST). Assignment completed directly without a confirmation dialog; removal used its confirmation dialog.
- Manual role removal/reassignment plus both audit events: **PASS**. Individual permission override create/remove and both audit events were already manually accepted (09:43/09:52 IST; see Account & Access entry above).
- Account & Access remains open for final source/edge-case reconciliation and page close-out. Do not mark the page 100% or move to the next Staff Profile page until that review is complete. No code changed in this manual test. `work` only; `main` untouched; document upload remains deferred/excluded.


### 2026-11-29 — role lifecycle Playwright confirmation

- Renamed the existing role lifecycle E2E test so its title matches the implemented interaction: assignment is direct; removal requires a confirmation dialog.
- User pulled `9b9226e8d787492a53fcd53699490c1e9ba5537a` and ran the focused test successfully: **1/1 PASS (14.2s)**.
- The change is test-title-only; no production code, backend code, migration or permission policy changed.
- Account & Access remains open for final review of the broader account lifecycle scope (enable/disable, password reset/credential sharing), effective-permission refresh and responsive acceptance. Do not mark 100% until those items are reconciled.


## 2026-11-29 — Account & Access manual account lifecycle acceptance

- Authenticated School Admin disabled `test.rahul27`. Directory `Login account = Disabled` filter returned exactly that staff member; Employment Details correctly retained `Employment status = active` while showing `Login status = Disabled`. History & Activity recorded **Account disabled** by `abcadmin` with Successful outcome.
- The same School Admin re-enabled the account using a locally entered temporary password. UI showed Login Enabled; success feedback stated **Staff account enabled. A password change is required at next sign-in.** History & Activity recorded **Account enabled** by `abcadmin` with Successful outcome.
- School Admin reset the staff password. Success feedback stated **Password reset. The staff member must change it at next sign-in.** History & Activity recorded **Password reset** by `abcadmin` with Successful outcome.
- End-to-end forced-change test: staff signed in with the temporary password and was routed to **Update your password** rather than the dashboard; after setting a new password, the user returned to login, signed in again and reached the Teacher dashboard as `test.rahul27`. No password values were shared in chat.
- Manual acceptance: account disable, disabled-filter visibility, employment/login status separation, enable, reset, forced password change and successful re-login **PASS**.
- This does not yet close Account & Access. Remaining close-out gates: verify effective-permission refresh after role/override changes (including a fresh protected request/session as appropriate), reconcile whether credential handoff/share needs separate manual acceptance under the approved scope, and complete final responsive/permission matrix review. Do not mark 100% until these are explicitly resolved. No production code or permission policy changed in this manual test. `work` only; `main` untouched; document upload remains deferred/excluded.

## 2026-11-29 — Account & Access live permission refresh acceptance PASS

- School Admin removed the Teacher role from `test.rahul27`; History & Activity showed **Role removed**, by `abcadmin`, Successful at 10:30 IST.
- Rahul's existing Incognito session remained signed in. After refreshing that same session, the visible workspaces changed from Dashboard, My Workload, Students, Attendance and Timetable to Dashboard and Settings only; the UI reported no additional workspaces assigned. No logout or fresh login was used for this check.
- Manual acceptance: role-removal audit and effective-permission refresh for an existing authenticated session **PASS**. This validates that the next protected requests use the updated role-derived access.
- Remaining Account & Access close-out: reconcile the credential handoff/share acceptance requirement and complete final responsive/permission-matrix review. Do not declare the page 100% complete until those are resolved. No production code, migration or permission policy changed. `work` only; `main` untouched; document upload deferred/excluded.


## 2026-11-29 — Account & Access password-reset credential handoff added

- Product decision confirmed: the same one-time **Copy credentials / Do this later** handoff must appear after both successful staff account creation and successful School Admin password reset.
- Frontend now opens the handoff after reset success with the target staff member's username and the newly entered temporary password. The handoff is available to an actor with `users.password_reset` even when they do not have `users.create`; permission-loss cleanup accounts for both capabilities.
- Copy remains an explicit clipboard action; nothing is automatically sent. The temporary password remains transient UI state only. Choosing **Do this later** closes and clears it; the password cannot be retrieved later. A later share requires another reset with a new temporary password. Staff must still change it at next sign-in.
- Added Playwright coverage for reset handoff visibility, username/password contents, clipboard copy and dismissal; the pending-reset test also confirms **Do this later** closes the handoff. Creation handoff tests remain in place.
- Code commits on `work`: `32316fbf` (reset handoff), `cc84110b` (E2E coverage), `fd487122` (permission dependency cleanup). Product/access documentation commits: `309c1db1` and `22e47e50`.
- **Verification pending:** local typecheck/design-token check, production build, focused reset Playwright tests, full Staff Management E2E/responsive suite, and backend checks if source comparison shows backend changes. Do not mark Account & Access complete until local verification and final responsive/permission review pass. `main` untouched; document upload deferred/excluded.


### 2026-11-29 — Staff password-reset credential handoff verification

- User confirmed the reset-generated one-time handoff displayed the correct staff name, username and actual temporary password; sensitive values were redacted in chat. The reset event was present in History & Activity with Successful outcome.
- Local Windows verification after pulling `f7b39cbe`: design-token check/typecheck **PASS**, production build **PASS**, password-reset focused Playwright **2/2 PASS**, full Staff Management Playwright **150/150 PASS**, responsive Playwright **1/1 PASS**.
- User's command ended at `f7b39cbe` with no `git status --short` entries (clean working tree). Backend code was unchanged; prior backend tests/vet/migrations remain the latest backend verification baseline.
- Credential handoff scope is now manually and automatically verified for password reset. Account & Access remains open for final page-wide responsive and permission-matrix review; document upload remains deferred/excluded; `main` untouched.


## 2026-11-29 — Account & Access permission dependency correction (verification pending)

- Route-level permission matrix reviewed: staff role list = `roles.read`; staff role assign/revoke = `roles.assign`; individual override list/create/remove = `permissions.override`. Repository checks independently enforce active same-school School Admin actor authority, target school membership, self-target/protected-admin restrictions, Teacher eligibility and exact active Platform Admin override delegation. Audit writes remain in the same transaction as mutations.
- Fixed an unnecessary frontend permission dependency in `StaffPermissionOverrides`: it no longer calls the `roles.read`-protected staff-role-list endpoint just to determine whether the selected employee is a protected School Admin. It now uses the existing `protected_school_admin` field returned by the staff profile. Backend mutation guards remain unchanged and authoritative.
- Added Playwright assertions that override management can load with `permissions.override` and no `roles.read`, and that protected School Admin override controls remain disabled using the profile's protected-account flag.
- Commits on `work`: `69933f59`, `79e410a0`, `68488402`, `db01125d`. Frontend local verification pending; no backend changes or migrations in this batch. Do not declare Account & Access complete until focused/full/responsive tests and final authenticated acceptance pass. `main` untouched; document upload deferred/excluded.


## 2026-11-29 — Account & Access permission dependency verification PASS

- User-confirmed local verification after pulling `work` through `9024db6b`: design-token check + TypeScript typecheck PASS; production Vite build PASS; focused Account & Access tests 3/3 PASS; full Staff Management Playwright suite 150/150 PASS; responsive suite 1/1 PASS.
- Regression coverage confirms the individual override panel works without `roles.read` and protected peer School Admin remains read-only. No backend or migration changes in this batch.
- `git status --short` was empty; HEAD `9024db6b` at end of local run.
- Account & Access is not yet signed off: final permission-matrix reconciliation and manual responsive review remain. `main` untouched; document upload deferred/excluded.


## 2026-11-29 — Account & Access route and onboarding cross-check

- Source audit cross-checked frontend capability gates with API route permissions: `users.read`, `users.create`, `users.disable`, `users.update`, `roles.read`, `roles.assign`, and `permissions.override` are consistently applied for their respective operations.
- Teaching onboarding transaction checks effective `roles.assign` before creating account/profile/default Teacher role; non-teaching onboarding receives no default Teacher role. No additional code mismatch found in this review.
- Automated responsive tests pass; manual narrow-screen visual review is still required before Account & Access page sign-off.


## 2026-11-29 — Staff Profile Account & Access page completed

- Account & Access final acceptance is complete for the currently approved scope. Evidence includes manual role/override/account lifecycle checks, audit-history confirmation, credential handoff and forced password-change/re-login, live permission refresh in an existing session, and final responsive visual acceptance.
- Final mobile defect fixed: delegated permission selector text (for example attendance.mark) now wraps to the next line and remains fully visible. User confirmed the full label is visible on mobile; other reviewed layouts were reported correct.
- Latest user-run local checks after pulling 496ac279: design-token check + TypeScript typecheck PASS; production build PASS; focused permission override test 1/1 PASS; full Staff Management Playwright 150/150 PASS; responsive Playwright 1/1 PASS.
- Staff Profile → Account & Access is now **100% complete for approved scope**. This does not mean the entire Staff Management page/area is complete. Document upload/storage/download remains deferred and excluded; main untouched.


## 2026-11-29 — Staff Profile → History & Activity completed

- Audit history source review: `school.audit.read` permission gate, same-school/employee scoping, newest-first order, bounded 50-event pagination, safe-summary rendering and refresh/loading/empty/retry/profile-switch states checked. Event writer coverage reviewed across account/profile, credential, role/override, qualification/certification/experience, attendance, leave, substitution and academic assignment activities.
- User-run verification: design-token check + typecheck PASS; production build PASS; targeted History & Activity tests 5/5 PASS; backend `go test ./...` PASS; `go vet ./...` PASS; responsive suite 1/1 PASS.
- Visual feedback improvements committed on `work`: compact Successful/Failed badges, right-aligned Refresh control, and chronological pagination order **Older events | Page | Newer events**. Added E2E assertions for the status font size and pagination control order.
- Post-change user-run verification: typecheck/design-token check PASS; production build PASS; focused History & Activity test 1/1 PASS; responsive suite 1/1 PASS. User manually checked desktop, mobile and tablet and confirmed the layout looks correct.
- **History & Activity page: 100% complete for approved scope.** Account & Access and Qualifications & Experience are also previously signed off; this does not imply every Staff Management page is complete. Document upload/storage/download remains deferred/excluded. `main` untouched.


## 2026-11-29 — Staff Profile Workload & Timetable page closed

- User-run frontend checks for the workload batch: design-token check/TypeScript typecheck and production build **PASS**; multi-day workload + CSV quoting focused E2E **1/1 PASS**; earlier focused workload E2E **5/5 PASS**; timetable conflict preview **1/1 PASS**; responsive suite **1/1 PASS**. Refresh alignment was manually accepted.
- User-run backend verification after the multi-day PostgreSQL fixture change: focused `TestTeacherWorkloadReportPostgresIntegration` **PASS** with `DB_NAME=school_management_test` and `RUN_POSTGRES_INTEGRATION_TESTS=1`; full `go test ./...` **PASS** (repository package 41.535s); `go vet ./...` **PASS**.
- Backend integration verifies Monday/Wednesday workload rows, teacher self-scope, school-wide staff inclusion and cross-school/academic-year isolation. The report does not infer teacher availability from unscheduled periods and excludes approved leave/substitute coverage from regular workload totals as specified.
- **Staff Profile → Workload & Timetable: 100% complete for the implemented/approved code scope.** Real-school-data acceptance is still pending until the school has actual timetable entries; no test fixtures were inserted into live school data. Recheck teacher schedules and report values after timetable setup.
- Qualifications & Experience, Account & Access, History & Activity and Workload & Timetable are now signed off individually. This is not a claim that the entire Staff Management area is complete; continue with the next page one at a time. Document upload/storage/download remains deferred/excluded. Work branch only; `main` untouched.


---

## 2026-12-01 — Staff Leave & Holidays specification approved; implementation pending

- Added [STAFF-LEAVE-HOLIDAYS-SPECIFICATION.md](../product/STAFF-LEAVE-HOLIDAYS-SPECIFICATION.md) as the canonical product and acceptance contract.
- User-locked decisions: **Staff Leave Year = School Academic Year** and **School Holiday Calendar = School Academic Year**. Calendar must not reset to January–December or infer a fixed April–March range; it must use each school's configured AY boundaries.
- Holiday creation/edit must support inclusive From Date–To Date. Single-day entries use the same date in both fields. Long summer vacation (30–40 days) and winter vacation (15+ days) are single range records. Winter range may cross December/January if it remains within the selected AY.
- Specification covers Leave Applications, Leave Calendar, Holiday Calendar, Leave Reports, fixed leave catalogue, permissions, audit rollback, pagination, CSV, overlap/date validation, Attendance interaction, phases and explicit exclusions.
- Public research references include Delhi DoE's 2026–27 circular and Himachal Pradesh Secondary Education Code (academic-year/vacation planning), plus SchoolAura, e-Schooling, MySchool and Stunov holiday-management documentation.
- **Docs-only update.** No application code, migration, local database or school data changed. No test/CI pass is claimed. Existing holiday UI/API is still single-date until a separate implementation batch changes and verifies it.
- Next: audit the current holiday schema, API, frontend form/list/calendar and test fixtures against the new specification; then implement Academic Year selection + date-range support as one Leave & Holidays page batch. Update backend contract, product roadmap and this status after implementation. Keep `main` untouched. Supporting document upload remains deferred/excluded.

## 2026-12-01 — Academic Year configurability correction

- User clarified that Academic Year is configured independently by each School Admin; it is not fixed to April–March or any standard 12-month duration. Admin chooses the Academic Year name, start date and end date and may configure any valid span/month boundaries supported by the existing Academic Year module.
- Updated the canonical Staff Leave & Holidays specification to make the saved Academic Year record and exact date boundaries authoritative, remove fixed-calendar assumptions from examples, strengthen acceptance criteria, and add broader ERP/session-calendar research references.
- Updated the backend contract and Staff Management roadmap to require the selected AY identity and exact stored bounds, with no calendar-year fallback or label-derived dates.
- Holiday ranges remain inclusive, one record per continuous vacation, and must fit wholly within the selected AY. Summer 30–40 days and winter 15+ days are supported without arbitrary short caps.
- Documentation-only correction on `work`; no application code, migration, local DB or school data changed. No tests/CI are claimed. `main` untouched.

## 2026-12-01 — Leave & Holidays implementation started: Holiday Calendar audit and first backend correction

- Audited the existing Academic Year module: `academic_years` already stores each school's admin-defined `name`, `starts_on`, `ends_on`, `status` and `is_current`; no fixed month or duration is imposed by the data model. The academic-years read endpoint currently uses the separate `academic_years.read` permission, so the Holiday Calendar integration must preserve the standalone `staff.holidays.read/manage` access model rather than accidentally requiring extra academic permissions.
- Audited current Holiday Calendar: frontend computes January–December with `yearRange()`, holiday API/schema stores only `holiday_date`, and records have no Academic Year foreign key. Existing service and repository also rejected date-filter ranges longer than 366 days.
- First backend correction committed: removed the calendar-derived 366-day maximum from holiday-list range validation and changed the service regression to accept a valid range longer than 366 days. This does not yet implement AY scoping or holiday date ranges.
- Remaining in this page batch: design and add safe AY linkage/backfill, date-range/category persistence, AY-scoped list/save validation, permission-safe Academic Year options, overlap protection, range-aware frontend form/list, deactivation/reactivation preservation, CSV export and focused regression/CI. No local/persistent DB migration has been applied; latest tests/CI are pending. `main` untouched.


### Holiday Calendar — Academic Year date-boundary batch

- Added a holiday-permission-scoped Academic Year options endpoint and connected the Holiday Calendar selector to the school's configured Academic Year records.
- Holiday date selection is bounded inclusively by the selected Academic Year's saved `starts_on` and `ends_on`; dates outside the range cannot be selected in the calendar.
- Backend holiday save validation verifies the selected Academic Year belongs to the same school and rejects dates outside its boundaries.
- Removed the calendar query's 366-day cap so unusual but valid configured Academic Year spans can be displayed.
- Tests were updated/added for Academic Year-scoped holiday saves. CI/local execution is pending; no local database migration has been applied.
- Still pending in the Holiday Calendar page: persist the AY relationship, date-range holiday records, category, overlap rules, and full page-level verification.

### Holiday Calendar — inclusive date-range and AY identity implementation batch

- Added migration V83 to persist Academic Year identity and inclusive holiday start/end dates; existing single-date records become one-day ranges. Backfill links only uniquely matching AY records and preserves ambiguous/unmatched historical records without guessing.
- Backend save validation checks both endpoints against the selected school's exact configured AY boundaries. Backend listing requires the selected AY ID and filters by that identity plus date-range overlap.
- Frontend now has separate Start Date and End Date controls, validates inclusive range ordering and AY boundaries, displays full date spans, and preserves the range when editing/deactivating/reactivating.
- Added PostgreSQL integration regression for a 37-day summer break and range overlap/boundary behavior.
- Migration V83 is committed but not applied locally. Backend/frontend verification and CI are pending. Holiday Calendar remains in progress; category, final overlap policy, CSV export, and end-to-end/manual page verification remain.


### Holiday Calendar — controlled category follow-up (V84)

- Added migration V84 for a controlled `school_holidays.category` field; existing records are retained and assigned `other`.
- Added the required category selector and visible category label to the Holiday Calendar UI. The eight options follow the approved product specification.
- Category is persisted in repository writes, returned in list results, retained on edit/deactivate/reactivate, and included in audit metadata. Unknown values are rejected; rollback refuses to discard non-default category data.
- Added a PostgreSQL integration test for persistence and invalid-category rejection. V84 and all related tests are pending local verification; Holiday Calendar is not yet declared complete.


## 2026-12-01 — Holiday Calendar category taxonomy correction

- Simplified the controlled holiday categories to broad classifications: National / Public, State / Regional, Religious / Festival, Vacation / Break, School Closure / Special, and Other.
- Summer Vacation, Winter Vacation, Autumn Break and a generic Vacation are holiday names under the single Vacation / Break category; they are not separate category values.
- Updated frontend category options, backend allowlist, V84 database CHECK constraint, PostgreSQL integration coverage and product/backend specifications. Regression coverage rejects the retired seasonal category keys.
- Changes remain on `work`; V84 has not been applied to local persistent databases. Wait for CI and local verification before migration.


## 2026-12-05 — Academic Assignments audit and decision checkpoint

- Reviewed the existing Academic Assignments page, repository, V17/V18 assignment schema/history guards and V26 timetable relationship. Existing create/list/revoke flows are a foundation; effective dates and notes/reason are not yet stored or accepted by the API.
- Confirmed the approved product rules in [Academic Assignments Specification](../product/ACADEMIC-ASSIGNMENTS-SPECIFICATION.md): one permanent Class In-charge per section on any date; no Primary/Additional role; inclusive Effective From/To within the Academic Year; no overlapping ranges for the same teacher + section + subject or for permanent Class In-charge in one section; different teachers may intentionally co-teach a subject.
- Work sequence: Subject Teacher lifecycle first, Class In-charge lifecycle second, date-aware timetable dependency integration third, Acting Class In-charge fourth. V26's existing timetable-revocation guard must not be weakened before its replacement is fully tested.
- Documentation updated in the product specification and Staff Management roadmap. No application code, schema migration, database or persistent school data changed in this checkpoint. No tests were run and no feature is marked complete. Work remains on `work`; `main` untouched.
- Next batch: inspect migration head and all assignment/timetable/substitution dependencies, then implement Subject Teacher lifecycle end-to-end with additive migration, API, UI, backend tests, Playwright tests and documentation in the same batch.


### Academic Assignments — simplicity correction (2026-12-05)

- The user has explicitly locked a minimum-fields/data-minimization rule. Subject Teacher requires Academic Year, Section, Subject, Teacher and Effective From; Effective To is optional. Permanent Class In-charge requires Academic Year, Section, Teacher and Effective From; Effective To is optional.
- Do not collect/store Notes, Reason, free-text revoke reasons, periods-per-week, Primary/Additional or speculative fields. Keep server-generated audit actor/timestamp metadata.
- This overrides earlier Notes/Reason wording in the Academic Assignments specification and checkpoint. Docs-only correction; no application code, schema, database or school data changed. Implementation remains pending.


### Academic Assignments — Phase 1 cross-module audit (2026-12-05)

- Confirmed migration head V86 and identified the complete Phase 1 safety boundary: Subject Teacher effective dates must also govern current student-roster authorization and substitution eligibility by `cover_date`. Weekly timetable entries have no occurrence date, so future-dated/finite-range assignments must not be linked until Phase 3 date-aware integration; preserve the V26 revoke dependency guard.
- Legacy Effective From will be backfilled from `assigned_at` in IST, clamped to the saved Academic Year boundaries; Effective To remains NULL because historical effective end dates are unknown. Original assigned/revoked timestamps remain unchanged.
- Audit/specification only; no code, schema, DB or school data changed. Phase 1 implementation and verification remain pending.


### Phase 1 implementation progress — V87 migration authored (2026-12-05)

- Added `000087_add_teacher_subject_assignment_effective_dates.up.sql` and its down migration on `work`.
- V87 adds `effective_from` / nullable `effective_to`, backfills legacy Effective From from `assigned_at` in Asia/Kolkata and clamps it to the Academic Year's saved boundaries, while preserving `assigned_at` and `revoked_at`.
- V87 enforces date ranges within the Academic Year, uses an advisory-lock-protected overlap check for the same teacher + section + subject (different teachers may co-teach), and adds a lookup index. It contains no Notes/Reason fields.
- For rolling compatibility, the database trigger supplies a current-IST/clamped Effective From when an older client omits it. The new API/UI will still make Effective From explicit and required.
- Migration has been authored/committed only; it has NOT been run against any database. No backend/frontend code or automated tests have yet been changed/run for this migration.


### Phase 1 — Subject Teacher dates: repository, API and UI batch (2026-12-05)

- Added date fields to the Subject Teacher repository model and list/create queries; the public API requires `effective_from`, accepts optional `effective_to`, validates date syntax/order, and maps same-teacher overlap to HTTP 409 with a field error.
- Preserved the existing service/repository interfaces for legacy callers while adding the date-aware creation method. Legacy internal callers use the V87 DB trigger's IST/current-year-clamped default; the public endpoint does not permit omission.
- Updated the existing Staff Management assignment screen: required Effective From, optional Effective To, Academic Year min/max constraints, IST-based default clamped to the selected year, and effective period in the assignment list. No new page or unnecessary fields.
- Added PostgreSQL integration assertions for returned effective dates and rejection of overlapping ranges.
- These changes are committed on `work`, but have not been built or tested in a local runtime. The V87 migration has not been run against a database. Student roster authorization and substitution date checks remain a required follow-on before Phase 1 can be called complete.


### Phase 1 — assignment date enforcement across consumers (2026-12-05)

- Updated the teacher student-enrollment roster authorization to grant Subject Teacher roster visibility only when today's Asia/Kolkata date falls inside the assignment's effective range. Class In-charge authorization remains unchanged pending Phase 2 date support.
- Added V88 database guards: weekly timetable entries can only reference an assignment effective today with no Effective To (weekly timetable has no occurrence date); dated substitute coverage requires the substitute's matching Subject Teacher assignment to be effective on `cover_date`.
- V88 retains V26's timetable dependency/revoke guard and V60's substitution validation; the new guards are additive.
- V88 and the roster query change are authored/committed but have not been run against PostgreSQL. No build, Go test, vet, typecheck, build or Playwright run has been performed in this environment. Phase 1 remains unverified until local validation and any resulting fixes.

## Academic Assignments — current implementation status (V89)

- V87/V88 Subject Teacher effective-date changes and V89 permanent Class In-charge effective-date changes are authored on `work`.
- Class In-charge now has inclusive Effective From / optional Effective To, year-boundary validation, serialized same-section overlap protection and sequential successor history.
- Legacy Class In-charge dates are backfilled from the IST date of `assigned_at`, clamped to the Academic Year; Effective To remains unknown/NULL.
- Current-IST effective-date checks now protect Class In-charge student roster, enrollment-history and attendance access.
- Added repository integration assertions and updated the assignment form/API contract.
- **Pending local verification:** V89 migration application, complete backend test suite, `go vet`, frontend `npm run typecheck`, `npm run build`, and focused Academic Assignments Playwright tests. No claim of local DB migration success or full browser acceptance is made.


## Academic Assignments — lifecycle batch (feature branch, 2026-12-06)

- Draft PR #8 contains the read-only Subject Teacher timetable dependency preview and revoke guard.
- Reused existing V90 migration to allow a one-time Effective To update on Subject Teacher and Class In-charge rows while preserving append-only identity and audit history. Added a database guard preventing Subject Teacher end/revoke while weekly timetable entries remain linked.
- Added transactional repository/service/handler/API paths for ending both assignment types; date update and audit write share one transaction.
- Added End Assignment UI actions and Playwright coverage for both assignment types. Existing immediate Revoke remains separately available.
- Added repository integration assertions for end-date persistence and repeated-submission rejection.
- **Unverified:** no PostgreSQL migration run, Go tests/vet, frontend typecheck/build, or Playwright execution has been performed in this environment. CI status is not confirmed. Do not merge or apply migrations to the persistent school_management database until validation succeeds.
- **Still pending:** explicit timetable replacement/removal in one transaction, one-step Class In-charge successor replacement, conflict/race tests, and full validation.


### Academic assignment lifecycle — atomic Subject Teacher timetable resolution (2026-12-06)

- Extended Subject Teacher End Assignment to accept explicit per-entry replacement or removal decisions.
- The server rechecks assignment/timetable permissions, locks the assignment and current linked weekly rows, rejects incomplete or stale resolutions, validates same-scope open-ended replacement assignments and relies on database slot constraints for collision detection.
- Explicit timetable replacements/removals, per-entry audit events, assignment Effective To and assignment audit event are one transaction.
- UI presents the linked weekly entries only after End Assignment is selected; a sole eligible replacement is preselected to minimize admin work. Explicit removal remains an individual choice.
- Added integration and Playwright coverage for mixed replacement/removal and stale/incomplete resolution.
- Backend CI for the previous end-date batch passed (migrations, Go tests including PostgreSQL integration, and go vet). **CI for this new resolution batch is pending.** Local validation has not been run. PR #8 remains Draft; do not merge or run migrations against persistent `school_management`.
- Next: inspect/fix new CI results, validate the frontend/browser flow, then implement atomic permanent Class In-charge successor replacement.

- Additional safety boundary: if linked weekly entries exist, Effective To must be today's Asia/Kolkata date. Weekly templates have no occurrence dates, so future/past assignment transitions cannot safely be represented until a date-aware timetable model exists.

### Academic assignment lifecycle — permanent Class In-charge replacement (2026-12-06)

- Implemented one-step replacement for permanent Class In-charge assignments. The old record ends one day before the successor's Effective From; both records and audit events are atomic.
- Successor must be a different active Teaching teacher in the same school with the system Teacher role. The date must be later than the old Effective From and remain inside the same Academic Year.
- Added repository integration coverage for success and audit-failure rollback, and a Playwright replacement-flow test.
- Validation pending. PR #8 remains Draft; no persistent `school_management` migration has been run.

### Latest academic-assignment lifecycle checkpoint — 2026-12-06

This checkpoint supersedes earlier lifecycle entries above that list timetable resolution and Class In-charge successor replacement as pending:
- Subject Teacher timetable dependency resolution now supports explicit per-entry replacement/removal in one transaction, with live-state/permission revalidation and audit records.
- Permanent Class In-charge replacement now updates the old Effective To to the day before the successor start, creates the successor, and writes both audits atomically.
- Integration tests cover incomplete resolution, audit-failure rollback, Class In-charge replacement and successor-audit rollback. Playwright covers both assignment resolution and Class In-charge replacement.
- Current PR-head CI: migration application passed; Go integration tests and Playwright are running; frontend TypeScript/Vite build passed. Final CI conclusions and local validation remain pending.
- PR #8 remains Draft. Do not run migrations against persistent `school_management`.


## 2026-12-06 — Academic Assignments lifecycle implementation checkpoint

- Continued the Academic Assignments batch on `feature/academic-assignment-lifecycle`; did not switch to unrelated Staff workflows.
- Delivered Subject Teacher and permanent Class In-charge effective-date lifecycle, database overlap protection, date-aware authorization, read-only timetable dependency preview, transactional end operations, atomic explicit timetable replacement/removal, and atomic permanent Class In-charge successor replacement.
- Latest code checkpoint validated by CI: `6e4b9a0549737d7e6469c48fd8379fe9740c387d`.
- Backend CI [47619722367](https://github.com/TheSumitNain/school-management-system/actions/runs/47619722367): PASS — ephemeral migrations, full Go/PostgreSQL integration tests and `go vet`.
- Frontend CI [47619722299](https://github.com/TheSumitNain/school-management-system/actions/runs/47619722299): TypeScript/Vite build PASS; Playwright 197 passed, 11 failed, 1 flaky. All Academic Assignment-specific and legacy assignment workflow tests passed. Remaining failures belong to other Staff/Leave/Attendance/Settings/report/responsive scenarios; do not treat the full suite as green.
- PR #8 remains Draft. The feature branch is available for authenticated manual testing, but local Windows checks and manual role/date/timetable acceptance remain outstanding.
- Next batch: review the complete feature diff and permission/date edge cases, run the user's focused local validation, fix only evidenced Academic Assignment regressions, then update acceptance status. Do not merge until local and manual gates are satisfied. Acting/temporary Class In-charge remains deferred Phase 4; persistent `school_management` must not receive these migrations during validation.


## 2026-12-06 — Academic Assignments local validation and empty-preview fix

- User-run Windows validation on the latest feature branch passed: full Go tests with PostgreSQL integration against `school_management_test`, `go vet ./...`, frontend `npm run typecheck` (including design-token check), `npm run build`, and focused `npx playwright test e2e/teacher-assignments.spec.ts` (**6 passed**).
- The application database `school_management` had its migrations applied successfully earlier; do not rerun or rewrite already-applied migrations.
- Fixed the Subject Teacher End Assignment dialog to visibly render the successful empty dependency-preview state: “No linked weekly timetable entries. Assignment history will be retained.” Added a Playwright regression assertion. The user confirmed the message in the actual Rahul / Class 12 · Science / Chemistry dialog and cancelled without mutating the assignment.
- Qualification advisory was manually verified: exact mismatch warning appears for Mathematics specialization against Chemistry; missing specialization produces no warning and assignment remains allowed.
- Remaining manual acceptance: inspect an assignment with linked weekly timetable entries, confirm dependency details and explicit replacement/removal choices, and cancel without changing live timetable data. Final authenticated read-only/no-manage access-scope checks remain release gates.
- PR #8 remains Draft and unmerged. Acting/temporary Class In-charge and date-aware timetable occurrences remain deferred.


## 2026-12-06 — Academic Assignments focused verification checkpoint

- User pulled commit `a88bfe7bcffab6f91fa328d999aa2895653bf66c`, which makes the read-only assignment E2E navigation locator deterministic, and reran the complete `frontend/e2e/teacher-assignments.spec.ts`: **8 passed (30.0s)**.
- User ran full backend `go test ./...` with `RUN_POSTGRES_INTEGRATION_TESTS=1` and `DB_NAME=school_management_test`, followed by `go vet ./...`: both passed.
- Previous focused frontend validation after the dependency empty-state UI fix included `npm run typecheck`, `npm run build`, and 6/6 focused assignment tests. The current focused suite is 8/8.
- GitHub Actions for `a88bfe7` were still in progress when checked. The preceding full frontend CI run had 200 passed, 11 failed and 1 flaky across the wider app; unrelated Staff/Leave/Attendance/Reports/responsive failures remain visible. The read-only assignment test's duplicate Academics locator was corrected in `a88bfe7`.
- Remaining manual acceptance: inspect a Subject Teacher assignment with linked weekly timetable entries, verify dependency preview and explicit resolution choices, then cancel without changing real timetable data. Do not seed dummy rows in `school_management`.
- PR #8 remains Draft and unmerged. Acting/temporary Class In-charge and date-aware timetable occurrences remain deferred. Do not mark Academic Assignments 100% complete until the linked-entry manual review and latest CI results are confirmed.


## 2026-12-06 — Academic Assignments latest GitHub CI confirmation

- GitHub Actions for documentation checkpoint `926f7f0e647df448518843e7997d507c870ebb72`: Backend CI [47660026957](https://github.com/TheSumitNain/school-management-system/actions/runs/47660026957) **PASS** — all migrations applied to ephemeral PostgreSQL, full Go/PostgreSQL integration tests and `go vet` succeeded.
- Frontend CI [47660026916](https://github.com/TheSumitNain/school-management-system/actions/runs/47660026916): TypeScript/Vite production build **PASS**; browser suite **200 passed, 12 failed**. All eight `e2e/teacher-assignments.spec.ts` tests passed in the full CI run, including dependency-resolution permission and read-only access tests. Legacy academic-assignment workspace, profile-history and assignment-report permission tests also passed.
- The 12 failures are outside the Academic Assignments-specific test cases: Settings, Staff profile/qualifications/experience/workload, Leave/Attendance and Monthly Summary/Responsive navigation. Full frontend CI is therefore **not green**; do not claim the whole application suite passes.
- Local focused verification remains **8/8 Playwright passed**, and the user's full Go/PostgreSQL integration suite plus `go vet` passed. Frontend typecheck/build passed locally earlier.
- Remaining Academic Assignments release gate: authenticated manual inspection of a real linked weekly timetable assignment's dependency preview and explicit replacement/removal choices, then cancel without mutation. Do not seed dummy timetable rows in persistent `school_management`.
- PR #8 remains Draft and unmerged. Acting/temporary Class In-charge and date-aware timetable occurrences remain deferred.


## 2026-12-11 — Staff Substitution API authorization test checkpoint

- Continued the Staff Substitution security audit on `feature/academic-assignment-lifecycle`; did not switch to Timetable.
- Added all seven registered Staff Substitution routes to the live HTTP permission test matrix in `backend/cmd/api/main_test.go`: list substitutions, list uncovered, mark uncovered, eligible candidates, create, cancel and replace.
- Each route now has assertions for no permission (403), exact permission reaching the handler (503 from the intentionally nil service), and the opposite read/manage permission being insufficient (403).
- Implementation commit: `624763aca5d003628a08be697d3e2ffa49e8d16d`. Test source was fetched back from the feature branch and all seven cases plus opposite-permission assertions were confirmed.
- Detailed route evidence and limitations are recorded in `docs/product/STAFF-SUBSTITUTION-API-AUTH-REVIEW-SUPPLEMENT-29.md`; follow-up documentation commit: `bad88a5ec7503f456d8f7ceaf76b3d443ceffd0a`.
- **Not yet verified:** Go formatting, focused test execution, full backend CI and frontend CI for these commits. Do not mark test execution or CI green until workflow results are checked.
- Remaining Staff Substitution gates: foreign actual-record-ID isolation tests, uncovered/candidate tenant negative tests, restricted `school_runtime` PostgreSQL integration acceptance, deployment-role provisioning, and real School Admin acceptance. Existing migration inventory and runtime findings remain in Supplement 28; do not repeat those scans.
- PR #8 remains Draft/unmerged. No DB, migration, grant or CI configuration was changed.


## 2026-12-11 — Staff Substitution authorization-order integration coverage

- Added a PostgreSQL integration test for the previously unverified repository authorization-order paths: mark uncovered (manage), list uncovered history (read), and eligible-candidate lookup (manage). The ordinary staff fixture must be rejected with `ErrStaffSubstitutionAccessDenied` before timetable/history data access.
- Test commit: `62fa72e512b5dcb647403df70bed3d72d9b65f68`; evidence recorded in Supplement 29, documentation commit `f5350ed566b2d2bc70763745f4d724245ba82a7a`.
- Existing actual-source review confirms school predicates on uncovered list/mark and candidate SQL, but this new test is authorization-order coverage only. Real foreign-school record-ID isolation remains pending; passing a foreign `schoolID` is not equivalent.
- Latest PR checks for earlier route-test commit `bad88a5` were both cancelled. The next integration-test and documentation commits require their own CI verification; no green status is claimed.
- No application runtime code, migrations, grants, database state, or CI configuration changed.


## 2026-12-11 — Staff Substitution tenant-fixture feasibility checkpoint

- Batch 30 inspected the existing rollback-scoped Staff Substitution workflow fixture and V13 school-role provisioning integration test.
- Confirmed a valid second-tenant substitution requires a complete foreign-school graph (users/staff profiles, academic year, class/section/subject, period, assignments and timetable entry); a foreign school ID or fabricated record ID is not sufficient evidence.
- The existing `schoolID + 999999` assertions remain wrong-school-scope argument checks, not actual foreign-record isolation tests.
- Supplement 29 now records the concrete six-assertion foreign-ID test plan and corrects the route-matrix source status: all seven route cases and read/manage separation are present in source; execution remains pending.
- Documentation commit: `a3d1bb76c0e0d0436793c96fa89a7a515c22f30d`.
- `SUB-AUTH-02-TEST` remains PARTIAL until real foreign substitution and timetable IDs are exercised and verified. No speculative test code was added; no application code, database, migration, grant or CI configuration changed.
- PR #8 remains Draft/unmerged. No test execution or green CI claim is made.


## 2026-12-11 — Staff Substitution authentication route coverage

- Added `TestStaffSubstitutionRoutesRejectMissingAndInvalidAuthentication` to `backend/cmd/api/main_test.go`.
- The test covers all seven substitution routes with both a missing Authorization header and an invalid bearer token; each request must return HTTP 401 through the shared router authentication middleware.
- Test-source commit: `d575847b3b44b43c8672e6622c0a7f92724bc9c1`.
- Supplement 29 records the test and its execution limitation; documentation commit: `c2b663c41e44cbf83089cb35d781310b0c3bd5ab`.
- Source was fetched back from GitHub. Go formatting, focused test execution and CI are still pending; no pass is claimed.
- `SUB-AUTH-03-AUTHN` source coverage is now DONE; runtime execution remains pending. Foreign-record isolation and restricted-runtime DB gates remain open.


## 2026-12-11 — Staff Substitution authentication CI checkpoint (Batch 32)

- Revalidated the missing/invalid authentication test against the exact fake token validator: only `valid-test-token` is accepted; the test uses no header and `Bearer invalid-test-token` for its two denial cases across all seven substitution routes.
- Backend CI run [48711315497](https://github.com/TheSumitNain/school-management-system/actions/runs/48711315497): ephemeral PostgreSQL setup and migration application completed; Go/PostgreSQL test step was still running and `go vet` was pending at checkpoint.
- Frontend CI run [48711315546](https://github.com/TheSumitNain/school-management-system/actions/runs/48711315546): TypeScript/Vite build passed; Playwright suite was still running at checkpoint.
- Supplement 29 records the evidence and explicitly leaves final CI conclusion open; documentation commit: `1d47bf23f95550471fa9e81e716736f5a6f083e9`.
- Do not claim full CI green until both workflows finish. Foreign actual-record-ID isolation and restricted `school_runtime` tests remain pending.


## 2026-12-11 — Foreign-record isolation fixture schema gate (Batch 33)

- Rechecked V4/V13/V17/V26/V28/V57/V60/V105 source. A valid second-school fixture can be built entirely inside a rollback-scoped integration transaction; V13 provisions the foreign school's system roles automatically.
- Fixture requires two foreign teaching users/profiles, one AY/class/section/subject, two periods, matching assignments and two timetable entries. The foreign substitution and uncovered decision must use separate lesson periods to avoid V60/V105 same-lesson/date conflicts.
- Next assertions use actual generated foreign record IDs: home list exclusion, cancel/replace foreign substitution rejection, uncovered list exclusion, foreign timetable ID mark rejection, and foreign timetable ID candidate lookup not-found.
- Do not substitute fabricated IDs or wrong-school-parameter tests for record-level tenant isolation.
- Supplement 29 Batch 33 documents exact source prerequisites and test assertions. Implementation and PostgreSQL execution remain pending.
- Current PR CI for previous head `79fbf6fd3cbd7aa6a82b0ab58e23891a9833e918`: frontend build complete/pass with Playwright still running; backend migrations complete with Go/PostgreSQL tests running and vet pending. A documentation-only commit now follows, so final CI for the new head must be checked separately.


## 2026-12-11 — Actual foreign-record tenant isolation test added (Batch 34)

- Added `TestStaffSubstitutionRejectsActualForeignSchoolRecordsPostgresIntegration` in `backend/internal/repository/staff_substitution_tenant_isolation_integration_test.go`.
- The rollback-scoped fixture creates a real second school, two foreign teaching users/profiles, a foreign School Admin, valid academic/assignment/timetable records, one real foreign substitution ID and one real foreign uncovered-decision ID.
- Assertions cover home-list exclusion, cancel/replace rejection by actual foreign substitution ID, uncovered-list exclusion, foreign timetable ID mark rejection, and foreign timetable ID candidate lookup not-found.
- Source review corrected the fixture to use a foreign School Admin as the teacher-assignment actor, as required by V17.
- Supplement 29 Batch 34 documents exact scope and test status. Source is added; Go compilation/formatting and PostgreSQL execution remain pending CI. This does not prove restricted `school_runtime` privileges.


## 2026-12-11 — Home actor fixture hardening (Batch 35)

- Review of `newPostgresIntegrationRepository` confirmed it creates a user/principal but no `staff_profiles` row.
- Added a same-school active staff profile for the home test actor before assigning the School Admin role, ensuring the repository authorization path can proceed to tenant-scope assertions.
- Supplement 29 records the finding and correction. Latest CI for the corrected source is pending; do not treat earlier CI for the prior source revision as proof of this correction.


## 2026-12-11 — CI role-assignment fixture correction (Batch 35)

- Backend CI run `48712441860` executed the new tenant-isolation integration test and failed during fixture setup because a Platform Admin attempted to assign routine Teacher roles; V24 correctly requires a same-school School Admin for routine staff-role assignments.
- Corrected fixture: Platform Admin with `platform.school_admins.create` assigns the foreign School Admin role; that foreign School Admin assigns Teacher roles to the two foreign teaching principals.
- Corrected the Platform Admin lookup to require the exact permission and aligned the bootstrap skip reason.
- This is a fixture-only correction. Latest corrected test still awaits fresh CI execution. Earlier frontend Playwright run was cancelled after its production build passed.


## 2026-12-11 — Staff Substitution tenant-isolation fixture correction (Batch 36)

- Inspected backend CI run [48713034798](https://github.com/TheSumitNain/school-management-system/actions/runs/48713034798) for PR head `abcf184bbe3a335cdd9ba6684ab7f1e27b758dc3`. The only failing Go test was `TestStaffSubstitutionRejectsActualForeignSchoolRecordsPostgresIntegration`; it failed while creating a foreign timetable entry with SQLSTATE PZ002, “school timezone is not configured.”
- Root cause: the newly inserted foreign school has a null timezone. V96 date-sensitive trigger logic correctly fails closed; the integration calendar context only represents the home school and does not configure the foreign tenant.
- Batch 36 correction: explicitly set the foreign fixture school's timezone to `Asia/Kolkata` inside the rollback-scoped transaction before creating foreign assignments/timetable entries. No migration, permanent grant, production/shared DB, or runtime application behavior changed.
- Evidence and validation boundary are recorded in Supplement 29, Batch 36. Fresh backend CI is required; foreign-record isolation remains unverified until the corrected test passes. `go vet` was skipped in the failed workflow.
- Next: inspect fresh CI, then proceed to isolated restricted-runtime role validation without repeating completed migration/trigger inventories or adding unapproved grants.


## 2026-12-11 — Staff Substitution privilege semantics checkpoint (Batch 37)

- Added Supplement 29 Batch 37: distinguish trigger creation-time EXECUTE checks from runtime trigger firing; document invoker-context trigger side effects, row-lock ACL requirements, independent sequence privileges, object ownership, memberships and default privileges.
- Runtime role acceptance checklist now requires actual DML under a restricted login against a disposable migrated cluster; catalog privilege output alone is not sufficient. Explicit negative cases include audit/uncovered history mutation, DDL, ownership changes, trigger disabling, cross-tenant IDs and SET ROLE/inherited owner powers.
- No grants, roles, migrations, production/shared DB or application behavior changed. Do not treat trigger-function EXECUTE ACL=false by itself as a runtime failure; installed trigger firing is distinct from a direct function call.
- Fresh CI for head 096ceaa326118656501c6fbd22ba50b5c5a301d9 was in progress at checkpoint (backend run 48713763202; frontend run 48713763383). Follow up for final results before advancing tenant-isolation or Playwright acceptance state.


## 2026-12-11 — Staff Substitution trigger lock-target inventory (Batch 38)

- Re-read the actual V60, V105, V106 and V107 trigger SQL and documented each explicit row-lock target in Supplement 29.
- Explicit locks: timetable_entries (V60/V105 FOR UPDATE); staff_profiles (V60 FOR UPDATE and V106 FOR SHARE); users (V60 FOR UPDATE OF sp,u); teacher_subject_assignments (V60 FOR UPDATE); staff_leave_requests (V107 FOR SHARE).
- Added separate plain-SELECT dependencies and V105 audit_events INSERT / uncovered-period UPDATE side effects. The runtime test must include an existing open uncovered row to exercise the automatic UPDATE trigger path.
- This is source-level inventory only. Effective ACLs, column-level minimum grants, sequence/FK/trigger-chain behavior and restricted-role execution remain unverified. No grants, roles, migrations or database changes.
- Supplement 29 Batch 38 commit: aa0fa4aa0855c55da7e3f0a5c2a99d56ef9dc050.


## 2026-12-11 — Staff Substitution runtime identity boundary (Batch 39)

- Verified backend CI run [48714118361](https://github.com/TheSumitNain/school-management-system/actions/runs/48714118361) on head afa5beb: ephemeral PostgreSQL 18 migration, full Go/PostgreSQL integration tests and go vet all passed. This includes the corrected actual-foreign-record tenant-isolation integration test.
- Inspected the workflow environment and job: migrations and integration tests connect as DB_USER=postgres. The CI pass is not least-privilege runtime-role evidence.
- The read-only audit script's school_runtime example is an input placeholder, not role provisioning. The checked workflow does not create a distinct runtime login or establish an owner/migrator/runtime identity model.
- Recorded audit-script gaps for database ACLs, column-level ACLs, schema ownership and transitive membership/SET ROLE reachability in Supplement 29 Batch 39.
- No roles, grants, migrations, application code, or databases were changed. Restricted-role execution remains pending; do not claim runtime least-privilege acceptance.


## 2026-12-11 — Staff Substitution audit-script expansion (Batch 40)

- Extended backend/scripts/audit_runtime_db_privileges.sql with read-only database CONNECT/CREATE/TEMP and owner reporting, per-column effective ACLs, schema ownership, and recursive role-membership / SET ROLE path reporting.
- The script remains non-mutating and requires an existing role supplied by the operator; it does not provision school_runtime or grant privileges.
- PostgreSQL 18 execution/syntax validation is still pending. Do not treat source addition as a successful audit run or restricted-role acceptance.
- No role, grant, migration, application runtime code or database was changed.
- Supplement 29 records the exact additions and verification boundary.


## 2026-12-11 — CI execution gate for runtime privilege audit (Batch 41)

- Added a backend CI step to execute backend/scripts/audit_runtime_db_privileges.sql against the ephemeral PostgreSQL 18 service after migrations.
- The step uses the existing postgres CI identity strictly to validate SQL/catalog compatibility; it is not restricted-runtime testing and does not prove least-privilege acceptance.
- Commit: 49157094f500f9053d3892eba49f2f15b14953a1. Fresh backend CI result is pending.
- Backend CI on prior head 4db7500 passed migrations, Go/PostgreSQL tests and go vet. Frontend build passed; full Playwright remained in progress at last check.
- No role, grant, migration or persistent database changed.


## 2026-12-11 — Restricted-role harness prerequisites (Batch 42)

- Inspected the shared PostgreSQL integration helper and Staff Substitution integration suites. The helper enforces DB_NAME=school_management_test but provisions fixtures and runs repository calls through one DB_USER/DB_PASSWORD pool.
- Existing Staff Substitution tests already cover tenant isolation, trigger paths, concurrency and audit rollback; reuse them rather than duplicating fixtures.
- Recorded the required two-pool architecture in Supplement 29: privileged setup/assertion pool plus separately provisioned non-superuser runtime pool. Verify current_user/session_user on the runtime connection.
- No runtime role model is defined by the inspected helper/workflow. No role or grants were created; do not guess a production grant matrix.
- Batch 41 audit SQL execution step passed in the current PostgreSQL 18 CI run; full backend tests and vet are still running at last check.
- No application code, test helper, migration or database changed.


## 2026-12-11 — Migration owner-role mechanism discovery (Batch 43)

- Found existing DB_MIGRATION_ROLE support in backend/cmd/migrate/main.go: migration connects as DB_USER and uses PostgreSQL startup role options to assume the migration owner role.
- Found an opt-in end-to-end PostgreSQL test in backend/cmd/migrate/main_test.go. It verifies current_user/session_user separation and ownership of a probe table plus migration versions table; it is gated by RUN_MIGRATION_ROLE_INTEGRATION_TESTS=1 and is not currently run by CI.
- V4 explicitly requires audit_events ownership to remain separate from the application runtime role. V13/V60 also define SECURITY DEFINER trigger functions with PUBLIC EXECUTE revoked.
- This establishes an existing owner-role mechanism, but not its deployment adoption, runtime membership/grants, or least-privilege repository execution. Backend CI still migrates and tests as postgres.
- Recorded the corrected finding and next CI-only validation step in Supplement 29. No production role, grant, migration, application code, or persistent database changed.


## 2026-12-11 — CI migration owner-role exercise (Batch 44)

- Backend CI now provisions a disposable NOLOGIN school_owner role, executes the existing migration login/owner separation integration test, and applies all migrations with DB_MIGRATION_ROLE=school_owner.
- Corrected privilege grants: CREATE on database, USAGE/CREATE on public schema, and TEMP on database. TEMP is not a schema privilege.
- Initial workflow attempt was superseded before reaching role setup; corrected commit b48b8d41a33e1f184497f2efec73583f11a629d0. Backend CI run 48715811957 is pending/queued at note time.
- No persistent database or production role/grant changed. Runtime-role repository tests remain pending.


## 2026-12-11 — Migration-owner CI passed; protected-object assertions added (Batch 45)

- Backend CI run 48715811957 passed: disposable owner provisioning, migration role end-to-end test, all migrations under school_owner, read-only privilege audit SQL, full Go/PostgreSQL integration suite, and go vet.
- Added backend/scripts/assert_migration_object_ownership.sql to assert NOLOGIN/non-superuser owner identity, ownership of audit_events and Staff Substitution tables, and owner/SECURITY DEFINER attributes of selected migration functions.
- Added a CI step to execute the new assertion after migrations. This new step is awaiting its own CI run and must not yet be marked PASS.
- The integration suite still uses postgres as the runtime/test login; restricted runtime-role operation tests are not yet implemented. No persistent DB roles/grants changed.


## 2026-12-11 — Protected-object ownership assertion CI passed (Batch 45)

- Backend push CI run 48716135425 passed all steps, including the new read-only object ownership assertion, full Go/PostgreSQL integration suite, and go vet.
- The assertion verified school_owner is NOLOGIN/non-superuser; owns audit_events and both Staff Substitution tables; and owns the selected V4/V13/V60/V105/V106/V107 functions with expected SECURITY DEFINER flags.
- Important limitation: CI still authenticates migrations as postgres superuser before SET ROLE school_owner. Next gate is a non-superuser school_migrator login with explicit SET ROLE membership.
- Frontend PR run 48716194153 has build and Chromium installation passed; Playwright remains in progress at note time.


## 2026-12-11 — Non-superuser migration login CI gate added (Batch 46)

- Replaced postgres-superuser migration authentication in CI with a disposable school_migrator LOGIN NOINHERIT NOSUPERUSER NOCREATEDB NOCREATEROLE role.
- Granted database CONNECT and membership in school_owner. The existing migration end-to-end test now verifies session_user=school_migrator and current_user=school_owner; full migrations use the same identity.
- Extended protected-object assertions to validate migrator attributes and membership SET/INHERIT flags.
- Bootstrap postgres remains for ephemeral role provisioning and read-only catalog assertions only.
- CI for the new gate is pending. This still does not implement or prove the API runtime role's least-privilege permissions. No persistent database changed.


## 2026-12-11 — API runtime identity boundary (Batch 47)

- Confirmed the API uses `DB_USER` / `DB_PASSWORD` directly through `database.Connect`; it does not apply `DB_MIGRATION_ROLE`.
- The migration CLI separately uses `DB_USER` as the authenticating migrator login and optionally assumes `DB_MIGRATION_ROLE` as the NOLOGIN object owner. Use process-specific environment/secret sets; do not add a redundant `DB_RUNTIME_USER` setting.
- Confirmed the shared PostgreSQL integration fixture creates fixtures and runs operations through one pool, so changing the entire suite to a restricted login would incorrectly require fixture/cleanup privileges from runtime.
- Defined the two-pool contract for a focused restricted-runtime test: privileged setup/assertion pool, isolated runtime pool, explicit `session_user` / `current_user` assertions, trigger-path operations, and negative DDL/audit mutation/SET ROLE checks.
- Added [Staff Substitution API Runtime Identity Supplement 30](../product/STAFF-SUBSTITUTION-API-RUNTIME-IDENTITY-SUPPLEMENT-30.md).
- No application code, migration, role, grant, production setting, or persistent database changed. The least-privilege grant matrix and runtime execution proof remain pending.


## 2026-12-11 — Batch 46 CI result and frontend rerun

- Backend push CI run [48716514988](https://github.com/TheSumitNain/school-management-system/actions/runs/48716514988) completed **PASS**: disposable non-superuser migrator login, migration-owner separation, all migrations, read-only privilege audit SQL, protected-object ownership assertions, full Go/PostgreSQL integration suite, and `go vet`.
- Frontend run [48716563084](https://github.com/TheSumitNain/school-management-system/actions/runs/48716563084) completed with production build and Chromium installation passed, but the Playwright step was **cancelled**. It is not a frontend acceptance pass.
- A second attempt was explicitly queued for the cancelled frontend job; inspect its final result before claiming Playwright acceptance.
- Batch 47 added the API runtime identity boundary in Supplement 30 and this status record. Documentation-only updates do not change the backend code checkpoint.
- PR #8 remains Draft and unmerged. Restricted API runtime-role operations and the approved minimum grant matrix remain pending.


## 2026-12-11 — Restricted API runtime role boundary test (Batch 48)

- Added an opt-in PostgreSQL integration test that connects independently as `school_runtime`, while existing integration fixture setup remains on the privileged CI identity.
- CI provisions disposable `school_runtime` with LOGIN, NOSUPERUSER, NOCREATEDB, NOCREATEROLE, database CONNECT and schema USAGE only; no table grants or migration-owner membership.
- The restricted connection asserts `session_user/current_user`, role flags, database/schema CREATE denial, no public object ownership, no MEMBER/SET path to `school_owner`, and denial of audit UPDATE/DELETE/TRUNCATE, schema CREATE and SET ROLE to owner.
- Added [Restricted Runtime Role Supplement 31](../product/STAFF-SUBSTITUTION-RESTRICTED-RUNTIME-ROLE-SUPPLEMENT-31.md).
- Backend CI for code commit `c663d1370239bff35c6e5c8bdd9b7ab1a4663527` is in progress. Do not mark the test passed until the full Go/PostgreSQL suite and vet finish.
- This is negative privilege-boundary proof only. Successful Staff Substitution operations, trigger execution under runtime identity, and the complete minimum grant matrix remain pending. No production/persistent database changed.


## 2026-12-11 — Restricted runtime privilege audit identity correction (Batch 49)

- Reviewed Batch 48's runtime-role test and identified an important interpretation boundary: `school_runtime` currently has only database CONNECT and public schema USAGE, so audit UPDATE/DELETE/TRUNCATE denial proves a deny-all baseline, not append-only behavior after legitimate API write grants are introduced.
- Changed backend CI to execute the read-only `audit_runtime_db_privileges.sql` inventory by authenticating as `school_runtime`, rather than passing the bootstrap `postgres` login as the runtime role argument. The report now observes effective privileges from the restricted identity and validates catalog visibility under that login.
- The full Go/PostgreSQL integration suite continues to use the privileged fixture identity; the focused restricted-runtime test continues to use its own connection. No broad DB_USER swap, production setting, permanent grant, role, migration, or persistent database change.
- Added [Staff Substitution Runtime Audit Identity Correction — Supplement 32](../product/STAFF-SUBSTITUTION-RUNTIME-AUDIT-IDENTITY-SUPPLEMENT-32.md).
- Fresh backend CI is required for the workflow change. Positive V60/V105/V106/V107 runtime workflows, legitimate API grants, and audit immutability after those grants remain pending.


## 2026-12-11 — Runtime grant dependency analysis (Batch 50)

- Derived candidate runtime object dependencies from `staff_substitution_repository.go`, `academic_repository.go`, `principal_authorization_repository.go`, `timetable_repository.go`, and V60 migration SQL.
- Confirmed the runtime path includes live RBAC reads (principals/users/schools, roles and permission/delegation/override relations), feature writes to `staff_substitutions`, audit INSERT, and trigger-side row-lock/read dependencies across timetable, staff profile, users, teacher assignments, academic year, leave request, section/class/subject and period relations.
- Recorded V105 uncovered-period update and V106/V107 row-share dependencies as acceptance paths that must be proven under the runtime login. Candidate grant shape is explicitly not a grant script; no privileges have been granted.
- Added [Staff Substitution Runtime Grant Dependency Analysis — Supplement 33](../product/STAFF-SUBSTITUTION-RUNTIME-GRANT-DEPENDENCY-SUPPLEMENT-33.md).
- Batch 49 CI: restricted runtime login completed the privilege audit; full Go/PostgreSQL suite was still running at the latest poll and go vet remained pending. No pass claim until final run conclusion.


## 2026-12-11 — Batch 49 CI completion

- Backend workflow run [48718150003](https://github.com/TheSumitNain/school-management-system/actions/runs/48718150003) completed successfully. The restricted-login runtime privilege inventory, migration-owner role setup, migration execution, protected-object ownership assertions, full Go/PostgreSQL integration suite, and `go vet` all passed.
- This confirms the read-only inventory works when authenticated as `school_runtime`; it does not yet prove successful feature DML or the final minimum API grant matrix. Those remain open and are documented in Supplement 33.


## 2026-12-11 — Restricted runtime two-pool harness contract (Batch 51)

- Inspected the current runtime boundary integration test: it proves login/ownership/schema/owner-role denials only; it does not perform successful Staff Substitution DML.
- Confirmed the existing `newPostgresIntegrationRepository` helper wires fixture setup and repository operations to one privileged pool, so it cannot be reused directly as runtime acceptance proof.
- Specified the required two-pool harness: privileged setup/assertion pool for fixtures/grant provisioning/assertions/cleanup; dedicated `school_runtime` pool used exclusively by `NewAcademicRepository(runtimePool)` for list/create/cancel/replace and trigger workflows. Live RBAC authorization must execute normally under runtime identity.
- Added [Staff Substitution Restricted Runtime Test Harness Design — Supplement 34](../product/STAFF-SUBSTITUTION-RESTRICTED-RUNTIME-HARNESS-SUPPLEMENT-34.md).
- No grants, migrations, production settings, or persistent DB changes were made. Successful runtime DML remains pending.


## 2026-12-11 — Restricted runtime list-path test scaffold (Batch 52)

- Added an opt-in two-pool integration test. The privileged pool creates the school/user/role fixture; a distinct `school_runtime` pgxpool is passed to `NewAcademicRepository` for `ListStaffSubstitutions` and its live RBAC authorization queries.
- The test asserts `session_user=current_user` equals the dedicated runtime login. Fixture role seeding is privileged and isolated; no runtime operation uses trigger bypass or elevated identity.
- The test is deliberately gated by `STAFF_SUBSTITUTION_RUNTIME_LIST_TEST=1`. The current CI workflow still provisions only CONNECT and schema USAGE; the relation-level SELECT grant update was blocked and was not applied. Therefore the positive list test has not run and is not claimed as passing.
- Added [Restricted Runtime List-Path Test — Supplement 35](../product/STAFF-SUBSTITUTION-RUNTIME-LIST-TEST-SUPPLEMENT-35.md). No production or persistent database changes were made.


## 2026-12-11 — Disposable runtime list grants and automatic test execution (Batch 53)

- The restricted runtime list test now provisions only the required SELECT relation grants through its privileged fixture pool, after confirming the runtime login is exactly `school_runtime`. The existing fixture helper enforces `school_management_test` before any fixture creation.
- The test no longer requires a separate opt-in flag; the backend CI step already supplies runtime credentials, so the positive list test runs automatically with the PostgreSQL integration suite.
- No write/sequence/schema-create/database-create/ownership/migration-owner privileges are granted. The actual list repository call continues to use a separate `school_runtime` pgxpool.
- Added [Restricted Runtime List Test — Disposable Grant Execution (Supplement 36)](../product/STAFF-SUBSTITUTION-RUNTIME-LIST-GRANT-SUPPLEMENT-36.md). CI completion is pending; no pass claimed yet.


## 2026-12-11 — Restricted runtime list CI pass and tenant-denial assertion (Batches 53–54)

- Batch 53 backend CI run `48719010544` completed successfully: migration role setup/separation, migrations, restricted runtime privilege audit, protected ownership assertions, full PostgreSQL-backed Go tests, and `go vet ./...` all passed. The opt-in runtime list test ran automatically using the disposable `school_runtime` credentials.
- Batch 54 extends the same runtime list test: a principal from the fixture school must receive `ErrStaffSubstitutionAccessDenied` when attempting to list against a second disposable tenant. The new assertion is committed and awaits CI validation.
- Added [Restricted Runtime Tenant-Isolation Check (Supplement 37)](../product/STAFF-SUBSTITUTION-RUNTIME-TENANT-ISOLATION-SUPPLEMENT-37.md).
- This proves only authorized empty-list access in Batch 53; Batch 54 tests tenant authorization denial. Non-empty tenant row isolation, runtime writes, audit INSERT/immutability, trigger dependencies, and permission revocation remain unproven.


## 2026-12-11 — Audit INSERT baseline denial added (Batch 55)

- Added a negative assertion that the current SELECT-only `school_runtime` baseline cannot INSERT into `audit_events` (expects SQLSTATE `42501`). Existing UPDATE/DELETE/TRUNCATE denial checks remain.
- This is intentionally a baseline restriction; later positive workflow tests must grant only the required INSERT capability and then prove UPDATE/DELETE/TRUNCATE remain denied.
- Added [Runtime Audit Insert Baseline Denial (Supplement 38)](../product/STAFF-SUBSTITUTION-RUNTIME-AUDIT-INSERT-BASELINE-SUPPLEMENT-38.md). CI validation pending.


## 2026-12-11 — Non-empty restricted runtime list test added (Batch 56)

- Added a separate two-pool PostgreSQL integration test that seeds a real, V60-trigger-validated substitution using the privileged setup pool and verifies exactly that row is returned through the `school_runtime` pool.
- The runtime login receives only the existing SELECT surface. No runtime write grants were added.
- Backend CI run `48720937003` passed the corrected non-empty runtime list integration test, full Go/PostgreSQL suite, migration-owner checks, privilege audit, ownership assertions, and `go vet ./...`. It does not prove create/cancel/replace or audit INSERT.
- Details: [Non-empty Restricted Runtime List Proof (Supplement 39)](../product/STAFF-SUBSTITUTION-RUNTIME-NONEMPTY-LIST-SUPPLEMENT-39.md).

## 2026-12-11 — Runtime non-empty list CI correction (Batch 56)

- Backend run [48720166107](https://github.com/TheSumitNain/school-management-system/actions/runs/48720166107) passed database provisioning, migration-owner separation, migrations, restricted-runtime privilege audit, and protected-object ownership assertions, but the Go test step failed at compile time because the runtime integration test import block contained literal backslash characters. This was a source syntax error; PostgreSQL runtime behavior was not reached, and `go vet` was skipped.
- Corrected the import block in commit `406f2c5aee1a40169fcce7100f4113c7c5ace9c3`. No test logic, grant, migration, or database setting changed.
- Added [Runtime Non-Empty List CI Correction — Supplement 40](../product/STAFF-SUBSTITUTION-RUNTIME-NONEMPTY-LIST-CI-CORRECTION-SUPPLEMENT-40.md).
- Fresh backend CI validation is required. Batch 56 remains pending until the corrected full Go/PostgreSQL suite and `go vet` pass; no production/persistent database was changed.

## 2026-12-11 — Second runtime import syntax correction (Batch 56)

- Backend run [48720780807](https://github.com/TheSumitNain/school-management-system/actions/runs/48720780807) again passed database setup, migration-owner separation, migration application, restricted-runtime audit, and object-ownership assertions. Go compilation then identified a second import-block syntax issue: a trailing comma after the `errors` import path. `go vet` was skipped because tests did not compile.
- Removed the invalid comma in commit `17d61d31eecc61cff8de94a8565b1e4fe478e33d`. No runtime behavior, grant, migration, or database setting changed.
- Added [Second Runtime Import Correction — Supplement 41](../product/STAFF-SUBSTITUTION-RUNTIME-NONEMPTY-LIST-CI-CORRECTION-SUPPLEMENT-41.md).
- Batch 56 remains pending fresh CI validation; do not count either failed compile run as a runtime list test result.

## 2026-12-11 — Runtime create dependency inventory (Batch 57)

- Traced `CreateStaffSubstitution` direct SQL and reviewed V103, V105, V106, and V107 trigger definitions. Recorded direct authorization/timezone/timetable/substitution/audit operations and trigger-side reads, row locks, uncovered-period update, and audit writes.
- Confirmed V103 uses a narrowly scoped SECURITY DEFINER timezone-lock helper with PUBLIC EXECUTE revoked and conditional EXECUTE grant to `school_runtime`; direct `schools` UPDATE is not required by that helper.
- Identified that V105's automatic open-uncovered resolution requires limited UPDATE on `staff_substitution_uncovered_periods`; V106/V107 row locks may require narrowly scoped UPDATE privileges in addition to SELECT. Exact column grants remain unapproved pending actual restricted-role tests.
- The original V60 trigger body still needs complete inventory before the create grant matrix is final. No grants were added.
- Added [Runtime Create Dependency Analysis — Supplement 42](../product/STAFF-SUBSTITUTION-RUNTIME-CREATE-DEPENDENCY-ANALYSIS-SUPPLEMENT-42.md).
- Batch 56 later closed successfully in backend CI run `48720937003` as recorded in the closure entry above. No runtime write grants or production/persistent database changes were made.


## 2026-12-11 — Complete substitution create trigger inventory (Batch 58)

- Completed source-level inspection of the original V60 INSERT guard and the V105/V106/V107 trigger bodies. The full relation/lock/write chain is recorded in [Runtime Create Trigger Inventory — Supplement 43](../product/STAFF-SUBSTITUTION-RUNTIME-CREATE-TRIGGER-INVENTORY-SUPPLEMENT-43.md).
- V60 row-locks `timetable_entries`, `staff_profiles`, `users`, and `teacher_subject_assignments`; V105 also row-locks `timetable_entries`; V106 row-locks `staff_profiles`; V107 row-locks linked `staff_leave_requests`.
- V105's AFTER INSERT resolver updates only `status`, `resolved_by_principal_id`, `resolved_at`, and `resolved_substitution_id` on a matching open uncovered-period declaration; its audit trigger writes to `audit_events`.
- PostgreSQL row-locking SELECT requires UPDATE privilege on locked relations. Because a column-level UPDATE grant still permits direct mutation of that column, no lock-related UPDATE grants have been approved. The supplement records controlled SECURITY DEFINER options and required negative-DML/ownership tests.
- No runtime grants, migrations, or database objects changed. At the time this inventory was committed, corrected CI run `48720937003` was still executing; its later successful completion is recorded in the subsequent Batch 56 closure entry below.


## 2026-12-11 — SECURITY DEFINER boundary review for substitution create (Batch 59)

- Confirmed CreateStaffSubstitution attaches no implicit calendar: it requires an authenticated schooltime.Calendar already present in context, then locks the school timezone through V103's SECURITY DEFINER helper before reading the timetable entry.
- Reviewed the full trigger bodies: V60 validation locks timetable/staff/user/teacher-subject rows; V106 and V107 take additional FOR SHARE locks; V105's resolver performs a narrowly constrained open-to-resolved UPDATE and its audit trigger inserts the resolution audit.
- SECURITY DEFINER is technically viable for these trusted trigger functions because they are owned by the migration owner when migrations run under SET ROLE school_owner, and their bodies schema-qualify application relations and set search_path=pg_catalog,public. However, changing trigger functions to SECURITY DEFINER broadens the authority of every DML caller that can fire those triggers. The migration must therefore preserve immutable-transition checks, explicitly assert function ownership/security/search_path, and include negative direct-DML tests on all trigger target relations.
- A runtime Create test must attach a calendar using schooltime.NewCalendar + schooltime.WithCalendar; a context without the authenticated calendar must fail before SQL writes. No timezone should be inferred from DB or environment.
- No migration, grant, code, or database object changed in this batch. No UPDATE grant was given to school_runtime.
- Details: [Runtime Create Trigger Inventory — Supplement 43](../product/STAFF-SUBSTITUTION-RUNTIME-CREATE-TRIGGER-INVENTORY-SUPPLEMENT-43.md). The next implementation batch should first add the dedicated create test fixture with the authenticated calendar context, then introduce the narrowly scoped trigger-function privilege migration only after negative-DML acceptance cases are specified.


## 2026-12-11 — Restricted runtime create calendar gate (Batch 60)

- Added a separate-identity PostgreSQL integration test that calls the real `CreateStaffSubstitution` method as `school_runtime` without an authenticated school calendar and expects `ErrSchoolTimezoneNotConfigured`.
- The test grants only the RBAC SELECT relations required to reach the calendar gate. It does not grant runtime INSERT/UPDATE/DELETE or change any migration/database object.
- This is a fail-closed context proof only; it does not establish a successful create, trigger execution under runtime, or audit INSERT.
- Code commit: `d9a8c2db12eeab2a831bf9cdb0e7f02f6fb6f180`. Documentation: [Restricted Runtime Create Calendar Gate Test — Supplement 45](../product/STAFF-SUBSTITUTION-RUNTIME-CREATE-CALENDAR-GATE-SUPPLEMENT-45.md).
- Backend CI validation is pending; do not count this test as passed until the Go/PostgreSQL suite and `go vet ./...` complete successfully. No production or persistent DB was changed.


## 2026-12-13 — Timetable retry E2E selector correction

- Reviewed the latest completed Frontend CI diagnostic log for run [48995883332](https://github.com/TheSumitNain/school-management-system/actions/runs/48995883332). The two Timetable retry scenarios failed because `getByRole("alert")` matched both the timetable load-error region and the independent “My cover assignments” error region. The recovery assertion also incorrectly required every page alert to disappear.
- Updated `frontend/e2e/timetable-conflict-preview.spec.ts` to scope both retry tests to the page's `.timetable-state.error` region, including the post-retry disappearance assertion. This preserves the intended timetable retry check without conflating it with the separate cover-assignment alert.
- Code commit: `dca559df30a4eb157a8755b39471a8614b35770e`. **Validation pending:** the previous run did not include this correction; wait for the new Frontend CI run to execute before calling either scenario fixed. No local test result is claimed.
- The latest subsequent Frontend CI attempt [49115799265](https://github.com/TheSumitNain/school-management-system/actions/runs/49115799265) and its targeted retry were cancelled during checkout, before Playwright started. These are infrastructure/cancellation outcomes, not test failures.
- No Staff Substitution runtime code or passing substitution scenarios were changed. No database, migration, or production configuration was touched. PR #8 remains Draft.
## 2026-12-15 — Reverse assignment-end-first substitution race test added

- Added `TestTeacherAssignmentEndFirstRejectsQueuedSubstitutionPostgresIntegration` to cover the reverse V93 order complementary to the existing substitution-first test.
- The test uses real repository operations and PostgreSQL barriers: assignment-end owns the substitute assignment and waits on a linked entry; substitution owns its independent covered entry and waits on the assignment. After releasing the barrier, assignment-end commits the school-local effective-to date and timetable replacements; queued substitution must fail V88 without partial substitution history/audit.
- Assertions cover two replacement entries, one assignment-end audit, two entry-replacement audits, and zero substitution rows/audits for the covered entry. Fixture effective-to is parsed from the school's local date.
- Source audit correction and design/status updates are in [Timetable Concurrency Lock Audit](../product/TIMETABLE-CONCURRENCY-LOCK-AUDIT.md) sections 32–33 and [Timetable Versioning Schema Design](../product/TIMETABLE-VERSIONING-SCHEMA-DESIGN.md) sections 33–34.
- Code head: `4a64aebaadbecdb74e8023dc646cae5078e84cb9`. Backend CI [49454272969](https://github.com/TheSumitNain/school-management-system/actions/runs/49454272969) is running; do not count as passed until the full PostgreSQL integration suite and `go vet ./...` pass. Frontend unchanged.
- No local/persistent/production DB or deployment role was touched. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — V114 fixes post-lock substitute assignment eligibility

- The new reverse-order PostgreSQL test first failed: after assignment-end committed `effective_to=school_today`, a queued substitution for a future cover date still succeeded. This was a real stale-snapshot gap, not a false-positive deadlock.
- Root cause: V60 locked the matching assignment `FOR UPDATE` but checked only `revoked_at IS NULL`; V88's later trigger checked the date range against a potentially stale outer INSERT statement snapshot.
- Added additive migration V114, `000114_recheck_substitute_assignment_effective_date`, which puts the cover-date range directly into V60's locking SELECT. PostgreSQL rechecks that predicate on the updated row after lock wait. V92's staff/user `FOR SHARE` behavior is preserved. A down migration restores V92 behavior.
- Updated the reverse-order integration test to identify the V114 post-lock rejection. It asserts the queued substitution creates no history/audit while assignment-end and both timetable replacement audits commit.
- Initial backend CI at code head `4a64aeba` failed on this newly exposed case. New exact-head CI after V114 is required; do not mark this fix passed until PostgreSQL integration and `go vet` pass.
- No local/persistent/production database was touched. PR #8 remains OPEN + DRAFT. Timetable versioning DDL remains blocked on the broader cross-timing-set lock/interval design.

---

## 2026-12-15 — V114 security-boundary correction

- The first V114 CI attempt stopped at `scripts/assert_migration_object_ownership.sql`: replacing `validate_v60_staff_substitution()` had reset V108's SECURITY DEFINER attribute.
- Corrected V114 up and down migrations to explicitly preserve `school_owner` ownership, `SECURITY DEFINER`, and fixed `search_path = pg_catalog, public`. This keeps the restricted runtime from receiving direct protected-table UPDATE privileges.
- The earlier CI failure was an actual migration security-audit finding; it is not counted as passed. A new exact-head CI must pass protected-object ownership, full PostgreSQL integration (including the queued assignment-end-first race), and `go vet ./...`.
- No user database or production role was changed. PR #8 remains OPEN + DRAFT.

---

## 2026-12-15 — Existing timetable lock keys audited against versioning

- Backend CI for V114 exact code head `1bd24323cb3a456454c49a48ea3b058303e58a1a` passed: migration chain, restricted runtime ACL, protected-object ownership, full PostgreSQL integration suite and `go vet ./...` (run [49455207102](https://github.com/TheSumitNain/school-management-system/actions/runs/49455207102)). PR #8 remains OPEN + DRAFT.
- Source audit verified period save/reorder lock order: timezone row, academic-year period-set advisory key, linked entries in ID order, then period rows. Entry save lacks a canonical resource/day advisory lock; delete has no explicit such lock. V61 substitution and V72/V94 leave approval use teacher/weekday/period-ID keys. V26 teacher/section unique indexes are exact-period-ID based; room interval conflicts are not enforced.
- These keys do not protect clock-overlap conflicts across distinct period IDs in separate timing sets. A shared canonical teacher/section/normalized-room + ISO-weekday key must be adopted atomically by all timetable, substitution, leave, assignment lifecycle, staff lifecycle and publication writers.
- No partial lock migration or timetable versioning DDL was started. Next gate is a complete writer matrix + transaction/trigger lock-order proof, then adversarial PostgreSQL tests for distinct-period-ID overlapping intervals. Existing V114 remains independently verified.
- No user local DB or production DB was accessed.

---



## 2026-12-15 — Canonical resource lock writer matrix

- Completed a first writer-path matrix for timetable entry save/delete, period save/reorder, substitution create/replace/cancel, leave approval, teacher assignment end/replace, staff employment/login lifecycle, and publication/section override.
- Verified important current order differences: period mutations use year advisory → linked entry row locks → period rows; substitution uses covered entry row → teacher/weekday/period-ID advisory → assignment eligibility; leave approval uses staff advisory/request row then trigger-acquired period-ID slot locks; assignment-end uses assignment row → linked entries. Timetable entry save lacks explicit canonical old/new resource locks; delete has no explicit canonical resource/timezone prefix.
- The new canonical resource/day lock must be introduced at a transaction boundary before root-row locks, or via a fully proven alternative protocol. Updates need both old and new resource keys and post-lock dependency revalidation. Staff profile/login paths and cancellation remain to be fully mapped.
- No code or migration changed in this batch; no partial lock rollout. V114 exact-head backend CI passed at `1bd24323cb3a456454c49a48ea3b058303e58a1a` (run [49455207102](https://github.com/TheSumitNain/school-management-system/actions/runs/49455207102)).

---



## 2026-12-15 — Staff lifecycle lock paths narrowed

- Mapped staff profile update: school timezone lock → refresh-principal advisory → school/staff leave-timeline advisory → users/auth_principals row locks → staff_profiles upsert.
- Mapped leave creation/update: shared school/staff advisory before staff-profile SHARE or leave-request row mutation; V111 trigger later takes timezone and V94 period-ID slot locks.
- Mapped account disable: timezone → refresh-principal advisory → user/auth-principal row locks; V112 trigger rechecks school-local lifecycle date. Password change uses refresh-principal lock but does not modify employment dates.
- V106 substitution locks original/substitute staff_profiles FOR SHARE in principal order; V109/V110 protect active-cover employment-date and joining-date validity.
- These lock prefixes are now recorded in Concurrency Lock Audit section 38. They reinforce that the canonical resource/day protocol must be integrated into the full wait-for graph, not added to a single trigger. No DDL/code changed.

---


## 2026-12-15 — V115 direct-runtime guard test and current CI checkpoint

- **DONE:** diagnosed the V115 backend CI failure on `44e9b0002bbfe4164050b0fcb536f4c60e7ad944`. The test attempted a direct lifecycle UPDATE while the create-only runtime phase intentionally had no UPDATE grant; PostgreSQL returned `42501` before the trigger, so expecting `55000` was invalid.
- **DONE:** current branch code head `68df2ba8402586ef77a7774796a1b0a711464740` moves the negative direct UPDATE probe to the Replace privilege phase, where only the permitted lifecycle columns are UPDATE-granted; it now tests the V115 trigger boundary rather than the privilege boundary. The same change audits table- and column-level DML against authoritative schedule source relations.
- **RUNNING:** current exact-head Backend CI [49465598796](https://github.com/TheSumitNain/school-management-system/actions/runs/49465598796) is initializing disposable containers; Frontend CI [49465598778](https://github.com/TheSumitNain/school-management-system/actions/runs/49465598778) is at the production build step. Previous attempts were cancelled before backend tests / during frontend build. Inspect these current workflows only; do not duplicate them.
- **PENDING:** inspect both existing exact-head CI results; address only a confirmed failure. If backend passes, continue complete writer-prefix/direct-DML coverage, then add adversarial distinct-period-ID half-open interval conflict tests for teacher, section and normalized room, including adjacent intervals accepted.
- **BLOCKED:** timetable versioning/publication DDL until the complete lock acquisition strategy and cross-timing-set interval conflict behavior are proven. Production DB-role provisioning remains blocked pending deployment-owner provisioning evidence and review.
- Persistent `school_management`, local databases, roles, grants, secrets and production settings remain untouched. PR #8 remains OPEN + DRAFT.

 
## 2026-12-15 — Expanded schedule writer-prefix matrix

- **DONE (code):** commit `ba008905df9139e80286195b069fb2055e702a6e` adds five more real repository operations to `TestScheduleMutexRepositoryWriterPrefixesPostgresIntegration`: period reorder, assignment create, assignment end, leave create and leave cancellation. Matrix now covers 17 writers including timetable, assignment, substitution, leave, staff profile and account lifecycle.
- **RUNNING:** Backend CI [49465788430](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788430) has passed disposable migrations, runtime ACL audit and protected-object ownership; PostgreSQL integration tests are running and `go vet` is pending. Frontend CI [49465788439](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788439) has passed TypeScript/Vite build; four Playwright shards are running.
- **PENDING:** inspect these exact-head workflows only. After green, implement distinct-period-ID half-open interval conflict tests across timing sets (teacher, section, normalized room; adjacent intervals accepted).
- **BLOCKED:** timetable versioning/publication DDL until complete writer-prefix/runtime DML and interval-conflict proof. Production DB-role provisioning still requires deployment-owner evidence and review.
- No local/persistent `school_management` database, role, grant, migration or production setting was touched. PR #8 remains OPEN + DRAFT.

 
## 2026-12-15 — Expanded writer-prefix matrix validated

- **DONE:** 17 repository writer prefixes are covered by `TestScheduleMutexRepositoryWriterPrefixesPostgresIntegration` on code head `ba008905df9139e80286195b069fb2055e702a6e`.
- **Backend PASS:** [49465788430](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788430) — full disposable migration/owner-runtime audit, Go/PostgreSQL integration suite and `go vet` succeeded.
- **Frontend PASS:** [49465788439](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788439) — TypeScript/Vite production build and Playwright shards 1–4 succeeded.
- Subsequent commits update only the existing project/product status documents; tested application and test sources are unchanged.
- **PENDING:** audit remaining effective runtime DML writer routes and classify every schedule-affecting writer. Then define timing-set/version schema and interval conflict matrix. **Cross-timing-set interval tests are currently BLOCKED** because V26 supports one timetable period set per school/academic year and enforces non-overlapping period times within it; separate timing sets do not yet exist.
- **BLOCKED:** timetable versioning/publication DDL until remaining writer/runtime trust-boundary review is accepted. Production DB-role provisioning still requires deployment-owner evidence and review.
- No local/persistent `school_management` database, role, grant, migration or production setting was touched. PR #8 remains OPEN + DRAFT.

 
## 2026-12-15 — Restricted runtime schedule-source DML audit expanded

- **DONE (test change):** commit `e26c36ee75aa842e63184c6bc9f2cb595c93d80f` adds `academic_years`, `classes`, `sections`, `subjects` and `timetable_periods` to the restricted `school_runtime` table/column DML audit. It checks table INSERT/UPDATE/DELETE/TRUNCATE and column INSERT/UPDATE. Workflow tables keep their separate narrow-grant assertions.
- **RUNNING:** exact-head Backend push CI [49466456639](https://github.com/TheSumitNain/school-management-system/actions/runs/49466456639) is initializing disposable containers. PR Backend [49466465087](https://github.com/TheSumitNain/school-management-system/actions/runs/49466465087) and Frontend [49466465086](https://github.com/TheSumitNain/school-management-system/actions/runs/49466465086) are queued/pending. Prior 17-writer matrix Backend/Frontend runs [49465788430](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788430) and [49465788439](https://github.com/TheSumitNain/school-management-system/actions/runs/49465788439) both passed; this latest commit changes only backend integration-test audit coverage.
- **PENDING:** inspect exact-head CI and continue source inventory for any remaining schedule-affecting direct DML routes.
- **BLOCKED:** cross-timing-set interval tests and timetable versioning DDL until a timing-set/version schema is designed; production DB-role provisioning remains blocked on deployment-owner evidence.
- No persistent/local `school_management` database, role, grant or migration was touched. PR #8 remains OPEN + DRAFT.

 
## 2026-12-15 — Class in-charge writers added to mutex protocol

- **DONE (code):** found class in-charge create/revoke/replace/end repository methods missing the shared schedule mutex. Added it after the timezone row lock and before assignment root-row locks/writes in commit `8ed1d2cc72112a719cd817ebab9bf0a73445d4b4`.
- **DONE (test code):** added four missing-target class in-charge probes to the writer-prefix barrier matrix; matrix now covers 21 writer entry points.
- **RUNNING:** Backend CI [49467132827](https://github.com/TheSumitNain/school-management-system/actions/runs/49467132827) has passed disposable migration/owner-runtime checks and the full Go/PostgreSQL integration step; `go vet` is running. Frontend production build has passed; all four Playwright shards are running in [49467132945](https://github.com/TheSumitNain/school-management-system/actions/runs/49467132945). Reuse these exact-head workflows.
- Previous source-DML audit expansion passed Backend [49466456639](https://github.com/TheSumitNain/school-management-system/actions/runs/49466456639) and [49466465087](https://github.com/TheSumitNain/school-management-system/actions/runs/49466465087), plus Frontend [49466465086](https://github.com/TheSumitNain/school-management-system/actions/runs/49466465086).
- **PENDING:** inspect current exact-head CI; then continue writer-source inventory and runtime boundary review. Cross-timing-set interval tests remain blocked by absent timing-set/version schema.
- No local/persistent `school_management` DB, migration, role or grant changed. PR #8 remains OPEN + DRAFT.

## 2026-12-15 — V122 timing-set/weekday configuration API and UI integration

- **DONE (migration):** V122 adds secured SECURITY DEFINER list/create timing-set and weekday-state functions. It enforces same-school/year/version draft ownership, weekday-mask scope, and that only a working weekday references a timing set from that same version. Runtime receives EXECUTE only; direct timing-set/weekday table DML remains denied. V122 migration and negative/positive SQL integration probes passed Backend CI [49512377466](https://github.com/TheSumitNain/school-management-system/actions/runs/49512377466).
- **DONE (application code):** added typed repository methods for listing timing sets and the seven-day calendar, creating a timing set, and updating a weekday. Mutations acquire the existing timezone-row lock then common schedule mutex and call only the narrow V122 functions. Added service methods, authenticated handlers/routes, and typed frontend API operations.
- **DONE (UI code):** Timetable version manager now lets an admin select a draft, create timing sets, review all seven weekdays, set in-scope days to needs-review/working/non-working, and map working days to a timing set. Out-of-scope days are read-only. Published versions are read-only in this editor.
- **RUNNING:** exact-head Backend CI [49513945939](https://github.com/TheSumitNain/school-management-system/actions/runs/49513945939) is provisioning its disposable PostgreSQL environment. Frontend CI [49513923703](https://github.com/TheSumitNain/school-management-system/actions/runs/49513923703) was queued for the UI change; inspect its existing result rather than starting a duplicate.
- **PENDING:** fix only any confirmed exact-head CI failure; then add update/rename/reorder timing-set support and prevent version publication until every in-scope weekday is resolved. Period catalogue selection and versioned entry allocation into the selected timing set remain the next UI/data slice.
- No local or persistent school_management database, role, grant, migration or production setting was touched. PR #8 remains OPEN + DRAFT.


## 2026-12-15 — V123 timing-set rename and ordering lifecycle

- **DONE (implementation):** added V123 `update_timetable_timing_set`, a narrow SECURITY DEFINER operation that changes a timing set's trimmed 1–80 character name and positive display order only when it belongs to the requested same-school/academic-year draft version. It verifies the common schedule mutex, locks the draft version and timing-set row, writes an audit event, and grants `school_runtime` EXECUTE without direct table UPDATE.
- **DONE (application wiring):** added repository/service/handler/PATCH route and typed frontend API operation. The draft editor now allows inline timing-set name/order edits and saves them through the secured operation; published versions remain read-only.
- **DONE (test source):** extended the existing V122 configuration PostgreSQL integration test with positive rename/reorder and invalid metadata rejection. The test runs in the disposable CI PostgreSQL environment only.
- **DONE (CI verified):** exact-head Backend CI [49519595044](https://github.com/TheSumitNain/school-management-system/actions/runs/49519595044) passed Go tests, PostgreSQL integration and vet. Frontend CI [49519595020](https://github.com/TheSumitNain/school-management-system/actions/runs/49519595020) passed TypeScript/Vite production build and all four Playwright acceptance shards. Reuse the workflows triggered by this commit; do not start duplicate runs.
- **PENDING:** publish-readiness enforcement (all in-scope weekdays resolved; working days mapped to valid timing sets), then version-owned period catalogue and versioned timetable allocations.
- No local or persistent `school_management` database, role, grant, or migration was changed. Staff Substitution remains development DONE; integrated manual testing stays pending until the effective Timetable workflow is ready.

## 2026-12-15 — V124 publication prerequisite readiness

- **DONE (migration source):** V124 adds read-only get_timetable_version_readiness(school, academic_year, version), a school_owner-owned SECURITY DEFINER function with fixed search path, PUBLIC revoked and school_runtime EXECUTE only. It evaluates seven explicit weekday rows, weekday-mask/state consistency, absence of in-scope needs_review, same-version timing-set mapping, and at least one non-break period for every working weekday's timing set.
- **DONE (application source):** added timetable.read repository/service/GET endpoint and typed frontend API. The version editor displays readiness blockers and counts.
- **BOUNDARY:** readiness is only the calendar/period prerequisite gate. It does not publish a version or claim timetable-entry completeness. Actual publication remains disabled until version-owned allocations and publication/effective-date behavior are implemented.
- **DONE (initial CI):** exact-head Backend push [49534158819](https://github.com/TheSumitNain/school-management-system/actions/runs/49534158819) and PR [49534171917](https://github.com/TheSumitNain/school-management-system/actions/runs/49534171917) passed migrations, runtime ACL, Go/PostgreSQL integration and vet. Frontend [49534171897](https://github.com/TheSumitNain/school-management-system/actions/runs/49534171897) passed TypeScript/Vite build and Playwright shards 1–4.
- **DONE (CI verified):** follow-up commit 8b183476a06169dd6108c7ecb1aac28b92241720 passed Backend push [49534931845](https://github.com/TheSumitNain/school-management-system/actions/runs/49534931845), Backend PR [49534945045](https://github.com/TheSumitNain/school-management-system/actions/runs/49534945045), and Frontend [49534945009](https://github.com/TheSumitNain/school-management-system/actions/runs/49534945009), including Go/PostgreSQL integration, vet, TypeScript/Vite and Playwright shards 1–4.
- **PENDING:** version-owned period catalogue CRUD and versioned timetable entry allocation, followed by publication/effective-date and date-resolved cross-timing-set conflict enforcement.
- No local or persistent school_management database, role, grant, migration or production setting was changed. Staff Substitution remains development DONE; integrated manual testing remains pending until Timetable workflow completion.

## 2026-12-15 — V125 version-owned period catalogue

- **DONE (application source):** added version-scoped period listing and create/update operations inside a selected draft timing set. Writes retain timezone-row lock → shared schedule mutex → period-set lock, verify the same-school/year draft version and timing-set ownership, preserve period-entry lock order and substitution protections, and rely on V120 half-open overlap enforcement within one timing set.
- **DONE (UI source):** version editor now displays each timing set's own period catalogue and allows draft-only period creation/editing. Period numbers are scoped to the timing set; equal clock ranges in separate timing sets are allowed.
- **DONE (test source):** disposable PostgreSQL integration coverage includes adjacent periods accepted, same-set overlaps rejected, same clock range across distinct timing sets accepted, and cross-timing-set edit rejected.
- **DONE (CI verified):** V125 exact-head Backend push [49536435583](https://github.com/TheSumitNain/school-management-system/actions/runs/49536435583), Backend PR [49536443914](https://github.com/TheSumitNain/school-management-system/actions/runs/49536443914), and Frontend [49536443985](https://github.com/TheSumitNain/school-management-system/actions/runs/49536443985) passed Go/PostgreSQL integration, vet, TypeScript/Vite and Playwright shards 1–4.
- **PENDING:** versioned timetable entry allocation using V118's same-version timing-set/working-weekday guard, then publication/effective-date lifecycle and date-resolved conflict enforcement.
- No local or persistent school_management database, role, grant, migration or production setting was changed.

## 2026-12-15 — V126 version-owned timetable entry allocation

- **DONE (application source):** added version-scoped entry list/create/update/delete APIs. Writes require a same-school/year draft version, lock timezone then the shared schedule mutex, and keep the version ID immutable. Assignment-to-section resolution is server-side; V26 validates active teacher/subject/section/period/assignment, V117 protects published versions, and V118 enforces version weekday mask, working state, same-version timing set and non-break period.
- **DONE (test source):** added PostgreSQL integration coverage for versioned entry create/list/update/delete with a real teacher-subject assignment. Negative weekday/timing-set/break constraints remain enforced by V118/V26 integration coverage.
- **RUNNING:** V126 exact-head Backend/Frontend CI is pending.
- **DONE (UI source):** the Timetable version panel now lists version allocations and supports draft-only create/edit/remove, selecting only active assignments for the selected section, working weekdays and the timing set mapped to that day. Local teacher/section slot conflicts are surfaced before submit; the database guards remain authoritative.
- **PENDING:** publication/effective-date lifecycle and date-resolved cross-timing-set conflict enforcement. Exact-head V126 CI is pending.
- No local or persistent school_management database, role, grant, migration or production setting was changed.

## 2026-12-15 — V127 draft-version operational isolation

- **DONE (repository boundary):** legacy timetable period lists/edits/reorder, legacy timetable entry lists/options/edits/deletes, and teacher workload calculations now exclude version-owned rows. Version-owned periods and entries remain accessible only through their version-scoped APIs.
- **DONE (Staff Substitution boundary):** recurring lesson candidate selection, substitution creation, uncovered-period decisions and own-cover reads are restricted to legacy operational timetable entries.
- **DONE (database guard):** V127 adds a school_owner-owned SECURITY DEFINER trigger guard that rejects substitution records targeting any version-owned entry until the publication effective-date resolver exists. PUBLIC is revoked; school_runtime receives EXECUTE only.
- **DONE (test source):** V126 PostgreSQL lifecycle integration now asserts that direct runtime-style insertion cannot create a substitution against a draft version entry.
- **RUNNING:** V127 exact-head Backend/Frontend CI is pending.
- No existing Staff Substitution workflow was reopened; this is the required isolation boundary for draft timetable versions.


## 2026-12-15 — V127 CI compile correction

- **Failure evidence:** exact-head Backend push [49540196190](https://github.com/TheSumitNain/school-management-system/actions/runs/49540196190) and PR [49540204937](https://github.com/TheSumitNain/school-management-system/actions/runs/49540204937) exposed a Go compile error in `timetable_service.go`: the version-entry repository interface incorrectly typed the optional room argument as `int64` instead of `*string`. The runs were cancelled during subsequent branch updates; they are not accepted as validation.
- **DONE (source fix):** corrected the interface signature to match `AcademicRepository.SaveTimetableVersionEntry` and the service call. No behavior or database schema changed.
- **DONE (Frontend):** [49540204780](https://github.com/TheSumitNain/school-management-system/actions/runs/49540204780) passed TypeScript/Vite and Playwright shards 1–4 for the pre-fix source; follow-up exact-head Frontend CI remains required for final acceptance.
- **RUNNING / PENDING:** new exact-head Backend and Frontend CI after the compile fix. Do not start duplicate workflows.
- **NEXT DESIGN GATE:** complete the date-resolved interval/resource-lock contract before publication DDL. Existing 33-writer mutex matrix and V115/V117 direct-DML assertions are evidence inputs; production runtime grants remain deployment-owner evidence, not inferred from disposable CI.
- No local/persistent `school_management` database, role, grant, migration or production setting was changed.


## 2026-12-15 — V127 exact-head validation checkpoint and next design gate

- **DONE:** service-interface compile correction is committed at `ffa63ca5906094b53a5ee82d3ee6481879c231af` (`SaveTimetableVersionEntry` room argument now matches `*string`).
- **RUNNING:** exact-head Backend push [49541215798](https://github.com/TheSumitNain/school-management-system/actions/runs/49541215798) and PR [49541227379](https://github.com/TheSumitNain/school-management-system/actions/runs/49541227379) have passed disposable migration, runtime ACL and protected-object ownership steps; Go/PostgreSQL integration is running and vet is pending.
- **PARTIAL / FRONTEND:** [49541227420](https://github.com/TheSumitNain/school-management-system/actions/runs/49541227420) passed TypeScript/Vite and Playwright shards 1–3. Shard 4 failed in the unrelated staff monthly report E2E because `getByRole('button', { name: 'Staff', exact: true })` matches both the sidebar navigation item and the dashboard workspace shortcut. The same ambiguity reproduced on retry. Fix the test by scoping this click to the `Main navigation` landmark; do not change application navigation behavior.
- **NEXT DESIGN GATE:** reconcile date-resolved half-open interval conflict validation with the existing school-level schedule mutex and DB assertion boundaries before publication DDL. The 33 repository-writer matrix plus V115/V117 assertions are evidence inputs, not a substitute for verifying every effective deployment DML route and both-order PostgreSQL interleavings. Section override replaces school default; do not merge schedules.
- No local/persistent `school_management` database, role, grant, migration or production setting was changed.


## 2026-12-15 — V127 mutex-prefix evidence extension

- **DONE (test source):** the repository-writer barrier matrix is expanded from 33 to 41 real writer paths, adding timetable version draft creation, timing-set create/update, weekday update, version period create/update, and version entry create/delete. Each path must wait on the existing school mutex before reaching its root-row write.
- **DONE (test source):** V127 direct substitution and uncovered-period guard probes now hold the exact school mutex first and assert the V127 rejection message, proving the version-scope guard rather than merely the earlier V115 mutex assertion.
- **DONE (test hardening):** the version-entry PostgreSQL fixture uses a valid 3–32 character username, explicitly creates a currently effective ongoing teacher assignment required by V88, and defers transaction rollback so setup failures cannot leave the pool blocked.
- **DONE (Frontend test source):** the Staff navigation click is scoped to the accessible Main navigation landmark, removing the duplicate dashboard shortcut match without changing application behavior.
- **RUNNING:** exact-head Backend/Frontend CI is required after these corrections.
- **NEXT DESIGN GATE:** add both-order PostgreSQL interleavings for the publication candidate against substitution, leave approval, period/entry mutation and assignment lifecycle. Do not add a second resource lock or a publication writer until the 41-writer matrix and those interleavings establish the exact protocol.
- No local/persistent school_management database, role, grant, migration or production setting was changed.


## 2026-12-15 — Date-resolved timetable conflict contract (design batch)

- **DONE (design):** updated `docs/product/TIMETABLE-CONCURRENCY-LOCK-AUDIT.md` section 75 with the operational resolver contract: school-local date/weekday selection, append-only supersession interval, section override replacing school default, same-scope priority tie-break, half-open intervals, teacher/section/normalized-room resource conflicts, and full affected-date-range validation.
- **CONDITIONAL (not approved yet):** retain the existing timezone-row lock -> school schedule mutex as the sole serialization candidate. No second resource/day lock family is proposed. Publication must acquire the mutex before resolver reads and hold it through conflict validation, append-only publication, version transition, audit and commit; use READ COMMITTED and avoid a pre-wait repeatable-read snapshot.
- **PENDING:** prove both transaction orders in disposable PostgreSQL for publication vs substitution/uncovered, leave/manual leave, period/entry edits, assignment/Teacher-role/employment lifecycle, and competing publication. Tests must assert actual `pg_locks` wait edges plus final lineage/business/audit state.
- **PENDING / BLOCKED:** complete resolver input/DML inventory and obtain deployment-owner effective runtime grant evidence. Disposable CI ACL evidence is not production approval. V127 continues to keep draft-version entries out of substitution operations.
- **RUNNING:** exact current-head Backend CI [49544308431](https://github.com/TheSumitNain/school-management-system/actions/runs/49544308431) has passed disposable migration, runtime ACL and protected-object ownership steps; Go/PostgreSQL integration is running and vet is pending. Frontend CI [49544308305](https://github.com/TheSumitNain/school-management-system/actions/runs/49544308305) has passed TypeScript/Vite build; Playwright shards 1–4 are running. Reuse these exact-head workflows; do not duplicate.
- **Safety:** no application code, migration, local/persistent `school_management` database, role, grant or production setting changed in this design batch. PR #8 remains OPEN + DRAFT.


## 2026-12-15 — V127 exact-head integration fixture correction

- **FAILURE EVIDENCE:** Backend CI [49544308431](https://github.com/TheSumitNain/school-management-system/actions/runs/49544308431) passed disposable migration application, owner/runtime separation, runtime ACL and protected-object ownership checks, then failed `TestTimetableVersionEntryRepositoryLifecyclePostgresIntegration` when its versioned-entry create returned `invalid timetable input`. `go vet` was skipped. Frontend CI [49544308305](https://github.com/TheSumitNain/school-management-system/actions/runs/49544308305) passed TypeScript/Vite but was cancelled while Playwright shards were running after the branch advanced.
- **ROOT CAUSE:** the test reused the leave workflow fixture's deliberately future planned AY (2027-01-01 to 2027-12-31). V101/V115 correctly rejects a timetable allocation without a currently effective teacher assignment.
- **DONE (test correction):** commit `de60ec9cae679cdddcb7ebb6ad8e5d660e872dc3` gives this test its own disposable active AY spanning `CURRENT_DATE - 30` to `CURRENT_DATE + 335`, and uses it consistently for section, assignment, version, period and entry setup. No production code or migration changed.
- **RUNNING / PENDING:** exact-head Backend and Frontend CI for the corrected test commit; accept only the new runs. V127 remains unvalidated until both complete.
- **DONE (design ledger):** the date-resolved interval conflict contract and conditional school-mutex proof gate are recorded in `docs/product/TIMETABLE-CONCURRENCY-LOCK-AUDIT.md` section 75. Both-order publication interleavings and deployment-owner runtime-grant evidence remain pending/blocked.
- No local/persistent `school_management` database, migration, role, grant or production setting was changed. PR #8 remains OPEN + DRAFT.


## 2026-12-15 — V127 exact-head CI accepted; concurrency proof is next

- **DONE (exact-head Backend CI):** [49545326948](https://github.com/TheSumitNain/school-management-system/actions/runs/49545326948) passed on PR head `ad89b60e3124b6666ba33ec3d5f7fb5005ad5b2f`; Go tests, PostgreSQL integration and `go vet` all succeeded.
- **DONE (exact-head Frontend CI):** [49545326979](https://github.com/TheSumitNain/school-management-system/actions/runs/49545326979) passed on the same head; TypeScript/Vite production build and Playwright shards 1–4 all succeeded.
- **DONE:** the V127 fixture correction from section 76 is validated. Do not repeat the passing CI or earlier V120/V125 suites without a relevant source change.
- **PENDING:** disposable PostgreSQL two-transaction publication-candidate interleavings against substitution/uncovered, leave/manual leave, legacy and version-owned period/entry changes, assignment/Teacher-role/employment lifecycle, and competing publication. Both transaction orders must expose the real `pg_locks` wait edge and assert final business/lineage/audit state.
- **BLOCKED:** deployment-owner effective runtime grant evidence remains unavailable; disposable CI ACL is not production grant approval. No publication DDL/API or activation until the concurrency proof and source/effective-grant inventory pass.
- PR #8 remains OPEN + DRAFT. No local/persistent `school_management` database, role, grant or production setting was touched.


## 2026-12-15 — Publication resolver source/DML inventory checkpoint

- **DONE (source inventory):** mapped candidate resolver reads across school timezone/academic year, publication lineage/version metadata, weekdays/timing sets, periods/entries, assignment/staff/role/academic eligibility, existing substitution/uncovered/leave commitments, and audit events. See `TIMETABLE-CONCURRENCY-LOCK-AUDIT.md` section 78.
- **DONE (verified controls):** V115 check-only mutex assertions cover restricted substitution/uncovered writes; V117 covers six timetable/version relations; the disposable runtime DML audit covers source relations including `principal_roles`; the repository mutex-prefix matrix covers 41 schedule-affecting writer paths.
- **IMPORTANT DISTINCTION:** V116 already provides the append-only `timetable_publications` ledger schema. The transactional publish operation, effective-date resolver and conflict validator are not implemented; the ledger schema is not publication functionality.
- **PENDING:** specify the final resolver SQL/read set and operational commitment policy (how existing leave, cover and uncovered records affect a candidate publication), then implement the publication transaction and its both-order PostgreSQL interleavings. The tests must assert real `pg_locks` wait edges and final publication lineage/version status/operational rows/audit count.
- **BLOCKED:** deployment-owner evidence for actual runtime login identity and effective grants (including inherited/column/default/sequence/SECURITY DEFINER privileges) remains unavailable. Disposable CI grants are not production evidence.
- No code, migration, local/persistent `school_management` database, role, grant or production setting changed in this audit batch. PR #8 remains OPEN + DRAFT.


## 2026-12-15 — V116 publication-ledger invariant review

- **DONE (schema review):** recorded missing application-enforced invariants for append-only chain-tip selection, chronological successor dates, exact scope snapshot, one publication per immutable version, academic-year date bounds, atomic version/audit writes and deterministic resolution of overlapping weekday scopes. See `TIMETABLE-CONCURRENCY-LOCK-AUDIT.md` section 79.
- **PENDING:** implement the publish transaction only after the documented source/effective-grant boundary is evidenced; include ledger-specific invalid-case tests and both-order publication-vs-writer PostgreSQL interleavings with actual wait edges and final persisted-state assertions.
- **BLOCKED:** deployment-owner effective runtime grants/login identity remain unavailable. The V116 append-only ledger is present, but there is still no publish API or date-effective operational resolver. No publication activation is enabled.
- No code, migration, local/persistent `school_management` database, role or grant changed. PR #8 remains OPEN + DRAFT.


## 2026-12-15 — Publish transaction implementation boundary

- **DONE (implementation contract):** documented the exact runtime transaction prefix: timetable authorization -> READ COMMITTED transaction -> secured school timezone row lock / stale-context check -> existing school advisory mutex -> all resolver and eligibility reads -> full affected-date conflict validation -> append publication -> version transition -> audit -> commit. See `TIMETABLE-CONCURRENCY-LOCK-AUDIT.md` section 80.
- **DONE (test design):** specified runtime-pool vs owner-setup-pool separation, actual `pg_locks` wait-edge polling, both transaction orders, fresh-connection persisted-state assertions, competing publication lineage checks and rollback injection points.
- **IMPORTANT ROLE SAFETY:** V117 trigger bypasses mutex assertion for superuser or `school_owner` member sessions. Publish proof must execute as disposable `school_runtime`; never add runtime login to `school_owner` to work around grants.
- **PENDING PRODUCT POLICY:** define how publication handles existing approved leave, substitution and uncovered-period commitments in the affected date interval. Do not silently rewrite/cancel/orphan them.
- **BLOCKED:** deployment-owner actual runtime login/effective grant evidence remains unavailable. Publish repository/service/handler, resolver and concurrency tests remain gated; no API or activation.
- No code, migration, local/persistent `school_management` database, role or grant changed. PR #8 remains OPEN + DRAFT.

## 2026-12-15 — Operational-record policy proposal for timetable publication

- **DONE (policy analysis):** cross-read the Staff Substitution leave/cover lifecycle contracts and Timetable specification. Added section 81 to TIMETABLE-CONCURRENCY-LOCK-AUDIT.md with a conservative proposed treatment for approved/cancelled leave, active/cancelled/completed substitutions, and open/resolved uncovered decisions.
- **PROPOSED, NOT APPROVED:** preserve leave unchanged; do not let unrelated leave block timetable publication; block only when an affected active future cover/open uncovered record would be detached from its exact lesson/date; preserve resolved/cancelled historical records. Require explicit audited reconciliation as a separate action rather than silent mutation.
- **PENDING PRODUCT CONFIRMATION:** decide hard block versus a separately authorized reconciliation workflow for affected active future cover/open uncovered records. No implementation may silently retarget, cancel, or resolve them.
- Existing exact-head CI on 8349bff273c37f17f4b423c8befe4a58503896a0: Backend run 49547630956 and Frontend run 49547631053 were still running at last poll; frontend build passed and Playwright shards were running. Reuse these runs.
- No code, migration, local/persistent school_management database, role, grant or production setting changed. PR #8 remains OPEN + DRAFT.

## 2026-12-15 — Deployment runtime identity evidence inventory

- **DONE (repository audit):** inspected the current branch root, `docs/project`, `backend`, and tracked GitHub workflows. No deployment/IaC directory, production database provisioning manifest, runtime secret mapping, or environment-specific runtime grant artifact is tracked. The only CI workflows are backend and frontend.
- **BLOCKED (external evidence):** CI proves the tested disposable `school_runtime` fixture only. It cannot establish deployed `session_user/current_user`, membership closure, inherited/column/sequence/default privileges, or production SECURITY DEFINER ownership/search-path. Section 82 of `TIMETABLE-CONCURRENCY-LOCK-AUDIT.md` lists the exact redacted deployment-owner evidence required.
- **SAFETY:** do not substitute the developer's persistent `school_management` DB or an owner/migration connection for production evidence. No database, role, grant, secret, or production setting was touched.
- **RUNNING (reuse only):** exact-head CI for `685e71c84fd9b7a1edb023b16453d3838338dc78`: Backend run `49548094844` Go/PostgreSQL/vet job running; Frontend run `49548094793` TypeScript/Vite passed and Playwright shards 1–4 running.
- PR #8 remains OPEN + DRAFT. Publication policy is proposed, not approved; publication API/resolver and concurrency proof remain pending.

## 2026-12-15 — Runtime evidence gate and exact-head CI refresh

- **DONE:** section 82 of `TIMETABLE-CONCURRENCY-LOCK-AUDIT.md` now defines the exact redacted deployment-owner evidence needed to validate the real runtime login and effective privileges. The repository contains no tracked deployment provisioning/IaC artifact from which this can be inferred.
- **RUNNING (latest documentation head):** `e68b53dc844af2d6cab665340eb392be75b70b10` has Backend CI run [49548488881](https://github.com/TheSumitNain/school-management-system/actions/runs/49548488881) (Go/PostgreSQL/vet in progress) and Frontend CI run [49548488955](https://github.com/TheSumitNain/school-management-system/actions/runs/49548488955) (TypeScript/Vite passed; Playwright shards 1–4 in progress). Poll these exact runs; do not duplicate.
- **SUPERSEDED:** earlier runs [49548094844](https://github.com/TheSumitNain/school-management-system/actions/runs/49548094844) and [49548094793](https://github.com/TheSumitNain/school-management-system/actions/runs/49548094793) belong to the prior head and are not acceptance evidence for this head; backend was cancelled after branch advancement.
- **PENDING PRODUCT DECISION:** approve or reject section 81's conservative hard-block/reconciliation proposal for affected active future substitutions and open uncovered decisions. No product rule is inferred from the proposal.
- **BLOCKED EXTERNAL:** deployment-owner evidence in section 82 is still absent. Do not substitute developer DB or disposable CI credentials.
- No application code, migration, local/persistent database, role, grant, secret, or production setting changed. PR #8 remains OPEN + DRAFT.

## 2026-12-15 — Timetable version lifecycle gap audit

- **DONE (code audit):** reviewed timetable handler/service/repository and frontend API/page contracts. Current version APIs cover list/create/configuration/readiness only; no publish/preview endpoint or effective-date resolver is present in the inspected contracts. Version models/types have no effective date range.
- **DONE (documentation):** added section 83 to `TIMETABLE-CONCURRENCY-LOCK-AUDIT.md` with verified boundary, six implementation slices, and safe gate ordering.
- **PENDING (design review):** review date-range persistence invariants and resolver semantics against the exact V116 publication ledger schema before migration design.
- **GATED:** do not implement publish API/UI until section 81 operational-record policy is explicitly approved and section 82 deployment runtime identity/effective-grant evidence is supplied.
- **RUNNING (reuse only):** exact head `569231527e547f118d5334b9e147e3791b7f267a`: Backend run `49548894866`; Frontend run `49548894379` (TypeScript/Vite passed; Playwright shards 1–4 in progress at last poll). These runs will be superseded by this documentation commit; check latest-head workflows rather than treating them as final acceptance.
- No application code, migration, local/persistent database, role, grant, secret, or production setting changed. PR #8 remains OPEN + DRAFT.

## 2026-12-15 — Previous-head CI final poll

- Backend run `49548894866` on superseded head `569231527e547f118d5334b9e147e3791b7f267a`: **success** (Go tests, PostgreSQL integration and vet).
- Frontend run `49548894379` on that same superseded head: TypeScript/Vite **success**; Playwright shard 3/4 and 2/4 **cancelled**, shards 1/4 and 4/4 still in progress at final poll. This is not a complete browser-acceptance pass.
- Latest branch head is documentation-only `2e381d04a8d11fe2fbdbea8f8ad44932ec060647`; no workflow was created for it. Do not infer full frontend CI success from the prior run.

## 2026-12-15 — Publication concurrency source cross-check

- **DONE (source audit):** verified `lockAcademicScheduleWrite` in `academic_repository.go` obtains the authenticated timezone snapshot, then secured school timezone-row lock, then the shared schedule advisory mutex. Timetable version create/configuration and legacy/version-owned timetable writes use this prefix before their schedule reads/row locks.
- **DONE (existing evidence inventory):** the 41-writer matrix already observes real advisory waiters in `pg_locks`; existing two-order PostgreSQL race coverage includes leave approval vs substitution assignment and substitution vs period reorder in both orders. Do not repeat these unchanged suites.
- **DONE (documentation):** audit sections 75, 80, 82 and 83 reconciled with the approved section 81 operational policy. Added section 84 with the exact publication-specific two-order race matrix, fresh-connection final-state assertions, rollback points and gated execution order.
- **PENDING:** publication transaction/resolver does not exist; implement only after deployment-owner runtime identity/effective-grant evidence is supplied and reviewed. Then add publication-specific races using existing fixture/barrier patterns; do not count existing generic writer tests as publication proof.
- **BLOCKED:** actual deployed runtime login identity/effective grants remain unavailable. No persistent developer database or migration-owner connection may substitute.
- No application code, migration, local/persistent database, role, grant, secret or production setting changed. PR #8 remains OPEN + DRAFT.

## 2026-12-15 — Publication API contract design batch

- **DONE (route/source audit):** confirmed registered timetable routes and handler/service/frontend API contracts expose draft version list/create, configuration and readiness only; no publish or publication-preview operation exists.
- **DONE (API design):** audit sections 85–86 define the route family, minimal request fields (academic year is derived from the path version), server-owned scope/chain-tip fields, read-only preview response, blocker/warning shape, publish response, deterministic conflict semantics and atomic audit contract.
- **SAFETY:** preview is informational and non-mutating; publish must recompute after the timezone-row lock and school mutex. No preview token or client-supplied predecessor is trusted. No code or migration was added.
- **PENDING:** backend publication repository/resolver and preview/publish handlers remain gated. First obtain deployment-owner actual runtime identity/effective-grant evidence; then implement the backend transaction and publication-specific two-order PostgreSQL tests from section 84 before wiring frontend controls.
- **BLOCKED:** deployment-owner runtime identity/effective grants are still not present in the repository. Persistent developer database and migration-owner connections remain prohibited substitutes.
- No application code, migration, local/persistent database, role, grant, secret or production setting changed. PR #8 remains OPEN + DRAFT.

## 2026-12-15 — Publish API request consistency correction

- **DONE:** reviewed the route contract against the current version model and repository scope checks. Removed redundant client-supplied `academic_year_id` from preview/publish requests; year is derived from the path's version row, preventing mismatched path/body year input.
- **DONE:** section 86 records the consistency rule. Preview and publish request bodies now contain only `effective_from` and (publish only) required `reason`.
- **PENDING/BLOCKED unchanged:** no endpoint code is added before deployment-owner runtime identity/effective-grant evidence is reviewed; publication-specific two-order PostgreSQL proof remains required after the transaction exists.
- No application code, migration, local/persistent database, role, grant, secret or production setting changed.

## 2026-12-15 — Deployment runtime evidence capture improvement

- **DONE:** extended the existing read-only `backend/scripts/audit_runtime_db_privileges.sql` to emit actual `current_database`, `session_user`, `current_user`, active role setting, `search_path`, current schema, application name and capture timestamp before its existing role/effective-grant inventory.
- **DONE:** audit section 82 now requires execution through the real deployed application connection with the supplied role variable matching the captured `session_user`; an administrator/migration connection cannot be substituted.
- **SAFETY:** the script only runs SELECTs and catalog inspection. It was not executed against local/persistent or production databases. No DDL, DML, role, grant, secret or production setting changed.
- **BLOCKED:** deployment owner has not supplied the redacted output. Publication runtime code remains gated; do not substitute developer DB evidence.

## 2026-12-15 — Timetable route and permission convention cross-check

- **DONE:** rechecked the current route registration in `backend/cmd/api/main.go`. Version list/readiness/configuration reads use `timetable.read`; draft mutations use `timetable.manage`. There is no publication-preview or publish route today.
- **DECISION CONFIRMED:** both new preview and publish operations remain POST routes guarded by `timetable.manage`. Preview intentionally does not use the existing read-only readiness permission because its response exposes affected teachers and operational substitution/uncovered records and must share the publication authorization boundary.
- **DONE:** API contract consistency correction is reflected in audit sections 85–86; year is derived from the path version, not duplicated in request JSON. Runtime evidence capture script change is tracked in audit section 87.
- **PENDING/BLOCKED unchanged:** no handler/repository code is wired while deployment-owner effective-runtime evidence remains unavailable. No local/persistent database was accessed.
