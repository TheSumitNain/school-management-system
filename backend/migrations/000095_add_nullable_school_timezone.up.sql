ALTER TABLE schools
    ADD COLUMN timezone TEXT NULL;

ALTER TABLE schools
    ADD CONSTRAINT schools_timezone_nonblank
    CHECK (timezone IS NULL OR (timezone <> '' AND timezone = BTRIM(timezone)));
