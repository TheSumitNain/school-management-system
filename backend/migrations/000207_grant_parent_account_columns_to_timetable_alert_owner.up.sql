BEGIN;

-- parent_accounts is a legacy postgres-owned table. The migration role
-- school_owner cannot grant privileges on it. A local/production DBA must
-- pre-provision only these two column privileges before applying V207:
--   GRANT SELECT (principal_id, mobile_verified_at)
--     ON TABLE public.parent_accounts TO school_owner;
-- Keep runtime and publisher roles without direct access.
DO $v207_assert$
BEGIN
  IF NOT pg_catalog.has_column_privilege(
       'school_owner','public.parent_accounts','principal_id','SELECT'
     )
     OR NOT pg_catalog.has_column_privilege(
       'school_owner','public.parent_accounts','mobile_verified_at','SELECT'
     ) THEN
    RAISE EXCEPTION 'V207 requires DBA pre-provisioning: school_owner needs SELECT on parent_accounts.principal_id and mobile_verified_at';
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
