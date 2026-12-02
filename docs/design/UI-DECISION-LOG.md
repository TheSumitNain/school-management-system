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
