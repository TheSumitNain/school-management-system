-- V76: introduce a globally stable staff leave catalogue and canonical leave links.
-- Existing school-scoped type/request IDs are retained for backward compatibility and history.
-- No historical leave or attendance row is deleted or silently remapped.

CREATE TABLE public.system_staff_leave_types (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code VARCHAR(10) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT ck_system_staff_leave_type_code CHECK (code IN ('CL','SL','EL','SCL','CO','ML','PL','CCL','DL','OL')),
    CONSTRAINT ck_system_staff_leave_type_name CHECK (length(btrim(name)) BETWEEN 2 AND 100)
);

INSERT INTO public.system_staff_leave_types(code,name) VALUES
 ('CL','Casual Leave'),
 ('SL','Sick / Medical Leave'),
 ('EL','Earned Leave'),
 ('SCL','Special Casual Leave'),
 ('CO','Compensatory Off'),
 ('ML','Maternity Leave'),
 ('PL','Paternity Leave'),
 ('CCL','Child Care Leave'),
 ('DL','Duty Leave'),
 ('OL','Other Leave');

COMMENT ON TABLE public.system_staff_leave_types IS
 'Global system-owned staff leave catalogue. IDs are permanent; retired rows remain for historical references.';

CREATE OR REPLACE FUNCTION public.guard_system_staff_leave_type_mutation()
RETURNS TRIGGER LANGUAGE plpgsql
AS $v76_guard_system_leave_catalogue$
BEGIN
    IF current_setting('app.allow_system_leave_catalogue_write', TRUE) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'staff leave catalogue is system managed'
          USING ERRCODE = '42501';
    END IF;
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'system leave catalogue entries cannot be deleted; retire them instead'
          USING ERRCODE = '23503';
    END IF;
    IF TG_OP = 'UPDATE' AND NEW.id <> OLD.id THEN
        RAISE EXCEPTION 'system leave catalogue IDs are immutable'
          USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$v76_guard_system_leave_catalogue$;

CREATE TRIGGER trg_guard_system_staff_leave_type_mutation
BEFORE UPDATE OR DELETE ON public.system_staff_leave_types
FOR EACH ROW EXECUTE FUNCTION public.guard_system_staff_leave_type_mutation();

ALTER TABLE public.staff_leave_types
    ADD COLUMN system_leave_type_id BIGINT;

UPDATE public.staff_leave_types school_type
   SET system_leave_type_id = global_type.id
  FROM public.system_staff_leave_types global_type
 WHERE school_type.system_code = global_type.code;

ALTER TABLE public.staff_leave_types
    ADD CONSTRAINT fk_staff_leave_type_global_catalogue
      FOREIGN KEY (system_leave_type_id) REFERENCES public.system_staff_leave_types(id) ON DELETE RESTRICT;

CREATE UNIQUE INDEX uq_staff_leave_type_school_global_catalogue
    ON public.staff_leave_types(school_id,system_leave_type_id)
    WHERE system_leave_type_id IS NOT NULL;

-- A legacy/custom school type deliberately remains NULL and is retained for historical requests.
ALTER TABLE public.staff_leave_requests
    ADD COLUMN system_leave_type_id BIGINT;

UPDATE public.staff_leave_requests request
   SET system_leave_type_id = school_type.system_leave_type_id
  FROM public.staff_leave_types school_type
 WHERE school_type.id = request.leave_type_id
   AND school_type.school_id = request.school_id;

ALTER TABLE public.staff_leave_requests
    ADD CONSTRAINT fk_staff_leave_request_global_catalogue
      FOREIGN KEY (system_leave_type_id) REFERENCES public.system_staff_leave_types(id) ON DELETE RESTRICT,
    ADD CONSTRAINT uq_staff_leave_request_id_school_staff
      UNIQUE (id,school_id,staff_principal_id);

CREATE INDEX ix_staff_leave_request_global_catalogue
    ON public.staff_leave_requests(system_leave_type_id,start_date,end_date)
    WHERE system_leave_type_id IS NOT NULL;

-- Attendance rows point to the canonical request/manual-leave record. Nullable during
-- this additive rollout so existing and not-yet-upgraded writers continue to work.
ALTER TABLE public.staff_attendance_records
    ADD COLUMN leave_request_id BIGINT;

ALTER TABLE public.staff_attendance_records
    ADD CONSTRAINT fk_staff_attendance_canonical_leave
      FOREIGN KEY (leave_request_id,school_id,staff_principal_id)
      REFERENCES public.staff_leave_requests(id,school_id,staff_principal_id)
      ON DELETE RESTRICT;

CREATE INDEX ix_staff_attendance_canonical_leave
    ON public.staff_attendance_records(leave_request_id)
    WHERE leave_request_id IS NOT NULL;

CREATE OR REPLACE FUNCTION public.validate_staff_attendance_canonical_leave()
RETURNS TRIGGER LANGUAGE plpgsql
AS $v76_validate_attendance_leave_link$
DECLARE
    v_status VARCHAR(12);
    v_start DATE;
    v_end DATE;
    v_duration VARCHAR(10);
    v_code VARCHAR(10);
    v_catalogue_id BIGINT;
BEGIN
    IF NEW.status <> 'leave' THEN
        IF NEW.leave_request_id IS NOT NULL THEN
            RAISE EXCEPTION 'only leave attendance can reference a canonical leave record'
              USING ERRCODE = '23514';
        END IF;
        RETURN NEW;
    END IF;

    -- NULL remains temporarily valid for legacy writers; a later enforcement migration
    -- will make the canonical link mandatory after all write paths have been migrated.
    IF NEW.leave_request_id IS NULL THEN
        RETURN NEW;
    END IF;

    SELECT request.status,request.start_date,request.end_date,
           request.duration_type,global_type.code,request.system_leave_type_id
      INTO v_status,v_start,v_end,v_duration,v_code,v_catalogue_id
      FROM public.staff_leave_requests request
      JOIN public.system_staff_leave_types global_type
        ON global_type.id=request.system_leave_type_id
     WHERE request.id=NEW.leave_request_id
       AND request.school_id=NEW.school_id
       AND request.staff_principal_id=NEW.staff_principal_id;

    IF NOT FOUND OR v_status <> 'approved'
       OR NEW.attendance_date NOT BETWEEN v_start AND v_end
       OR NEW.leave_duration_type <> v_duration
       OR NEW.leave_type_code <> v_code THEN
        RAISE EXCEPTION 'attendance leave entry does not match an approved canonical leave record'
          USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$v76_validate_attendance_leave_link$;

CREATE TRIGGER trg_validate_staff_attendance_canonical_leave
BEFORE INSERT OR UPDATE OF status,attendance_date,school_id,staff_principal_id,
    leave_type_code,leave_duration_type,leave_request_id
ON public.staff_attendance_records
FOR EACH ROW EXECUTE FUNCTION public.validate_staff_attendance_canonical_leave();

COMMENT ON COLUMN public.staff_leave_types.system_leave_type_id IS
 'Stable global catalogue identity; NULL only for preserved legacy/custom historical types.';
COMMENT ON COLUMN public.staff_leave_requests.system_leave_type_id IS
 'Stable global catalogue identity for canonical requests; NULL only for preserved legacy/custom historical requests.';
COMMENT ON COLUMN public.staff_attendance_records.leave_request_id IS
 'Canonical approved leave request/manual leave record that produced this daily attendance projection.';
