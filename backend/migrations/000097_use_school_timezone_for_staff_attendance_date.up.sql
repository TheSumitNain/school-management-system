-- V97: move the effective staff-attendance future-date guard to the
-- configured tenant calendar. Do not enable this fail-closed trigger until
-- every existing school has been explicitly reconciled to a valid IANA zone.
DO $v97_timezone_preflight$
BEGIN
    IF EXISTS (
        SELECT 1
          FROM public.schools
         WHERE timezone IS NULL
            OR timezone = ''
            OR timezone <> BTRIM(timezone)
            OR NOT EXISTS (
                SELECT 1
                  FROM pg_catalog.pg_timezone_names zone
                 WHERE zone.name = schools.timezone
            )
    ) THEN
        RAISE EXCEPTION
            'V97 requires every existing school to have an explicitly reconciled, valid IANA timezone; resolve Platform Admin timezone records before migrating'
            USING ERRCODE = 'PZ002';
    END IF;
END;
$v97_timezone_preflight$;

-- Preserve V86's approved-future-leave projection exception. All other
-- future attendance is rejected against the school-local date from the
-- affected row's school_id, never the DB session timezone.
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
    PERFORM 1
      FROM public.schools
     WHERE id = NEW.school_id
     FOR SHARE;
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
