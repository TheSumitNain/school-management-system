# Staff Substitution — Historical Fixture Employment Boundary Supplement 73

> **Historical evidence note.** This supplement records a focused employment/leave guard scenario and the validation state available when it was written. The current backend CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Do not interpret dated pending-CI wording below as the current dashboard.

## Failure observed

The restricted-runtime lifecycle integration test creates a valid historical substitution on the previous Monday in the disposable 2026–27 Academic Year. On the current CI date (2026-12-11), that historical date is in December 2026.

Earlier V106/V110 Create-boundary probes deliberately set both fixture teachers' joining dates to **2027-01-04** to prove that a cover on the exact joining date is accepted and a cover before it is rejected. The test restored the original date after each probe, but the original date was itself 2027-01-04. The later historical fixture therefore failed at the V110 trigger with SQLSTATE `23514`, correctly reporting that the cover date preceded a teacher's joining date.

This was a fixture sequencing defect, not a production guard defect.

## Correction

After the real restricted-runtime Create → Replace → Cancel lifecycle has completed and the employment-period edit-after-cancellation assertions have run, the fixture now restores both teachers' joining dates to **2026-04-01**, the start of the disposable Academic Year.

This date is:
- within the fixture Academic Year;
- earlier than the historical previous-Monday cover date;
- compatible with the retained employment end date (2027-01-03);
- changed only after active substitutions have been cancelled, so V109's active-history guard remains fully exercised.

The historical row is still inserted through the privileged fixture connection and validated by the real database triggers. The restricted runtime Cancel and Replace methods must still reject historical coverage, and the test still verifies the row remains active with no lifecycle audit events.

## Integrity retained

- No production migration or trigger was changed.
- V106 inclusive employment-end validation remains unchanged.
- V110 inclusive joining-date validation remains unchanged.
- V109 still prevents profile-date edits that invalidate active substitutions.
- No trigger is disabled and no constraint is bypassed.
- The test does not weaken its historical cancellation/replacement assertions.

## Validation

The previous backend CI run reached the historical fixture and failed specifically because its date preceded the fixture teachers' joining dates. The corrected fixture is committed; at this supplement's checkpoint, a new backend CI run was required before this batch could be called green. Consult the current-status ledger for later full-suite evidence.
