# UI Decision Log

## 2026-12-02 — Universal semantic colours are separate from themes
**Decision:** Information, error, success, warning, active, inactive/deactivated, enabled, disabled, pending, neutral, and destructive/delete colours are universal semantic roles across the entire project.

**Rules:**
- These colours are not theme colours and must not change when a user changes the application theme.
- Theme palettes are limited to brand identity and restrained interactive accents.
- Do not make a page, card, or full content area uniformly theme-coloured.
- Use centralized semantic tokens, with light/dark variants preserving meaning and contrast.
- Disabled/inactive states are neutral; destructive/delete actions are red; active/enabled states are green.
- Status meaning must also be conveyed by text, icon, or shape, not colour alone.
- Status badges, table indicators, and selected attendance controls must use matching semantic text, border, and subtle tinted surface so the state is obvious immediately on page load; selected controls must not use the theme primary colour as a substitute for their semantic meaning.

**Adoption:** Apply shared UI standards one page at a time, testing each page before moving to the next.

## 2026-12-02 — Every modal and form uses one visual field system
**Decision:** All fields inside every form and modal must look consistent across the project. Labels, entered values, helper text, validation messages, spacing, alignment, and control geometry must not vary by field meaning or page.

**Rules:**
- Use the shared form typography and geometry tokens; no page-specific label or value font overrides.
- Email, joining date, password, select, textarea, and other controls share the same value typography and common dimensions.
- Required/optional markers do not change the base label typography.
- Functional differences such as checkbox dimensions remain intentional, while their surrounding label and spacing remain consistent.
- Exceptions require a documented reason.

**Adoption:** Enforce the shared contract in FieldLabel and shared modal styles, then apply it to each page's custom form wrappers during page-by-page migration.

## 2026-12-02 — Form consistency migration expanded

Applied the universal form typography and control scale to Student, Staff, Academic, Attendance, Role, Teacher Assignment, Timetable, Platform Admin, and Staff workspace form/filter styles. Shared date-picker and select triggers now consume the same control typography tokens. The design-token checker requires the shared label/control tokens in the migrated style files so future edits cannot silently remove the contract. This is an incremental adoption milestone, not a claim that every legacy or future form has already been visually verified.


## 2026-12-02 — Distinct premium theme palette families

**Status: Superseded.** The historical grouping below was replaced by the independent accent architecture recorded later in this log; accent palettes no longer control sidebar surfaces.

**Historical decision:** Keep exactly eight palettes, grouped by navigation treatment and separated by clearly different colour families.

**Dark sidebar (also dark in Light appearance mode):**
- Royal Blue — deep navy navigation and clear royal-blue actions.
- Ocean Teal — deep teal navigation and calm teal actions.
- Slate — deep blue-grey navigation and neutral slate actions.
- Forest — deep forest navigation and restrained green actions.

**Premium light sidebar:**
- Amethyst — visible purple brand accents with a soft lavender sidebar.
- Mauve — muted plum/rose-violet accents with a warm mauve sidebar.
- Champagne Gold — rich, readable gold-brown actions with a warm ivory sidebar.
- Soft Rose — restrained rose accents with a pale rose sidebar.

**Rules:**
- Do not repeat blue, green, grey, or teal as premium light-sidebar options; those colour families are already represented by the dark-sidebar group.
- Premium palettes must have a clearly visible brand accent. Never use low-contrast, washed-out, or disabled-looking colours for normal navigation or primary actions.
- Keep workspace, cards, forms, and tables neutral; brand colour is limited to accents and subtle selected states.
- Dark sidebars must be deep and visibly coloured, not pure black.
- Every palette supports Light and Dark appearance modes.
- Semantic success, warning, error, information, active, inactive, pending, disabled, and destructive colours remain independent of all palettes.
- Saved preferences for retired palettes are migrated to the nearest retained palette.

**Retired:** Terracotta, Saffron, Dune, Glacier, Obsidian, Graphite, Ruby, Copper, Cobalt, Alpine, Evergreen, and Lagoon. The older Iris and Blush names are also migrated rather than exposed as selectable options.


## 2026-12-02 — Appearance, visual theme style and accent are independent

**Decision:** The application has three independent user preferences:
- **Appearance mode:** Light, Dark, System, or Automatic Schedule. Controls neutral surfaces, text contrast, borders, and colour-scheme behaviour.
- **Theme style:** Glassmorphism, Linear Gradient, Minimal Professional, Soft Depth, Elegant Executive, or Midnight Glow. Controls surface treatment, blur, gradients, elevation, radii, and decorative effects.
- **Accent palette:** Royal Blue, Ocean Teal, Slate, Forest, Amethyst, Mauve, Champagne Gold, or Soft Rose. Controls brand and interactive accent colours only.

**Rules:**
- Changing one preference must never reset either of the other two.
- Accent palettes must not define sidebar, workspace, card, form, modal, or table surfaces.
- Appearance mode owns all neutral Light/Dark surface and text tokens.
- Theme styles must preserve control geometry, form typography, semantic colours, readability, accessibility, and responsive behaviour.
- Glass blur is selective and must have a reduced-transparency fallback; data-heavy tables and form controls remain readable.
- Semantic success, warning, error, information, active, inactive, pending, disabled, and destructive colours remain independent of all three preferences.
- Existing saved palette values migrate to accentPalette; old appearance and schedule choices are preserved. New theme style defaults to Minimal Professional.

**Initial style catalogue:** Glassmorphism, Linear Gradient, Minimal Professional, Soft Depth, Elegant Executive, Midnight Glow.


## 2026-12-02 — Theme styles expanded; Audience Experience removed

**Decision:** Remove the separate Audience Experience setting and its presets. Keep visual customisation focused on three independent controls: Appearance mode, Theme style, and Accent palette.

**Theme style catalogue:** Glassmorphism, Linear Gradient, Minimal Professional, Soft Depth, Elegant Executive, Midnight Glow, Aurora Atmosphere, Contour Flow, and Soft Neumorphic.

**Rules:** Theme styles may change background treatments, translucency, blur, gradients, texture, elevation, and glow. They must not change data, permissions, workflows, semantic status colours, standard form typography, or control geometry. Transparency must have a reduced-transparency fallback. Dense data surfaces must remain readable in every style. Existing theme preferences are migrated to persistence version 12 without changing appearance, accent, or schedule selections. Legacy Paper & Canvas and School Doodles selections migrate to Contour Flow.


## 2026-12-02 — Contour Flow refinement and four additional accents

**Decision:** Thin Contour Flow strokes to 0.6px and tighten contour spacing. Add four distinct accent options: Lime Pop (#C7F45B), Bhagwa, Ice Mint (#82ECE4), and Coral, bringing the catalogue to twelve.

**Accessibility:** Bright swatch colours remain true to their preview values; action colours are contrast-adjusted for readable text in Light and Dark modes. Semantic status colours and neutral surfaces remain independent.


## 2026-12-02 — Twenty distinct accent palette options

**Decision:** Remove Forest from the selectable accent palette and expand the catalogue to exactly twenty options. Add Indigo, Sky Blue, Cyan, Jade, Fuchsia, Plum, Burgundy, Crimson, and Tangerine to the existing eleven remaining palettes.

**Migration:** Existing saved Forest selections migrate to Ocean Teal so no user is left with an unsupported palette value. The theme style and appearance preferences remain unchanged.

**Accessibility:** Each new palette has separate Light and Dark action/focus shades and a distinct preview swatch. Accent palettes remain independent of neutral surfaces and universal semantic status colours.


## 2026-12-03 — Unified application tooltips

**Decision:** Use one shared tooltip layer for every application hint. Normalize native HTML `title` attributes into the same `data-tooltip` pipeline so browser-default tooltip bubbles cannot appear in any route, including lazily rendered pages and dialogs.

**Visual contract:** Theme-aware raised surface, semantic text/border, subtle brand edge, shared typography/radius/spacing/shadow tokens, viewport-safe placement, and reduced-motion-aware entrance. Preserve keyboard focus behavior and expose visible tooltip content via `aria-describedby`.

**Verification:** Extend Settings E2E coverage to test both existing data-tooltip navigation hints and dynamically inserted native title attributes, including cleanup and accessible description wiring.


## 2026-12-03 — Debounced remote search is mandatory across all pages

**Decision:** Every remote search field uses one shared debounced-search contract. Search keystrokes update local input state immediately, but do not each trigger an API request.

**Standard:** 300ms default debounce, whitespace normalization, no request for empty/whitespace-only terms, pagination reset on settled term changes, cancellation or stale-response protection, and cache/query keys scoped by search term plus tenant/user/permission context.

**Coverage:** Applies to page/table/directory search and remote dropdown/autocomplete lookups. It does not apply to local-only filtering, initial list loading, or explicit create/update/delete/form-submit actions. Page-specific timers and direct per-keystroke remote calls are prohibited.

**Adoption and verification:** Inventory all search controls page by page, migrate them to the shared hook/component, and test request counts, final-term correctness, clearing, pagination reset, and stale-response handling. Documentation of the contract is not itself proof that every page has been migrated.


## 2026-12-03 — Theme-consistent textareas and predictable modal scrolling

**Decision:** Textareas and description fields use the same theme-aware input surface token as text inputs and selects throughout the application. Shared modals keep their header stationary and scroll only their content region when required.

**Rules:** A modal that fits the available viewport must not display unnecessary scrollbars. Long forms may scroll within the content area while keeping the modal header and actions usable. No horizontal scrolling or clipping of required form content is permitted; layouts must wrap responsively.

**Verification:** Check short and long modals on desktop and mobile in Light and Dark appearance modes, including textarea background, placeholder, focus, disabled, and validation states.


## 2026-12-03 — Enforce modal form and leave-type selector consistency

**Observed issue:** Add Holiday used a page-specific textarea background and a nested form scroll region, which bypassed the shared theme surface and modal scrolling contract. Staff Attendance also exposed only three leave types until a “See more” action was used.

**Decision:** All text-entry controls use the semantic `--color-surface` token even when feature CSS sets dimensions. The shared modal content is the only scroll owner; feature forms must not create nested scrolling. Modal action rows reuse the shared modal action styling. Staff Attendance displays the complete active leave-type list in the shared Select popup, without See more / See less controls.

**Verification:** Add regression assertions for textarea/input computed-background parity, no modal-body overflow when the form fits, and all four fixture leave types visible with no See more / See less controls.

## 2026-12-03 — Staff overview metrics use semantic status colours

**Decision:** Staff overview summary cards and account-readiness counts communicate data meaning through semantic colour, not neutral number styling alone.

**Rules:** Total counts use info; active employment and healthy enabled access use success; incomplete profiles, disabled login on active employees, and pending password changes use warning/danger according to impact; inactive employment remains neutral. Attention metrics resolve to success when their count is zero. Cards use matching foreground, border and subtle surface tint; readiness counts use semantic foreground. Labels remain explicit so colour is never the only status cue.

**Verification:** Staff overview E2E asserts summary values and semantic state for all four cards and all three readiness counts.

## 2026-12-03 — Avoid redundant holiday calendar context text

**Decision:** The holiday calendar's selected Academic Year control is sufficient context. Remove the extra “Showing holidays for [year] ([start] to [end])” line to preserve vertical space for actual holiday data, statuses, and future content.

## 2026-12-03 — Industry benchmark review is mandatory before UI sign-off

**Decision:** Every page/workflow UI review must compare its information hierarchy and interaction patterns with relevant established school ERP / SaaS products, starting with the supplied CoreAxis School ERP manual: https://coreaxis.info/manual/dashboard.html.

**Rules:**
- Review what the user needs to know first, the order of metrics/actions/data, what belongs in a card versus a table/list, what supporting context each metric needs, and which semantic status colour communicates its meaning.
- Use benchmark products as usability evidence, not as a mandate to copy their branding, exact layout, or business rules.
- Record adopted patterns and deliberate deviations. Consider role permissions, Indian school workflows, realistic data scale, accessibility, responsive behaviour, and existing project scope.
- A page cannot be signed off on visual consistency or passing build alone; the benchmark review, relevant functional tests, and responsive/light-dark checks are part of completion.
- Reuse the CoreAxis dashboard/staff benchmark notes in UI-DESIGN-SYSTEM.md and refresh the comparison when a page's workflow materially changes.

**Initial benchmark observations:** CoreAxis places date/session and key KPI cards first, followed by needs-attention and upcoming items, then monthly/operational summaries and shortcuts. Its KPI cards pair the main value with a label and useful context. Staff attendance surfaces daily counts and marked progress before the register; leave review exposes days and remaining balance before approval; holiday planning foregrounds the academic year, working/holiday totals and a year-at-a-glance calendar.

**Adoption:** Mandatory from 2026-12-03 for every page, beginning with the ongoing Staff Management page-by-page review.

## 2026-12-03 — Attendance KPI counts are school-wide, not page-local

**Decision:** Daily attendance summary cards must report the selected date across the full eligible school roster. Pagination applies only to the visible register.

**Rules:** Never download all staff attendance rows into the browser to calculate headline counts. Use a school-scoped, permission-checked backend aggregate. Keep page-local counts explicitly labelled if they remain visible during the migration. Missing attendance rows must not be treated as holidays; calendar rules determine non-working days.

**Adoption:** Implement the aggregate summary contract as the next Staff Attendance improvement, preserving the 50-row pagination limit and existing search/filter behaviour.


## 2026-12-03 — Staff action controls use shared components
- Identical actions must not be independently recreated with inconsistent icons, sizes, gaps, labels or loading behaviour.
- Introduced `StaffRefreshButton` and adopted it in Staff Attendance (daily and monthly), History & Activity, Leave Applications, Holiday Calendar, Operational Reports, Substitutions, Teaching Workload and Workload Report.
- Refresh icon is always present; fetching disables the action and animates the icon with a clear “Refreshing…” label. Reduced-motion settings are respected.
- Future action standardization must use shared components for Add, Edit, Delete, Save, Cancel, Export, Copy and View rather than page-specific button markup.


## 2026-12-03 — Staff data-first semantic presentation

**Decision:** Apply semantic data visualisation across every Staff workspace tab, not only action controls or status badges. KPI/summary cards use label-number-context hierarchy, semantic border/accent/tint, and prominent tabular numbers. Attendance, leave, verification, employment/access and workload values use meaning-based roles; context-only values stay neutral. Tables highlight meaningful status/numeric data without painting every cell.


## 2026-12-03 — Compact data typography and shared modal rhythm

**Decision:** Reduce unnecessary visual loudness in Staff History & Activity and use compact event typography with semantic tinted cards. Standardize all modal headers, content spacing, form controls and actions with a compact shared rhythm; preserve centralized form tokens and semantic colour.


### 2026-12-03 — Staff button affordances, hover feedback and empty workload presentation
- Profile edit actions are compact and content-sized; add actions use plus icons; navigation actions use directional icons and spacing that distinguishes them from headings.
- Empty qualification/certification/experience lists must not make Add actions look disabled.
- Workload and timetable cards keep semantic colour and icons for zero-valued metrics; empty schedules use an explicit informative state.
- Every Staff workspace and modal button has a consistent hover/focus response and a deliberate disabled state.

### 2026-12-04 — Staff Leave and Holidays navigation and filter hierarchy
- Leave and Holidays are separate top-level Staff Management tabs, consistent with the reference ERP's distinct Leave Management and Holiday Calendar destinations. Each opens directly into its own workspace; nested duplicate navigation is removed.
- Leave Applications is list-first. Search and Status stay visible; Leave Type, Academic Year and date range are collapsed under Advanced Filters. Avoid a duplicate Staff selector because search already covers staff name and employee code.
- Keep list actions beside the Applications heading. Preserve existing server-side filters, pagination, permissions, confirmation flows and semantic status styling.
- Reference workflow: https://coreaxis.info/manual/dashboard.html (Staff, Staff Attendance, Leave Management and Holiday Calendar navigation). These references inform patterns, not a requirement to clone vendor features.


## 2026-12-04 — Compact primary search/filter toolbar

**Decision:** Primary search, status/scope selector and Advanced Filters disclosure share one compact desktop row. Search uses the flexible remaining width while the selector and action retain content-appropriate widths. Secondary filters stay below the row and collapsed by default. At smaller breakpoints the toolbar reflows without clipping or reducing shared typography/control sizing.

**First adoption:** Staff Management Leave Applications. This corrects the oversized full-width search field that previously occupied its own row and separated Status and Advanced Filters.
