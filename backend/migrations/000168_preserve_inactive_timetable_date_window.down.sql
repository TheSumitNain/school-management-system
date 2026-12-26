-- V168 down migration intentionally does not restore the V167 clone function.
--
-- The clone/revision workflow was superseded by the approved same-record
-- Published -> Draft -> edit -> republish lifecycle. Recreating the legacy
-- SECURITY DEFINER entry point during rollback would reintroduce an
-- unsupported mutation path. Keep the retirement in place on rollback.
DO $v168_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V168 down migration must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v168_owner_check$;
