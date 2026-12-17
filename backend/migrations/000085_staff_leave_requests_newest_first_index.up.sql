CREATE INDEX ix_staff_leave_requests_school_created_id
    ON public.staff_leave_requests(school_id, created_at DESC, id DESC);
