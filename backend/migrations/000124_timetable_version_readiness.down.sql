-- V124 down: remove the read-only readiness evaluator.
DO $v124_owner_check$ BEGIN
 IF current_user <> 'school_owner' THEN RAISE EXCEPTION 'V124 down must run as school_owner; current_user=%',current_user; END IF;
END; $v124_owner_check$;
DROP FUNCTION IF EXISTS public.get_timetable_version_readiness(BIGINT,BIGINT,BIGINT);
