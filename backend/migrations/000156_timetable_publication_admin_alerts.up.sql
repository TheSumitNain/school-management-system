-- V156: durable, deduplicated school-admin alerts for timetable auto-publish lifecycle.
DO $v156_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V156 must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v156_owner_check$;

CREATE TABLE public.timetable_publication_alerts (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  school_id BIGINT NOT NULL REFERENCES public.schools(id) ON DELETE RESTRICT,
  alert_type TEXT NOT NULL CHECK (alert_type IN ('auto_publish_upcoming','timetable_expiring','auto_publish_failed')),
  dedupe_key TEXT NOT NULL CHECK (length(btrim(dedupe_key)) BETWEEN 1 AND 180),
  title TEXT NOT NULL CHECK (length(btrim(title)) BETWEEN 1 AND 180),
  message TEXT NOT NULL CHECK (length(btrim(message)) BETWEEN 1 AND 2000),
  timetable_version_id BIGINT REFERENCES public.timetable_versions(id) ON DELETE RESTRICT,
  schedule_id BIGINT REFERENCES public.timetable_publication_schedules(id) ON DELETE RESTRICT,
  publication_id BIGINT REFERENCES public.timetable_publications(id) ON DELETE RESTRICT,
  alert_date DATE NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  acknowledged_at TIMESTAMPTZ,
  CONSTRAINT ux_timetable_publication_alert_school_dedupe UNIQUE(school_id,dedupe_key)
);
CREATE INDEX ix_timetable_publication_alert_unacknowledged
  ON public.timetable_publication_alerts(school_id,created_at DESC,id DESC)
  WHERE acknowledged_at IS NULL;
CREATE INDEX ix_timetable_publication_alert_history
  ON public.timetable_publication_alerts(school_id,created_at DESC,id DESC);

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
AS $v156_ack$
DECLARE v_updated INTEGER;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0 OR p_school_id IS NULL OR p_school_id<=0 OR p_alert_id IS NULL OR p_alert_id<=0 THEN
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
  UPDATE public.timetable_publication_alerts
     SET acknowledged_at=statement_timestamp()
   WHERE id=p_alert_id AND school_id=p_school_id AND acknowledged_at IS NULL;
  GET DIAGNOSTICS v_updated=ROW_COUNT;
  RETURN v_updated=1;
END;
$v156_ack$;

DO $v156_security$
DECLARE fn RECORD;
BEGIN
  FOR fn IN SELECT * FROM (VALUES
    ('refresh_timetable_publication_alerts()'),
    ('list_timetable_publication_alerts(BIGINT,BIGINT)'),
    ('acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT)')
  ) AS f(signature)
  LOOP
    EXECUTE format('ALTER FUNCTION public.%s OWNER TO school_owner',fn.signature);
    EXECUTE format('REVOKE ALL ON FUNCTION public.%s FROM PUBLIC,school_timetable_publisher',fn.signature);
  END LOOP;
  REVOKE ALL ON public.timetable_publication_alerts FROM PUBLIC,school_runtime,school_timetable_publisher;
  GRANT EXECUTE ON FUNCTION public.refresh_timetable_publication_alerts() TO school_runtime;
  GRANT EXECUTE ON FUNCTION public.list_timetable_publication_alerts(BIGINT,BIGINT) TO school_runtime;
  GRANT EXECUTE ON FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT) TO school_runtime;
END;
$v156_security$;

DO $v156_assert$
BEGIN
  IF has_table_privilege('school_runtime','public.timetable_publication_alerts','SELECT')
     OR has_table_privilege('school_runtime','public.timetable_publication_alerts','INSERT')
     OR has_table_privilege('school_runtime','public.timetable_publication_alerts','UPDATE')
     OR has_table_privilege('school_runtime','public.timetable_publication_alerts','DELETE')
     OR NOT has_function_privilege('school_runtime','public.refresh_timetable_publication_alerts()','EXECUTE')
     OR NOT has_function_privilege('school_runtime','public.list_timetable_publication_alerts(bigint,bigint)','EXECUTE')
     OR NOT has_function_privilege('school_runtime','public.acknowledge_timetable_publication_alert(bigint,bigint,bigint)','EXECUTE') THEN
    RAISE EXCEPTION 'V156 alert least-privilege boundary is invalid';
  END IF;
END;
$v156_assert$;
