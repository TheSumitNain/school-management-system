# Staff Substitution — V106 Inclusive Final Working Date Supplement 65

## Purpose

Complement the negative V106 tests by proving that the final working date is inclusive for both teachers.

## Guard contract

V106 rejects only when:

`cover_date > employment_end_date`

A substitution on the exact final working date is valid. This applies independently to the original teacher and the substitute teacher.

## Integration proof

The restricted-runtime Create fixture first proves that a cover dated **2027-01-04** is rejected when either teacher's employment end date is **2027-01-03**. Each profile is restored after its negative probe.

Immediately before the successful runtime Create, the test sets both the original and substitute teacher's employment end dates to **2027-01-04**. The real Create operation through `school_runtime` must succeed. This proves equality is accepted, not treated as employment having already ended.

The same successful creation continues to exercise the V105 uncovered-period resolver and V107 approved-leave effective-end guard.

## Security and scope

- Negative and boundary profile setup is limited to disposable test profiles through the privileged setup pool.
- The successful application Create uses the separate restricted `school_runtime` connection.
- No runtime staff-profile UPDATE privilege is added; V108 retains the SECURITY DEFINER row-lock boundary.
- No production grants, migrations, or persistent database state are changed.

## Validation status

- Test and documentation committed on `feature/academic-assignment-lifecycle`.
- Backend PostgreSQL integration and `go vet` validation are pending CI.
