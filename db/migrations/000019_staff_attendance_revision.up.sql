ALTER TABLE staff_attendances
    ADD COLUMN revision BIGINT NOT NULL DEFAULT 1 CHECK (revision > 0);
