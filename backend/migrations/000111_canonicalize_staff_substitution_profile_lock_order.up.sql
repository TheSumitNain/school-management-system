-- V111: canonicalize V60 staff-profile SHARE lock order without undoing V92.
DO $v111_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V111 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v111_owner_check$;

CREATE OR REPLACE FUNCTION public.validate_v60_staff_substitution()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v92$
DECLARE
  v_entry public.timetable_entries%ROWTYPE;
  v_period_id BIGINT;
  v_academic_year_id BIGINT;
  v_class_name VARCHAR(100);
  v_section_name VARCHAR(40);
  v_subject_name VARCHAR(120);
  v_original_teacher_name VARCHAR(160);
  v_substitute_teacher_name VARCHAR(160);
  v_period_number INTEGER;
  v_period_name VARCHAR(80);
  v_period_starts_at TIME;
  v_period_ends_at TIME;
  v_room VARCHAR(80);
BEGIN
  SELECT te.* INTO v_entry
    FROM public.timetable_entries te
   WHERE te.id=NEW.timetable_entry_id AND te.school_id=NEW.school_id
   FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'substitution timetable entry not found' USING ERRCODE='23503';
  END IF;

  -- SHARE locks preserve V92's compatibility with FK KEY SHARE locks.
  -- Both profile rows are acquired in canonical order so role-swapped
  -- concurrent Create operations cannot form an original/substitute cycle.
  PERFORM 1
    FROM public.staff_profiles sp
   WHERE sp.school_id=NEW.school_id
     AND sp.principal_id IN (
       NEW.original_teacher_principal_id,
       NEW.substitute_teacher_principal_id
     )
   ORDER BY sp.principal_id
   FOR SHARE;

  v_period_id:=v_entry.period_id;
  v_academic_year_id:=v_entry.academic_year_id;
  NEW.academic_year_id:=v_academic_year_id;
  IF NOT EXISTS (SELECT 1 FROM public.academic_years ay WHERE ay.id=v_academic_year_id AND ay.school_id=NEW.school_id AND ay.status<>'closed' AND NEW.cover_date BETWEEN ay.starts_on AND ay.ends_on) THEN
    RAISE EXCEPTION 'cover date must fall inside the timetable academic year' USING ERRCODE='23514';
  END IF;
  IF NEW.period_id<>v_period_id THEN
    RAISE EXCEPTION 'substitution period must match the recurring timetable entry' USING ERRCODE='23514';
  END IF;

  IF NEW.original_teacher_principal_id<>v_entry.teacher_principal_id
     OR EXTRACT(ISODOW FROM NEW.cover_date)::integer<>v_entry.day_of_week THEN
    RAISE EXCEPTION 'substitution must match the original teacher and timetable weekday' USING ERRCODE='23514';
  END IF;

  -- SHARE is sufficient to prevent concurrent employment-status changes,
  -- and is compatible with KEY SHARE taken by timetable-entry teacher FKs.
  PERFORM 1 FROM public.staff_profiles original_sp
   WHERE original_sp.principal_id=NEW.original_teacher_principal_id
     AND original_sp.school_id=NEW.school_id
     AND original_sp.employment_status='active'
   FOR SHARE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'original teacher must have active employment' USING ERRCODE='23514';
  END IF;

  -- Do not take FOR UPDATE on users here: assignment-end may already own the
  -- replacement assignment row and need KEY SHARE on users while changing the
  -- recurring timetable teacher. SHARE preserves status serialization without
  -- forming the assignment-row -> users-row deadlock cycle.
  PERFORM 1
    FROM public.staff_profiles sp
    JOIN public.users u ON u.principal_id=sp.principal_id AND u.school_id=sp.school_id
   WHERE sp.principal_id=NEW.substitute_teacher_principal_id
     AND sp.school_id=NEW.school_id
     AND sp.employment_status='active'
     AND u.status='active'
   FOR SHARE OF sp,u;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'substitute must be active staff with an enabled login' USING ERRCODE='23514';
  END IF;

  PERFORM 1 FROM public.teacher_subject_assignments a
   WHERE a.school_id=NEW.school_id
     AND a.academic_year_id=v_academic_year_id
     AND a.section_id=v_entry.section_id
     AND a.subject_id=v_entry.subject_id
     AND a.teacher_principal_id=NEW.substitute_teacher_principal_id
     AND a.revoked_at IS NULL
   FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'substitute requires an active matching class and subject assignment' USING ERRCODE='23514';
  END IF;

  IF EXISTS (
    SELECT 1 FROM public.timetable_entries te
     WHERE te.school_id=NEW.school_id
       AND te.academic_year_id=v_academic_year_id
       AND te.teacher_principal_id=NEW.substitute_teacher_principal_id
       AND te.day_of_week=v_entry.day_of_week
       AND te.period_id=v_period_id
  ) THEN
    RAISE EXCEPTION 'substitute already has a recurring timetable class in this period' USING ERRCODE='23505',
      CONSTRAINT='ux_timetable_entries_teacher_slot';
  END IF;

  IF NEW.approved_leave_request_id IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM public.staff_leave_requests lr
     WHERE lr.id=NEW.approved_leave_request_id
       AND lr.school_id=NEW.school_id
       AND lr.staff_principal_id=NEW.original_teacher_principal_id
       AND lr.status='approved'
       AND lr.duration_type='full_day'
       AND lr.start_date<=NEW.cover_date
       AND lr.end_date>=NEW.cover_date
  ) THEN
    RAISE EXCEPTION 'leave reference must be approved for the original teacher and cover date' USING ERRCODE='23514';
  END IF;

  SELECT cl.name,sec.name,subj.name,orig.full_name,subsp.full_name,
         p.period_number,p.name,p.starts_at,p.ends_at,te.room
    INTO v_class_name,v_section_name,v_subject_name,v_original_teacher_name,v_substitute_teacher_name,
         v_period_number,v_period_name,v_period_starts_at,v_period_ends_at,v_room
    FROM public.timetable_entries te
    JOIN public.sections sec ON sec.id=te.section_id AND sec.school_id=te.school_id
    JOIN public.classes cl ON cl.id=sec.class_id AND cl.school_id=sec.school_id
    JOIN public.subjects subj ON subj.id=te.subject_id AND subj.school_id=te.school_id
    JOIN public.staff_profiles orig ON orig.principal_id=NEW.original_teacher_principal_id AND orig.school_id=NEW.school_id
    JOIN public.staff_profiles subsp ON subsp.principal_id=NEW.substitute_teacher_principal_id AND subsp.school_id=NEW.school_id
    JOIN public.timetable_periods p ON p.id=te.period_id AND p.school_id=te.school_id
   WHERE te.id=NEW.timetable_entry_id AND te.school_id=NEW.school_id;
  NEW.class_name_snapshot:=v_class_name;
  NEW.section_name_snapshot:=v_section_name;
  NEW.subject_name_snapshot:=v_subject_name;
  NEW.original_teacher_name_snapshot:=v_original_teacher_name;
  NEW.substitute_teacher_name_snapshot:=v_substitute_teacher_name;
  NEW.period_number_snapshot:=v_period_number;
  NEW.period_name_snapshot:=v_period_name;
  NEW.period_starts_at_snapshot:=v_period_starts_at;
  NEW.period_ends_at_snapshot:=v_period_ends_at;
  NEW.room_snapshot:=v_room;

  PERFORM pg_advisory_xact_lock(hashtextextended(
    NEW.school_id::text||':'||NEW.substitute_teacher_principal_id::text||':'||
    EXTRACT(ISODOW FROM NEW.cover_date)::integer::text||':'||v_period_id::text,0));
  RETURN NEW;
END;
$v92$;

ALTER FUNCTION public.validate_v60_staff_substitution() OWNER TO school_owner;
ALTER FUNCTION public.validate_v60_staff_substitution() SECURITY DEFINER;
ALTER FUNCTION public.validate_v60_staff_substitution()
  SET search_path=pg_catalog,public;

COMMENT ON FUNCTION public.validate_v60_staff_substitution() IS
'Trigger-only SECURITY DEFINER boundary for V60/V92 eligibility validation; acquires original and substitute staff-profile SHARE locks in ascending principal ID order, preserving FK KEY SHARE compatibility.';

DO $v111_assert$
DECLARE
  v_definition text;
  v_timetable_lock integer;
  v_sorted_lock integer;
  v_original_check integer;
  v_substitute_check integer;
BEGIN
  SELECT pg_catalog.pg_get_functiondef('public.validate_v60_staff_substitution()'::regprocedure)
    INTO v_definition;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc p
    JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
    WHERE n.nspname='public' AND p.proname='validate_v60_staff_substitution'
      AND p.prosecdef
      AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
      AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
  ) THEN
    RAISE EXCEPTION 'V111 V60 owner/SECURITY DEFINER/search_path assertion failed';
  END IF;
  v_timetable_lock:=POSITION('WHERE te.id=NEW.timetable_entry_id' IN v_definition);
  v_sorted_lock:=POSITION('ORDER BY sp.principal_id' IN v_definition);
  v_original_check:=POSITION('original_sp.employment_status=''active''' IN v_definition);
  v_substitute_check:=POSITION('WHERE sp.principal_id=NEW.substitute_teacher_principal_id' IN v_definition);
  IF v_timetable_lock=0 OR v_sorted_lock=0 OR v_original_check=0 OR v_substitute_check=0
     OR v_timetable_lock>v_sorted_lock OR v_sorted_lock>v_original_check OR v_sorted_lock>v_substitute_check
     OR POSITION('ORDER BY sp.principal_id' IN v_definition)=0
     OR POSITION('ORDER BY sp.principal_id' IN v_definition)>POSITION('FOR SHARE' IN v_definition) THEN
    RAISE EXCEPTION 'V111 timetable-first/canonical SHARE lock order was not installed';
  END IF;
  IF POSITION('FOR SHARE OF sp,u' IN v_definition)=0 THEN
    RAISE EXCEPTION 'V111 must preserve V92 compatible SHARE locks on substitute user rows';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_trigger t
    JOIN pg_catalog.pg_class c ON c.oid=t.tgrelid
    JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
    WHERE n.nspname='public' AND c.relname='staff_substitutions'
      AND t.tgname='trg_validate_v60_staff_substitution'
      AND NOT t.tgisinternal AND t.tgenabled<>'D'
  ) THEN
    RAISE EXCEPTION 'V111 V60 substitution validation trigger is missing or disabled';
  END IF;
END;
$v111_assert$;
