BEGIN;

REVOKE SELECT (principal_id, mobile_verified_at)
  ON TABLE public.parent_accounts FROM school_owner;

COMMIT;
