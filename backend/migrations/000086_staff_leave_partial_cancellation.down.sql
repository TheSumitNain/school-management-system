-- Restore the pre-V86 canonical leave and future-date validation rules.
CREATE OR REPLACE FUNCTION public.validate_staff_attendance_canonical_leave()
RETURNS TRIGGER LANGUAGE plpgsql
AS $v76_validate_attendance_leave_link$
DECLARE
    v_status VARCHAR(12);
    v_start DATE;
    v_end DATE;
    v_duration VARCHAR(10);
    v_code VARCHAR(10);
    v_catalogue_id BIGINT;
BEGIN
    IF NEW.status <> 'leave' THEN
        IF NEW.leave_request_id IS NOT NULL THEN
            RAISE EXCEPTION 'only leave attendance can reference a canonical leave record'
              USING ERRCODE = '23514';
        END IF;
        RETURN NEW;
    END IF;

    IF NEW.leave_request_id IS NULL THEN
        RETURN NEW;
    END IF;

    SELECT request.status,request.start_date,request.end_date,
           request.duration_type,global_type.code,request.system_leave_type_id
      INTO v_status,v_start,v_end,v_duration,v_code,v_catalogue_id
      FROM public.staff_leave_requests request
      JOIN public.system_staff_leave_types global_type
        ON global_type.id=request.system_leave_type_id
     WHERE request.id=NEW.leave_request_id
       AND request.school_id=NEW.school_id
       AND request.staff_principal_id=NEW.staff_principal_id;

    IF NOT FOUND OR v_status <> 'approved'
       OR NEW.attendance_date NOT BETWEEN v_start AND v_end
       OR NEW.leave_duration_type <> v_duration
       OR NEW.leave_type_code <> v_code THEN
        RAISE EXCEPTION 'attendance leave entry does not match an approved canonical leave record'
          USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$v76_validate_attendance_leave_link$;

CREATE OR REPLACE FUNCTION public.validate_staff_attendance_date()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $v80_staff_attendance_date$
DECLARE
    v_school_today DATE := (NOW() AT TIME ZONE 'Asia/Kolkata')::date;
    v_is_approved_leave_projection BOOLEAN := FALSE;
BEGIN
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
                   AND request.end_date >= NEW.attendance_date
            ) INTO v_is_approved_leave_projection;
        END IF;

        IF NOT v_is_approved_leave_projection THEN
            RAISE EXCEPTION 'staff attendance cannot be recorded for a future school date'
                USING ERRCODE = '23514';
        END IF;
    END IF;
    RETURN NEW;
END;
$v80_staff_attendance_date$;


-- Restore V71's original full-range substitute overlap check.
CREATE OR REPLACE FUNCTION public.guard_v71_substitution_against_approved_leave()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v71$
BEGIN
  IF EXISTS (
    SELECT 1
      FROM public.staff_leave_requests lr
     WHERE lr.school_id=NEW.school_id
       AND lr.staff_principal_id=NEW.substitute_teacher_principal_id
       AND lr.status='approved'
       AND lr.start_date<=NEW.cover_date
       AND lr.end_date>=NEW.cover_date
  ) THEN
    RAISE EXCEPTION 'substitute has approved leave on the proposed cover date'
      USING ERRCODE='23505', CONSTRAINT='staff_substitution_leave_overlap';
  END IF;
  RETURN NEW;
END;
$v71$;

DO $v86_rollback_guard$
BEGIN
    IF EXISTS (
      SELECT 1 FROM public.staff_leave_requests
       WHERE status='cancelled'
         AND cancelled_start_date IS NOT NULL
         AND decided_by_principal_id IS NOT NULL
    ) THEN
      RAISE EXCEPTION 'cannot roll back V86 after an approved leave has been cancelled; preserve approval and cancellation history';
    END IF;
END;
$v86_rollback_guard$;

ALTER TABLE public.staff_leave_requests
    DROP CONSTRAINT IF EXISTS ck_staff_leave_request_decision,
    ADD CONSTRAINT ck_staff_leave_request_decision CHECK (
      (status IN ('pending','cancelled') AND decided_by_principal_id IS NULL AND decided_at IS NULL)
      OR (status IN ('approved','rejected') AND decided_by_principal_id IS NOT NULL AND decided_at IS NOT NULL)
    );

DROP INDEX IF EXISTS public.ix_staff_leave_requests_effective_dates;
ALTER TABLE public.staff_leave_requests
    DROP CONSTRAINT IF EXISTS ck_staff_leave_request_cancellation_metadata,
    DROP CONSTRAINT IF EXISTS fk_staff_leave_request_canceller_school,
    DROP COLUMN IF EXISTS effective_end_date,
    DROP COLUMN IF EXISTS cancelled_at,
    DROP COLUMN IF EXISTS cancelled_by_principal_id,
    DROP COLUMN IF EXISTS cancellation_reason,
    DROP COLUMN IF EXISTS cancelled_end_date,
    DROP COLUMN IF EXISTS cancelled_start_date;
