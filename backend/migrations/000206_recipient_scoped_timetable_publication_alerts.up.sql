BEGIN;

ALTER TABLE public.timetable_publication_alerts
  DROP CONSTRAINT IF EXISTS timetable_publication_alerts_alert_type_check;
ALTER TABLE public.timetable_publication_alerts
  ADD CONSTRAINT timetable_publication_alerts_alert_type_check
  CHECK (alert_type IN (
    'auto_publish_upcoming','timetable_expiring','auto_publish_failed','timetable_applied'
  ));

CREATE TABLE public.timetable_publication_alert_recipient_states (
  alert_id BIGINT NOT NULL REFERENCES public.timetable_publication_alerts(id) ON DELETE CASCADE,
  principal_id BIGINT NOT NULL REFERENCES public.auth_principals(id) ON DELETE RESTRICT,
  acknowledged_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  PRIMARY KEY(alert_id,principal_id)
);
ALTER TABLE public.timetable_publication_alert_recipient_states OWNER TO school_owner;
REVOKE ALL ON TABLE public.timetable_publication_alert_recipient_states
  FROM PUBLIC,school_runtime,school_timetable_publisher;
CREATE INDEX ix_timetable_publication_alert_recipient_pending
  ON public.timetable_publication_alert_recipient_states(principal_id,acknowledged_at DESC);

CREATE OR REPLACE FUNCTION public.refresh_timetable_applied_alerts()
RETURNS INTEGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v206_applied$
DECLARE
  v_school RECORD;
  v_today DATE;
  v_count INTEGER:=0;
  v_rows INTEGER;
BEGIN
  FOR v_school IN SELECT id,timezone FROM public.schools ORDER BY id LOOP
    IF v_school.timezone IS NULL OR NOT EXISTS (
      SELECT 1 FROM pg_catalog.pg_timezone_names z WHERE z.name=v_school.timezone
    ) THEN
      CONTINUE;
    END IF;
    v_today:=(statement_timestamp() AT TIME ZONE v_school.timezone)::DATE;

    DELETE FROM public.timetable_publication_alerts a
     WHERE a.school_id=v_school.id
       AND a.alert_type='timetable_applied'
       AND NOT EXISTS (
         SELECT 1
           FROM public.timetable_publications p
           JOIN public.timetable_versions v
             ON v.id=p.timetable_version_id AND v.school_id=p.school_id
            AND v.academic_year_id=p.academic_year_id
          WHERE p.id=a.publication_id AND p.school_id=v_school.id
            AND p.effective_from<=v_today AND p.effective_from>=v_today-7
            AND (p.effective_until_exclusive IS NULL OR p.effective_until_exclusive>v_today)
            AND NOT EXISTS (
              SELECT 1 FROM public.timetable_publication_lifecycle_events e
               WHERE e.school_id=p.school_id AND e.publication_id=p.id
                 AND e.event_type='withdrawn'
            )
       );

    INSERT INTO public.timetable_publication_alerts(
      school_id,alert_type,dedupe_key,title,message,
      timetable_version_id,publication_id,alert_date
    )
    SELECT p.school_id,'timetable_applied',
      'timetable-applied:'||p.id::TEXT,
      'New timetable is now active',
      format('Timetable "%s" became active on %s. Check the updated weekly timetable for your class or section.',
        v.name,to_char(p.effective_from,'DD Mon YYYY')),
      v.id,p.id,p.effective_from
    FROM public.timetable_publications p
    JOIN public.timetable_versions v
      ON v.id=p.timetable_version_id AND v.school_id=p.school_id
     AND v.academic_year_id=p.academic_year_id
    WHERE p.school_id=v_school.id
      AND p.effective_from<=v_today AND p.effective_from>=v_today-7
      AND (p.effective_until_exclusive IS NULL OR p.effective_until_exclusive>v_today)
      AND NOT EXISTS (
        SELECT 1 FROM public.timetable_publication_lifecycle_events e
         WHERE e.school_id=p.school_id AND e.publication_id=p.id
           AND e.event_type='withdrawn'
      )
    ON CONFLICT(school_id,dedupe_key) DO NOTHING;
    GET DIAGNOSTICS v_rows=ROW_COUNT;
    v_count:=v_count+v_rows;
  END LOOP;
  RETURN v_count;
END;
$v206_applied$;

ALTER FUNCTION public.refresh_timetable_applied_alerts() OWNER TO school_owner;
ALTER FUNCTION public.refresh_timetable_applied_alerts() SECURITY DEFINER;
ALTER FUNCTION public.refresh_timetable_applied_alerts() SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.refresh_timetable_applied_alerts()
  FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE OR REPLACE FUNCTION public.timetable_publication_alert_is_for_principal(
  p_actor_principal_id BIGINT,p_school_id BIGINT,p_alert_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE plpgsql
STABLE
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v206_audience$
DECLARE
  v_alert public.timetable_publication_alerts%ROWTYPE;
  v_academic_year_id BIGINT;
  v_timetable_version_id BIGINT;
  v_effective_from DATE;
  v_snapshot JSONB;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0 OR p_alert_id IS NULL OR p_alert_id<=0 THEN
    RETURN FALSE;
  END IF;

  SELECT a.* INTO v_alert
    FROM public.timetable_publication_alerts a
   WHERE a.id=p_alert_id AND a.school_id=p_school_id;
  IF NOT FOUND THEN RETURN FALSE; END IF;

  -- School Admins retain the operational oversight feed. Other staff and
  -- linked parents receive only alerts for timetables affecting them.
  IF EXISTS (
    SELECT 1
      FROM public.auth_principals ap
      JOIN public.users u ON u.principal_id=ap.id
      JOIN public.principal_roles pr ON pr.principal_id=ap.id AND pr.revoked_at IS NULL
      JOIN public.roles r ON r.id=pr.role_id
     WHERE ap.id=p_actor_principal_id AND ap.principal_type='staff' AND ap.status='active'
       AND u.school_id=p_school_id AND u.status='active'
       AND r.school_id=p_school_id AND r.principal_type='staff'
       AND r.scope_type='school' AND r.role_key='school_admin' AND r.is_system
  ) THEN
    RETURN TRUE;
  END IF;

  IF v_alert.schedule_id IS NOT NULL THEN
    SELECT s.academic_year_id,s.timetable_version_id,s.effective_from
      INTO v_academic_year_id,v_timetable_version_id,v_effective_from
      FROM public.timetable_publication_schedules s
     WHERE s.id=v_alert.schedule_id AND s.school_id=p_school_id;
    IF NOT FOUND THEN RETURN FALSE; END IF;

    IF EXISTS (
      SELECT 1
        FROM public.timetable_entries e
        JOIN public.auth_principals ap
          ON ap.id=e.teacher_principal_id AND ap.principal_type='staff' AND ap.status='active'
        JOIN public.users u ON u.principal_id=ap.id AND u.school_id=e.school_id AND u.status='active'
       WHERE e.school_id=p_school_id AND e.academic_year_id=v_academic_year_id
         AND e.timetable_version_id=v_timetable_version_id
         AND e.teacher_principal_id=p_actor_principal_id
    ) THEN
      RETURN TRUE;
    END IF;

    IF EXISTS (
      SELECT 1
        FROM public.timetable_entries e
        JOIN public.student_enrollments se
          ON se.school_id=e.school_id AND se.academic_year_id=e.academic_year_id
         AND se.section_id=e.section_id AND se.status='active'
         AND se.enrolled_at<=v_effective_from
         AND (se.ended_at IS NULL OR se.ended_at>=v_effective_from)
        JOIN public.students st
          ON st.id=se.student_id AND st.school_id=se.school_id AND st.status='active'
        JOIN public.student_guardians sg
          ON sg.student_id=st.id AND sg.school_id=st.school_id AND sg.revoked_at IS NULL
        JOIN public.guardians g
          ON g.id=sg.guardian_id AND g.school_id=sg.school_id AND g.status='active'
        JOIN public.parent_guardian_links pgl
          ON pgl.guardian_id=g.id AND pgl.school_id=g.school_id AND pgl.revoked_at IS NULL
        JOIN public.auth_principals ap
          ON ap.id=pgl.principal_id AND ap.principal_type='parent' AND ap.status='active'
       WHERE e.school_id=p_school_id AND e.academic_year_id=v_academic_year_id
         AND e.timetable_version_id=v_timetable_version_id
         AND pgl.principal_id=p_actor_principal_id
    ) THEN
      RETURN TRUE;
    END IF;
    RETURN FALSE;
  END IF;

  IF v_alert.publication_id IS NOT NULL THEN
    SELECT p.academic_year_id,p.timetable_version_id,p.effective_from,s.content_snapshot
      INTO v_academic_year_id,v_timetable_version_id,v_effective_from,v_snapshot
      FROM public.timetable_publications p
      JOIN public.timetable_publication_content_snapshots s
        ON s.school_id=p.school_id AND s.publication_id=p.id
     WHERE p.id=v_alert.publication_id AND p.school_id=p_school_id;
    IF NOT FOUND THEN RETURN FALSE; END IF;

    IF EXISTS (
      SELECT 1
        FROM jsonb_array_elements(COALESCE(v_snapshot->'allocations','[]'::JSONB)) allocation(value)
        JOIN public.auth_principals ap
          ON ap.id=NULLIF(COALESCE(
            allocation.value->'teacher'->>'principal_id',
            allocation.value->'entry'->>'teacher_principal_id'
          ),'')::BIGINT
         AND ap.principal_type='staff' AND ap.status='active'
        JOIN public.users u ON u.principal_id=ap.id AND u.school_id=p_school_id AND u.status='active'
       WHERE ap.id=p_actor_principal_id
    ) THEN
      RETURN TRUE;
    END IF;

    IF EXISTS (
      SELECT 1
        FROM jsonb_array_elements(COALESCE(v_snapshot->'allocations','[]'::JSONB)) allocation(value)
        JOIN public.student_enrollments se
          ON se.school_id=p_school_id
         AND se.academic_year_id=v_academic_year_id
         AND se.section_id=NULLIF(allocation.value->'entry'->>'section_id','')::BIGINT
         AND se.status='active'
         AND se.enrolled_at<=v_effective_from
         AND (se.ended_at IS NULL OR se.ended_at>=v_effective_from)
        JOIN public.students st
          ON st.id=se.student_id AND st.school_id=se.school_id AND st.status='active'
        JOIN public.student_guardians sg
          ON sg.student_id=st.id AND sg.school_id=st.school_id AND sg.revoked_at IS NULL
        JOIN public.guardians g
          ON g.id=sg.guardian_id AND g.school_id=sg.school_id AND g.status='active'
        JOIN public.parent_guardian_links pgl
          ON pgl.guardian_id=g.id AND pgl.school_id=g.school_id AND pgl.revoked_at IS NULL
        JOIN public.auth_principals ap
          ON ap.id=pgl.principal_id AND ap.principal_type='parent' AND ap.status='active'
       WHERE pgl.principal_id=p_actor_principal_id
    ) THEN
      RETURN TRUE;
    END IF;
  END IF;

  RETURN FALSE;
END;
$v206_audience$;

ALTER FUNCTION public.timetable_publication_alert_is_for_principal(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.timetable_publication_alert_is_for_principal(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.timetable_publication_alert_is_for_principal(BIGINT,BIGINT,BIGINT)
  SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.timetable_publication_alert_is_for_principal(BIGINT,BIGINT,BIGINT)
  FROM PUBLIC,school_runtime,school_timetable_publisher;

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
  v_count:=v_count+public.refresh_timetable_applied_alerts();
  RETURN v_count;
END;
$v156_refresh$;CREATE OR REPLACE FUNCTION public.list_timetable_publication_alerts(
  p_actor_principal_id BIGINT,p_school_id BIGINT
)
RETURNS SETOF public.timetable_publication_alerts
LANGUAGE plpgsql
STABLE
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v206_list$
DECLARE
  v_today DATE;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0 THEN
    RAISE EXCEPTION 'invalid timetable publication alert list input' USING ERRCODE='23514';
  END IF;
  IF NOT EXISTS (
    SELECT 1
      FROM public.auth_principals ap
     WHERE ap.id=p_actor_principal_id AND ap.status='active'
       AND (
         (ap.principal_type='staff' AND EXISTS (
           SELECT 1 FROM public.users u
            WHERE u.principal_id=ap.id AND u.school_id=p_school_id AND u.status='active'
         ))
         OR
         (ap.principal_type='parent' AND EXISTS (
           SELECT 1
             FROM public.parent_guardian_links pgl
             JOIN public.guardians g ON g.id=pgl.guardian_id AND g.school_id=pgl.school_id
             JOIN public.student_guardians sg ON sg.guardian_id=g.id AND sg.school_id=g.school_id
             JOIN public.students st ON st.id=sg.student_id AND st.school_id=sg.school_id
            WHERE pgl.principal_id=ap.id AND pgl.school_id=p_school_id
              AND pgl.revoked_at IS NULL AND g.status='active'
              AND sg.revoked_at IS NULL AND st.status='active'
         ))
       )
  ) THEN
    RAISE EXCEPTION 'timetable publication alert actor is not an active school staff or linked parent principal'
      USING ERRCODE='42501';
  END IF;

  SELECT (statement_timestamp() AT TIME ZONE s.timezone)::DATE
    INTO v_today
    FROM public.schools s
   WHERE s.id=p_school_id AND s.status='active';
  IF NOT FOUND THEN
    RAISE EXCEPTION 'timetable publication alert school is not active' USING ERRCODE='42501';
  END IF;

  RETURN QUERY
    SELECT a.id,a.school_id,a.alert_type,a.dedupe_key,a.title,a.message,
           a.timetable_version_id,a.schedule_id,a.publication_id,a.alert_date,a.created_at,
           CASE WHEN a.alert_type='auto_publish_upcoming' THEN NULL
                ELSE recipient_state.acknowledged_at END
      FROM public.timetable_publication_alerts a
      LEFT JOIN public.timetable_publication_alert_recipient_states recipient_state
        ON recipient_state.alert_id=a.id
       AND recipient_state.principal_id=p_actor_principal_id
     WHERE a.school_id=p_school_id
       AND (
         (a.alert_type='auto_publish_upcoming' AND EXISTS (
           SELECT 1
             FROM public.timetable_publication_schedules s
             JOIN public.timetable_versions v
               ON v.id=s.timetable_version_id AND v.school_id=s.school_id
              AND v.academic_year_id=s.academic_year_id
            WHERE s.id=a.schedule_id AND s.school_id=p_school_id
              AND s.status='scheduled' AND v.auto_publish
              AND s.effective_from>v_today AND s.effective_from<=v_today+7
         ))
         OR
         (a.alert_type='auto_publish_failed' AND EXISTS (
           SELECT 1 FROM public.timetable_publication_schedules s
            WHERE s.id=a.schedule_id AND s.school_id=p_school_id AND s.status='failed'
         ))
         OR
         (a.alert_type='timetable_expiring' AND EXISTS (
           SELECT 1
             FROM public.timetable_publications p
             JOIN public.timetable_versions v
               ON v.id=p.timetable_version_id AND v.school_id=p.school_id
              AND v.academic_year_id=p.academic_year_id
            WHERE p.id=a.publication_id AND p.school_id=p_school_id
              AND p.effective_from<=v_today
              AND (p.effective_until_exclusive IS NULL OR p.effective_until_exclusive>v_today)
              AND v.end_date>v_today AND v.end_date<=v_today+7
              AND NOT EXISTS (
                SELECT 1 FROM public.timetable_publication_lifecycle_events e
                 WHERE e.school_id=p.school_id AND e.publication_id=p.id AND e.event_type='withdrawn'
              )
         ))
         OR
         (a.alert_type='timetable_applied' AND EXISTS (
           SELECT 1 FROM public.timetable_publications p
            WHERE p.id=a.publication_id AND p.school_id=p_school_id
              AND p.effective_from<=v_today AND p.effective_from>=v_today-7
              AND (p.effective_until_exclusive IS NULL OR p.effective_until_exclusive>v_today)
              AND NOT EXISTS (
                SELECT 1 FROM public.timetable_publication_lifecycle_events e
                 WHERE e.school_id=p.school_id AND e.publication_id=p.id AND e.event_type='withdrawn'
              )
         ))
       )
       AND (a.alert_type='auto_publish_upcoming' OR recipient_state.acknowledged_at IS NULL)
       AND public.timetable_publication_alert_is_for_principal(p_actor_principal_id,p_school_id,a.id)
     ORDER BY a.created_at DESC,a.id DESC
     LIMIT 100;
END;
$v206_list$;

ALTER FUNCTION public.list_timetable_publication_alerts(BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.list_timetable_publication_alerts(BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.list_timetable_publication_alerts(BIGINT,BIGINT) SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.list_timetable_publication_alerts(BIGINT,BIGINT)
  FROM PUBLIC,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.list_timetable_publication_alerts(BIGINT,BIGINT) TO school_runtime;

CREATE OR REPLACE FUNCTION public.acknowledge_timetable_publication_alert(
  p_actor_principal_id BIGINT,p_school_id BIGINT,p_alert_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v206_ack$
DECLARE
  v_alert_type TEXT;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0 OR p_alert_id IS NULL OR p_alert_id<=0 THEN
    RAISE EXCEPTION 'invalid timetable publication alert acknowledgement input'
      USING ERRCODE='23514';
  END IF;
  IF NOT EXISTS (
    SELECT 1
      FROM public.auth_principals ap
     WHERE ap.id=p_actor_principal_id AND ap.status='active'
       AND (
         (ap.principal_type='staff' AND EXISTS (
           SELECT 1 FROM public.users u
            WHERE u.principal_id=ap.id AND u.school_id=p_school_id AND u.status='active'
         ))
         OR
         (ap.principal_type='parent' AND EXISTS (
           SELECT 1
             FROM public.parent_guardian_links pgl
             JOIN public.guardians g ON g.id=pgl.guardian_id AND g.school_id=pgl.school_id
             JOIN public.student_guardians sg ON sg.guardian_id=g.id AND sg.school_id=g.school_id
             JOIN public.students st ON st.id=sg.student_id AND st.school_id=sg.school_id
            WHERE pgl.principal_id=ap.id AND pgl.school_id=p_school_id
              AND pgl.revoked_at IS NULL AND g.status='active'
              AND sg.revoked_at IS NULL AND st.status='active'
         ))
       )
  ) THEN
    RAISE EXCEPTION 'timetable publication alert actor is not an active school staff or linked parent principal'
      USING ERRCODE='42501';
  END IF;

  SELECT a.alert_type INTO v_alert_type
    FROM public.timetable_publication_alerts a
   WHERE a.id=p_alert_id AND a.school_id=p_school_id
   FOR UPDATE;
  IF NOT FOUND THEN RETURN FALSE; END IF;

  -- Upcoming reminders remain visible for the entire seven-day window and
  -- cannot be dismissed by any one recipient.
  IF v_alert_type='auto_publish_upcoming' THEN
    RETURN FALSE;
  END IF;
  IF NOT public.timetable_publication_alert_is_for_principal(p_actor_principal_id,p_school_id,p_alert_id) THEN
    RAISE EXCEPTION 'timetable publication alert is not addressed to this principal'
      USING ERRCODE='42501';
  END IF;

  INSERT INTO public.timetable_publication_alert_recipient_states(
    alert_id,principal_id,acknowledged_at
  ) VALUES(p_alert_id,p_actor_principal_id,statement_timestamp())
  ON CONFLICT(alert_id,principal_id) DO UPDATE
    SET acknowledged_at=EXCLUDED.acknowledged_at;
  RETURN TRUE;
END;
$v206_ack$;

ALTER FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT)
  SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT)
  FROM PUBLIC,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT)
  TO school_runtime;

DO $v206_assert$
DECLARE
  v_list TEXT;
  v_ack TEXT;
  v_refresh TEXT;
BEGIN
  SELECT pg_catalog.pg_get_functiondef(
    'public.list_timetable_publication_alerts(bigint,bigint)'::regprocedure
  ) INTO v_list;
  SELECT pg_catalog.pg_get_functiondef(
    'public.acknowledge_timetable_publication_alert(bigint,bigint,bigint)'::regprocedure
  ) INTO v_ack;
  SELECT pg_catalog.pg_get_functiondef(
    'public.refresh_timetable_publication_alerts()'::regprocedure
  ) INTO v_refresh;

  IF position('timetable_publication_alert_is_for_principal' IN v_list)=0
     OR position('timetable_publication_alert_recipient_states' IN v_list)=0
     OR position('timetable_publication_alert_recipient_states' IN v_ack)=0
     OR position('refresh_timetable_applied_alerts' IN v_refresh)=0 THEN
    RAISE EXCEPTION 'V206 recipient scoping, per-recipient acknowledgement, or applied alert refresh is missing';
  END IF;
  IF pg_catalog.has_table_privilege('school_runtime',
       'public.timetable_publication_alert_recipient_states','SELECT')
     OR pg_catalog.has_table_privilege('school_runtime',
       'public.timetable_publication_alert_recipient_states','INSERT')
     OR pg_catalog.has_table_privilege('school_timetable_publisher',
       'public.timetable_publication_alert_recipient_states','SELECT')
     OR pg_catalog.has_table_privilege('school_timetable_publisher',
       'public.timetable_publication_alert_recipient_states','INSERT') THEN
    RAISE EXCEPTION 'V206 alert recipient state table must remain inaccessible to application roles';
  END IF;
  IF NOT pg_catalog.has_function_privilege('school_runtime',
       'public.list_timetable_publication_alerts(bigint,bigint)','EXECUTE')
     OR NOT pg_catalog.has_function_privilege('school_runtime',
       'public.acknowledge_timetable_publication_alert(bigint,bigint,bigint)','EXECUTE')
     OR pg_catalog.has_function_privilege('school_timetable_publisher',
       'public.list_timetable_publication_alerts(bigint,bigint)','EXECUTE')
     OR pg_catalog.has_function_privilege('school_timetable_publisher',
       'public.acknowledge_timetable_publication_alert(bigint,bigint,bigint)','EXECUTE')
     OR pg_catalog.has_function_privilege('school_runtime',
       'public.timetable_publication_alert_is_for_principal(bigint,bigint,bigint)','EXECUTE')
     OR pg_catalog.has_function_privilege('school_timetable_publisher',
       'public.timetable_publication_alert_is_for_principal(bigint,bigint,bigint)','EXECUTE') THEN
    RAISE EXCEPTION 'V206 alert function privilege boundary is invalid';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_constraint
     WHERE conrelid='public.timetable_publication_alerts'::regclass
       AND conname='timetable_publication_alerts_alert_type_check'
       AND pg_catalog.pg_get_constraintdef(oid) LIKE '%timetable_applied%'
  ) THEN
    RAISE EXCEPTION 'V206 applied timetable alert type is not enabled';
  END IF;
END;
$v206_assert$;

COMMIT;
