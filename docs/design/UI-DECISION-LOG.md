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
