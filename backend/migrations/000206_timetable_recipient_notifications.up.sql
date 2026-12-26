-- V206: durable recipient-scoped timetable notices for teachers and authenticated Parents.
DO $v206_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V206 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regclass('public.timetable_publication_content_snapshots') IS NULL
     OR to_regclass('public.timetable_publication_schedules') IS NULL
     OR to_regclass('public.parent_guardian_links') IS NULL THEN
    RAISE EXCEPTION 'V206 requires V12, timetable schedules, and V172 publication snapshots';
  END IF;
END;
$v206_owner_check$;

CREATE TABLE public.timetable_recipient_notifications (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  school_id BIGINT NOT NULL REFERENCES public.schools(id) ON DELETE RESTRICT,
  recipient_principal_id BIGINT NOT NULL REFERENCES public.auth_principals(id) ON DELETE RESTRICT,
  recipient_type TEXT NOT NULL CHECK (recipient_type IN ('staff','parent')),
  notification_type TEXT NOT NULL CHECK (notification_type IN ('auto_publish_upcoming','timetable_applied')),
  dedupe_key TEXT NOT NULL CHECK (length(btrim(dedupe_key)) BETWEEN 1 AND 220),
  timetable_version_id BIGINT NOT NULL REFERENCES public.timetable_versions(id) ON DELETE RESTRICT,
  schedule_id BIGINT REFERENCES public.timetable_publication_schedules(id) ON DELETE RESTRICT,
  publication_id BIGINT REFERENCES public.timetable_publications(id) ON DELETE RESTRICT,
  effective_date DATE NOT NULL,
  title TEXT NOT NULL CHECK (length(btrim(title)) BETWEEN 1 AND 180),
  message TEXT NOT NULL CHECK (length(btrim(message)) BETWEEN 1 AND 2000),
  created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  read_at TIMESTAMPTZ,
  CONSTRAINT uq_timetable_recipient_notification_dedupe
    UNIQUE(school_id,recipient_principal_id,dedupe_key),
  CONSTRAINT ck_timetable_recipient_notification_episode CHECK (
    (notification_type='auto_publish_upcoming' AND schedule_id IS NOT NULL AND publication_id IS NULL)
    OR
    (notification_type='timetable_applied' AND publication_id IS NOT NULL AND schedule_id IS NULL)
  )
);
CREATE INDEX ix_timetable_recipient_notifications_inbox
 ON public.timetable_recipient_notifications(school_id,recipient_principal_id,created_at DESC,id DESC)
 WHERE read_at IS NULL;
CREATE INDEX ix_timetable_recipient_notifications_history
 ON public.timetable_recipient_notifications(school_id,recipient_principal_id,created_at DESC,id DESC);

CREATE OR REPLACE FUNCTION public.guard_timetable_recipient_notification()
RETURNS TRIGGER LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public
AS $v206_guard$
BEGIN
 IF TG_OP='DELETE' THEN
   RAISE EXCEPTION 'timetable recipient notification history cannot be deleted' USING ERRCODE='55000';
 END IF;
 IF TG_OP='UPDATE' THEN
   IF NEW.id IS DISTINCT FROM OLD.id OR NEW.school_id IS DISTINCT FROM OLD.school_id
      OR NEW.recipient_principal_id IS DISTINCT FROM OLD.recipient_principal_id
      OR NEW.recipient_type IS DISTINCT FROM OLD.recipient_type
      OR NEW.notification_type IS DISTINCT FROM OLD.notification_type
      OR NEW.dedupe_key IS DISTINCT FROM OLD.dedupe_key
      OR NEW.timetable_version_id IS DISTINCT FROM OLD.timetable_version_id
      OR NEW.schedule_id IS DISTINCT FROM OLD.schedule_id
      OR NEW.publication_id IS DISTINCT FROM OLD.publication_id
      OR NEW.effective_date IS DISTINCT FROM OLD.effective_date
      OR NEW.title IS DISTINCT FROM OLD.title OR NEW.message IS DISTINCT FROM OLD.message
      OR NEW.created_at IS DISTINCT FROM OLD.created_at THEN
     RAISE EXCEPTION 'timetable recipient notification content is immutable' USING ERRCODE='55000';
   END IF;
   IF OLD.read_at IS NOT NULL AND NEW.read_at IS DISTINCT FROM OLD.read_at THEN
     RAISE EXCEPTION 'notification acknowledgement is monotonic' USING ERRCODE='55000';
   END IF;
   IF OLD.notification_type='auto_publish_upcoming' AND OLD.read_at IS NULL AND NEW.read_at IS NOT NULL THEN
     RAISE EXCEPTION 'upcoming timetable reminders cannot be acknowledged before their due date' USING ERRCODE='55000';
   END IF;
 END IF;
 RETURN NEW;
END;
$v206_guard$;
ALTER FUNCTION public.guard_timetable_recipient_notification() OWNER TO school_owner;
REVOKE ALL ON FUNCTION public.guard_timetable_recipient_notification() FROM PUBLIC,school_runtime,school_timetable_publisher;
CREATE TRIGGER trg_guard_timetable_recipient_notification
 BEFORE UPDATE ON public.timetable_recipient_notifications
 FOR EACH ROW EXECUTE FUNCTION public.guard_timetable_recipient_notification();

CREATE OR REPLACE FUNCTION public.refresh_timetable_recipient_notifications()
RETURNS INTEGER LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public
AS $v206_refresh$
DECLARE
 s RECORD;
 v_today DATE;
 v_inserted INTEGER:=0;
 v_rows INTEGER;
BEGIN
 FOR s IN SELECT id,timezone FROM public.schools WHERE status='active' ORDER BY id LOOP
   IF s.timezone IS NULL OR NOT EXISTS(SELECT 1 FROM pg_catalog.pg_timezone_names z WHERE z.name=s.timezone) THEN
     CONTINUE;
   END IF;
   v_today:=(statement_timestamp() AT TIME ZONE s.timezone)::DATE;

   -- A pending reminder is retained with its original ID throughout the full
   -- seven-day window and is removed only when it is no longer upcoming.
   DELETE FROM public.timetable_recipient_notifications n
    WHERE n.school_id=s.id AND n.notification_type='auto_publish_upcoming'
      AND NOT EXISTS (
        SELECT 1 FROM public.timetable_publication_schedules ps
        JOIN public.timetable_versions tv ON tv.id=ps.timetable_version_id
          AND tv.school_id=ps.school_id AND tv.academic_year_id=ps.academic_year_id
        WHERE ps.id=n.schedule_id AND ps.school_id=n.school_id
          AND ps.status='scheduled' AND tv.auto_publish
          AND ps.effective_from>v_today AND ps.effective_from<=v_today+7
      );

   WITH eligible AS (
     SELECT DISTINCT ps.id schedule_id,ps.school_id,ps.academic_year_id,ps.timetable_version_id,
       ps.effective_from,ap.id recipient_id,'staff'::TEXT recipient_type
     FROM public.timetable_publication_schedules ps
     JOIN public.timetable_versions tv ON tv.id=ps.timetable_version_id
       AND tv.school_id=ps.school_id AND tv.academic_year_id=ps.academic_year_id
     JOIN public.timetable_entries te ON te.timetable_version_id=tv.id
       AND te.school_id=tv.school_id AND te.academic_year_id=tv.academic_year_id
     JOIN public.auth_principals ap ON ap.id=te.teacher_principal_id
       AND ap.principal_type='staff' AND ap.status='active'
     JOIN public.users u ON u.principal_id=ap.id AND u.school_id=ps.school_id AND u.status='active'
     WHERE ps.school_id=s.id AND ps.status='scheduled' AND tv.auto_publish
       AND ps.effective_from>v_today AND ps.effective_from<=v_today+7
     UNION
     SELECT DISTINCT ps.id,ps.school_id,ps.academic_year_id,ps.timetable_version_id,
       ps.effective_from,ap.id,'parent'::TEXT
     FROM public.timetable_publication_schedules ps
     JOIN public.timetable_versions tv ON tv.id=ps.timetable_version_id
       AND tv.school_id=ps.school_id AND tv.academic_year_id=ps.academic_year_id
     JOIN public.timetable_entries te ON te.timetable_version_id=tv.id
       AND te.school_id=tv.school_id AND te.academic_year_id=tv.academic_year_id
     JOIN public.student_enrollments se ON se.school_id=ps.school_id
       AND se.academic_year_id=ps.academic_year_id AND se.section_id=te.section_id AND se.status='active'
     JOIN public.students st ON st.id=se.student_id AND st.school_id=se.school_id AND st.status='active'
     JOIN public.student_guardians sg ON sg.student_id=st.id AND sg.school_id=st.school_id AND sg.revoked_at IS NULL
     JOIN public.guardians g ON g.id=sg.guardian_id AND g.school_id=sg.school_id
       AND g.status='active' AND g.parent_portal_enabled_at IS NOT NULL
     JOIN public.parent_guardian_links pgl ON pgl.guardian_id=g.id AND pgl.school_id=g.school_id
       AND pgl.revoked_at IS NULL
     JOIN public.auth_principals ap ON ap.id=pgl.principal_id
       AND ap.principal_type='parent' AND ap.status='active'
     WHERE ps.school_id=s.id AND ps.status='scheduled' AND tv.auto_publish
       AND ps.effective_from>v_today AND ps.effective_from<=v_today+7
   )
   INSERT INTO public.timetable_recipient_notifications(
     school_id,recipient_principal_id,recipient_type,notification_type,dedupe_key,
     timetable_version_id,schedule_id,effective_date,title,message
   )
   SELECT e.school_id,e.recipient_id,e.recipient_type,'auto_publish_upcoming',
     'schedule:'||e.schedule_id::TEXT,e.timetable_version_id,e.schedule_id,e.effective_from,
     'Upcoming timetable',
     format('Timetable "%s" is scheduled to take effect on %s.',
       tv.name,to_char(e.effective_from,'DD Mon YYYY'))
   FROM eligible e JOIN public.timetable_versions tv ON tv.id=e.timetable_version_id
   ON CONFLICT(school_id,recipient_principal_id,dedupe_key) DO NOTHING;
   GET DIAGNOSTICS v_rows=ROW_COUNT;
   v_inserted:=v_inserted+v_rows;

   -- Applied notices are sourced from the immutable snapshot for that exact
   -- publication episode, never from the mutable same-record timetable rows.
   WITH current_publications AS (
     SELECT DISTINCT ON (l.school_id,l.publication_id)
       l.school_id,p.academic_year_id,p.timetable_version_id,p.id publication_id,
       l.effective_from,snap.content_snapshot
     FROM public.timetable_publication_school_lineage l
     JOIN public.timetable_publications p ON p.id=l.publication_id AND p.school_id=l.school_id
     JOIN public.timetable_publication_content_snapshots snap ON snap.publication_id=p.id
       AND snap.school_id=p.school_id AND snap.academic_year_id=p.academic_year_id
       AND snap.timetable_version_id=p.timetable_version_id
     WHERE l.school_id=s.id AND l.effective_from<=v_today
     ORDER BY l.school_id,l.publication_id,l.effective_from DESC
   ), recipients AS (
     SELECT DISTINCT cp.school_id,cp.academic_year_id,cp.timetable_version_id,
       cp.publication_id,cp.effective_from,cp.content_snapshot->'version'->>'name' snapshot_name,
       (a->'entry'->>'teacher_principal_id')::BIGINT recipient_id,'staff'::TEXT recipient_type
     FROM current_publications cp
     CROSS JOIN LATERAL jsonb_array_elements(cp.content_snapshot->'allocations') a
     JOIN public.auth_principals ap ON ap.id=(a->'entry'->>'teacher_principal_id')::BIGINT
       AND ap.principal_type='staff' AND ap.status='active'
     JOIN public.users u ON u.principal_id=ap.id AND u.school_id=cp.school_id AND u.status='active'
     UNION
     SELECT DISTINCT cp.school_id,cp.academic_year_id,cp.timetable_version_id,
       cp.publication_id,cp.effective_from,cp.content_snapshot->'version'->>'name',pgl.principal_id,'parent'::TEXT
     FROM current_publications cp
     CROSS JOIN LATERAL jsonb_array_elements(cp.content_snapshot->'allocations') a
     JOIN public.student_enrollments se ON se.school_id=cp.school_id
       AND se.academic_year_id=cp.academic_year_id
       AND se.section_id=(a->'entry'->>'section_id')::BIGINT AND se.status='active'
     JOIN public.students st ON st.id=se.student_id AND st.school_id=se.school_id AND st.status='active'
     JOIN public.student_guardians sg ON sg.student_id=st.id AND sg.school_id=st.school_id AND sg.revoked_at IS NULL
     JOIN public.guardians g ON g.id=sg.guardian_id AND g.school_id=sg.school_id
       AND g.status='active' AND g.parent_portal_enabled_at IS NOT NULL
     JOIN public.parent_guardian_links pgl ON pgl.guardian_id=g.id AND pgl.school_id=g.school_id
       AND pgl.revoked_at IS NULL
     JOIN public.auth_principals ap ON ap.id=pgl.principal_id
       AND ap.principal_type='parent' AND ap.status='active'
   )
   INSERT INTO public.timetable_recipient_notifications(
     school_id,recipient_principal_id,recipient_type,notification_type,dedupe_key,
     timetable_version_id,publication_id,effective_date,title,message
   )
   SELECT r.school_id,r.recipient_id,r.recipient_type,'timetable_applied',
     'publication:'||r.publication_id::TEXT,r.timetable_version_id,r.publication_id,r.effective_from,
     'Timetable updated',
     format('The timetable "%s" is now in effect from %s.',
       COALESCE(r.snapshot_name,tv.name),to_char(r.effective_from,'DD Mon YYYY'))
   FROM recipients r JOIN public.timetable_versions tv ON tv.id=r.timetable_version_id
   ON CONFLICT(school_id,recipient_principal_id,dedupe_key) DO NOTHING;
   GET DIAGNOSTICS v_rows=ROW_COUNT;
   v_inserted:=v_inserted+v_rows;
 END LOOP;
 RETURN v_inserted;
END;
$v206_refresh$;

CREATE OR REPLACE FUNCTION public.list_timetable_recipient_notifications(
 p_actor_principal_id BIGINT,p_school_id BIGINT,p_include_read BOOLEAN DEFAULT FALSE
) RETURNS SETOF public.timetable_recipient_notifications
LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path=pg_catalog,public
AS $v206_list$
DECLARE actor_type TEXT;
BEGIN
 SELECT principal_type INTO actor_type FROM public.auth_principals
  WHERE id=p_actor_principal_id AND status='active';
 IF NOT FOUND OR p_school_id IS NULL OR p_school_id<=0 THEN
   RAISE EXCEPTION 'invalid notification principal or school' USING ERRCODE='42501';
 END IF;
 IF actor_type='staff' THEN
   IF NOT EXISTS(SELECT 1 FROM public.users u JOIN public.schools s ON s.id=u.school_id
      WHERE u.principal_id=p_actor_principal_id AND u.school_id=p_school_id
        AND u.status='active' AND s.status='active') THEN
     RAISE EXCEPTION 'staff principal is not active in selected school' USING ERRCODE='42501';
   END IF;
 ELSIF actor_type='parent' THEN
   IF NOT EXISTS(
     SELECT 1 FROM public.parent_guardian_links pgl
     JOIN public.guardians g ON g.id=pgl.guardian_id AND g.school_id=pgl.school_id
     JOIN public.student_guardians sg ON sg.guardian_id=g.id AND sg.school_id=g.school_id AND sg.revoked_at IS NULL
     JOIN public.students st ON st.id=sg.student_id AND st.school_id=sg.school_id AND st.status='active'
     JOIN public.student_enrollments se ON se.student_id=st.id AND se.school_id=st.school_id
       AND se.status='active'
     JOIN public.schools s ON s.id=pgl.school_id AND s.status='active'
     WHERE pgl.principal_id=p_actor_principal_id AND pgl.school_id=p_school_id
       AND pgl.revoked_at IS NULL AND g.status='active' AND g.parent_portal_enabled_at IS NOT NULL
   ) THEN RAISE EXCEPTION 'Parent principal is not actively linked to selected school' USING ERRCODE='42501'; END IF;
 ELSE
   RAISE EXCEPTION 'principal type cannot access timetable notifications' USING ERRCODE='42501';
 END IF;
 RETURN QUERY SELECT n.* FROM public.timetable_recipient_notifications n
  WHERE n.school_id=p_school_id AND n.recipient_principal_id=p_actor_principal_id
    AND n.recipient_type=actor_type AND (p_include_read OR n.read_at IS NULL)
    AND (actor_type<>'parent' OR EXISTS(
      SELECT 1 FROM public.parent_guardian_links pgl
      JOIN public.guardians g ON g.id=pgl.guardian_id AND g.school_id=pgl.school_id
      JOIN public.student_guardians sg ON sg.guardian_id=g.id AND sg.school_id=g.school_id AND sg.revoked_at IS NULL
      JOIN public.students st ON st.id=sg.student_id AND st.school_id=sg.school_id AND st.status='active'
      JOIN public.student_enrollments se ON se.student_id=st.id AND se.school_id=st.school_id AND se.status='active'
      WHERE pgl.principal_id=p_actor_principal_id AND pgl.school_id=n.school_id
        AND pgl.revoked_at IS NULL AND g.status='active' AND g.parent_portal_enabled_at IS NOT NULL
    ))
  ORDER BY n.created_at DESC,n.id DESC LIMIT 100;
END;
$v206_list$;

CREATE OR REPLACE FUNCTION public.acknowledge_timetable_recipient_notification(
 p_actor_principal_id BIGINT,p_school_id BIGINT,p_notification_id BIGINT
) RETURNS BOOLEAN LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public
AS $v206_ack$
DECLARE n public.timetable_recipient_notifications%ROWTYPE; actor_type TEXT; changed INTEGER;
BEGIN
 SELECT principal_type INTO actor_type FROM public.auth_principals
  WHERE id=p_actor_principal_id AND status='active';
 IF NOT FOUND THEN RAISE EXCEPTION 'inactive notification principal' USING ERRCODE='42501'; END IF;
 SELECT * INTO n FROM public.timetable_recipient_notifications
  WHERE id=p_notification_id AND school_id=p_school_id AND recipient_principal_id=p_actor_principal_id
    AND recipient_type=actor_type FOR UPDATE;
 IF NOT FOUND THEN RETURN FALSE; END IF;
 IF actor_type='staff' THEN
   IF NOT EXISTS(SELECT 1 FROM public.users u JOIN public.schools s ON s.id=u.school_id
      WHERE u.principal_id=p_actor_principal_id AND u.school_id=p_school_id AND u.status='active' AND s.status='active') THEN
     RAISE EXCEPTION 'staff principal is not active in selected school' USING ERRCODE='42501';
   END IF;
 ELSIF actor_type='parent' THEN
   IF NOT EXISTS(
     SELECT 1 FROM public.parent_guardian_links pgl
     JOIN public.guardians g ON g.id=pgl.guardian_id AND g.school_id=pgl.school_id
     JOIN public.student_guardians sg ON sg.guardian_id=g.id AND sg.school_id=g.school_id AND sg.revoked_at IS NULL
     JOIN public.students st ON st.id=sg.student_id AND st.school_id=sg.school_id AND st.status='active'
     JOIN public.student_enrollments se ON se.student_id=st.id AND se.school_id=st.school_id AND se.status='active'
     WHERE pgl.principal_id=p_actor_principal_id AND pgl.school_id=p_school_id AND pgl.revoked_at IS NULL
       AND g.status='active' AND g.parent_portal_enabled_at IS NOT NULL
   ) THEN RAISE EXCEPTION 'Parent principal is not actively linked to selected school' USING ERRCODE='42501'; END IF;
 ELSE RAISE EXCEPTION 'principal type cannot acknowledge timetable notifications' USING ERRCODE='42501';
 END IF;
 IF n.notification_type='auto_publish_upcoming' THEN RETURN FALSE; END IF;
 UPDATE public.timetable_recipient_notifications SET read_at=COALESCE(read_at,statement_timestamp())
  WHERE id=n.id AND school_id=p_school_id AND recipient_principal_id=p_actor_principal_id AND read_at IS NULL;
 GET DIAGNOSTICS changed=ROW_COUNT;
 RETURN changed=1;
END;
$v206_ack$;

ALTER FUNCTION public.refresh_timetable_recipient_notifications() OWNER TO school_owner;
ALTER FUNCTION public.refresh_timetable_recipient_notifications() SECURITY DEFINER;
ALTER FUNCTION public.refresh_timetable_recipient_notifications() SET search_path=pg_catalog,public;
ALTER FUNCTION public.list_timetable_recipient_notifications(BIGINT,BIGINT,BOOLEAN) OWNER TO school_owner;
ALTER FUNCTION public.list_timetable_recipient_notifications(BIGINT,BIGINT,BOOLEAN) SECURITY DEFINER;
ALTER FUNCTION public.list_timetable_recipient_notifications(BIGINT,BIGINT,BOOLEAN) SET search_path=pg_catalog,public;
ALTER FUNCTION public.acknowledge_timetable_recipient_notification(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.acknowledge_timetable_recipient_notification(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.acknowledge_timetable_recipient_notification(BIGINT,BIGINT,BIGINT) SET search_path=pg_catalog,public;

REVOKE ALL ON TABLE public.timetable_recipient_notifications FROM PUBLIC,school_runtime,school_timetable_publisher;
REVOKE ALL ON FUNCTION public.guard_timetable_recipient_notification() FROM PUBLIC,school_runtime,school_timetable_publisher;
REVOKE ALL ON FUNCTION public.refresh_timetable_recipient_notifications() FROM PUBLIC,school_timetable_publisher;
REVOKE ALL ON FUNCTION public.list_timetable_recipient_notifications(BIGINT,BIGINT,BOOLEAN) FROM PUBLIC,school_timetable_publisher;
REVOKE ALL ON FUNCTION public.acknowledge_timetable_recipient_notification(BIGINT,BIGINT,BIGINT) FROM PUBLIC,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.refresh_timetable_recipient_notifications() TO school_runtime;
GRANT EXECUTE ON FUNCTION public.list_timetable_recipient_notifications(BIGINT,BIGINT,BOOLEAN) TO school_runtime;
GRANT EXECUTE ON FUNCTION public.acknowledge_timetable_recipient_notification(BIGINT,BIGINT,BIGINT) TO school_runtime;

DO $v206_assert$
BEGIN
 IF has_table_privilege('school_runtime','public.timetable_recipient_notifications','SELECT')
    OR has_table_privilege('school_runtime','public.timetable_recipient_notifications','INSERT')
    OR has_table_privilege('school_runtime','public.timetable_recipient_notifications','UPDATE')
    OR has_table_privilege('school_runtime','public.timetable_recipient_notifications','DELETE')
    OR NOT has_function_privilege('school_runtime','public.refresh_timetable_recipient_notifications()','EXECUTE')
    OR NOT has_function_privilege('school_runtime','public.list_timetable_recipient_notifications(bigint,bigint,boolean)','EXECUTE')
    OR NOT has_function_privilege('school_runtime','public.acknowledge_timetable_recipient_notification(bigint,bigint,bigint)','EXECUTE')
    OR has_function_privilege('school_timetable_publisher','public.refresh_timetable_recipient_notifications()','EXECUTE') THEN
   RAISE EXCEPTION 'V206 timetable recipient notification privilege boundary is invalid';
 END IF;
END;
$v206_assert$;
