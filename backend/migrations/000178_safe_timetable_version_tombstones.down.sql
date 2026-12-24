-- V178 is intentionally forward-only after installation. The migration replaces
-- a destructive deletion routine and introduces tombstones; restoring the old
-- V164/V165 physical-delete implementation would silently re-enable loss of
-- substitution, uncovered-period and signed publication history.
DO $v178_down_guard$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V178 down must run as school_owner; current_user=%',current_user;
  END IF;
  RAISE EXCEPTION 'V178 rollback is prohibited: restoring the legacy physical-delete routine would violate timetable history preservation';
END;
$v178_down_guard$;
