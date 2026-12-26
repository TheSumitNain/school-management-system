-- Restore the legacy database-session-date default for rollback only.
ALTER TABLE public.student_enrollments
    ALTER COLUMN enrolled_at SET DEFAULT CURRENT_DATE;
