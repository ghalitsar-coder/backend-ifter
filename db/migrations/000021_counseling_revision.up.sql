ALTER TABLE counseling_records ADD COLUMN revision BIGINT NOT NULL DEFAULT 1 CHECK (revision > 0);
