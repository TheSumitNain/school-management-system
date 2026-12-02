# Interaction and Validation Standards

## Feedback
- Success: green semantic treatment.
- Error: red semantic treatment.
- Warning: amber semantic treatment.
- Information: blue/cyan semantic treatment.
- Pending: amber semantic treatment.
- Inactive/deactivated and disabled: neutral grey semantic treatment.
- Destructive/delete: red semantic treatment.

## Forms
- Validate on submit and, where appropriate, after a field has been touched.
- Show concise inline messages adjacent to the relevant field.
- Preserve entered values after recoverable errors.
- Prevent duplicate submissions while saving.
- Do not close a modal on failed save; close/reset after successful save.
- Block no-op submissions and show a consistent no-changes message.
- Explain the impact of destructive actions and require confirmation when data is removed or revoked.

## State coverage
Every interactive page should be checked for loading, empty, success, validation error, server error, permission denied, disabled, and read-only states.
