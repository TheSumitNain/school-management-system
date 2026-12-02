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


## 2026-12-02 — Audience Experience is a universal independent preference

**Decision:** Add an Audience Experience preference that every user can choose, regardless of role, age, gender, or portal. It is independent of Appearance mode, Theme style, and Accent palette.

**Initial catalogue:** Standard, Elder Friendly, Kids Friendly, Pink Dream, Nature Calm, and Focus Mode.

**Rules:**
- Experiences are opt-in presets; never infer or enforce them based on role, age, gender, or student/parent/staff status.
- Elder Friendly may increase typography and touch-target sizes, strengthen contrast, and reduce clutter.
- Kids Friendly may use cheerful illustrations and playful decoration, while keeping forms, tables, operational data, and navigation clear and professional.
- Pink Dream is available to everyone; no gender-based defaults or restrictions.
- Nature Calm and Focus Mode affect presentation only, not data, permissions, workflows, or semantic status meaning.
- Every experience must combine with all existing appearance modes, theme styles, and accent palettes.
- Use centralized tokens and shared components; do not hide, clip, truncate, or compress information.
- Respect reduced-motion preferences and provide a one-click Standard reset.
- This preference is not an age detector, child-safety feature, or substitute for accessibility testing.

**Implementation sequence:** first fix the stale responsive assertion for the current eight accent palettes and six theme styles; then implement the audience preference in the theme store and Settings; then add combination, persistence, responsive, and accessibility regression coverage.
