-- V178 rollback is allowed only before the first user-visible tombstone.
DO $v178_down_guard$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V178 down must run as school_owner; current_user=%',current_user;
  END IF;
  IF EXISTS (SELECT 1 FROM public.timetable_version_archives WHERE removal_action='deleted') THEN
    RAISE EXCEPTION 'V178 rollback blocked: deleted timetable tombstones exist; preserve the forward-only history boundary';
  END IF;
END;
$v178_down_guard$;

DROP TRIGGER IF EXISTS trg_zz_v178_tombstone_guard ON public.timetable_entries;
DROP TRIGGER IF EXISTS trg_zz_v178_tombstone_guard ON public.timetable_periods;
DROP TRIGGER IF EXISTS trg_zz_v178_tombstone_guard ON public.timetable_version_weekdays;
DROP TRIGGER IF EXISTS trg_zz_v178_tombstone_guard ON public.timetable_timing_sets;
DROP TRIGGER IF EXISTS trg_zz_v178_tombstone_guard ON public.timetable_versions;
DROP FUNCTION IF EXISTS public.guard_tombstoned_timetable_content();

-- Restore the V166 audit wrapper and the V165/V164 implementation boundary.
CREATE OR REPLACE FUNCTION public.delete_school_timetable_version_with_audit(
  p_actor_principal_id BIGINT,p_school_id BIGINT,p_timetable_version_id BIGINT
)
RETURNS BOOLEAN LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public
AS $v166_restore$
DECLARE v_status TEXT; v_deleted BOOLEAN; v_action TEXT;
BEGIN
  SELECT status INTO v_status FROM public.timetable_versions
   WHERE id=p_timetable_version_id AND school_id=p_school_id FOR UPDATE;
  IF NOT FOUND THEN RETURN FALSE; END IF;
  v_deleted:=public.delete_school_timetable_version(p_actor_principal_id,p_school_id,p_timetable_version_id);
  IF NOT v_deleted THEN RETURN FALSE; END IF;
  v_action:=CASE WHEN v_status='published' THEN 'school.timetable.version.archived'
                 ELSE 'school.timetable.version.deleted' END;
  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES(p_actor_principal_id,p_school_id,v_action,'timetable_version',p_timetable_version_id::TEXT,'success',
         jsonb_build_object('timetable_version_id',p_timetable_version_id));
  RETURN TRUE;
END;
$v166_restore$;
ALTER FUNCTION public.delete_school_timetable_version_with_audit(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.delete_school_timetable_version_with_audit(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.delete_school_timetable_version_with_audit(BIGINT,BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.delete_school_timetable_version_with_audit(BIGINT,BIGINT,BIGINT) FROM PUBLIC,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.delete_school_timetable_version_with_audit(BIGINT,BIGINT,BIGINT) TO school_runtime;

ALTER TABLE public.timetable_version_archives
  DROP CONSTRAINT ck_timetable_version_archives_removal_reason,
  DROP CONSTRAINT ck_timetable_version_archives_removal_action,
  DROP COLUMN removal_reason,
  DROP COLUMN removal_action;
