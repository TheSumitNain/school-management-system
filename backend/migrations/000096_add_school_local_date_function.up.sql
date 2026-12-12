-- Resolve a tenant-local calendar date from the timezone owned by the school row.
-- This helper is intentionally not wired into legacy triggers yet: existing schools
-- must be explicitly reconciled before date-sensitive consumers fail closed.
CREATE OR REPLACE FUNCTION public.school_local_date(
    p_school_id BIGINT,
    p_instant TIMESTAMPTZ DEFAULT statement_timestamp()
)
RETURNS DATE
LANGUAGE plpgsql
STABLE
AS $$
DECLARE
    v_timezone TEXT;
BEGIN
    IF p_instant IS NULL THEN
        RAISE EXCEPTION USING
            ERRCODE = 'PZ004',
            MESSAGE = 'school local date requires a non-null instant';
    END IF;

    SELECT timezone
      INTO v_timezone
      FROM public.schools
     WHERE id = p_school_id;

    IF NOT FOUND THEN
        RAISE EXCEPTION USING
            ERRCODE = 'PZ001',
            MESSAGE = 'school timezone school not found';
    END IF;

    IF v_timezone IS NULL OR v_timezone = '' THEN
        RAISE EXCEPTION USING
            ERRCODE = 'PZ002',
            MESSAGE = 'school timezone is not configured';
    END IF;

    IF v_timezone <> BTRIM(v_timezone)
       OR NOT EXISTS (
            SELECT 1
              FROM pg_catalog.pg_timezone_names
             WHERE name = v_timezone
       ) THEN
        RAISE EXCEPTION USING
            ERRCODE = 'PZ003',
            MESSAGE = 'school timezone identifier is invalid';
    END IF;

    RETURN (p_instant AT TIME ZONE v_timezone)::DATE;
END;
$$;
