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

Appearance mode (Light/Dark/System/Schedule), visual theme style, and accent palette are separate controls. The appearance system owns neutral surfaces and text; theme style owns visual treatments such as glass blur, gradients, elevation, and glow; accent palette owns brand and interactive accent colours. Every combination must remain readable, responsive, and semantically consistent. See DESIGN-TOKENS.md for the complete catalogue and constraints.


## Independent audience experience

Audience Experience is a fourth independent personal preference, available to every authenticated user regardless of role, gender, age, or portal. It complements rather than replaces Appearance mode, Theme style, and Accent palette.

Initial experience catalogue:
- **Standard:** current default density, typography, and visual language.
- **Elder Friendly:** user-selectable larger readable typography, larger touch targets, clearer labels, stronger contrast, and reduced visual clutter. It must not infer a user's age.
- **Kids Friendly:** cheerful but controlled illustrations, friendly empty states, approachable iconography, and playful decorative details. Core data tables, forms, validation, navigation, and status meanings remain professional and fully usable.
- **Pink Dream:** optional soft pink, lavender, and elegant decorative accents; available to every user without gender assumptions or restrictions.
- **Nature Calm:** restrained natural tones and calm decorative details, while neutral surfaces and semantic status tokens remain governed by the other settings.
- **Focus Mode:** reduced decorative motion and visual clutter, clear hierarchy, and distraction-minimised content presentation.

Rules:
- Audience Experience is opt-in and per-user; never auto-assign it from role, age, gender, student status, or other inferred attributes.
- All experiences must work with every Appearance mode, Theme style, and Accent palette.
- Experiences may adjust typography scale, touch target sizing, illustration treatment, and decorative density only through centralized tokens/components.
- Do not hide, truncate, compress, or remove operational data to achieve an experience.
- Do not change permission behaviour, workflows, validation rules, or semantic status meanings.
- Respect reduced-motion preferences; decorative animation must be optional and non-essential.
- Elder Friendly is an accessibility-oriented preset, not a substitute for operating-system zoom, assistive technology, or formal accessibility testing.
- Kids Friendly is a visual presentation, not a child-safety/privacy control.
- Settings must provide a clear Standard reset and preserve all other independent preferences when an experience changes.
- Add the feature only after a shared token contract and cross-combination responsive/accessibility tests are in place.
