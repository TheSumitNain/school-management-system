# Staff Substitution — Spreadsheet-Safe CSV Export Supplement 74

> **Historical evidence note.** This supplement records a focused UI/query/export contract and the validation checkpoint available when it was written. The present browser CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Pending, queued, cancelled or in-progress wording below is not the live dashboard.

## Scope

The substitution-history CSV export includes school-controlled and staff-entered text fields such as class, section, subject, room and teacher display names. A CSV opened in spreadsheet software can interpret cells beginning with formula markers as executable formulas rather than plain text.

## Existing implementation

The shared CSV cell formatter in `StaffSubstitutionWorkspace.tsx`:
- converts nullish values to an empty string;
- prefixes an apostrophe when the cell begins with `=`, `+`, `-` or `@`, allowing leading whitespace;
- doubles embedded double quotes;
- wraps every cell in double quotes.

This keeps the output structurally valid CSV while neutralizing spreadsheet formula prefixes. The export remains UTF-8 with BOM for spreadsheet compatibility.

## Regression coverage added

A focused Playwright acceptance test exports a row containing:
- a class name beginning with `=1+1`;
- a section name beginning with a whitespace-prefixed `-`;
- a subject beginning with a tab-prefixed `@`;
- an original teacher display name beginning with `+cmd`;
- a room value containing embedded double quotes.

The test reads the downloaded CSV and asserts both cells are apostrophe-prefixed inside correctly quoted CSV cells. Existing tests continue to verify full multi-page export and that a failed later page creates no partial download.

## Product/data contract

- Formula neutralization applies to every exported text cell, not only the currently known display fields.
- CSV export remains bounded to 50 rows per request and validates pagination consistency before creating the download.
- No partial CSV is created if a later page fails, changes its total, returns an incomplete page, or repeats/returns an invalid record ID.
- This is an export-format safeguard; it does not alter stored names, reasons, or other source data.

## Empty-history behavior

- The export control remains disabled when the server reports `total=0`; users are not offered a download with no history rows.
- The Playwright regression test verifies this empty-state behavior rather than forcing a header-only download.

## Validation status

The new Playwright test is committed. Frontend CI must complete the browser acceptance suite on the latest branch head before the change is considered validated. Backend behavior and database migrations are unchanged.
