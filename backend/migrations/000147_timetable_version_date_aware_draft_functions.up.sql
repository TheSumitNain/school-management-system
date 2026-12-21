-- V147: replace legacy draft write entry points with date-aware contracts.
-- All overlap checks are serialized by the existing school schedule mutex.
DO $v147_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V147 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v147_owner_check$;

CREATE OR REPLACE FUNCTION public.create_timetable_version_draft(
  p_actor_principal_id BIGINT, p_school_id BIGINT, p_academic_year_id BIGINT,
  p_scope_type TEXT, p_section_id BIGINT, p_day_scope_type TEXT,
  p_weekday_mask SMALLINT, p_priority INTEGER, p_name TEXT,
  p_start_date DATE, p_end_date DATE, p_auto_publish BOOLEAN
)
RETURNS SETOF public.timetable_versions
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, public
AS $v147_create$
DECLARE
  v_item public.timetable_versions%ROWTYPE;
  v_overlap RECORD;
BEGIN
  IF p_start_date IS NULL OR p_end_date IS NULL OR p_end_date < p_start_date
     OR p_auto_publish IS NULL THEN
    RAISE EXCEPTION 'valid timetable Start Date and End Date are required; End Date cannot precede Start Date'
      USING ERRCODE='23514';
  END IF;
  IF p_auto_publish THEN
    SELECT v.id,v.name,GREATEST(v.start_date,p_start_date) AS overlap_start,
           LEAST(v.end_date,p_end_date) AS overlap_end
      INTO v_overlap
      FROM public.timetable_versions v
     WHERE v.school_id=p_school_id AND v.auto_publish
       AND v.start_date IS NOT NULL AND v.end_date IS NOT NULL
       AND v.start_date <= p_end_date AND v.end_date >= p_start_date
     ORDER BY v.start_date,v.id LIMIT 1;
    IF FOUND THEN
      RAISE EXCEPTION 'Auto-publish date range conflicts with timetable "%" (ID %); overlapping dates: % to %',
        v_overlap.name,v_overlap.id,v_overlap.overlap_start,v_overlap.overlap_end
        USING ERRCODE='23P01';
    END IF;
  END IF;

  SELECT * INTO v_item FROM public.create_timetable_version_draft(
    p_actor_principal_id,p_school_id,p_academic_year_id,p_scope_type,p_section_id,
    p_day_scope_type,p_weekday_mask,p_priority,p_name
  );
  UPDATE public.timetable_versions
     SET start_date=p_start_date,end_date=p_end_date,auto_publish=p_auto_publish
   WHERE id=v_item.id AND school_id=p_school_id
  RETURNING * INTO v_item;
  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES(p_actor_principal_id,p_school_id,'school.timetable.version.validity_configured',
         'timetable_version',v_item.id::TEXT,'success',
         jsonb_build_object('start_date',v_item.start_date,'end_date',v_item.end_date,
                            'auto_publish',v_item.auto_publish));
  RETURN NEXT v_item;
END;
$v147_create$;

CREATE OR REPLACE FUNCTION public.update_timetable_version_draft(
  p_actor_principal_id BIGINT, p_school_id BIGINT, p_academic_year_id BIGINT,
  p_timetable_version_id BIGINT, p_scope_type TEXT, p_section_id BIGINT,
  p_day_scope_type TEXT, p_weekday_mask SMALLINT, p_priority INTEGER, p_name TEXT,
  p_start_date DATE, p_end_date DATE, p_auto_publish BOOLEAN
)
RETURNS SETOF public.timetable_versions
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, public
AS $v147_update$
DECLARE
  v_item public.timetable_versions%ROWTYPE;
  v_overlap RECORD;
BEGIN
  IF p_start_date IS NULL OR p_end_date IS NULL OR p_end_date < p_start_date
     OR p_auto_publish IS NULL THEN
    RAISE EXCEPTION 'valid timetable Start Date and End Date are required; End Date cannot precede Start Date'
      USING ERRCODE='23514';
  END IF;
  IF p_auto_publish THEN
    SELECT v.id,v.name,GREATEST(v.start_date,p_start_date) AS overlap_start,
           LEAST(v.end_date,p_end_date) AS overlap_end
      INTO v_overlap
      FROM public.timetable_versions v
     WHERE v.school_id=p_school_id AND v.id<>p_timetable_version_id AND v.auto_publish
       AND v.start_date IS NOT NULL AND v.end_date IS NOT NULL
       AND v.start_date <= p_end_date AND v.end_date >= p_start_date
     ORDER BY v.start_date,v.id LIMIT 1;
    IF FOUND THEN
      RAISE EXCEPTION 'Auto-publish date range conflicts with timetable "%" (ID %); overlapping dates: % to %',
        v_overlap.name,v_overlap.id,v_overlap.overlap_start,v_overlap.overlap_end
        USING ERRCODE='23P01';
    END IF;
  END IF;

  SELECT * INTO v_item FROM public.update_timetable_version_draft(
    p_actor_principal_id,p_school_id,p_academic_year_id,p_timetable_version_id,
    p_scope_type,p_section_id,p_day_scope_type,p_weekday_mask,p_priority,p_name
  );
  UPDATE public.timetable_versions
     SET start_date=p_start_date,end_date=p_end_date,auto_publish=p_auto_publish
   WHERE id=p_timetable_version_id AND school_id=p_school_id
  RETURNING * INTO v_item;
  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES(p_actor_principal_id,p_school_id,'school.timetable.version.validity_updated',
         'timetable_version',v_item.id::TEXT,'success',
         jsonb_build_object('start_date',v_item.start_date,'end_date',v_item.end_date,
                            'auto_publish',v_item.auto_publish));
  RETURN NEXT v_item;
END;
$v147_update$;

ALTER FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT,DATE,DATE,BOOLEAN) OWNER TO school_owner;
ALTER FUNCTION public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT,DATE,DATE,BOOLEAN) OWNER TO school_owner;
ALTER FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT,DATE,DATE,BOOLEAN) SECURITY DEFINER;
ALTER FUNCTION public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT,DATE,DATE,BOOLEAN) SECURITY DEFINER;
ALTER FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT,DATE,DATE,BOOLEAN) SET search_path=pg_catalog, public;
ALTER FUNCTION public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT,DATE,DATE,BOOLEAN) SET search_path=pg_catalog, public;
REVOKE ALL ON FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT,DATE,DATE,BOOLEAN) FROM PUBLIC;
REVOKE ALL ON FUNCTION public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT,DATE,DATE,BOOLEAN) FROM PUBLIC;

DO $v147_grants$
BEGIN
  IF EXISTS(SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
    GRANT EXECUTE ON FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT,DATE,DATE,BOOLEAN) TO school_runtime;
    GRANT EXECUTE ON FUNCTION public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT,DATE,DATE,BOOLEAN) TO school_runtime;
    REVOKE EXECUTE ON FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) FROM school_runtime;
    REVOKE EXECUTE ON FUNCTION public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) FROM school_runtime;
  END IF;
END;
$v147_grants$;

COMMENT ON FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT,DATE,DATE,BOOLEAN) IS
'Creates a draft with required inclusive validity dates and optional Auto-publish. Rejects school-wide overlapping Auto-publish windows under the school schedule mutex.';
COMMENT ON FUNCTION public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT,DATE,DATE,BOOLEAN) IS
'Updates draft metadata and required inclusive validity dates. Rejects school-wide overlapping Auto-publish windows under the school schedule mutex.';
