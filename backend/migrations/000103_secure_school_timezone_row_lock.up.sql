-- V103: keep school timezone row locking behind a narrowly granted helper.
-- SECURITY DEFINER is required because runtime intentionally has no UPDATE
-- privilege on public.schools, which PostgreSQL requires for SELECT FOR SHARE.
CREATE OR REPLACE FUNCTION public.lock_school_timezone_row(p_school_id bigint)
RETURNS SETOF bigint
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v103_lock_school_timezone$
BEGIN
    RETURN QUERY
    SELECT s.id
      FROM public.schools s
     WHERE s.id = p_school_id
     FOR SHARE;
END;
$v103_lock_school_timezone$;

REVOKE ALL ON FUNCTION public.lock_school_timezone_row(bigint) FROM PUBLIC;
DO $v103_runtime_grant$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'school_runtime') THEN
        EXECUTE 'GRANT EXECUTE ON FUNCTION public.lock_school_timezone_row(bigint) TO school_runtime';
    END IF;
END;
$v103_runtime_grant$;

CREATE OR REPLACE FUNCTION public.validate_staff_attendance_date()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $v97_staff_attendance_date$
DECLARE
    v_school_today DATE;
    v_is_approved_leave_projection BOOLEAN := FALSE;
BEGIN
    -- Direct SQL writers must serialize with Platform Admin timezone updates
    -- before resolving the row's school-local date.
    PERFORM 1 FROM public.lock_school_timezone_row(NEW.school_id);
    IF NOT FOUND THEN
        RAISE EXCEPTION 'school timezone school not found'
            USING ERRCODE = 'PZ001';
    END IF;

    v_school_today := public.school_local_date(NEW.school_id, statement_timestamp());

    IF NEW.attendance_date > v_school_today THEN
        IF NEW.status = 'leave' AND NEW.leave_request_id IS NOT NULL THEN
            SELECT EXISTS (
                SELECT 1
                  FROM public.staff_leave_requests request
                 WHERE request.id = NEW.leave_request_id
                   AND request.school_id = NEW.school_id
                   AND request.staff_principal_id = NEW.staff_principal_id
                   AND request.status = 'approved'
                   AND request.start_date <= NEW.attendance_date
                   AND request.effective_end_date >= NEW.attendance_date
            ) INTO v_is_approved_leave_projection;
        END IF;

        IF NOT v_is_approved_leave_projection THEN
            RAISE EXCEPTION 'staff attendance cannot be recorded for a future school date'
                USING ERRCODE = '23514';
        END IF;
    END IF;
    RETURN NEW;
END;
$v97_staff_attendance_date$;

CREATE OR REPLACE FUNCTION public.validate_v20_attendance_record()
RETURNS trigger LANGUAGE plpgsql SET search_path = pg_catalog, public
AS $v98$
DECLARE
    v_year_start DATE;
    v_year_end DATE;
    v_ended_at DATE;
    v_school_today DATE;
BEGIN
    IF TG_OP = 'UPDATE' AND (
        NEW.school_id IS DISTINCT FROM OLD.school_id OR
        NEW.enrollment_id IS DISTINCT FROM OLD.enrollment_id OR
        NEW.attendance_date IS DISTINCT FROM OLD.attendance_date OR
        NEW.marked_by_principal_id IS DISTINCT FROM OLD.marked_by_principal_id OR
        NEW.created_at IS DISTINCT FROM OLD.created_at
    ) THEN
        RAISE EXCEPTION 'attendance identity is immutable';
    END IF;

    SELECT ay.starts_on, ay.ends_on, e.ended_at
      INTO v_year_start, v_year_end, v_ended_at
      FROM public.student_enrollments e
      JOIN public.academic_years ay ON ay.id=e.academic_year_id AND ay.school_id=e.school_id
     WHERE e.id=NEW.enrollment_id AND e.school_id=NEW.school_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'attendance enrollment does not exist in this school';
    END IF;

    IF NEW.attendance_date < v_year_start OR NEW.attendance_date > v_year_end
       OR (v_ended_at IS NOT NULL AND NEW.attendance_date > v_ended_at) THEN
        RAISE EXCEPTION 'attendance date is outside the student enrollment period';
    END IF;

    -- Serialize direct SQL writes with Platform Admin timezone updates too.
    PERFORM 1 FROM public.lock_school_timezone_row(NEW.school_id);
    IF NOT FOUND THEN
        RAISE EXCEPTION 'school timezone school not found'
            USING ERRCODE = 'PZ001';
    END IF;

    v_school_today := public.school_local_date(NEW.school_id, statement_timestamp());
    IF NEW.attendance_date > v_school_today THEN
        RAISE EXCEPTION 'future attendance cannot be recorded';
    END IF;
    RETURN NEW;
END;
$v98$;

CREATE OR REPLACE FUNCTION public.validate_student_birth_date_school_timezone()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v99_dob$
DECLARE
    v_today DATE;
BEGIN
    IF NEW.date_of_birth IS NULL THEN
        RETURN NEW;
    END IF;
    PERFORM 1 FROM public.lock_school_timezone_row(NEW.school_id);
    IF NOT FOUND THEN
        RAISE EXCEPTION 'student birth date school not found' USING ERRCODE='PZ001';
    END IF;
    v_today := public.school_local_date(NEW.school_id, statement_timestamp());
    IF NEW.date_of_birth > v_today THEN
        RAISE EXCEPTION 'student date of birth cannot be in the future' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END;
$v99_dob$;

CREATE OR REPLACE FUNCTION public.validate_student_physical_date_school_timezone()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v99_physical$
DECLARE
    v_today DATE;
BEGIN
    PERFORM 1 FROM public.lock_school_timezone_row(NEW.school_id);
    IF NOT FOUND THEN
        RAISE EXCEPTION 'student physical measurement school not found' USING ERRCODE='PZ001';
    END IF;
    v_today := public.school_local_date(NEW.school_id, statement_timestamp());
    IF NEW.measured_on > v_today THEN
        RAISE EXCEPTION 'student physical measurement date cannot be in the future' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END;
$v99_physical$;

CREATE OR REPLACE FUNCTION public.guard_v88_timetable_assignment_effective_range()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v101_v88$
DECLARE
  v_today DATE;
BEGIN
  PERFORM 1 FROM public.lock_school_timezone_row(NEW.school_id);
  IF NOT FOUND THEN
    RAISE EXCEPTION 'timetable school not found' USING ERRCODE='PZ001';
  END IF;
  v_today := public.school_local_date(NEW.school_id, statement_timestamp());

  IF NOT EXISTS (
    SELECT 1
      FROM public.teacher_subject_assignments a
     WHERE a.id = NEW.teacher_subject_assignment_id
       AND a.school_id = NEW.school_id
       AND a.academic_year_id = NEW.academic_year_id
       AND a.section_id = NEW.section_id
       AND a.subject_id = NEW.subject_id
       AND a.teacher_principal_id = NEW.teacher_principal_id
       AND a.revoked_at IS NULL
       AND a.effective_from <= v_today
       AND a.effective_to IS NULL
  ) THEN
    RAISE EXCEPTION 'weekly timetable entries require a currently effective ongoing teacher assignment'
      USING ERRCODE = '23514',
            CONSTRAINT = 'timetable_entries_teacher_assignment_effective_range';
  END IF;
  RETURN NEW;
END;
$v101_v88$;

CREATE OR REPLACE FUNCTION public.guard_v93_teacher_assignment_future_substitutions()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v101_v93$
DECLARE
  v_today DATE;
BEGIN
  PERFORM 1 FROM public.lock_school_timezone_row(OLD.school_id);
  IF NOT FOUND THEN
    RAISE EXCEPTION 'teacher assignment school not found' USING ERRCODE='PZ001';
  END IF;
  v_today := public.school_local_date(OLD.school_id, statement_timestamp());

  IF (
    (NEW.effective_to IS DISTINCT FROM OLD.effective_to AND NEW.effective_to IS NOT NULL)
    OR (OLD.revoked_at IS NULL AND NEW.revoked_at IS NOT NULL)
  ) AND EXISTS (
    SELECT 1
      FROM public.staff_substitutions ss
      JOIN public.timetable_entries te
        ON te.id = ss.timetable_entry_id
       AND te.school_id = ss.school_id
     WHERE ss.school_id = OLD.school_id
       AND ss.status = 'active'
       AND ss.substitute_teacher_principal_id = OLD.teacher_principal_id
       AND te.academic_year_id = OLD.academic_year_id
       AND te.section_id = OLD.section_id
       AND te.subject_id = OLD.subject_id
       AND NOT EXISTS (
         SELECT 1
           FROM public.teacher_subject_assignments eligible
          WHERE eligible.school_id = OLD.school_id
            AND eligible.academic_year_id = OLD.academic_year_id
            AND eligible.section_id = OLD.section_id
            AND eligible.subject_id = OLD.subject_id
            AND eligible.teacher_principal_id = OLD.teacher_principal_id
            AND eligible.id <> OLD.id
            AND eligible.revoked_at IS NULL
            AND eligible.effective_from <= ss.cover_date
            AND (eligible.effective_to IS NULL OR eligible.effective_to >= ss.cover_date)
       )
       AND (
         (NEW.effective_to IS NOT NULL AND ss.cover_date > NEW.effective_to)
         OR (NEW.revoked_at IS NOT NULL AND ss.cover_date >= v_today)
       )
  ) THEN
    RAISE EXCEPTION 'teacher assignment has future active substitution coverage; cancel or resolve those covers before ending or revoking the assignment'
      USING ERRCODE = '23514',
            CONSTRAINT = 'teacher_assignment_future_substitution_dependencies';
  END IF;

  RETURN NEW;
END;
$v101_v93$;

CREATE OR REPLACE FUNCTION public.validate_v87_teacher_subject_assignment_dates()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v102_v87$
DECLARE
  v_year public.academic_years%ROWTYPE;
  v_today DATE;
BEGIN
  PERFORM 1 FROM public.lock_school_timezone_row(NEW.school_id);
  IF NOT FOUND THEN
    RAISE EXCEPTION 'teacher assignment school was not found' USING ERRCODE='PZ001';
  END IF;

  SELECT * INTO v_year
    FROM public.academic_years
   WHERE id = NEW.academic_year_id AND school_id = NEW.school_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'teacher assignment academic year was not found'
      USING ERRCODE = '23503';
  END IF;

  IF NEW.effective_from IS NULL THEN
    v_today := public.school_local_date(NEW.school_id, statement_timestamp());
    NEW.effective_from := GREATEST(v_year.starts_on, LEAST(v_today, v_year.ends_on));
  END IF;

  IF NEW.effective_from < v_year.starts_on OR NEW.effective_from > v_year.ends_on
     OR (NEW.effective_to IS NOT NULL AND
         (NEW.effective_to < NEW.effective_from OR NEW.effective_to > v_year.ends_on)) THEN
    RAISE EXCEPTION 'teacher assignment effective dates must be within the academic year'
      USING ERRCODE = '23514',
            CONSTRAINT = 'teacher_subject_assignments_effective_range_check';
  END IF;

  IF NEW.revoked_at IS NULL THEN
    PERFORM pg_advisory_xact_lock(hashtextextended(
      NEW.school_id::text || ':' || NEW.academic_year_id::text || ':' ||
      NEW.section_id::text || ':' || NEW.subject_id::text || ':' ||
      NEW.teacher_principal_id::text, 0));

    IF EXISTS (
      SELECT 1
        FROM public.teacher_subject_assignments existing
       WHERE existing.school_id = NEW.school_id
         AND existing.academic_year_id = NEW.academic_year_id
         AND existing.section_id = NEW.section_id
         AND existing.subject_id = NEW.subject_id
         AND existing.teacher_principal_id = NEW.teacher_principal_id
         AND existing.revoked_at IS NULL
         AND existing.id IS DISTINCT FROM NEW.id
         AND existing.effective_from <= COALESCE(NEW.effective_to, 'infinity'::date)
         AND COALESCE(existing.effective_to, 'infinity'::date) >= NEW.effective_from
    ) THEN
      RAISE EXCEPTION 'teacher already has an overlapping assignment for this section and subject'
        USING ERRCODE = '23505',
              CONSTRAINT = 'teacher_subject_assignments_effective_overlap';
    END IF;
  END IF;

  RETURN NEW;
END;
$v102_v87$;

CREATE OR REPLACE FUNCTION public.validate_v89_class_incharge_effective_dates()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v102_v89$
DECLARE
  v_year public.academic_years%ROWTYPE;
  v_today DATE;
BEGIN
  PERFORM 1 FROM public.lock_school_timezone_row(NEW.school_id);
  IF NOT FOUND THEN
    RAISE EXCEPTION 'class in-charge school was not found' USING ERRCODE='PZ001';
  END IF;

  SELECT * INTO v_year
    FROM public.academic_years
   WHERE id = NEW.academic_year_id
     AND school_id = NEW.school_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'class in-charge academic year was not found'
      USING ERRCODE = '23503';
  END IF;

  IF NEW.effective_from IS NULL THEN
    v_today := public.school_local_date(NEW.school_id, statement_timestamp());
    NEW.effective_from := GREATEST(v_year.starts_on, LEAST(v_today, v_year.ends_on));
  END IF;

  IF NEW.effective_from < v_year.starts_on
     OR NEW.effective_from > v_year.ends_on
     OR (NEW.effective_to IS NOT NULL AND
         (NEW.effective_to < NEW.effective_from OR NEW.effective_to > v_year.ends_on)) THEN
    RAISE EXCEPTION 'class in-charge effective dates must be within the academic year'
      USING ERRCODE = '23514',
            CONSTRAINT = 'class_incharge_assignments_effective_range_check';
  END IF;

  IF NEW.revoked_at IS NULL THEN
    PERFORM pg_advisory_xact_lock(hashtextextended(
      NEW.school_id::text || ':' || NEW.academic_year_id::text || ':' || NEW.section_id::text, 0));

    IF EXISTS (
      SELECT 1
        FROM public.class_incharge_assignments existing
       WHERE existing.school_id = NEW.school_id
         AND existing.academic_year_id = NEW.academic_year_id
         AND existing.section_id = NEW.section_id
         AND existing.revoked_at IS NULL
         AND existing.id IS DISTINCT FROM NEW.id
         AND existing.effective_from <= COALESCE(NEW.effective_to, 'infinity'::date)
         AND COALESCE(existing.effective_to, 'infinity'::date) >= NEW.effective_from
    ) THEN
      RAISE EXCEPTION 'section already has an overlapping permanent class in-charge assignment'
        USING ERRCODE = '23505',
              CONSTRAINT = 'class_incharge_assignments_effective_overlap';
    END IF;
  END IF;

  RETURN NEW;
END;
$v102_v89$;

COMMENT ON FUNCTION public.lock_school_timezone_row(bigint) IS
'Acquires a transaction-scoped FOR SHARE lock on a school row for runtime timezone-sensitive trigger validation without granting runtime direct UPDATE privileges.';
