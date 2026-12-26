-- V138: enforce clock-time conflicts across operational timetable timing sets.
-- Preserve V114's effective-date recheck and lock ordering.
-- SELECT FOR UPDATE must re-evaluate effective_to after waiting for assignment-end;
-- later BEFORE triggers may still read the outer INSERT statement snapshot.
-- Preserve V92 SHARE locks for staff/user FK lock compatibility.
--
-- Assignment-end may hold a teacher_subject_assignments row and then update a
-- timetable_entries.teacher_principal_id FK to users. Substitution validation
-- must not hold FOR UPDATE on that users row while waiting for the assignment.
-- FOR SHARE still serializes status/profile updates (which require a conflicting
-- row lock), while remaining compatible with the FK's KEY SHARE lock.

CREATE OR REPLACE FUNCTION public.validate_v60_staff_substitution()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v138$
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
     AND a.effective_from <= NEW.cover_date
     AND (a.effective_to IS NULL OR a.effective_to >= NEW.cover_date)
   FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'substitute requires an active matching class and subject assignment' USING ERRCODE='23514';
  END IF;

  -- Different published timetable versions can own different timing sets.
  -- Period IDs therefore do not define a teacher conflict: compare actual
  -- half-open clock intervals, and ignore rows not operational on cover_date.
  IF EXISTS (
    SELECT 1
      FROM public.timetable_entries busy
      JOIN public.timetable_periods busy_period
        ON busy_period.id=busy.period_id
       AND busy_period.school_id=busy.school_id
       AND busy_period.academic_year_id=busy.academic_year_id
      JOIN public.timetable_periods target_period
        ON target_period.id=v_period_id
       AND target_period.school_id=NEW.school_id
       AND target_period.academic_year_id=v_academic_year_id
     WHERE busy.school_id=NEW.school_id
       AND busy.academic_year_id=v_academic_year_id
       AND busy.teacher_principal_id=NEW.substitute_teacher_principal_id
       AND busy.day_of_week=v_entry.day_of_week
       AND busy_period.starts_at < target_period.ends_at
       AND busy_period.ends_at > target_period.starts_at
       AND public.v135_timetable_entry_is_operational_on_date(
         busy.school_id,busy.id,NEW.cover_date
       )
  ) THEN
    RAISE EXCEPTION 'substitute already has a recurring timetable class overlapping this period'
      USING ERRCODE='23505',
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
$v138$;

COMMENT ON FUNCTION public.validate_v60_staff_substitution() IS
'Validates dated substitution eligibility. Staff profile/user rows use SHARE locks, compatible with timetable teacher foreign-key KEY SHARE locks, to avoid assignment-end lock-order deadlocks.';


-- Preserve V108's trusted trigger-only execution boundary and fixed search path.
ALTER FUNCTION public.validate_v60_staff_substitution() OWNER TO school_owner;
ALTER FUNCTION public.validate_v60_staff_substitution() SECURITY DEFINER;
ALTER FUNCTION public.validate_v60_staff_substitution() SET search_path = pg_catalog, public;


DO $v138_assert$
DECLARE
  v_owner TEXT;
  v_security_definer BOOLEAN;
  v_config TEXT[];
  v_definition TEXT;
BEGIN
  SELECT pg_catalog.pg_get_userbyid(p.proowner),p.prosecdef,p.proconfig,
         pg_catalog.pg_get_functiondef(p.oid)
    INTO v_owner,v_security_definer,v_config,v_definition
    FROM pg_catalog.pg_proc p
   WHERE p.oid='public.validate_v60_staff_substitution()'::regprocedure;

  IF v_owner IS DISTINCT FROM 'school_owner'
     OR v_security_definer IS DISTINCT FROM TRUE
     OR COALESCE(array_to_string(v_config,','),'') NOT LIKE '%search_path=pg_catalog, public%' THEN
    RAISE EXCEPTION 'V138 substitution guard security ownership/configuration is invalid';
  END IF;
  IF position('BUSY_PERIOD.STARTS_AT < TARGET_PERIOD.ENDS_AT' IN upper(v_definition))=0
     OR position('BUSY_PERIOD.ENDS_AT > TARGET_PERIOD.STARTS_AT' IN upper(v_definition))=0
     OR position('V135_TIMETABLE_ENTRY_IS_OPERATIONAL_ON_DATE' IN upper(v_definition))=0 THEN
    RAISE EXCEPTION 'V138 substitution guard is missing operational clock-time overlap validation';
  END IF;
END;
$v138_assert$;

COMMENT ON FUNCTION public.validate_v60_staff_substitution() IS
'V138 preserves V114 effective-date and lock-order guards while rejecting substitute timetable conflicts by operational clock-time overlap across published timing sets.';
