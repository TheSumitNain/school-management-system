-- V152: add a separate append-only, school-wide publication lineage.
-- The legacy publication FK remains untouched because it is academic-year scoped.
DO $v152_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V152 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v152_owner_check$;

-- Do not reinterpret ambiguous or expired legacy history. A single global
-- chronological chain is safe to backfill only when all published windows
-- are configured, valid, and non-overlapping.
DO $v152_preflight$
DECLARE
  v_bad_scope_ids BIGINT[];
  v_bad_window_ids BIGINT[];
  v_overlap RECORD;
BEGIN
  SELECT array_agg(p.id ORDER BY p.id)
    INTO v_bad_scope_ids
    FROM public.timetable_publications p
   WHERE p.scope_type <> 'school_default'
      OR p.section_id IS NOT NULL
      OR p.day_scope_type <> 'all_week'
      OR p.weekday_mask <> 127;
  IF v_bad_scope_ids IS NOT NULL THEN
    RAISE EXCEPTION 'V152 blocked: non-school-wide publication history requires review; publication IDs=%',v_bad_scope_ids
      USING ERRCODE='55000';
  END IF;

  SELECT array_agg(p.id ORDER BY p.id)
    INTO v_bad_window_ids
    FROM public.timetable_publications p
    JOIN public.timetable_versions v
      ON v.id=p.timetable_version_id
     AND v.school_id=p.school_id
     AND v.academic_year_id=p.academic_year_id
   WHERE v.start_date IS NULL OR v.end_date IS NULL
      OR p.effective_from < v.start_date
      OR p.effective_from > v.end_date;
  IF v_bad_window_ids IS NOT NULL THEN
    RAISE EXCEPTION 'V152 blocked: publication rows have missing or invalid configured date windows; publication IDs=%',v_bad_window_ids
      USING ERRCODE='55000';
  END IF;

  SELECT current_row.school_id,current_row.id AS publication_id,
         prior_row.id AS predecessor_publication_id,current_row.effective_from,
         prior_version.end_date AS predecessor_end_date
    INTO v_overlap
    FROM public.timetable_publications current_row
    JOIN public.timetable_versions current_version
      ON current_version.id=current_row.timetable_version_id
     AND current_version.school_id=current_row.school_id
     AND current_version.academic_year_id=current_row.academic_year_id
    JOIN public.timetable_publications prior_row
      ON prior_row.school_id=current_row.school_id
     AND (prior_row.effective_from,prior_row.id)<(current_row.effective_from,current_row.id)
    JOIN public.timetable_versions prior_version
      ON prior_version.id=prior_row.timetable_version_id
     AND prior_version.school_id=prior_row.school_id
     AND prior_version.academic_year_id=prior_row.academic_year_id
   WHERE prior_version.end_date >= current_row.effective_from
   ORDER BY current_row.school_id,current_row.effective_from,current_row.id,
            prior_row.effective_from DESC,prior_row.id DESC
   LIMIT 1;
  IF FOUND THEN
    RAISE EXCEPTION 'V152 blocked: school-wide publication windows overlap; school %, predecessor publication %, next publication %, next effective date %, predecessor end date %',
      v_overlap.school_id,v_overlap.predecessor_publication_id,v_overlap.publication_id,
      v_overlap.effective_from,v_overlap.predecessor_end_date
      USING ERRCODE='55000';
  END IF;

  IF EXISTS (
    SELECT 1 FROM public.timetable_publications
     GROUP BY school_id,effective_from
    HAVING count(*)>1
  ) THEN
    RAISE EXCEPTION 'V152 blocked: duplicate school-wide publication effective dates require review'
      USING ERRCODE='55000';
  END IF;
END;
$v152_preflight$;

CREATE TABLE public.timetable_publication_school_lineage (
  publication_id BIGINT PRIMARY KEY
    REFERENCES public.timetable_publications(id) ON DELETE RESTRICT,
  school_id BIGINT NOT NULL
    REFERENCES public.schools(id) ON DELETE RESTRICT,
  predecessor_publication_id BIGINT,
  effective_from DATE NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  CONSTRAINT timetable_publication_school_lineage_publication_school_unique
    UNIQUE (publication_id,school_id),
  CONSTRAINT timetable_publication_school_lineage_predecessor_fkey
    FOREIGN KEY (predecessor_publication_id,school_id)
    REFERENCES public.timetable_publication_school_lineage(publication_id,school_id)
    ON DELETE RESTRICT,
  CONSTRAINT timetable_publication_school_lineage_no_self_link
    CHECK (predecessor_publication_id IS NULL OR predecessor_publication_id<>publication_id)
);

CREATE UNIQUE INDEX ux_timetable_publication_school_lineage_successor
  ON public.timetable_publication_school_lineage(predecessor_publication_id)
  WHERE predecessor_publication_id IS NOT NULL;
CREATE UNIQUE INDEX ux_timetable_publication_school_lineage_school_date
  ON public.timetable_publication_school_lineage(school_id,effective_from);
CREATE INDEX ix_timetable_publication_school_lineage_school_order
  ON public.timetable_publication_school_lineage(school_id,effective_from,publication_id);

-- Preserve legacy append-only publication rows exactly as written.
-- The new table is the cross-academic-year chronological chain.
WITH ordered AS (
  SELECT p.id AS publication_id,p.school_id,p.effective_from,
         lag(p.id) OVER (PARTITION BY p.school_id ORDER BY p.effective_from,p.id) AS predecessor_publication_id
    FROM public.timetable_publications p
)
INSERT INTO public.timetable_publication_school_lineage(
  publication_id,school_id,predecessor_publication_id,effective_from
)
SELECT publication_id,school_id,predecessor_publication_id,effective_from
  FROM ordered
 ORDER BY school_id,effective_from,publication_id;

CREATE OR REPLACE FUNCTION public.reject_timetable_publication_school_lineage_mutation()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v152_append_only$
BEGIN
  RAISE EXCEPTION 'school-wide timetable publication lineage is append-only'
    USING ERRCODE='55000';
END;
$v152_append_only$;

ALTER FUNCTION public.reject_timetable_publication_school_lineage_mutation() OWNER TO school_owner;
ALTER FUNCTION public.reject_timetable_publication_school_lineage_mutation() SECURITY DEFINER;
ALTER FUNCTION public.reject_timetable_publication_school_lineage_mutation() SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.reject_timetable_publication_school_lineage_mutation() FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE TRIGGER trg_guard_timetable_publication_school_lineage_append_only
BEFORE UPDATE OR DELETE ON public.timetable_publication_school_lineage
FOR EACH ROW EXECUTE FUNCTION public.reject_timetable_publication_school_lineage_mutation();

REVOKE ALL ON TABLE public.timetable_publication_school_lineage FROM PUBLIC,school_runtime,school_timetable_publisher;
GRANT SELECT ON TABLE public.timetable_publication_school_lineage TO school_timetable_publisher,school_runtime;

DO $v152_assert$
BEGIN
  IF (SELECT count(*) FROM public.timetable_publication_school_lineage)
       <> (SELECT count(*) FROM public.timetable_publications) THEN
    RAISE EXCEPTION 'V152 lineage backfill count does not match publication ledger';
  END IF;
  IF EXISTS (
    SELECT 1 FROM public.timetable_publication_school_lineage l
    LEFT JOIN public.timetable_publication_school_lineage predecessor
      ON predecessor.publication_id=l.predecessor_publication_id
     AND predecessor.school_id=l.school_id
    WHERE l.predecessor_publication_id IS NOT NULL
      AND predecessor.publication_id IS NULL
  ) THEN
    RAISE EXCEPTION 'V152 lineage contains a missing predecessor';
  END IF;
  IF NOT has_table_privilege('school_runtime','public.timetable_publication_school_lineage','SELECT')
     OR has_table_privilege('school_runtime','public.timetable_publication_school_lineage','INSERT')
     OR has_table_privilege('school_runtime','public.timetable_publication_school_lineage','UPDATE')
     OR has_table_privilege('school_runtime','public.timetable_publication_school_lineage','DELETE')
     OR NOT has_table_privilege('school_timetable_publisher','public.timetable_publication_school_lineage','SELECT')
     OR has_table_privilege('school_timetable_publisher','public.timetable_publication_school_lineage','INSERT') THEN
    RAISE EXCEPTION 'V152 lineage least-privilege boundary is invalid';
  END IF;
END;
$v152_assert$;

COMMENT ON TABLE public.timetable_publication_school_lineage IS
'Append-only school-wide chronological predecessor chain across academic years. The legacy timetable_publications rows and V130 signed assertion payload remain unchanged.';
