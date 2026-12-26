BEGIN;

-- V206's SECURITY DEFINER audience/list routines are owned by school_owner.
-- They must verify a linked parent's mobile verification state, but the
-- runtime and publisher roles must not receive direct access to parent data.
GRANT SELECT (principal_id, mobile_verified_at)
  ON TABLE public.parent_accounts TO school_owner;

DO $v207_assert$
BEGIN
  IF NOT pg_catalog.has_column_privilege(
       'school_owner','public.parent_accounts','principal_id','SELECT'
     )
     OR NOT pg_catalog.has_column_privilege(
       'school_owner','public.parent_accounts','mobile_verified_at','SELECT'
     ) THEN
    RAISE EXCEPTION 'V207 school_owner is missing the parent-account columns required by recipient-scoped timetable alerts';
  END IF;

  IF pg_catalog.has_column_privilege(
       'school_runtime','public.parent_accounts','principal_id','SELECT'
     )
     OR pg_catalog.has_column_privilege(
       'school_runtime','public.parent_accounts','mobile_verified_at','SELECT'
     )
     OR pg_catalog.has_column_privilege(
       'school_timetable_publisher','public.parent_accounts','principal_id','SELECT'
     )
     OR pg_catalog.has_column_privilege(
       'school_timetable_publisher','public.parent_accounts','mobile_verified_at','SELECT'
     ) THEN
    RAISE EXCEPTION 'V207 must not grant parent-account column access to runtime or publisher';
  END IF;
END;
$v207_assert$;

COMMIT;
