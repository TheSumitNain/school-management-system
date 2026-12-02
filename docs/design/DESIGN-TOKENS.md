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
