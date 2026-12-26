-- V100: application writers must supply an explicit, validated school-local
-- DATE for every enrollment. Do not inherit PostgreSQL session CURRENT_DATE.
ALTER TABLE public.student_enrollments
    ALTER COLUMN enrolled_at DROP DEFAULT;
