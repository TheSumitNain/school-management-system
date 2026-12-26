BEGIN;

-- Remove derived applied notices before restoring the original alert type set.
DELETE FROM public.timetable_publication_alerts WHERE alert_type='timetable_applied';

CREATE OR REPLACE FUNCTION public.refresh_timetable_publication_alerts()
RETURNS INTEGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v156_refresh$
DECLARE
  v_school RECORD;
  v_today DATE;
  v_count INTEGER:=0;
  v_rows INTEGER;
  v_upcoming RECORD;
  v_next_name TEXT;
  v_next_date DATE;
  v_message TEXT;
  v_has_current BOOLEAN;
BEGIN
  FOR v_school IN SELECT id,timezone FROM public.schools ORDER BY id LOOP
    IF v_school.timezone IS NULL OR NOT EXISTS (
      SELECT 1 FROM pg_catalog.pg_timezone_names z WHERE z.name=v_school.timezone
    ) THEN
      CONTINUE;
    END IF;
    v_today:=(statement_timestamp() AT TIME ZONE v_school.timezone)::DATE;

    -- Remove stale, unacknowledged reminders when a schedule is switched OFF,
    -- cancelled through the explicit OFF lifecycle, rescheduled, or becomes due.
    DELETE FROM public.timetable_publication_alerts a
     WHERE a.school_id=v_school.id
       AND a.alert_type='auto_publish_upcoming'
       AND a.acknowledged_at IS NULL
       AND NOT EXISTS (
         SELECT 1
           FROM public.timetable_publication_schedules s
           JOIN public.timetable_versions v
             ON v.id=s.timetable_version_id AND v.school_id=s.school_id
            AND v.academic_year_id=s.academic_year_id
          WHERE s.id=a.schedule_id AND s.school_id=v_school.id
            AND s.status='scheduled' AND v.auto_publish
            AND s.effective_from>v_today AND s.effective_from<=v_today+7
       );

    INSERT INTO public.timetable_publication_alerts(
      school_id,alert_type,dedupe_key,title,message,timetable_version_id,schedule_id,alert_date
    )
    SELECT s.school_id,'auto_publish_upcoming',
      'auto-publish-upcoming:'||s.id::TEXT,
      'Upcoming timetable auto-publish',
      format('Timetable "%s" is scheduled to auto-publish on %s.',
        v.name,to_char(s.effective_from,'DD Mon YYYY')),
      v.id,s.id,v_today
    FROM public.timetable_publication_schedules s
    JOIN public.timetable_versions v
      ON v.id=s.timetable_version_id AND v.school_id=s.school_id
     AND v.academic_year_id=s.academic_year_id
    WHERE s.school_id=v_school.id AND s.status='scheduled'
      AND v.auto_publish
      AND s.effective_from>v_today AND s.effective_from<=v_today+7
    ON CONFLICT(school_id,dedupe_key) DO NOTHING;
    GET DIAGNOSTICS v_rows=ROW_COUNT;
    v_count:=v_count+v_rows;

    SELECT p.id AS publication_id,v.id AS version_id,v.name AS current_name,
           v.end_date
      INTO v_upcoming
      FROM public.timetable_publication_school_lineage l
      JOIN public.timetable_publications p
        ON p.id=l.publication_id AND p.school_id=l.school_id
      JOIN public.timetable_versions v
        ON v.id=p.timetable_version_id AND v.school_id=p.school_id
       AND v.academic_year_id=p.academic_year_id
     WHERE l.school_id=v_school.id AND l.effective_from<=v_today
     ORDER BY l.effective_from DESC,l.publication_id DESC
     LIMIT 1;
    v_has_current:=FOUND;

    -- A manual publication or End Date extension can make a pending expiry
    -- reminder obsolete. Keep acknowledged rows as audit history.
    DELETE FROM public.timetable_publication_alerts a
     WHERE a.school_id=v_school.id
       AND a.alert_type='timetable_expiring'
       AND a.acknowledged_at IS NULL
       AND (
         a.publication_id IS DISTINCT FROM v_upcoming.publication_id
         OR v_upcoming.end_date IS NULL
         OR v_upcoming.end_date<=v_today
         OR v_upcoming.end_date>v_today+7
       );

    IF v_has_current THEN
      IF v_upcoming.end_date>v_today AND v_upcoming.end_date<=v_today+7 THEN
        SELECT v.name,s.effective_from INTO v_next_name,v_next_date
          FROM public.timetable_publication_schedules s
          JOIN public.timetable_versions v
            ON v.id=s.timetable_version_id AND v.school_id=s.school_id
           AND v.academic_year_id=s.academic_year_id
         WHERE s.school_id=v_school.id AND s.status='scheduled'
           AND v.auto_publish AND s.effective_from>=v_upcoming.end_date+1
         ORDER BY s.effective_from,s.id
         LIMIT 1;
        IF FOUND THEN
          v_message:=format('Current timetable "%s" expires on %s. Upcoming timetable "%s" is scheduled to auto-publish on %s.',
            v_upcoming.current_name,to_char(v_upcoming.end_date,'DD Mon YYYY'),
            v_next_name,to_char(v_next_date,'DD Mon YYYY'));
        ELSE
          v_message:=format('Current timetable "%s" expires on %s. Extend its End Date or create a new timetable and enable Auto-publish.',
            v_upcoming.current_name,to_char(v_upcoming.end_date,'DD Mon YYYY'));
        END IF;
        INSERT INTO public.timetable_publication_alerts(
          school_id,alert_type,dedupe_key,title,message,timetable_version_id,publication_id,alert_date
        ) VALUES(
          v_school.id,'timetable_expiring',
          'timetable-expiring:'||v_upcoming.publication_id::TEXT,
          'Current timetable expires soon',v_message,
          v_upcoming.version_id,v_upcoming.publication_id,v_today
        ) ON CONFLICT(school_id,dedupe_key) DO UPDATE
            SET title=EXCLUDED.title,message=EXCLUDED.message,alert_date=EXCLUDED.alert_date
          WHERE public.timetable_publication_alerts.acknowledged_at IS NULL
            AND (public.timetable_publication_alerts.title IS DISTINCT FROM EXCLUDED.title
              OR public.timetable_publication_alerts.message IS DISTINCT FROM EXCLUDED.message
              OR public.timetable_publication_alerts.alert_date IS DISTINCT FROM EXCLUDED.alert_date);
        GET DIAGNOSTICS v_rows=ROW_COUNT;
        v_count:=v_count+v_rows;
      END IF;
    END IF;

    INSERT INTO public.timetable_publication_alerts(
      school_id,alert_type,dedupe_key,title,message,timetable_version_id,schedule_id,alert_date
    )
    SELECT s.school_id,'auto_publish_failed',
      'auto-publish-failed:'||s.id::TEXT,
      'Timetable auto-publish failed',
      format('Timetable "%s" failed to auto-publish for %s. Error: %s',
        v.name,to_char(s.effective_from,'DD Mon YYYY'),left(COALESCE(s.last_error,'No failure detail recorded.'),1400)),
      v.id,s.id,v_today
    FROM public.timetable_publication_schedules s
    JOIN public.timetable_versions v
      ON v.id=s.timetable_version_id AND v.school_id=s.school_id
     AND v.academic_year_id=s.academic_year_id
    WHERE s.school_id=v_school.id AND s.status='failed'
    ON CONFLICT(school_id,dedupe_key) DO NOTHING;
    GET DIAGNOSTICS v_rows=ROW_COUNT;
    v_count:=v_count+v_rows;
  END LOOP;
  RETURN v_count;
END;
$v156_refresh$;

CREATE OR REPLACE FUNCTION public.list_timetable_publication_alerts(
  p_actor_principal_id BIGINT,p_school_id BIGINT
)
RETURNS SETOF public.timetable_publication_alerts
LANGUAGE plpgsql
STABLE
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v156_list$
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0 THEN
    RAISE EXCEPTION 'invalid timetable publication alert list input' USING ERRCODE='23514';
  END IF;
  IF NOT EXISTS (
    SELECT 1
      FROM public.auth_principals ap
      JOIN public.users u ON u.principal_id=ap.id
      JOIN public.schools s ON s.id=u.school_id
     WHERE ap.id=p_actor_principal_id AND ap.principal_type='staff' AND ap.status='active'
       AND u.school_id=p_school_id AND u.status='active' AND s.status='active'
  ) THEN
    RAISE EXCEPTION 'timetable publication alert actor is not an active staff principal in this school' USING ERRCODE='42501';
  END IF;
  RETURN QUERY
    SELECT a.* FROM public.timetable_publication_alerts a
     WHERE a.school_id=p_school_id AND a.acknowledged_at IS NULL
     ORDER BY a.created_at DESC,a.id DESC
     LIMIT 100;
END;
$v156_list$;

CREATE OR REPLACE FUNCTION public.acknowledge_timetable_publication_alert(
  p_actor_principal_id BIGINT,p_school_id BIGINT,p_alert_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v158_ack$
DECLARE v_updated INTEGER;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0
     OR p_alert_id IS NULL OR p_alert_id<=0 THEN
    RAISE EXCEPTION 'invalid timetable publication alert acknowledgement input' USING ERRCODE='23514';
  END IF;
  IF NOT EXISTS (
    SELECT 1
      FROM public.auth_principals ap
      JOIN public.users u ON u.principal_id=ap.id
      JOIN public.schools s ON s.id=u.school_id
     WHERE ap.id=p_actor_principal_id AND ap.principal_type='staff' AND ap.status='active'
       AND u.school_id=p_school_id AND u.status='active' AND s.status='active'
  ) THEN
    RAISE EXCEPTION 'timetable publication alert actor is not an active staff principal in this school' USING ERRCODE='42501';
  END IF;

  -- Upcoming Auto-publish reminders are intentionally non-dismissible.
  -- The refresh function removes them only when the schedule is due, turned
  -- OFF/cancelled, or otherwise no longer qualifies for the seven-day window.
  IF EXISTS (
    SELECT 1 FROM public.timetable_publication_alerts a
     WHERE a.id=p_alert_id AND a.school_id=p_school_id
       AND a.alert_type='auto_publish_upcoming' AND a.acknowledged_at IS NULL
  ) THEN
    RETURN FALSE;
  END IF;

  UPDATE public.timetable_publication_alerts
     SET acknowledged_at=statement_timestamp()
   WHERE id=p_alert_id AND school_id=p_school_id AND acknowledged_at IS NULL;
  GET DIAGNOSTICS v_updated=ROW_COUNT;
  RETURN v_updated=1;
END;
$v158_ack$;

ALTER FUNCTION public.list_timetable_publication_alerts(BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.list_timetable_publication_alerts(BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.list_timetable_publication_alerts(BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.list_timetable_publication_alerts(BIGINT,BIGINT)
  FROM PUBLIC,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.list_timetable_publication_alerts(BIGINT,BIGINT) TO school_runtime;

ALTER FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT)
  FROM PUBLIC,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT)
  TO school_runtime;

DROP FUNCTION IF EXISTS public.timetable_publication_alert_is_for_principal(BIGINT,BIGINT,BIGINT);
DROP FUNCTION IF EXISTS public.refresh_timetable_applied_alerts();

DROP INDEX IF EXISTS public.ix_timetable_publication_alert_recipient_pending;
DROP TABLE IF EXISTS public.timetable_publication_alert_recipient_states;

ALTER TABLE public.timetable_publication_alerts
  DROP CONSTRAINT IF EXISTS timetable_publication_alerts_alert_type_check;
ALTER TABLE public.timetable_publication_alerts
  ADD CONSTRAINT timetable_publication_alerts_alert_type_check
  CHECK (alert_type IN ('auto_publish_upcoming','timetable_expiring','auto_publish_failed'));

COMMIT;
