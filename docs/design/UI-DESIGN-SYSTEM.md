# UI Design System

## Purpose
Provide one consistent, accessible, responsive UI language across every module. Pages must use shared components and documented tokens rather than inventing local visual styles.

## Core principles
- Consistency: the same control has the same appearance, states, spacing, and interaction everywhere.
- Clear hierarchy: page, section, content, and action areas remain visually distinct.
- Theme is not status: changing the selected theme must never recolor the whole page into one dominant hue.
- Semantic meaning is universal: information, success, warning, error, active, inactive, enabled, disabled, and destructive actions use fixed semantic roles independent of the selected theme.
- Responsive integrity: content wraps and reflows; it must not be hidden, clipped, or compressed to fit.
- Accessibility: maintain readable contrast, visible keyboard focus, meaningful labels, and non-colour status cues.
- Data statuses must be visually scannable without opening a detail view: use the semantic foreground, matching border, and a restrained semantic surface tint on selected status controls, badges, chips, and row indicators. Present/active/enabled use success; absent/error/rejected/destructive use danger; pending/attention/late use warning; leave/half-day/informational states use info; inactive/cancelled/disabled use neutral. Selected status controls must never inherit the current accent palette as a substitute for semantic meaning.
- Reuse before invention: extend shared components instead of creating module-specific versions.

## Theme versus semantic colours
Theme palettes are for brand identity and restrained interactive accents (for example primary actions, selected navigation, focus rings, and subtle brand highlights). Theme colours must not replace semantic status colours.

Semantic colours are universal across every theme and module. They must remain recognisable in light and dark modes, with accessible contrast-adjusted variants where needed. A theme switch may change surfaces, text, borders, and brand accents, but must not turn success, warning, error, information, active/inactive, or destructive states into the theme colour.

Do not create theme variants of semantic colours. Remove/refrain from using theme-derived status palettes such as theme-success, theme-danger, theme-warning, theme-info, or status colours mapped to primary/secondary. Use the shared semantic tokens.

## Page completion standard
A page is complete only after shared components, validation, permissions, loading/empty/error states, responsive layouts, light/dark modes, and relevant regression tests have been checked.

## Adoption
Apply the system one page at a time. Audit each page, migrate its controls to shared components/tokens, verify behaviour and responsive states, then move to the next page. Do not redesign unrelated pages in one risky bulk change.


## Independent appearance and theme styles

Appearance mode (Light/Dark/System/Schedule), visual theme style, and accent palette are separate controls. The appearance system owns neutral surfaces and text; theme style owns visual treatments such as glass blur, gradients, elevation, and glow; accent palette owns brand and interactive accent colours. Every combination must remain readable, responsive, and semantically consistent. Decorative workspace effects such as Contour Flow must use low-opacity, theme-token-tinted contour lines behind content, never compete with forms or data. See DESIGN-TOKENS.md for the complete catalogue and constraints.


## 2026-12-02 — Contour Flow refinement and expanded accent palette

**Decision:** Make Contour Flow contour strokes thinner (0.6px) and reduce the distance between contour lines for a more detailed, subtle texture. Expand the independent accent palette to twenty options: remove Forest and add Indigo, Sky Blue, Cyan, Jade, Fuchsia, Plum, Burgundy, Crimson, and Tangerine, while retaining Lime Pop (preview #C7F45B), Bhagwa, Ice Mint (preview #82ECE4), and Coral.

**Rules:** Accent swatches may show bright reference colours, while interactive brand/action tokens use contrast-adjusted tones where needed. Light and Dark variants must preserve readable button text, focus indicators, and selected states. Accent palettes never replace semantic success/warning/error colours or neutral surfaces.


## Global tooltip contract

All application tooltips use the shared `GlobalTooltipLayer` portal and `data-tooltip` attributes; native browser `title` tooltips are not used for application UI. Tooltips inherit the active neutral text/surface tokens, use the shared font family, compact 11px typography, 8px radius, compact spacing and elevation from the central tooltip tokens, and remain above scroll containers through a fixed-position document-level layer. They appear on pointer hover and keyboard focus, dismiss on pointer exit, Escape, scroll or resize, and support a right-side placement for the collapsed tablet navigation rail. Keep descriptive `aria-label` values on icon-only controls; a tooltip is supplementary, not a replacement for accessible naming.


### Global tooltip standard

All application tooltips use the shared `GlobalTooltipLayer` and the theme-aware `.app-tooltip` surface. Both explicit `data-tooltip` labels and native HTML `title` attributes are normalized into this layer, including controls mounted later by lazy-loaded pages and dialogs. Browser-default title bubbles are not permitted. Tooltips use theme surface/text/border/shadow tokens, remain viewport-clamped, support keyboard focus and Escape dismissal, and expose their content through `aria-describedby` while visible.


## Global search and API request contract

Every user-facing search field across every module and page must use the shared debounced-search behaviour. A search field must never issue a list/filter API request directly for every keystroke.

**Rules:**
- Keep the text input responsive by updating local input state immediately; debounce only the value that drives remote search (default delay: 300ms).
- Trigger the initial page/list load according to its normal lifecycle; debounce applies to user-entered search changes, not unrelated create/update/delete actions.
- Do not send a request for whitespace-only input. Normalize leading/trailing whitespace before comparing or submitting a search term.
- Reset pagination to the first page when the debounced search term changes.
- Cancel the previous in-flight request where supported (AbortController/query cancellation); otherwise ignore stale responses so older results cannot replace newer results.
- Keep existing loading, empty, error, permission, tenant-scope, and server-side filtering behaviour intact.
- Search terms must remain part of query/cache keys. Do not share cached results across different search terms, schools, users, or permission scopes.
- Use a single shared debounce utility/hook or shared search component; page-specific timers and ad-hoc debounce implementations are not permitted.
- Apply this contract to directory/table search, dropdown/autocomplete remote search, and other user-entered remote lookup fields. Do not debounce local-only filtering or explicit form submissions.
- Add regression tests that type several characters rapidly and assert that only the final settled term triggers a request, stale results are ignored, clearing search restores the unfiltered list, and pagination resets. Reset the page index immediately when the user edits the search or filters, before the debounced term reaches the query; never issue a transient request for the new term against the previous page offset.
- Audit every page and nested modal/dropdown for search controls; a shared utility existing in the codebase does not count as adoption until each remote search consumer uses it.

**Default debounce interval:** 300ms. A shared constant may be tuned centrally after measured UX/API testing; individual pages must not choose their own delay.


## Global textarea and modal scrolling contract

- Every textarea/description field uses the same `--color-surface`, text, placeholder, border, focus, disabled, and typography tokens as other text-entry controls. This applies globally, including fields outside shared modals.
- Shared modal shells keep the header stationary. The content region is the only vertical scroll container, and only when its content exceeds the available dialog height.
- A modal whose content fits its available height must not show a needless vertical or horizontal scrollbar. Horizontal overflow must be prevented by responsive wrapping and min-width handling, not by clipping required content.
- Keep the action area reachable when long forms need scrolling; do not introduce nested scroll regions inside the modal body unless a specific data grid requires one.
- Verify representative short and long forms at desktop and mobile sizes in both Light and Dark appearance modes.


## Form controls and modal consistency — enforcement

- Text inputs, selects, and textareas use `--color-surface` for their surface in every module and modal. Page-level CSS may define sizing, spacing, and resize behaviour, but must not assign a different background surface.
- Modal forms must not create their own nested scroll container. The shared modal content region owns vertical overflow; it scrolls only when content exceeds the available dialog height.
- Shared modal header, content padding, field labels, control sizing, and action-row styles are the baseline for all dialogs. Feature-specific modal classes may arrange fields but must reuse shared modal action styles.
- Long option lists remain complete inside the shared Select popup and use its own list scrolling. Do not add “See more / See less” footer controls to reveal a subset of options.
- Regression checks cover Add Holiday textarea/input surface parity, modal body overflow when the form fits, and the complete staff attendance leave-type list.

## Global form and modal contract

This contract applies to every module and every user-facing form, not only dialogs:

- Text inputs, selects, textareas, search fields, and editable date/time controls share the same neutral control surface token, `--color-surface`, with the same text, placeholder, border, focus, disabled, and validation semantics. A textarea must not look like a different product control from a text input.
- Page and feature CSS may control layout, width, height, and intentional control-specific geometry; it must not replace shared surface, text, border, focus, or semantic validation colours with page-specific values.
- Field labels, required/optional markers, helper text, errors, control typography, and label-to-control spacing use the shared form tokens and FieldLabel patterns. Required/optional markers must not change the base label typography. Non-label wrappers around controls (including date/status field groups) must explicitly use the same label font, line height, and label-to-control gap tokens; they must not fall back to feature-local font sizes or spacing.
- Every modal uses the shared Modal shell. The dialog header remains visible; only the shared modal content region owns vertical scrolling when content exceeds the available height. Feature forms must not add nested scroll containers or horizontal overflow.
- Modal action rows use the shared `.app-modal-actions` contract for alignment, spacing, button size, and responsive wrapping. Feature-specific action rows may not introduce smaller or differently styled buttons.
- Use shared Select and DatePicker components for user-facing option and date selection. Do not add page-specific dropdown menus or calendars.
- Keep full option lists available; do not hide options behind inconsistent “See more / See less” controls unless the user explicitly requests progressive disclosure for a genuinely large dataset.

**Adoption rule:** Audit and migrate one page at a time. A page is not complete until create/edit/detail dialogs and inline forms have been checked in Light and Dark modes, desktop and mobile widths, and normal, focus, disabled, invalid, loading, and long-content states. Add a focused regression test for any global rule that previously regressed.

## Staff overview metric semantics

- Summary cards and readiness counts must communicate the meaning of their data immediately, not use the same neutral number styling for every state.
- Total/volume metrics use the informational semantic treatment. Positive operational states (active employment, enabled access when present, complete profiles) use success. Attention-needed counts (missing login access, pending password changes, incomplete profiles, or zero enabled logins) use warning or danger according to user impact. Inactive historical counts remain neutral.
- Apply semantic foreground and a subtle matching border/surface tint to the entire summary card; colour the key numeric value as well. Readiness-list counts use the same semantic foreground.
- Derive the treatment from the actual metric meaning and current count. A zero attention count becomes success; a non-zero attention count becomes warning/danger. Do not colour every non-zero number green or every zero number red without considering what the metric represents.
- Preserve accessible text labels; colour is an additional scan cue, never the only way the state is conveyed.
- Regression tests must cover both the numeric values and their semantic state classes/data attributes.

## Compact contextual guidance

- Do not add explanatory lines that merely repeat a selected filter or selector value (for example, “Showing holidays for [Academic Year] ([start] to [end])”). The selected Academic Year control already communicates that context. Reserve vertical space for actionable content and actual status/empty/error messages; avoid forcing pages to fill space with redundant context text.


## Shared Staff workspace presentation

- Every Staff tab (Overview, Directory, Academic Assignments, Attendance, Leave & Holidays, Substitutions, Workload, Reports and ID Cards) shares one visual contract for page headings, panel surfaces, field labels, control typography, action sizing, table headers/cells, borders, radii and responsive spacing.
- Tab-specific CSS may arrange content and preserve domain-specific geometry, but must not introduce a different form-control surface, label scale, action height, table typography or neutral panel treatment.
- All staff status chips use the same semantic roles: success for approved/completed/active/enabled, warning for pending, danger for rejected/errors, info for scheduled/informational states, and neutral for cancelled/inactive/disabled.
- The shared implementation lives in `StaffWorkspace.shared.css`, imported by the Staff Management page after its page stylesheet so it can normalize all tab workspaces without duplicating per-tab rules. Printed ID-card artwork remains intentionally distinct from the on-screen workspace shell.

## Industry reference and product benchmark review (mandatory)

**Reference reviewed:** CoreAxis School ERP User Manual, Dashboard and Staff workflows — https://coreaxis.info/manual/dashboard.html (reviewed 2026-12-03).

Before marking any page or workflow UI complete, perform a short product benchmark against the supplied reference and at least one relevant, credible industry product/manual when available. The goal is to validate information architecture and usability, not to copy another product's branding or proprietary layout.

For every page, record and evaluate:

1. **Purpose and first-screen answer:** what question must the user answer immediately; place the most time-sensitive and decision-relevant information first.
2. **Information sequence:** page context/date/session → high-value summary metrics → items needing action → primary workflow/data table → secondary insights/history. Change this sequence only when the workflow makes another order more useful.
3. **Metric/card design:** every metric has a clear label, prominent value, relevant unit/time period, and one useful supporting detail or comparison where available. Use cards only for meaningful summaries/actions; do not turn every field or arbitrary count into a card. Related metrics form a consistent group and are ordered by user priority.
4. **Semantic colour:** choose colour from the meaning and consequence of the data, not decoration or the current theme. Success = healthy/completed/active; warning = pending/attention/due soon; danger = failed/overdue/blocked/destructive; info = neutral facts/scheduled/reference; neutral = inactive/disabled/cancelled/history. A metric's zero/non-zero state must be interpreted in context. Keep surfaces neutral and use restrained semantic border/tint/icon/text.
5. **Action hierarchy:** one clear primary action per workflow area; secondary actions visually quieter; destructive actions separated and confirmed. Make actionable cards/rows navigate to the relevant task only when the destination and permission are valid.
6. **Data presentation:** show the fields needed to decide or act, in decision order; use readable column labels, aligned numeric/date values, visible statuses, clear sorting/filtering/pagination, and useful row actions. Avoid redundant columns and hidden critical information.
7. **Operational guidance:** show eligibility, balances, counts, validation, consequences, and next steps at the point of decision; distinguish empty, loading, stale, permission-denied and error states.
8. **Consistency and accessibility:** compare forms, labels, control sizes, spacing, tabs, tables, badges, icons, tooltips and modals against the shared system; test keyboard/focus, non-colour status cues, contrast, long text, dark/light and responsive layouts.
9. **Role and scale:** confirm that the information and actions match the role's permissions and remain useful at realistic school/staff/student volumes.

### Benchmark learnings to apply

- Dashboard: show the date/session and a compact first row of high-value KPIs; each KPI combines value, label and context (for example attendance percentage plus marked classes, or collections plus receipt count). Follow with a clearly prioritised “Needs attention” list and “Today & upcoming”; place month-to-date financial/operational summaries and lower-priority shortcuts or history later. Cards and attention rows should link to the relevant permitted workflow.
- Staff attendance: selected-day status counts and marked/total progress belong above the register; the register must make each staff member's P/A/leave/holiday state immediately scannable; monthly totals should remain distinct from the daily marking workflow.
- Leave: show leave balances and days/balance/eligibility feedback next to the application decision; approvers need applicant, type, dates, days and remaining balance before approve/reject/return actions; calendar and register serve different scan tasks.
- Holiday calendar: make the academic year explicit, show working-day/holiday totals, provide a readable year-at-a-glance calendar, and distinguish public/school/vacation/restricted days with a documented legend. Restricted holidays must not be confused with school-closed days.

**Completion gate:** the page review must include a short benchmark note in the page's implementation/review record: reference(s) checked, useful patterns adopted, patterns intentionally not adopted (and why), and resulting tests. A page is not complete merely because its controls look consistent or its build passes.

### Staff workspace benchmark review — 2026-12-03

**Reviewed:** CoreAxis Staff, Staff Attendance, Leave Management and Holiday Calendar workflows against the current Staff Management workspace.

**Patterns adopted in this implementation pass:**
- Staff overview KPI cards now follow a common anatomy: semantic edge accent, meaning-related icon, concise label, prominent value and contextual supporting line. The card surface remains neutral; semantic colour is restrained to the accent, icon, and key value.
- Account readiness/attention is placed before routine quick actions so access risks and pending credential work are encountered first.
- Attendance retains the benchmark sequence of selected-day counts/progress before the daily register, with monthly totals in a separate view.
- Leave review must put staff/type/date/days/balance information before the decision controls; calendar and register remain separate information tasks.

**Known comparison gaps to validate before expanding scope:**
- The current holiday workspace shows academic year and active/inactive/total holiday counts, but does not yet expose the benchmark's working-day, holiday-day, Sunday/Saturday-off summary or twelve-month year-at-a-glance. Do not fabricate these figures; first confirm that school calendar rules and API data support them, then plan the smallest coherent enhancement.
- The current leave phase does not include leave quotas/accrual/balance calculations. Do not display placeholder balances; retain clear workflow and decision context until the underlying business rules are implemented.
- Exact CoreAxis visual styling and business rules are not copied. Our existing permissions, India-focused school calendar, multi-tenant isolation and approved project scope take precedence.

### Attendance summary data contract

- Daily attendance summary cards represent the full eligible school roster for the selected date, not the currently visible page. They must remain accurate when the user changes pagination.
- Do not fetch every staff row into the browser to calculate summary counts. Use a school-scoped, permission-checked SQL aggregate/API response and keep the staff register independently paginated (maximum 50 rows per page).
- Keep search/filter scope explicit: school-wide KPI totals remain school-wide unless the UI clearly labels a filtered summary. Page-local counts must be labelled as current-page counts and must never be presented as whole-school totals.
- The summary should account for Present, Absent, Half day, Leave, Legacy Late (when present), and Not marked. Holiday/non-working days must follow the actual school calendar rules; do not infer holiday counts from missing attendance rows.


### History and activity information hierarchy
Staff History & Activity is not a plain text log. Each event uses a consistent hierarchy: event/action title (14px semibold), actor context (12px muted with a small uppercase descriptor), outcome chip (11px bold with semantic success/danger colour, border and subtle tint), and timestamp (11px muted tabular numerals). Successful events must be visibly successful; failed events must use danger semantics, never the generic inactive/neutral treatment. Metadata aligns consistently on desktop and stacks cleanly on narrow screens. This pattern is mandatory for audit/activity timelines across modules.


### Shared action controls and icon consistency
Actions that represent the same operation must use the same shared component and presentation across all Staff workspaces. Refresh actions use the shared `StaffRefreshButton`: a 15px refresh icon, 8px icon-label gap, 36px minimum height, 13px semibold label, accessible name, disabled state while fetching, and a spinning icon plus “Refreshing…” label while loading (respecting reduced-motion preferences). Do not create text-only Refresh buttons or page-specific refresh icon variants. Apply the same consolidation principle to Add, Edit, Delete, Save, Cancel, Export, Copy and View actions as those controls are standardized. Shared behaviour is more important than merely matching CSS.


### Staff data visual hierarchy — mandatory across every tab
- Data meaning must be visible on first scan across Overview, Directory, Academic Assignments, Attendance, Leave & Holidays, Substitutions, Workload, Reports, ID Cards and History & Activity. This is not a badge-only rule.
- Summary/KPI cards use a clear label → prominent tabular number → optional supporting context hierarchy. Give each card a restrained semantic border/accent and subtle semantic surface tint when the metric has a defined meaning; use neutral treatment for context-only data.
- Attendance: Present = success, Absent = danger, Late/unmarked = warning, Leave/Half-day = info. Use the same semantic treatment in daily totals, monthly totals/legend, report metrics and row values.
- Leave: Approved = success, Pending = warning, Rejected = danger, Cancelled = neutral. Holiday active = success, inactive = neutral, category/context = info.
- Verification: Verified = success, Pending = warning, Rejected = danger. Employment active/login enabled = success; inactive/disabled = neutral or danger only where it represents a real access risk.
- Workload and assignment counts are informational; only highlight a genuinely high/attention metric as warning. Do not colour every number arbitrarily or use the accent palette as a substitute for semantic meaning.
- Tables remain readable and information-dense, but status columns and meaningful numeric columns carry semantic cues. Do not colour every cell or entire row without a domain reason. Colour supplements visible text and accessible labels.
- All metric cards and status visuals must be checked in Light and Dark modes and against the industry benchmark before a page is declared complete.


### Compact data typography and modal rhythm — mandatory
- Typography must follow information density and importance, not visual loudness. Ordinary data/event titles use 12–13px, secondary metadata 10–11px, labels 11–12px, and status chips 9–10px where legible. Reserve larger sizes for page-level headings and genuinely primary KPI values only.
- History & Activity is a compact audit timeline: 12px event title, 10px actor/timestamp metadata, compact 9px status chip, subtle semantic card tint and a narrow semantic edge. Do not enlarge every event or make audit history visually shouty.
- All modals share compact header/content/action spacing, 15px modal title, 11px description, existing form label/control tokens, compact 11px actions, and consistent surface/border/radius. Do not add bespoke modal sizing or typography per page without an accessibility or content-density reason.
- Semantic colour should create a restrained combination of text, border and low-opacity surface tint; do not rely on black-and-white text alone, and do not flood whole panels with saturated colour.


## Staff action affordances and empty workload states (2026-12-03)
- Buttons that open an add/create form or modal show a leading plus icon. Edit, delete, refresh, and navigation actions use purpose-matched icons; navigation actions use a directional/navigation symbol.
- Buttons remain intrinsically sized to their label and purpose. Profile Personal Details and Employment edit actions must not stretch to full row width; Add Qualification, Add Certification, and Add Experience remain compact and visibly actionable even when their lists are empty.
- Academic Assignment navigation is visually separated from its heading and descriptive text, with clear button surface, spacing, and navigation icon.
- Workload and timetable summaries retain semantic information styling and metric icons even when counts are zero. Empty timetable data is an informative state, not a disabled-looking table; zero counts remain readable and neutral while populated counts use success/info semantics.
- All Staff workspace and profile-modal buttons provide subtle hover feedback, visible keyboard focus, and clear disabled treatment. Hover feedback must not obscure semantic selected states, and reduced-motion preferences disable movement/animation.

## Staff Leave and Holiday workspace layout (2026-12-04)
- Use separate top-level Leave and Holidays destinations within Staff Management; avoid nested tabs that duplicate the main navigation.
- Leave Applications prioritizes the list: Search and Status remain visible; secondary filters are disclosed through a collapsed-by-default Advanced Filters control.
- Do not repeat a Staff dropdown when the search field already searches staff name and employee code.
- Keep the Applications list full-width. Maintain shared control typography, centralized semantic color tokens, responsive wrapping and existing button sizing. Do not solve local layout issues by changing global typography or unrelated page grids.


## Global compact filter toolbar contract (2026-12-04)

- A page's primary search, primary status/scope selector, and Advanced Filters disclosure belong in one compact toolbar row on desktop whenever those controls coexist.
- Search receives the flexible column, not the entire row: use a bounded/flexible grid such as minmax(240px, 1fr) alongside intrinsically sized selectors and action buttons. Never let a search input expand so far that it pushes adjacent primary filters onto another desktop row.
- Keep control heights, label typography, neutral surfaces, focus states, and button sizing on shared form/control tokens. Do not shrink typography or alter global input tokens to solve a local width problem.
- Advanced filters remain collapsed by default and reveal secondary filters below the primary toolbar.
- At tablet/mobile breakpoints, reflow intentionally: search may take a full row, while status and Advanced Filters remain grouped where space permits; on narrow phones they may stack. Do not clip, hide, or compress labels and controls.
- Apply this standard page by page; a global rule documents the expected pattern but must not force a risky one-shot redesign of unrelated pages.
- Regression checks verify desktop toolbar alignment and responsive wrapping at tablet and phone widths.
