ALTER TABLE schools
    DROP CONSTRAINT IF EXISTS schools_timezone_nonblank;

ALTER TABLE schools
    DROP COLUMN IF EXISTS timezone;
