# Design Tokens

## Token layers
1. **Foundation tokens**: surfaces, text, borders, spacing, typography, radius, elevation, and focus.
2. **Theme tokens**: brand/primary accents and selected/interactive emphasis.
3. **Semantic tokens**: fixed meaning-based colours, independent of theme.

## Semantic colour roles (universal)
| Role | Intended use | Colour family |
|---|---|---|
| Information | Informational notices, help/status information | Blue / cyan |
| Success | Successful save, completion, positive confirmation | Green |
| Warning | Caution, pending attention, potentially risky action | Amber / yellow |
| Error | Validation errors, failed operations, critical problems | Red |
| Active | Active/enabled records and currently effective states | Green |
| Inactive / Deactivated | Inactive, archived, deactivated records | Neutral grey |
| Enabled | Enabled setting or capability | Green |
| Disabled | Disabled control or unavailable capability | Neutral grey |
| Destructive / Delete | Delete, revoke, permanently remove, destructive confirmation | Red |
| Pending | Waiting for review/action | Amber |
| Neutral | Draft, unknown, not applicable, ordinary metadata | Neutral grey |

Semantic colour families are fixed across themes. Exact shades must be defined as centralized tokens with light/dark variants that preserve the same meaning and adequate contrast. Do not pick arbitrary hex values inside components.

## Theme colours
Theme colours are reserved for brand identity and restrained interaction accents: primary buttons, selected navigation/tab indicators, links where appropriate, focus rings, and subtle highlights. Theme colours must not be used to paint every card, panel, table row, or page background.

## Rules
- Never map semantic roles to the current theme's primary colour.
- Never use success green for a generic primary action.
- Never use error red for ordinary inactive/disabled states.
- Disabled controls use neutral styling and remain distinguishable from destructive actions.
- A delete action uses destructive styling; a deactivated record uses neutral inactive styling.
- Status must also have text/icon/shape; never communicate meaning by colour alone.
- Use central CSS variables/design tokens only. No component-level hard-coded colour values.
- Check contrast in both light and dark themes.
