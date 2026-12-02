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

## Behaviour
- Labels must be associated with their controls.
- Required and optional fields must be clearly identified.
- Validation is inline and near the affected field; do not rely on browser-native validation bubbles.
- No-change forms must not call the API and should communicate that there is nothing to save.
- Save success, failure, destructive confirmation, loading, empty, and permission-denied states must be consistent.
- Disabled controls use neutral disabled styling, not error red.
- Destructive actions use the shared danger variant.
