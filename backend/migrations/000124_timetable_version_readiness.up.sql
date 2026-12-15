-- V124: read-only, owner-controlled publication prerequisite evaluation.
DO $v124_owner_check$ BEGIN
 IF current_user <> 'school_owner' THEN RAISE EXCEPTION 'V124 must run as school_owner; current_user=%',current_user; END IF;
END; $v124_owner_check$;
CREATE OR REPLACE FUNCTION public.get_timetable_version_readiness(p_school_id BIGINT,p_academic_year_id BIGINT,p_version_id BIGINT)
RETURNS TABLE(is_ready BOOLEAN,weekday_count INTEGER,unresolved_weekday_count INTEGER,scope_mismatch_count INTEGER,working_weekday_count INTEGER,invalid_timing_set_count INTEGER,missing_period_count INTEGER,blockers TEXT[])
LANGUAGE SQL STABLE SECURITY DEFINER SET search_path=pg_catalog,public
AS $v124$
WITH target AS (
 SELECT v.id,v.weekday_mask FROM public.timetable_versions v
 WHERE v.id=p_version_id AND v.school_id=p_school_id AND v.academic_year_id=p_academic_year_id
), facts AS (
 SELECT COUNT(wd.iso_weekday)::INTEGER weekday_count,
 COUNT(*) FILTER(WHERE (t.weekday_mask::INTEGER & (1 << (wd.iso_weekday-1)))<>0 AND wd.day_state='needs_review')::INTEGER unresolved_weekday_count,
 COUNT(*) FILTER(WHERE ((t.weekday_mask::INTEGER & (1 << (wd.iso_weekday-1)))<>0 AND wd.day_state='out_of_scope') OR ((t.weekday_mask::INTEGER & (1 << (wd.iso_weekday-1)))=0 AND wd.day_state<>'out_of_scope'))::INTEGER scope_mismatch_count,
 COUNT(*) FILTER(WHERE wd.day_state='working')::INTEGER working_weekday_count,
 COUNT(*) FILTER(WHERE wd.day_state='working' AND (ts.id IS NULL OR ts.timetable_version_id<>t.id))::INTEGER invalid_timing_set_count,
 COUNT(*) FILTER(WHERE wd.day_state='working' AND NOT EXISTS(
   SELECT 1 FROM public.timetable_periods p WHERE p.school_id=p_school_id AND p.academic_year_id=p_academic_year_id AND p.timing_set_id=wd.timing_set_id AND p.is_break=FALSE
 ))::INTEGER missing_period_count
 FROM target t
 LEFT JOIN public.timetable_version_weekdays wd ON wd.timetable_version_id=t.id AND wd.school_id=p_school_id AND wd.academic_year_id=p_academic_year_id
 LEFT JOIN public.timetable_timing_sets ts ON ts.id=wd.timing_set_id AND ts.school_id=p_school_id AND ts.academic_year_id=p_academic_year_id AND ts.timetable_version_id=t.id
), evaluated AS (
 SELECT f.*,(weekday_count=7 AND unresolved_weekday_count=0 AND scope_mismatch_count=0 AND invalid_timing_set_count=0 AND missing_period_count=0) is_ready FROM facts f
)
SELECT is_ready,weekday_count,unresolved_weekday_count,scope_mismatch_count,working_weekday_count,invalid_timing_set_count,missing_period_count,
 array_remove(ARRAY[
 CASE WHEN weekday_count<>7 THEN 'The seven-day calendar is incomplete' END,
 CASE WHEN unresolved_weekday_count>0 THEN 'Resolve every in-scope weekday marked needs review' END,
 CASE WHEN scope_mismatch_count>0 THEN 'Weekday states do not match the version weekday mask' END,
 CASE WHEN invalid_timing_set_count>0 THEN 'Every working weekday must use a timing set owned by this version' END,
 CASE WHEN missing_period_count>0 THEN 'Every working timing set needs at least one non-break period' END
 ],NULL)::TEXT[]
FROM evaluated;
$v124$;
ALTER FUNCTION public.get_timetable_version_readiness(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.get_timetable_version_readiness(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.get_timetable_version_readiness(BIGINT,BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.get_timetable_version_readiness(BIGINT,BIGINT,BIGINT) FROM PUBLIC;
DO $v124_grant$ BEGIN
 IF EXISTS(SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
  GRANT EXECUTE ON FUNCTION public.get_timetable_version_readiness(BIGINT,BIGINT,BIGINT) TO school_runtime;
 END IF;
END; $v124_grant$;
DO $v124_assert$
DECLARE v_owner TEXT; v_secdef BOOLEAN; v_config TEXT[];
BEGIN
 SELECT pg_catalog.pg_get_userbyid(p.proowner),p.prosecdef,p.proconfig INTO v_owner,v_secdef,v_config
 FROM pg_catalog.pg_proc p WHERE p.oid='public.get_timetable_version_readiness(bigint,bigint,bigint)'::regprocedure;
 IF v_owner<>'school_owner' OR NOT v_secdef OR COALESCE(array_to_string(v_config,','),'') NOT LIKE '%search_path=pg_catalog, public%' THEN
  RAISE EXCEPTION 'V124 readiness function security ownership/configuration is invalid';
 END IF;
 IF EXISTS(SELECT 1 FROM pg_catalog.pg_proc p,LATERAL pg_catalog.aclexplode(COALESCE(p.proacl,pg_catalog.acldefault('f',p.proowner))) acl
  WHERE p.oid='public.get_timetable_version_readiness(bigint,bigint,bigint)'::regprocedure AND acl.grantee=0 AND acl.privilege_type='EXECUTE') THEN
  RAISE EXCEPTION 'V124 readiness function must not grant PUBLIC EXECUTE';
 END IF;
 IF EXISTS(SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime')
 AND NOT has_function_privilege('school_runtime','public.get_timetable_version_readiness(bigint,bigint,bigint)','EXECUTE') THEN
  RAISE EXCEPTION 'school_runtime must be able to execute V124 readiness function';
 END IF;
END; $v124_assert$;
COMMENT ON FUNCTION public.get_timetable_version_readiness(BIGINT,BIGINT,BIGINT) IS
'Read-only publication prerequisite evaluation: seven scope-consistent weekdays, no in-scope needs_review state, same-version timing sets, and at least one non-break period per working timing set. Does not publish or assert timetable-entry completeness.';
