package recap

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ghalitsar-coder/backend-ifter/internal/db"
)

type Repository interface {
	GenerateStudentRecaps(ctx context.Context, schoolID int64, month, year int16) error
	SyncAllStudentRecaps(ctx context.Context, schoolID int64) (SyncStudentsResult, error)
	ListTeacherAttendanceSessions(ctx context.Context, schoolID int64, month, year *int16) ([]TeacherAttendanceSession, error)
	ListStudentRecaps(ctx context.Context, schoolID int64, month, year int16) ([]StudentRecap, error)
	ListStudentRecapsLive(ctx context.Context, schoolID int64, month, year int16) ([]StudentRecap, error)
	ListStudentDailyAttendances(ctx context.Context, studentID, schoolID int64, month, year int16) ([]StudentDailyAttendance, error)
	StudentRecapStatus(ctx context.Context, id, schoolID int64) (string, error)
	VerifyStudentRecap(ctx context.Context, id, schoolID, userID int64) (Verification, error)
	GenerateStaffRecaps(ctx context.Context, schoolID int64, month, year int16) error
	ListStaffRecaps(ctx context.Context, schoolID int64, month, year int16) ([]StaffRecap, error)
	StaffRecapStatus(ctx context.Context, id, schoolID int64) (string, error)
	VerifyStaffRecap(ctx context.Context, id, schoolID, userID int64) (Verification, error)
}

type PostgresRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool, queries: db.New(pool)}
}

func (r *PostgresRepository) GenerateStudentRecaps(ctx context.Context, schoolID int64, month, year int16) error {
	_, err := r.queries.GenerateStudentAttendanceRecaps(ctx, db.GenerateStudentAttendanceRecapsParams{
		Bulan: month, Tahun: year, SchoolID: schoolID,
	})
	return err
}

// SyncAllStudentRecaps aggregates every month that has teacher-recorded student attendances
// into student_attendance_recaps, preserving locked rows and updating draft rows.
func (r *PostgresRepository) SyncAllStudentRecaps(ctx context.Context, schoolID int64) (SyncStudentsResult, error) {
	tag, err := r.pool.Exec(ctx, `
		INSERT INTO student_attendance_recaps (
			student_id, class_id, bulan, tahun,
			total_hadir, total_sakit, total_izin, total_alpa,
			persentase_hadir, status_kunci
		)
		SELECT
			sa.student_id,
			s.class_id,
			extract(month FROM s.tanggal)::smallint AS bulan,
			extract(year FROM s.tanggal)::smallint AS tahun,
			count(*) FILTER (WHERE sa.status = 'hadir')::integer,
			count(*) FILTER (WHERE sa.status = 'sakit')::integer,
			count(*) FILTER (WHERE sa.status = 'izin')::integer,
			count(*) FILTER (WHERE sa.status = 'alpa')::integer,
			round(100.0 * count(*) FILTER (WHERE sa.status = 'hadir') / count(*), 2),
			'draft'
		FROM student_attendances sa
		JOIN attendance_sessions s ON s.id = sa.session_id
		JOIN classes c ON c.id = s.class_id
		JOIN academic_years ay ON ay.id = c.academic_year_id
		WHERE ay.school_id = $1
		GROUP BY sa.student_id, s.class_id, extract(year FROM s.tanggal), extract(month FROM s.tanggal)
		ON CONFLICT (student_id, class_id, bulan, tahun)
		DO UPDATE SET
			total_hadir = EXCLUDED.total_hadir,
			total_sakit = EXCLUDED.total_sakit,
			total_izin = EXCLUDED.total_izin,
			total_alpa = EXCLUDED.total_alpa,
			persentase_hadir = EXCLUDED.persentase_hadir
		WHERE student_attendance_recaps.status_kunci = 'draft'`, schoolID)
	if err != nil {
		return SyncStudentsResult{}, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT
			r.bulan,
			r.tahun,
			count(*)::bigint AS student_count
		FROM student_attendance_recaps r
		JOIN classes c ON c.id = r.class_id
		JOIN academic_years ay ON ay.id = c.academic_year_id
		WHERE ay.school_id = $1
		GROUP BY r.bulan, r.tahun
		ORDER BY r.tahun DESC, r.bulan DESC`, schoolID)
	if err != nil {
		return SyncStudentsResult{}, err
	}
	defer rows.Close()

	periods := make([]SyncedPeriod, 0)
	for rows.Next() {
		var p SyncedPeriod
		if err := rows.Scan(&p.Month, &p.Year, &p.StudentCount); err != nil {
			return SyncStudentsResult{}, err
		}
		periods = append(periods, p)
	}
	if err := rows.Err(); err != nil {
		return SyncStudentsResult{}, err
	}

	return SyncStudentsResult{
		TotalSynced:   tag.RowsAffected(),
		SyncedPeriods: periods,
	}, nil
}

// ListTeacherAttendanceSessions lists sessions that already contain student attendance entries
// recorded by teachers, optionally filtered by month and year.
func (r *PostgresRepository) ListTeacherAttendanceSessions(ctx context.Context, schoolID int64, month, year *int16) ([]TeacherAttendanceSession, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			s.id,
			s.tanggal::date AS tanggal,
			extract(month FROM s.tanggal)::smallint AS bulan,
			extract(year FROM s.tanggal)::smallint AS tahun,
			s.class_id,
			c.nama_kelas AS class_name,
			s.recorded_by,
			st.nama AS teacher_name,
			coalesce(subj.nama, 'Presensi Harian') AS subject_name,
			count(sa.id)::integer AS total_recorded,
			count(*) FILTER (WHERE sa.status = 'hadir')::integer AS total_hadir,
			count(*) FILTER (WHERE sa.status = 'sakit')::integer AS total_sakit,
			count(*) FILTER (WHERE sa.status = 'izin')::integer AS total_izin,
			count(*) FILTER (WHERE sa.status = 'alpa')::integer AS total_alpa,
			s.is_locked
		FROM attendance_sessions s
		JOIN classes c ON c.id = s.class_id
		JOIN academic_years ay ON ay.id = c.academic_year_id
		JOIN staff st ON st.id = s.recorded_by
		LEFT JOIN class_subjects cs ON cs.id = s.class_subject_id
		LEFT JOIN subjects subj ON subj.id = cs.subject_id
		JOIN student_attendances sa ON sa.session_id = s.id
		WHERE ay.school_id = $1
		  AND ($2::smallint IS NULL OR extract(month FROM s.tanggal)::smallint = $2)
		  AND ($3::smallint IS NULL OR extract(year FROM s.tanggal)::smallint = $3)
		GROUP BY s.id, s.tanggal, s.class_id, c.nama_kelas, c.tingkat, s.recorded_by, st.nama, subj.nama, s.is_locked
		ORDER BY s.tanggal DESC, c.tingkat, c.nama_kelas, s.id DESC`,
		schoolID, month, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]TeacherAttendanceSession, 0)
	for rows.Next() {
		var item TeacherAttendanceSession
		var tanggal time.Time
		if err := rows.Scan(
			&item.SessionID,
			&tanggal,
			&item.Month,
			&item.Year,
			&item.ClassID,
			&item.ClassName,
			&item.TeacherID,
			&item.TeacherName,
			&item.SubjectName,
			&item.TotalRecorded,
			&item.TotalHadir,
			&item.TotalSakit,
			&item.TotalIzin,
			&item.TotalAlpa,
			&item.IsLocked,
		); err != nil {
			return nil, err
		}
		item.Tanggal = tanggal.Format("2006-01-02")
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *PostgresRepository) ListStudentRecaps(ctx context.Context, schoolID int64, month, year int16) ([]StudentRecap, error) {
	rows, err := r.queries.ListStudentAttendanceRecaps(ctx, db.ListStudentAttendanceRecapsParams{
		SchoolID: schoolID, Bulan: month, Tahun: year,
	})
	if err != nil {
		return nil, err
	}

	items := make([]StudentRecap, 0, len(rows))
	for _, row := range rows {
		items = append(items, StudentRecap{
			ID: row.ID, StudentID: row.StudentID, StudentName: row.StudentName,
			ClassID: row.ClassID, ClassName: row.ClassName, Month: row.Bulan,
			Year: row.Tahun, TotalHadir: row.TotalHadir, TotalSakit: row.TotalSakit,
			TotalIzin: row.TotalIzin, TotalAlpa: row.TotalAlpa,
			AttendanceRate: row.PersentaseHadir, Status: row.StatusKunci,
			VerifiedBy: row.VerifiedBy, CreatedAt: row.CreatedAt,
		})
	}
	return items, nil
}

// ListStudentRecapsLive reads the period recap straight from the attendance log, so a saved
// attendance row is visible immediately while locked recaps keep their verified snapshot.
func (r *PostgresRepository) ListStudentRecapsLive(ctx context.Context, schoolID int64, month, year int16) ([]StudentRecap, error) {
	rows, err := r.queries.ListStudentAttendanceRecapsLive(ctx, db.ListStudentAttendanceRecapsLiveParams{
		SchoolID: schoolID, Bulan: month, Tahun: year,
	})
	if err != nil {
		return nil, err
	}

	items := make([]StudentRecap, 0, len(rows))
	for _, row := range rows {
		items = append(items, StudentRecap{
			ID: row.ID, StudentID: row.StudentID, StudentName: row.StudentName,
			ClassID: row.ClassID, ClassName: row.ClassName, Month: row.Bulan,
			Year: row.Tahun, TotalHadir: row.TotalHadir, TotalSakit: row.TotalSakit,
			TotalIzin: row.TotalIzin, TotalAlpa: row.TotalAlpa,
			AttendanceRate: row.PersentaseHadir, Status: row.StatusKunci,
			VerifiedBy: row.VerifiedBy, CreatedAt: row.CreatedAt,
		})
	}
	return items, nil
}

// ListStudentDailyAttendances returns the per-day rows of one student inside a period.
func (r *PostgresRepository) ListStudentDailyAttendances(ctx context.Context, studentID, schoolID int64, month, year int16) ([]StudentDailyAttendance, error) {
	rows, err := r.queries.ListStudentDailyAttendances(ctx, db.ListStudentDailyAttendancesParams{
		StudentID: studentID, SchoolID: schoolID, Bulan: int32(month), Tahun: int32(year),
	})
	if err != nil {
		return nil, err
	}

	items := make([]StudentDailyAttendance, 0, len(rows))
	for _, row := range rows {
		items = append(items, StudentDailyAttendance{
			Tanggal: row.Tanggal.Format("2006-01-02"), Status: row.Status, Keterangan: row.Keterangan,
		})
	}
	return items, nil
}

// StudentRecapStatus reports the lock state of one recap row inside the school scope.
func (r *PostgresRepository) StudentRecapStatus(ctx context.Context, id, schoolID int64) (string, error) {
	return r.queries.StudentAttendanceRecapStatus(ctx, db.StudentAttendanceRecapStatusParams{
		ID: id, SchoolID: schoolID,
	})
}

func (r *PostgresRepository) VerifyStudentRecap(ctx context.Context, id, schoolID, userID int64) (Verification, error) {
	row, err := r.queries.VerifyStudentAttendanceRecap(ctx, db.VerifyStudentAttendanceRecapParams{
		ID: id, SchoolID: schoolID, UserID: &userID,
	})
	if err != nil {
		return Verification{}, err
	}
	return Verification{ID: row.ID, Status: row.StatusKunci, VerifiedBy: row.VerifiedBy}, nil
}

func (r *PostgresRepository) GenerateStaffRecaps(ctx context.Context, schoolID int64, month, year int16) error {
	_, err := r.queries.GenerateStaffAttendanceRecaps(ctx, db.GenerateStaffAttendanceRecapsParams{
		Bulan: month, Tahun: year, SchoolID: schoolID,
	})
	return err
}

func (r *PostgresRepository) ListStaffRecaps(ctx context.Context, schoolID int64, month, year int16) ([]StaffRecap, error) {
	rows, err := r.queries.ListStaffAttendanceRecaps(ctx, db.ListStaffAttendanceRecapsParams{
		SchoolID: schoolID, Bulan: month, Tahun: year,
	})
	if err != nil {
		return nil, err
	}
	items := make([]StaffRecap, 0, len(rows))
	for _, row := range rows {
		items = append(items, StaffRecap{
			ID: row.ID, StaffID: row.StaffID, StaffName: row.StaffName, NIP: row.Nip,
			Month: row.Bulan, Year: row.Tahun, TotalWorkdays: row.TotalHariKerja,
			TotalHadir: row.TotalHadir, TotalTerlambat: row.TotalTerlambat,
			TotalIzin: row.TotalIzin, TotalSakit: row.TotalSakit, TotalAlpa: row.TotalAlpa,
			AttendanceRate: row.PersentaseHadir, Status: row.StatusKunci,
			VerifiedBy: row.VerifiedBy, CreatedAt: row.CreatedAt,
		})
	}
	return items, nil
}

func (r *PostgresRepository) StaffRecapStatus(ctx context.Context, id, schoolID int64) (string, error) {
	return r.queries.StaffAttendanceRecapStatus(ctx, db.StaffAttendanceRecapStatusParams{
		ID: id, SchoolID: schoolID,
	})
}

func (r *PostgresRepository) VerifyStaffRecap(ctx context.Context, id, schoolID, userID int64) (Verification, error) {
	row, err := r.queries.VerifyStaffAttendanceRecap(ctx, db.VerifyStaffAttendanceRecapParams{
		ID: id, SchoolID: schoolID, UserID: &userID,
	})
	if err != nil {
		return Verification{}, err
	}
	return Verification{ID: row.ID, Status: row.StatusKunci, VerifiedBy: row.VerifiedBy}, nil
}
