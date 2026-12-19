-- V105: explicit, auditable decisions that a dated lesson will remain uncovered.
-- These decisions are separate from substitution assignments and never use a fake teacher.
CREATE TABLE public.staff_substitution_uncovered_periods (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    school_id BIGINT NOT NULL,
    academic_year_id BIGINT NOT NULL,
    timetable_entry_id BIGINT NOT NULL,
    period_id BIGINT NOT NULL,
    original_teacher_principal_id BIGINT NOT NULL,
    cover_date DATE NOT NULL,
    class_name_snapshot VARCHAR(100) NOT NULL,
    section_name_snapshot VARCHAR(40) NOT NULL,
    subject_name_snapshot VARCHAR(120) NOT NULL,
    original_teacher_name_snapshot VARCHAR(160) NOT NULL,
    period_number_snapshot INTEGER NOT NULL,
    period_name_snapshot VARCHAR(80) NOT NULL,
    period_starts_at_snapshot TIME NOT NULL,
    period_ends_at_snapshot TIME NOT NULL,
    room_snapshot VARCHAR(80),
    reason VARCHAR(1000) NOT NULL,
    status VARCHAR(10) NOT NULL DEFAULT 'open'
        CHECK (status IN ('open','resolved')),
    recorded_by_principal_id BIGINT NOT NULL,
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_by_principal_id BIGINT,
    resolved_at TIMESTAMPTZ,
    resolved_substitution_id BIGINT,
    CONSTRAINT staff_substitution_uncovered_year_school_fkey
      FOREIGN KEY(academic_year_id,school_id)
      REFERENCES public.academic_years(id,school_id) ON DELETE RESTRICT,
    CONSTRAINT staff_substitution_uncovered_entry_school_fkey
      FOREIGN KEY(timetable_entry_id,school_id)
      REFERENCES public.timetable_entries(id,school_id) ON DELETE RESTRICT,
    CONSTRAINT staff_substitution_uncovered_period_scope_fkey
      FOREIGN KEY(period_id,school_id,academic_year_id)
      REFERENCES public.timetable_periods(id,school_id,academic_year_id) ON DELETE RESTRICT,
    CONSTRAINT staff_substitution_uncovered_teacher_fkey
      FOREIGN KEY(original_teacher_principal_id,school_id)
      REFERENCES public.staff_profiles(principal_id,school_id) ON DELETE RESTRICT,
    CONSTRAINT staff_substitution_uncovered_recorder_fkey
      FOREIGN KEY(recorded_by_principal_id,school_id)
      REFERENCES public.users(principal_id,school_id) ON DELETE RESTRICT,
    CONSTRAINT staff_substitution_uncovered_resolver_fkey
      FOREIGN KEY(resolved_by_principal_id,school_id)
      REFERENCES public.users(principal_id,school_id) ON DELETE RESTRICT,
    CONSTRAINT staff_substitution_uncovered_substitution_fkey
      FOREIGN KEY(resolved_substitution_id)
      REFERENCES public.staff_substitutions(id) ON DELETE RESTRICT,
    CONSTRAINT staff_substitution_uncovered_reason_check
      CHECK (length(btrim(reason)) BETWEEN 1 AND 1000),
    CONSTRAINT staff_substitution_uncovered_resolution_check
      CHECK (
        (status='open' AND resolved_by_principal_id IS NULL AND resolved_at IS NULL AND resolved_substitution_id IS NULL)
        OR
        (status='resolved' AND resolved_by_principal_id IS NOT NULL AND resolved_at IS NOT NULL AND resolved_substitution_id IS NOT NULL)
      )
);

CREATE UNIQUE INDEX ux_staff_substitution_uncovered_open_lesson_date
  ON public.staff_substitution_uncovered_periods(school_id,timetable_entry_id,cover_date)
  WHERE status='open';
CREATE INDEX ix_staff_substitution_uncovered_school_date
  ON public.staff_substitution_uncovered_periods(school_id,cover_date DESC,id DESC);

CREATE OR REPLACE FUNCTION public.guard_v105_staff_substitution_uncovered_period()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v105$
DECLARE
  v_entry public.timetable_entries%ROWTYPE;
  v_substitution public.staff_substitutions%ROWTYPE;
BEGIN
  IF TG_OP='DELETE' THEN
    RAISE EXCEPTION 'uncovered-period decisions are historical records and cannot be deleted'
      USING ERRCODE='23514';
  END IF;

  IF TG_OP='INSERT' THEN
    -- Serialize an uncovered declaration against assignment creation for the same lesson.
    SELECT te.* INTO v_entry
      FROM public.timetable_entries te
     WHERE te.id=NEW.timetable_entry_id AND te.school_id=NEW.school_id
     FOR UPDATE;
    IF NOT FOUND THEN
      RAISE EXCEPTION 'uncovered-period timetable entry not found' USING ERRCODE='23503';
    END IF;
    NEW.academic_year_id:=v_entry.academic_year_id;
    NEW.period_id:=v_entry.period_id;
    NEW.original_teacher_principal_id:=v_entry.teacher_principal_id;
    SELECT cl.name,sec.name,subj.name,sp.full_name,p.period_number,p.name,p.starts_at,p.ends_at,v_entry.room
      INTO NEW.class_name_snapshot,NEW.section_name_snapshot,NEW.subject_name_snapshot,
           NEW.original_teacher_name_snapshot,NEW.period_number_snapshot,NEW.period_name_snapshot,
           NEW.period_starts_at_snapshot,NEW.period_ends_at_snapshot,NEW.room_snapshot
      FROM public.sections sec
      JOIN public.classes cl ON cl.id=sec.class_id AND cl.school_id=sec.school_id
      JOIN public.subjects subj ON subj.id=v_entry.subject_id AND subj.school_id=v_entry.school_id
      JOIN public.staff_profiles sp ON sp.principal_id=v_entry.teacher_principal_id AND sp.school_id=v_entry.school_id
      JOIN public.timetable_periods p ON p.id=v_entry.period_id AND p.school_id=v_entry.school_id
     WHERE sec.id=v_entry.section_id AND sec.school_id=v_entry.school_id;
    IF NOT FOUND THEN
      RAISE EXCEPTION 'uncovered-period timetable snapshot could not be created' USING ERRCODE='23503';
    END IF;
    IF EXTRACT(ISODOW FROM NEW.cover_date)::integer<>v_entry.day_of_week
       OR NOT EXISTS (
         SELECT 1 FROM public.academic_years ay
          WHERE ay.id=NEW.academic_year_id AND ay.school_id=NEW.school_id
            AND ay.status<>'closed' AND NEW.cover_date BETWEEN ay.starts_on AND ay.ends_on
       ) THEN
      RAISE EXCEPTION 'uncovered-period date must match the lesson weekday and academic year'
        USING ERRCODE='23514';
    END IF;
    IF NEW.status<>'open' OR NEW.resolved_by_principal_id IS NOT NULL
       OR NEW.resolved_at IS NOT NULL OR NEW.resolved_substitution_id IS NOT NULL THEN
      RAISE EXCEPTION 'new uncovered-period decisions must start open'
        USING ERRCODE='23514';
    END IF;
    IF EXISTS (
      SELECT 1 FROM public.staff_substitutions ss
       WHERE ss.school_id=NEW.school_id
         AND ss.timetable_entry_id=NEW.timetable_entry_id
         AND ss.cover_date=NEW.cover_date
         AND ss.status='active'
    ) THEN
      RAISE EXCEPTION 'lesson already has active substitute coverage'
        USING ERRCODE='23505', CONSTRAINT='ux_staff_substitutions_entry_date_active';
    END IF;
    RETURN NEW;
  END IF;

  -- Only an open declaration may transition to resolved; its identity/reason
  -- remain immutable and the linked active cover must match the exact lesson/date.
  IF OLD.status<>'open' OR NEW.status<>'resolved'
     OR NEW.id IS DISTINCT FROM OLD.id
     OR NEW.school_id IS DISTINCT FROM OLD.school_id
     OR NEW.academic_year_id IS DISTINCT FROM OLD.academic_year_id
     OR NEW.timetable_entry_id IS DISTINCT FROM OLD.timetable_entry_id
     OR NEW.period_id IS DISTINCT FROM OLD.period_id
     OR NEW.original_teacher_principal_id IS DISTINCT FROM OLD.original_teacher_principal_id
     OR NEW.cover_date IS DISTINCT FROM OLD.cover_date
     OR NEW.class_name_snapshot IS DISTINCT FROM OLD.class_name_snapshot
     OR NEW.section_name_snapshot IS DISTINCT FROM OLD.section_name_snapshot
     OR NEW.subject_name_snapshot IS DISTINCT FROM OLD.subject_name_snapshot
     OR NEW.original_teacher_name_snapshot IS DISTINCT FROM OLD.original_teacher_name_snapshot
     OR NEW.period_number_snapshot IS DISTINCT FROM OLD.period_number_snapshot
     OR NEW.period_name_snapshot IS DISTINCT FROM OLD.period_name_snapshot
     OR NEW.period_starts_at_snapshot IS DISTINCT FROM OLD.period_starts_at_snapshot
     OR NEW.period_ends_at_snapshot IS DISTINCT FROM OLD.period_ends_at_snapshot
     OR NEW.room_snapshot IS DISTINCT FROM OLD.room_snapshot
     OR NEW.reason IS DISTINCT FROM OLD.reason
     OR NEW.recorded_by_principal_id IS DISTINCT FROM OLD.recorded_by_principal_id
     OR NEW.recorded_at IS DISTINCT FROM OLD.recorded_at
     OR NEW.resolved_by_principal_id IS NULL
     OR NEW.resolved_at IS NULL
     OR NEW.resolved_substitution_id IS NULL THEN
    RAISE EXCEPTION 'uncovered-period decisions are immutable except for one open-to-resolved transition'
      USING ERRCODE='23514';
  END IF;
  SELECT * INTO v_substitution
    FROM public.staff_substitutions ss
   WHERE ss.id=NEW.resolved_substitution_id
     AND ss.school_id=NEW.school_id
     AND ss.timetable_entry_id=NEW.timetable_entry_id
     AND ss.cover_date=NEW.cover_date
     AND ss.status='active';
  IF NOT FOUND THEN
    RAISE EXCEPTION 'uncovered-period resolution must reference active coverage for the same lesson/date'
      USING ERRCODE='23514';
  END IF;
  RETURN NEW;
END;
$v105$;

CREATE TRIGGER trg_guard_v105_staff_substitution_uncovered_period
BEFORE INSERT OR UPDATE OR DELETE ON public.staff_substitution_uncovered_periods
FOR EACH ROW EXECUTE FUNCTION public.guard_v105_staff_substitution_uncovered_period();

CREATE OR REPLACE FUNCTION public.audit_v105_staff_substitution_uncovered_period()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v105$
BEGIN
  IF TG_OP='INSERT' THEN
    INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
    VALUES(NEW.recorded_by_principal_id,NEW.school_id,'staff.substitution.uncovered.marked',
      'staff_substitution_uncovered_period',NEW.id::text,'success',
      jsonb_build_object('timetable_entry_id',NEW.timetable_entry_id,'academic_year_id',NEW.academic_year_id,
        'cover_date',NEW.cover_date,'reason',NEW.reason));
  ELSIF OLD.status='open' AND NEW.status='resolved' THEN
    INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
    VALUES(NEW.resolved_by_principal_id,NEW.school_id,'staff.substitution.uncovered.resolved',
      'staff_substitution_uncovered_period',NEW.id::text,'success',
      jsonb_build_object('resolved_substitution_id',NEW.resolved_substitution_id,'cover_date',NEW.cover_date));
  END IF;
  RETURN NULL;
END;
$v105$;

CREATE TRIGGER trg_audit_v105_staff_substitution_uncovered_period
AFTER INSERT OR UPDATE ON public.staff_substitution_uncovered_periods
FOR EACH ROW EXECUTE FUNCTION public.audit_v105_staff_substitution_uncovered_period();

-- Assignment creation automatically resolves an explicit open decision in the
-- same transaction. If assignment or audit fails, the declaration stays open.
CREATE OR REPLACE FUNCTION public.resolve_v105_staff_substitution_uncovered_period()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v105$
BEGIN
  UPDATE public.staff_substitution_uncovered_periods
     SET status='resolved',
         resolved_by_principal_id=NEW.created_by_principal_id,
         resolved_at=NOW(),
         resolved_substitution_id=NEW.id
   WHERE school_id=NEW.school_id
     AND timetable_entry_id=NEW.timetable_entry_id
     AND cover_date=NEW.cover_date
     AND status='open';
  RETURN NEW;
END;
$v105$;

CREATE TRIGGER trg_resolve_v105_staff_substitution_uncovered_period
AFTER INSERT ON public.staff_substitutions
FOR EACH ROW EXECUTE FUNCTION public.resolve_v105_staff_substitution_uncovered_period();
