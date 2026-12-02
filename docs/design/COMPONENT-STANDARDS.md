# Component Standards

All modules must use shared implementations or shared style primitives for the same control type.

## Standardised controls
- Buttons: primary, secondary, tertiary/ghost, danger; consistent height, padding, icon gap, focus, hover, disabled, and loading states.
- Text inputs and textareas: consistent label, required marker, placeholder, helper text, error text, focus, disabled, and read-only treatment.
- Search: shared search field, clear action, debounce behaviour where applicable, and empty result treatment.
- Select/dropdown: consistent trigger, option list, selected/disabled options, keyboard behaviour, and portal positioning.
- Checkbox/radio/switch: shared alignment, hit area, checked, unchecked, indeterminate, and disabled states.
- Date picker: shared trigger, calendar surface, month/year navigation, range selection, bounds, and validation.
- Tables: consistent headers, row height, alignment, wrapping, empty/loading/error states, pagination, and responsive overflow strategy.
- Tabs/navigation: shared active indicator, keyboard behaviour, wrapping/scrolling rules, and selected state.
- Modal/dialog: shared width, spacing, header/footer, scroll behaviour, close/cancel/save rules, and confirmation pattern.
- Toast/alert/badge: use semantic colour roles and consistent wording/placement.
- Labels/help: consistent typography, required/optional indicators, and info affordances.
- Field labels must use the shared `frontend/src/shared/components/FieldLabel.tsx` component wherever a field has a visible label. It keeps `*` / `(Optional)` inline with the label, provides consistent help affordances, and must not be replaced by page-specific required/optional markup. The required `*` or `(Optional)` indicator must stay on the same line as its field label; it must never be placed on a separate line below the label. Conditional requirements (for example, “Required when used”) also remain inline. Use `status="none"` for search/filter/configuration labels that are not form requirements; do not incorrectly mark filters as optional. Use `required`, `conditional`, or the default optional status only for actual data-entry fields.

## Universal form and modal visual consistency

Every form and modal must render the same field system, regardless of module or field meaning. Email, joining date, password, dropdown, textarea, search/filter field, and other controls must not acquire different typography or geometry merely because they are on different pages.

- Field labels use the shared `FieldLabel` component and the exact same font family, size, weight, line-height, and text colour.
- Text inputs, selects, date pickers, textareas, and other value-entry controls use the same control font family, size, weight, line-height, height, padding, border, radius, and focus treatment.
- Helper text and validation errors each use one shared typography scale and spacing rule.
- Label-to-control gap, field-to-field gap, form row gap, and modal content padding use foundation tokens.
- Required/optional markers may communicate status, but must not change the label's base typography or cause a different label style.
- Different control types may retain their functional affordances (for example, a checkbox remains compact), but their surrounding label, helper, error, alignment, and spacing remain consistent.
- A page or modal must not add local font-size/weight overrides for standard form labels or values. Any justified exception must be documented in the UI decision log.

## Behaviour
- Labels must be associated with their controls.
- Required and optional fields must be clearly identified on the same line as the label: required uses `*`; optional uses `(Optional)`. The indicator must not drop to a second line at narrow widths. Conditional requirements remain inline as descriptive text.
- Validation is inline and near the affected field; do not rely on browser-native validation bubbles.
- No-change forms must not call the API and should communicate that there is nothing to save.
- Save success, failure, destructive confirmation, loading, empty, and permission-denied states must be consistent.
- Disabled controls use neutral disabled styling, not error red.
- Destructive actions use the shared danger variant.

## Shared geometry and visual contract

Every page must use the same foundation tokens for:
- margins, padding, field gaps, card padding, section spacing, and responsive page gutters;
- label/control alignment, icon-to-text gaps, action-row alignment, and table cell alignment;
- font family, size, weight, line-height, and text hierarchy;
- control/button heights, checkbox/radio sizes, icon sizes, border widths, radii, and elevation;
- focus, hover, active, disabled, loading, invalid, read-only, and destructive states.

Do not introduce one-off pixel values for common components. A justified exception must be documented in the UI decision log and must not create inconsistent behaviour for the same control on another page.

### Form consistency adoption status

The shared form contract is now applied to the common field components and the current Student, Staff, Academic, Attendance, Role, Teacher Assignment, Timetable, Platform Admin, and Staff workspace form/filter styles. Custom date-picker and select triggers also consume the shared control typography tokens. The design-token checker now guards these migrated styles against dropping the shared label/control typography tokens. This is an incremental migration: any newly added form or legacy form discovered outside this coverage must adopt the same tokens before its page is considered complete.

### Compact form typography baseline

The Class / Section / Subject academic form typography is the reference baseline for all standard forms: 11px labels, 12px entered/control text, 10px helper text, and 11px validation errors. These are centrally tokenized. A module must not enlarge standard field typography independently; preserve the same readable compact scale across all forms and modals.
