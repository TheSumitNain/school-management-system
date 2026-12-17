# Design Tokens

## Token layers
1. **Foundation tokens**: surfaces, text, borders, spacing, typography, radius, elevation, and focus.
2. **Theme tokens**: brand/primary accents and selected/interactive emphasis.
3. **Semantic tokens**: fixed meaning-based colours, independent of theme.

## Semantic colour roles (universal)
| Role | Token family | Intended use |
|---|---|---|
| Information | `--color-info*` | Informational notices, help/status information |
| Success | `--color-success*` | Successful save, completion, positive confirmation |
| Warning | `--color-warning*` | Caution, pending attention, potentially risky action |
| Error | `--color-danger*` | Validation errors, failed operations, critical problems |
| Active / Enabled | `--color-status-active*` | Active records and enabled settings |
| Inactive / Deactivated | `--color-status-inactive*` | Inactive, archived, deactivated records |
| Pending | `--color-status-pending*` | Waiting for review/action |
| Disabled | `--color-disabled*` | Disabled controls and unavailable capabilities |
| Destructive / Delete | `--color-action-danger*` | Delete, revoke, permanently remove, destructive confirmation |
| Neutral | Neutral foundation tokens | Draft, unknown, not applicable, ordinary metadata |

The universal semantic token definitions live in the shared semantic section of `frontend/src/styles/tokens.css`, outside palette blocks. Light and dark modes may use different contrast-safe shades, but every palette must preserve the same semantic meaning. Palette selectors are prohibited from overriding semantic tokens.

### Required semantic tokens
- Information: `--color-info`, `--color-info-soft`, `--color-info-border`
- Success: `--color-success`, `--color-success-soft`, `--color-success-border`
- Warning: `--color-warning`, `--color-warning-soft`, `--color-warning-border`
- Error/destructive: `--color-danger`, `--color-danger-soft`, `--color-danger-border`
- Active: `--color-status-active`, `--color-status-active-soft`
- Inactive: `--color-status-inactive`, `--color-status-inactive-soft`
- Pending: `--color-status-pending`, `--color-status-pending-soft`
- Disabled: `--color-disabled`, `--color-disabled-soft`
- Destructive action: `--color-action-danger`, `--color-action-danger-hover`

### Universal form typography tokens

All modal and form fields share these tokens, independent of page or field type:

| Token | Purpose |
|---|---|
| `--form-label-font-size`, `--form-label-font-weight`, `--form-label-line-height` | One consistent label style |
| `--form-control-font-size`, `--form-control-font-weight`, `--form-control-line-height` | One consistent value-entry style |
| `--form-helper-font-size`, `--form-error-font-size` | Consistent helper and validation text |
| `--form-label-control-gap`, `--form-field-gap`, `--form-row-gap` | Consistent field and form spacing |

Do not override these values in individual pages or modals. The shared `FieldLabel` and modal form styles consume these tokens; new shared controls must use the same contract.

## Theme colours
Theme colours are reserved for brand identity and restrained interaction accents: primary buttons, selected navigation/tab indicators, links where appropriate, focus rings, and subtle highlights. Theme colours must not be used to paint every card, panel, table row, or page background.

## Rules
- Never map semantic roles to the current theme's primary colour.
- Never use success green for a generic primary action.
- Never use error red for ordinary inactive/disabled states.
- Disabled controls use neutral styling and remain distinguishable from destructive actions.
- A delete action uses destructive styling; a deactivated record uses neutral inactive styling.
- Active/enabled uses green; inactive/deactivated/disabled uses neutral grey; pending uses amber.
- Status must also have text/icon/shape; never communicate meaning by colour alone.
- Use central CSS variables/design tokens only. No component-level hard-coded colour values.
- Check contrast in both light and dark themes.
- Automated design-token checks must fail if semantic tokens are missing or a palette block overrides them.

## Complete UI foundation scales

The following values are central contracts, not page-local styling choices:

- **Spacing:** `--space-0` through `--space-12`, plus page, section, card, field, and control-gap aliases. Use these for margin, padding, grid/flex gaps, and section rhythm.
- **Typography:** shared font-size, weight, line-height, and letter-spacing scales. Page-specific arbitrary font sizes are not allowed for standard UI.
- **Control geometry:** small/medium/large control and button heights, checkbox/radio dimensions, and icon-size scale.
- **Shape and elevation:** shared border widths, radius scale, and shadow levels.
- **Motion and layering:** standard transition durations/easing and z-index layers for dropdowns, sticky content, overlays, toasts, and tooltips.
- **Semantic actions:** delete/revoke/permanent removal use `--color-action-danger*`; validation and operation errors use `--color-danger*`. Disabled/inactive stays neutral and is never styled as destructive.

The token checker verifies required foundation and semantic token coverage. New values must be added here and to the checker before component adoption.

### Compact form typography baseline

Use the compact typography already established in the Class / Section / Subject academic forms as the project-wide baseline:

- Field labels: **11px**, semibold (600), line-height 1.4
- Entered values and control text: **12px**, regular (400), line-height 1.4
- Helper text: **10px**
- Validation errors: **11px**

These values are centrally defined by the form tokens. Do not increase standard form typography to 13–14px on individual pages. Headings, table content, badges, and explanatory page copy have their own hierarchy and should not be mistaken for field typography.


## Independent visual theme system

The theme engine separates three preferences. They are stored independently and may be combined freely:

| Preference | Options | Responsibility |
|---|---|---|
| Appearance mode | Light, Dark, System, Automatic Schedule | Neutral page/workspace/surface/sidebar/input colours, text, borders and colour scheme |
| Theme style | Glassmorphism, Linear Gradient, Minimal Professional, Soft Depth, Elegant Executive, Midnight Glow, Aurora Atmosphere, Contour Flow, Soft Neumorphic | Surface effects, blur, gradients, elevation, radius and decorative treatment |
| Accent palette | Royal Blue, Ocean Teal, Slate, Amethyst, Mauve, Champagne Gold, Soft Rose, Lime Pop, Bhagwa, Ice Mint, Coral, Indigo, Sky Blue, Cyan, Jade, Fuchsia, Plum, Burgundy, Crimson, Tangerine | Brand, primary action, focus, selected navigation and restrained highlights only |

### Theme-style constraints
- Glassmorphism uses selective translucent surfaces and blur; never reduce text, form, table or modal readability. Respect reduced-transparency preferences and use a solid-surface fallback.
- Linear Gradient uses controlled gradients for primary actions and selected decorative areas, not as a blanket page or table background.
- Minimal Professional is the default and uses clean surfaces and crisp borders.
- Soft Depth uses restrained elevation and shadows, not excessive floating panels.
- Elegant Executive uses refined neutral surfaces and understated borders.
- Midnight Glow uses restrained accent glow, not bright neon across the application.
- Aurora Atmosphere uses layered radial background light; keep content surfaces readable and animation non-essential.
- Contour Flow uses fine 0.6px low-contrast topographic contour lines with tighter spacing and soft ambient gradients on the workspace only. Keep content surfaces, forms, tables, dialogs and data grids opaque and readable; use brand tokens at restrained opacity and support Light/Dark modes without changing layout or contrast.
- Soft Neumorphic uses subtle raised/inset depth with visible borders and accessible contrast; avoid low-contrast controls.
- Every style supports both Light and Dark appearance modes and all accent palettes.
- Theme styles must not change shared form typography, control geometry, spacing, semantic status colours, or responsive layout.

### Migration
The persisted theme store is version 12. Existing palette values migrate to accentPalette, including legacy retired identifiers. Existing Light/Dark/System/Schedule preferences and schedule times are retained. Existing users receive minimal as the initial theme style. Legacy Paper & Canvas and School Doodles selections migrate to Contour Flow. The accent palette no longer controls sidebar or workspace surfaces. Twenty accent palettes are available. Forest is retired and existing Forest preferences migrate to Ocean Teal. The expanded catalogue adds Indigo, Sky Blue, Cyan, Jade, Fuchsia, Plum, Burgundy, Crimson, and Tangerine alongside Lime Pop (#C7F45B), Bhagwa, Ice Mint (#82ECE4), and Coral; saturated colours use contrast-adjusted action tones where required.
