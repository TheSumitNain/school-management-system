-- V107: linked original-teacher leave must still cover the substitution date.
-- V86 keeps the original end_date immutable after partial cancellation; use the
-- generated effective_end_date as the authoritative last approved date.
CREATE OR REPLACE FUNCTION public.guard_v107_staff_substitution_effective_leave_end()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v107$
BEGIN
  IF NEW.approved_leave_request_id IS NOT NULL THEN
    -- Serialize the reference check with partial cancellation of the leave row.
    PERFORM 1
      FROM public.staff_leave_requests lr
     WHERE lr.id=NEW.approved_leave_request_id
       AND lr.school_id=NEW.school_id
       AND lr.staff_principal_id=NEW.original_teacher_principal_id
       AND lr.status='approved'
       AND lr.duration_type='full_day'
       AND lr.start_date<=NEW.cover_date
       AND lr.effective_end_date>=NEW.cover_date
     FOR SHARE;

    IF NOT FOUND THEN
      RAISE EXCEPTION 'leave reference must remain approved for the original teacher and cover date'
        USING ERRCODE='23514',
              CONSTRAINT='staff_substitution_effective_leave_end_check';
    END IF;
  END IF;
  RETURN NEW;
END;
$v107$;

-- Trigger names sort after V60/V106 guards so this final effective-date check
-- sees the validated substitution identity and date.
CREATE TRIGGER trg_zzz_guard_v107_staff_substitution_effective_leave_end
BEFORE INSERT OR UPDATE OF school_id,cover_date,original_teacher_principal_id,approved_leave_request_id
ON public.staff_substitutions
FOR EACH ROW
EXECUTE FUNCTION public.guard_v107_staff_substitution_effective_leave_end();

COMMENT ON FUNCTION public.guard_v107_staff_substitution_effective_leave_end() IS
'Ensures an optional linked original-teacher leave request remains approved through the cover date after partial cancellation.';
