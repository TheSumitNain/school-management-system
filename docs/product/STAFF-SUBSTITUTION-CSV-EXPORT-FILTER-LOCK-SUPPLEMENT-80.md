# Staff Substitution CSV Export Filter-Lock Supplement 80

> **Historical evidence note.** This supplement records a focused UI/query/export contract and the validation checkpoint available when it was written. The present browser CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Pending, queued, cancelled or in-progress wording below is not the live dashboard.

## Purpose

Document the filter interaction contract while a complete multi-page substitution-history CSV is being assembled.

## Audit finding

The history date pickers and staff selector were already disabled during export. The debounced staff-search input remained editable, however. Although the export operation used the filter values captured when it started, allowing the search text to change during the download could make the visible filter state appear inconsistent with the export in progress.

## Change

In `frontend/src/features/school-admin/components/StaffSubstitutionWorkspace.tsx`, the staff-search input now receives `disabled={isExporting}`, matching the date pickers and staff selector.

No API contract, query key, pagination size, filter semantics, CSV format, or backend behavior changes.

## Regression coverage

Added Playwright test:

`substitution history filters stay locked while the complete CSV is being prepared`

The test:
1. Seeds 51 matching history records so export requires two requests.
2. Holds the second page response open.
3. Confirms the staff-search input and staff selector are disabled while export is pending.
4. Releases the second page and waits for the CSV download.
5. Confirms both controls become enabled again after export completes.

Extended the existing later-page failure regression to grant staff-search permission and verify that the staff-search input, staff selector and Export button are enabled again after the second page returns HTTP 503. The failed export still creates no download.

The test also exercises the real multi-page export path and checks the expected download filename.

## Documentation contract

- All filters that influence substitution export remain locked while export is being assembled.
- The lock covers From date, To date, staff-search input, and staff selector.
- Controls are restored in the export cleanup path whether the operation succeeds or fails.
- Export remains all-or-nothing: no partial CSV is downloaded when a page fails or pagination becomes inconsistent.

## Validation status

- UI fix committed in `736df840`.
- Playwright pending-export regression committed in `0054b0b4`.
- Failure-cleanup restoration assertions committed in `ef4412b7`.
- Main completion specification updated.
- Latest frontend CI must complete the Playwright suite before this regression is considered verified.
