CREATE UNIQUE INDEX classes_period_homeroom_unique
    ON classes (academic_year_id, wali_kelas_id)
    WHERE wali_kelas_id IS NOT NULL;
