-- V86: preserve approved leave history while cancelling only current/future dates.
-- Original start_date/end_date remain immutable. effective_end_date is the last
-- date that remains approved; cancellation metadata records the removed suffix.
ALTER TABLE public.staff_leave_requests
    DROP CONSTRAINT ck_staff_leave_request_decision,
    ADD CONSTRAINT ck_staff_leave_request_decision CHECK (
      (status = 'pending' AND decided_by_principal_id IS NULL AND decided_at IS NULL)
      OR (status IN ('approved','rejected') AND decided_by_principal_id IS NOT NULL AND decided_at IS NOT NULL)
      OR (status = 'cancelled' AND (
        (decided_by_principal_id IS NULL AND decided_at IS NULL)
        OR (decided_by_principal_id IS NOT NULL AND decided_at IS NOT NULL)
      ))
    ),
    ADD COLUMN cancelled_start_date DATE,
    ADD COLUMN cancelled_end_date DATE,
    ADD COLUMN cancellation_reason VARCHAR(1000),
    ADD COLUMN cancelled_by_principal_id BIGINT,
    ADD COLUMN cancelled_at TIMESTAMPTZ,
    ADD COLUMN effective_end_date DATE
      GENERATED ALWAYS AS (COALESCE(cancelled_start_date - 1, end_date)) STORED,
    ADD CONSTRAINT fk_staff_leave_request_canceller_school
      FOREIGN KEY (cancelled_by_principal_id, school_id)
      REFERENCES public.users(principal_id, school_id),
    ADD CONSTRAINT ck_staff_leave_request_cancellation_metadata CHECK (
      (cancelled_start_date IS NULL AND cancelled_end_date IS NULL
       AND cancellation_reason IS NULL AND cancelled_by_principal_id IS NULL
       AND cancelled_at IS NULL)
      OR
      (cancelled_start_date IS NOT NULL AND cancelled_end_date IS NOT NULL
       AND cancellation_reason IS NOT NULL AND length(btrim(cancellation_reason)) BETWEEN 1 AND 1000
       AND cancelled_by_principal_id IS NOT NULL AND cancelled_at IS NOT NULL
       AND cancelled_start_date >= start_date
       AND cancelled_start_date <= cancelled_end_date
       AND cancelled_end_date = end_date)
    );

CREATE INDEX ix_staff_leave_requests_effective_dates
    ON public.staff_leave_requests(school_id, staff_principal_id, start_date, effective_end_date)
    WHERE status = 'approved';

-- Canonical leave rows may only exist inside the still-approved portion.
CREATE OR REPLACE FUNCTION public.validate_staff_attendance_canonical_leave()
RETURNS TRIGGER LANGUAGE plpgsql
AS $v86_validate_attendance_leave_link$
DECLARE
    v_status VARCHAR(12);
    v_start DATE;
    v_effective_end DATE;
    v_duration VARCHAR(10);
    v_code VARCHAR(10);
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

    SELECT request.status, request.start_date, request.effective_end_date,
           request.duration_type, global_type.code
      INTO v_status, v_start, v_effective_end, v_duration, v_code
      FROM public.staff_leave_requests request
      JOIN public.system_staff_leave_types global_type
        ON global_type.id = request.system_leave_type_id
     WHERE request.id = NEW.leave_request_id
       AND request.school_id = NEW.school_id
       AND request.staff_principal_id = NEW.staff_principal_id;

    IF NOT FOUND OR v_status <> 'approved'
       OR NEW.attendance_date NOT BETWEEN v_start AND v_effective_end
       OR NEW.leave_duration_type <> v_duration
       OR NEW.leave_type_code <> v_code THEN
        RAISE EXCEPTION 'attendance leave entry does not match an active canonical leave date'
          USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$v86_validate_attendance_leave_link$;

CREATE OR REPLACE FUNCTION public.validate_staff_attendance_date()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $v86_staff_attendance_date$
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
$v86_staff_attendance_date$;


-- Substitution coverage may be assigned on dates released by a partial cancellation.
CREATE OR REPLACE FUNCTION public.guard_v71_substitution_against_approved_leave()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v86$
BEGIN
  IF EXISTS (
    SELECT 1
      FROM public.staff_leave_requests lr
     WHERE lr.school_id=NEW.school_id
       AND lr.staff_principal_id=NEW.substitute_teacher_principal_id
       AND lr.status='approved'
       AND lr.start_date<=NEW.cover_date
       AND lr.effective_end_date>=NEW.cover_date
  ) THEN
    RAISE EXCEPTION 'substitute has approved leave on the proposed cover date'
      USING ERRCODE='23505', CONSTRAINT='staff_substitution_leave_overlap';
  END IF;
  RETURN NEW;
END;
$v86$;
