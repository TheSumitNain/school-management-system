-- V116: additive foundation for versioned timetable schedules.
-- Legacy timetable rows remain readable/writable: both new linkage columns
-- are nullable and no existing rows are backfilled or rewritten here.
DO $v116_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V116 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v116_owner_check$;

CREATE TABLE public.timetable_versions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    school_id BIGINT NOT NULL,
    academic_year_id BIGINT NOT NULL,
    scope_type TEXT NOT NULL
        CHECK (scope_type IN ('school_default', 'section_override')),
    section_id BIGINT,
    scope_key BIGINT GENERATED ALWAYS AS (COALESCE(section_id, 0)) STORED,
    day_scope_type TEXT NOT NULL DEFAULT 'all_week'
        CHECK (day_scope_type IN ('all_week', 'selected_weekdays')),
    weekday_mask SMALLINT NOT NULL DEFAULT 127,
    priority INTEGER NOT NULL DEFAULT 0,
    name VARCHAR(120) NOT NULL
        CHECK (length(btrim(name)) BETWEEN 1 AND 120),
    revision_number INTEGER NOT NULL CHECK (revision_number > 0),
    status TEXT NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'published')),
    legacy_compatibility BOOLEAN NOT NULL DEFAULT FALSE,
    source_version_id BIGINT,
    created_by_principal_id BIGINT,
    updated_by_principal_id BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
    CONSTRAINT timetable_versions_scope_check CHECK (
        (scope_type = 'school_default' AND section_id IS NULL)
        OR (scope_type = 'section_override' AND section_id IS NOT NULL)
    ),
    CONSTRAINT timetable_versions_day_scope_check CHECK (
        (day_scope_type = 'all_week' AND weekday_mask = 127)
        OR (day_scope_type = 'selected_weekdays' AND weekday_mask BETWEEN 1 AND 126)
    ),
    CONSTRAINT timetable_versions_academic_year_fkey
        FOREIGN KEY (academic_year_id, school_id)
        REFERENCES public.academic_years (id, school_id) ON DELETE RESTRICT,
    CONSTRAINT timetable_versions_section_fkey
        FOREIGN KEY (section_id, school_id, academic_year_id)
        REFERENCES public.sections (id, school_id, academic_year_id) ON DELETE RESTRICT,
    CONSTRAINT timetable_versions_source_fkey
        FOREIGN KEY (source_version_id, school_id, academic_year_id)
        REFERENCES public.timetable_versions (id, school_id, academic_year_id) ON DELETE RESTRICT,
    CONSTRAINT timetable_versions_creator_fkey
        FOREIGN KEY (created_by_principal_id, school_id)
        REFERENCES public.users (principal_id, school_id) ON DELETE RESTRICT,
    CONSTRAINT timetable_versions_updater_fkey
        FOREIGN KEY (updated_by_principal_id, school_id)
        REFERENCES public.users (principal_id, school_id) ON DELETE RESTRICT,
    CONSTRAINT timetable_versions_id_school_year_unique
        UNIQUE (id, school_id, academic_year_id),
    CONSTRAINT timetable_versions_scope_reference_unique
        UNIQUE (id, school_id, academic_year_id, scope_type, scope_key, day_scope_type, weekday_mask),
    CONSTRAINT timetable_versions_publication_snapshot_unique
        UNIQUE (id, school_id, academic_year_id, scope_type, scope_key, day_scope_type, weekday_mask, priority),
    CONSTRAINT timetable_versions_revision_unique
        UNIQUE (school_id, academic_year_id, scope_type, scope_key, day_scope_type, weekday_mask, revision_number)
);

CREATE INDEX ix_timetable_versions_school_year_scope
    ON public.timetable_versions (school_id, academic_year_id, scope_type, scope_key, day_scope_type, weekday_mask, priority DESC, status);

CREATE TABLE public.timetable_timing_sets (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    school_id BIGINT NOT NULL,
    academic_year_id BIGINT NOT NULL,
    timetable_version_id BIGINT NOT NULL,
    name VARCHAR(80) NOT NULL
        CHECK (length(btrim(name)) BETWEEN 1 AND 80),
    sort_order INTEGER NOT NULL DEFAULT 1 CHECK (sort_order > 0),
    created_by_principal_id BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
    CONSTRAINT timetable_timing_sets_version_fkey
        FOREIGN KEY (timetable_version_id, school_id, academic_year_id)
        REFERENCES public.timetable_versions (id, school_id, academic_year_id) ON DELETE RESTRICT,
    CONSTRAINT timetable_timing_sets_creator_fkey
        FOREIGN KEY (created_by_principal_id, school_id)
        REFERENCES public.users (principal_id, school_id) ON DELETE RESTRICT,
    CONSTRAINT timetable_timing_sets_id_school_year_unique
        UNIQUE (id, school_id, academic_year_id),
    CONSTRAINT timetable_timing_sets_version_reference_unique
        UNIQUE (id, school_id, academic_year_id, timetable_version_id)
);

CREATE UNIQUE INDEX ux_timetable_timing_sets_version_name
    ON public.timetable_timing_sets (timetable_version_id, lower(btrim(name)));

CREATE INDEX ix_timetable_timing_sets_version_order
    ON public.timetable_timing_sets (timetable_version_id, sort_order, id);

CREATE TABLE public.timetable_version_weekdays (
    school_id BIGINT NOT NULL,
    academic_year_id BIGINT NOT NULL,
    timetable_version_id BIGINT NOT NULL,
    iso_weekday SMALLINT NOT NULL CHECK (iso_weekday BETWEEN 1 AND 7),
    day_state TEXT NOT NULL
        CHECK (day_state IN ('out_of_scope', 'needs_review', 'working', 'non_working')),
    timing_set_id BIGINT,
    updated_by_principal_id BIGINT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
    CONSTRAINT timetable_version_weekdays_pk
        PRIMARY KEY (timetable_version_id, iso_weekday),
    CONSTRAINT timetable_version_weekdays_version_fkey
        FOREIGN KEY (timetable_version_id, school_id, academic_year_id)
        REFERENCES public.timetable_versions (id, school_id, academic_year_id) ON DELETE RESTRICT,
    CONSTRAINT timetable_version_weekdays_timing_set_fkey
        FOREIGN KEY (timing_set_id, school_id, academic_year_id, timetable_version_id)
        REFERENCES public.timetable_timing_sets (id, school_id, academic_year_id, timetable_version_id) ON DELETE RESTRICT,
    CONSTRAINT timetable_version_weekdays_updater_fkey
        FOREIGN KEY (updated_by_principal_id, school_id)
        REFERENCES public.users (principal_id, school_id) ON DELETE RESTRICT,
    CONSTRAINT timetable_version_weekdays_state_timing_check CHECK (
        (day_state = 'working' AND timing_set_id IS NOT NULL)
        OR (day_state IN ('out_of_scope', 'needs_review', 'non_working') AND timing_set_id IS NULL)
    )
);

CREATE INDEX ix_timetable_version_weekdays_timing_set
    ON public.timetable_version_weekdays (timing_set_id)
    WHERE timing_set_id IS NOT NULL;

CREATE TABLE public.timetable_publications (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    school_id BIGINT NOT NULL,
    academic_year_id BIGINT NOT NULL,
    scope_type TEXT NOT NULL
        CHECK (scope_type IN ('school_default', 'section_override')),
    section_id BIGINT,
    scope_key BIGINT GENERATED ALWAYS AS (COALESCE(section_id, 0)) STORED,
    day_scope_type TEXT NOT NULL
        CHECK (day_scope_type IN ('all_week', 'selected_weekdays')),
    weekday_mask SMALLINT NOT NULL,
    priority INTEGER NOT NULL,
    timetable_version_id BIGINT NOT NULL,
    effective_from DATE NOT NULL,
    supersedes_publication_id BIGINT,
    published_by_principal_id BIGINT NOT NULL,
    published_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
    reason TEXT NOT NULL CHECK (length(btrim(reason)) BETWEEN 1 AND 1000),
    CONSTRAINT timetable_publications_scope_check CHECK (
        (scope_type = 'school_default' AND section_id IS NULL)
        OR (scope_type = 'section_override' AND section_id IS NOT NULL)
    ),
    CONSTRAINT timetable_publications_day_scope_check CHECK (
        (day_scope_type = 'all_week' AND weekday_mask = 127)
        OR (day_scope_type = 'selected_weekdays' AND weekday_mask BETWEEN 1 AND 126)
    ),
    CONSTRAINT timetable_publications_academic_year_fkey
        FOREIGN KEY (academic_year_id, school_id)
        REFERENCES public.academic_years (id, school_id) ON DELETE RESTRICT,
    CONSTRAINT timetable_publications_section_fkey
        FOREIGN KEY (section_id, school_id, academic_year_id)
        REFERENCES public.sections (id, school_id, academic_year_id) ON DELETE RESTRICT,
    CONSTRAINT timetable_publications_version_scope_fkey
        FOREIGN KEY (timetable_version_id, school_id, academic_year_id, scope_type, scope_key, day_scope_type, weekday_mask, priority)
        REFERENCES public.timetable_versions (id, school_id, academic_year_id, scope_type, scope_key, day_scope_type, weekday_mask, priority) ON DELETE RESTRICT,
    CONSTRAINT timetable_publications_supersedes_fkey
        FOREIGN KEY (supersedes_publication_id, school_id, academic_year_id, scope_type, scope_key, day_scope_type, weekday_mask)
        REFERENCES public.timetable_publications (id, school_id, academic_year_id, scope_type, scope_key, day_scope_type, weekday_mask) ON DELETE RESTRICT,
    CONSTRAINT timetable_publications_publisher_fkey
        FOREIGN KEY (published_by_principal_id, school_id)
        REFERENCES public.users (principal_id, school_id) ON DELETE RESTRICT,
    CONSTRAINT timetable_publications_id_scope_unique
        UNIQUE (id, school_id, academic_year_id, scope_type, scope_key, day_scope_type, weekday_mask)
);

CREATE UNIQUE INDEX ux_timetable_publications_successor
    ON public.timetable_publications (supersedes_publication_id)
    WHERE supersedes_publication_id IS NOT NULL;

CREATE UNIQUE INDEX ux_timetable_publications_default_root
    ON public.timetable_publications (school_id, academic_year_id, day_scope_type, weekday_mask)
    WHERE scope_type = 'school_default' AND supersedes_publication_id IS NULL;

CREATE UNIQUE INDEX ux_timetable_publications_section_root
    ON public.timetable_publications (school_id, academic_year_id, section_id, day_scope_type, weekday_mask)
    WHERE scope_type = 'section_override' AND supersedes_publication_id IS NULL;

CREATE UNIQUE INDEX ux_timetable_publications_default_effective_from
    ON public.timetable_publications (school_id, academic_year_id, day_scope_type, weekday_mask, effective_from)
    WHERE scope_type = 'school_default';

CREATE UNIQUE INDEX ux_timetable_publications_section_effective_from
    ON public.timetable_publications (school_id, academic_year_id, section_id, day_scope_type, weekday_mask, effective_from)
    WHERE scope_type = 'section_override';

CREATE INDEX ix_timetable_publications_resolve
    ON public.timetable_publications
       (school_id, academic_year_id, scope_type, scope_key, day_scope_type, weekday_mask, priority DESC, effective_from DESC, id DESC);

-- The publication ledger is append-only. A replacement is a new row that
-- references its predecessor; UPDATE/DELETE is never a valid workflow.
CREATE OR REPLACE FUNCTION public.reject_timetable_publication_mutation()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v116_publication_guard$
BEGIN
    RAISE EXCEPTION 'timetable publication history is append-only'
        USING ERRCODE = '55000';
END;
$v116_publication_guard$;

ALTER FUNCTION public.reject_timetable_publication_mutation() OWNER TO school_owner;
ALTER FUNCTION public.reject_timetable_publication_mutation() SECURITY DEFINER;
ALTER FUNCTION public.reject_timetable_publication_mutation() SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.reject_timetable_publication_mutation() FROM PUBLIC;

CREATE TRIGGER trg_guard_timetable_publications_append_only
BEFORE UPDATE OR DELETE ON public.timetable_publications
FOR EACH ROW EXECUTE FUNCTION public.reject_timetable_publication_mutation();

-- Nullable links preserve the complete V26 legacy read/write path. Backfill
-- and enforcement are separate migrations after the seven-day review process.
ALTER TABLE public.timetable_periods
    ADD COLUMN timing_set_id BIGINT;

ALTER TABLE public.timetable_periods
    ADD CONSTRAINT timetable_periods_timing_set_scope_fkey
    FOREIGN KEY (timing_set_id, school_id, academic_year_id)
    REFERENCES public.timetable_timing_sets (id, school_id, academic_year_id)
    ON DELETE RESTRICT;

ALTER TABLE public.timetable_entries
    ADD COLUMN timetable_version_id BIGINT;

ALTER TABLE public.timetable_entries
    ADD CONSTRAINT timetable_entries_version_scope_fkey
    FOREIGN KEY (timetable_version_id, school_id, academic_year_id)
    REFERENCES public.timetable_versions (id, school_id, academic_year_id)
    ON DELETE RESTRICT;

CREATE INDEX ix_timetable_periods_timing_set
    ON public.timetable_periods (school_id, academic_year_id, timing_set_id)
    WHERE timing_set_id IS NOT NULL;

CREATE INDEX ix_timetable_entries_version
    ON public.timetable_entries (school_id, academic_year_id, timetable_version_id)
    WHERE timetable_version_id IS NOT NULL;

COMMENT ON TABLE public.timetable_versions IS
'Immutable after publication; versioned school-default or complete section-override timetable content. Legacy compatibility versions remain unpublished until weekdays and timezone are reviewed.';
COMMENT ON COLUMN public.timetable_versions.legacy_compatibility IS
'Marks the unpublished version container linked to legacy V26 rows during backfill; it is not a publication and remains on the compatibility path until explicitly reviewed.';
COMMENT ON TABLE public.timetable_timing_sets IS
'Version-owned clock-time sets; each ISO weekday maps to one timing set only when marked working.';
COMMENT ON TABLE public.timetable_version_weekdays IS
'Explicit seven-day version calendar; out_of_scope distinguishes day-specific versions, while needs_review is distinct from non_working and cannot be published unresolved.';
COMMENT ON TABLE public.timetable_publications IS
'Append-only publication lineage keyed by school/section and weekday scope. Higher priority wins among overlapping applicable weekday scopes; effective end dates derive from the next publication in the same chain.';

DO $v116_assert$
DECLARE
    v_owner_count INTEGER;
    v_trigger_count INTEGER;
    v_period_nullable TEXT;
    v_entry_nullable TEXT;
    v_timezone_exists BOOLEAN;
BEGIN
    SELECT count(*)
      INTO v_owner_count
      FROM pg_catalog.pg_class c
      JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
     WHERE n.nspname = 'public'
       AND c.relname IN ('timetable_versions', 'timetable_timing_sets',
                         'timetable_version_weekdays', 'timetable_publications')
       AND pg_catalog.pg_get_userbyid(c.relowner) = 'school_owner';

    IF v_owner_count <> 4 THEN
        RAISE EXCEPTION 'V116 expected four school_owner-owned timetable version tables; found %', v_owner_count;
    END IF;

    SELECT count(*)
      INTO v_trigger_count
      FROM pg_catalog.pg_trigger t
      JOIN pg_catalog.pg_class c ON c.oid = t.tgrelid
      JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
     WHERE n.nspname = 'public'
       AND c.relname = 'timetable_publications'
       AND t.tgname = 'trg_guard_timetable_publications_append_only'
       AND t.tgenabled = 'O'
       AND NOT t.tgisinternal;

    IF v_trigger_count <> 1 THEN
        RAISE EXCEPTION 'V116 publication append-only trigger is missing or disabled';
    END IF;

    SELECT is_nullable INTO v_period_nullable
      FROM information_schema.columns
     WHERE table_schema = 'public' AND table_name = 'timetable_periods' AND column_name = 'timing_set_id';
    SELECT is_nullable INTO v_entry_nullable
      FROM information_schema.columns
     WHERE table_schema = 'public' AND table_name = 'timetable_entries' AND column_name = 'timetable_version_id';
    SELECT EXISTS (
      SELECT 1 FROM information_schema.columns
       WHERE table_schema = 'public' AND table_name = 'schools' AND column_name = 'timezone'
    ) INTO v_timezone_exists;

    IF v_period_nullable IS DISTINCT FROM 'YES'
       OR v_entry_nullable IS DISTINCT FROM 'YES'
       OR NOT v_timezone_exists THEN
        RAISE EXCEPTION 'V116 legacy compatibility assertion failed: period nullable=%, entry nullable=%, school timezone exists=%',
          v_period_nullable, v_entry_nullable, v_timezone_exists;
    END IF;
END;
$v116_assert$;
