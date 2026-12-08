ALTER TABLE schools
    ADD COLUMN time_zone TEXT NOT NULL DEFAULT 'Asia/Jakarta',
    ADD CONSTRAINT chk_schools_time_zone CHECK (time_zone <> '' AND time_zone <> 'Local');
