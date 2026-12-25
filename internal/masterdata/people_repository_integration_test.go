package masterdata

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/ghalitsar-coder/backend-ifter/internal/auth"
)

func TestPostgresPeopleTransactions(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	suffix := time.Now().UnixNano() % 1000000
	first, classes := peopleFixtureSchool(t, ctx, pool, fmt.Sprintf("71%06d", suffix))
	second, otherClasses := peopleFixtureSchool(t, ctx, pool, fmt.Sprintf("72%06d", suffix))
	repo := NewPeoplePostgresRepository(pool)
	service := NewPeopleService(repo)

	t.Run("isolates identifiers and preserves enrollment history", func(t *testing.T) {
		nisn := "I" + fmt.Sprint(suffix)
		input := StudentInput{
			NIS: "N" + fmt.Sprint(suffix), NISN: &nisn, Nama: "Ayu Uji",
			JenisKelamin: "P", ClassID: classes[0], TglMasuk: "2026-07-01",
		}
		created, err := service.CreateStudent(ctx, first, input)
		if err != nil || created.ClassID == nil || *created.ClassID != classes[0] {
			t.Fatalf("create student = %+v, %v", created, err)
		}
		if _, err := service.CreateStudent(ctx, first, input); !errors.Is(err, ErrConflict) {
			t.Fatalf("duplicate NIS and NISN in same school error = %v", err)
		}
		input.ClassID = otherClasses[0]
		if _, err := service.CreateStudent(ctx, first, input); !errors.Is(err, ErrInvalidRelation) {
			t.Fatalf("create with foreign class error = %v", err)
		}
		foreign, err := service.CreateStudent(ctx, second, input)
		if err != nil || foreign.ID == created.ID {
			t.Fatalf("same identifiers in separate school = %+v, %v", foreign, err)
		}
		if _, err := service.ChangeEnrollment(ctx, second, created.ID, EnrollmentInput{
			ClassID: otherClasses[1], TglMasuk: "2026-08-01",
		}); !errors.Is(err, ErrNotFound) {
			t.Fatalf("move a foreign student error = %v", err)
		}

		move := EnrollmentInput{ClassID: classes[1], TglMasuk: "2026-08-01", ExpectedClassID: &classes[0]}
		if _, err := service.ChangeEnrollment(ctx, first, created.ID, move); err != nil {
			t.Fatal(err)
		}
		replayed, err := service.ChangeEnrollment(ctx, first, created.ID, move)
		if err != nil || replayed.ClassID == nil || *replayed.ClassID != classes[1] ||
			replayed.TglMasuk == nil || *replayed.TglMasuk != move.TglMasuk {
			t.Fatalf("exact replay = %+v, %v", replayed, err)
		}
		if _, err := service.ChangeEnrollment(ctx, first, created.ID, EnrollmentInput{
			ClassID: classes[2], TglMasuk: "2026-09-01", ExpectedClassID: &classes[0],
		}); !errors.Is(err, ErrConflict) {
			t.Fatalf("stale move error = %v", err)
		}
		if _, err := service.ChangeEnrollment(ctx, first, created.ID, EnrollmentInput{
			ClassID: classes[0], TglMasuk: "2026-09-01", ExpectedClassID: &classes[1],
		}); !errors.Is(err, ErrConflict) {
			t.Fatalf("reactivate archived class error = %v", err)
		}
		var active, archived int
		if err := pool.QueryRow(ctx, `
			SELECT count(*) FILTER (WHERE class_id = $2 AND status = 'aktif'),
			       count(*) FILTER (WHERE class_id = $3 AND status = 'pindah')
			FROM class_enrollments WHERE student_id = $1`, created.ID, classes[1], classes[0]).
			Scan(&active, &archived); err != nil || active != 1 || archived != 1 {
			t.Fatalf("kept active and archived enrollments = %d/%d, %v", active, archived, err)
		}

		var unassignedID int64
		if err := pool.QueryRow(ctx, `
			INSERT INTO students (school_id, nama, jenis_kelamin)
			VALUES ($1, 'Belum Masuk', 'L') RETURNING id`, first).Scan(&unassignedID); err != nil {
			t.Fatal(err)
		}
		students, err := service.ListStudents(ctx, first)
		if err != nil || len(students) != 2 || students[0].ID != created.ID || students[1].ID != unassignedID ||
			students[1].ClassID != nil || students[1].TglMasuk != nil {
			t.Fatalf("list students = %+v, %v", students, err)
		}
		if _, err := service.ChangeEnrollment(ctx, first, unassignedID, EnrollmentInput{
			ClassID: classes[2], TglMasuk: "2027-01-01",
		}); !errors.Is(err, ErrInvalidRelation) {
			t.Fatalf("assign outside term error = %v", err)
		}
		if _, err := service.ChangeEnrollment(ctx, first, unassignedID, EnrollmentInput{
			ClassID: classes[2], TglMasuk: "2026-11-01",
		}); err != nil {
			t.Fatalf("assign unassigned student = %v", err)
		}
	})

	t.Run("updates a student identity and deactivates without hard delete", func(t *testing.T) {
		input := StudentInput{
			NIS: "U" + fmt.Sprint(suffix), Nama: "Budi Uji", JenisKelamin: "L",
			ClassID: classes[0], TglMasuk: "2026-07-01",
		}
		created, err := service.CreateStudent(ctx, first, input)
		if err != nil {
			t.Fatal(err)
		}
		phone := "0812" + fmt.Sprint(suffix)
		updated, err := service.UpdateStudent(ctx, first, created.ID, StudentUpdateInput{
			NIS: "U" + fmt.Sprint(suffix), Nama: "Budi Diperbarui", JenisKelamin: "L", NoHPOrtu: &phone,
		})
		if err != nil || updated.Nama != "Budi Diperbarui" || updated.NoHPOrtu == nil || *updated.NoHPOrtu != phone {
			t.Fatalf("update student = %+v, %v", updated, err)
		}
		if _, err := service.UpdateStudent(ctx, second, created.ID, StudentUpdateInput{
			NIS: "U" + fmt.Sprint(suffix), Nama: "Foreign", JenisKelamin: "L",
		}); !errors.Is(err, ErrNotFound) {
			t.Fatalf("cross-school update error = %v, want not found", err)
		}
		stopped, err := service.DeactivateStudent(ctx, first, created.ID)
		if err != nil || stopped.IsActive {
			t.Fatalf("deactivate student = %+v, %v", stopped, err)
		}
		if _, err := service.DeactivateStudent(ctx, first, created.ID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("repeat deactivate error = %v, want not found", err)
		}
		var status string
		if err := pool.QueryRow(ctx, `SELECT status FROM class_enrollments WHERE student_id=$1`, created.ID).
			Scan(&status); err != nil || status != "keluar" {
			t.Fatalf("closed enrollment status = %q, %v", status, err)
		}
		var stillThere bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM students WHERE id=$1)`, created.ID).
			Scan(&stillThere); err != nil || !stillThere {
			t.Fatalf("deactivated student was hard deleted: %t, %v", stillThere, err)
		}
	})

	t.Run("provisions a staff account and rolls back unavailable roles", func(t *testing.T) {
		username := fmt.Sprintf("people-%d", suffix)
		const password = "integration-only-password"
		in := StaffInput{Username: username, Password: password, Nama: "Guru Uji", Roles: []string{"tu", "guru"}}
		created, err := service.CreateStaff(ctx, first, in)
		if err != nil || !slices.Equal(created.Roles, []string{"guru", "tu"}) || !created.IsActive {
			t.Fatalf("create staff = %+v, %v", created, err)
		}
		in.Password = "changed-test-password"
		if _, err := service.CreateStaff(ctx, second, in); !errors.Is(err, ErrConflict) {
			t.Fatalf("duplicate username error = %v", err)
		}
		var stored string
		if err := pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE username = $1 AND school_id = $2`,
			username, first).Scan(&stored); err != nil || bcrypt.CompareHashAndPassword([]byte(stored), []byte(password)) != nil {
			t.Fatalf("original login secret was not preserved: %v", err)
		}
		ungranted := username + "-missing-role"
		if _, err := repo.CreateStaff(ctx, second, StaffInput{
			Username: ungranted, Nama: "Uncommitted fixture", Roles: []string{"guru", "missing_fixture_role"},
		}, stored); !errors.Is(err, ErrInvalidRelation) {
			t.Fatalf("partial role grant error = %v", err)
		}
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)`, ungranted).
			Scan(&exists); err != nil || exists {
			t.Fatalf("partially granted account exists = %t, %v", exists, err)
		}
		if staff, err := service.ListStaff(ctx, second); err != nil || len(staff) != 0 {
			t.Fatalf("foreign school staff = %+v, %v", staff, err)
		}
		staff, err := service.ListStaff(ctx, first)
		if err != nil || len(staff) != 1 || staff[0].ID != created.ID {
			t.Fatalf("school staff = %+v, %v", staff, err)
		}

		reset := StaffPasswordResetInput{Password: "replacement-password-fixture", ExpectedAuthVersion: created.AuthVersion}
		authRepo := auth.NewPostgresRepository(pool)
		account, err := authRepo.FindByUsername(ctx, username)
		if err != nil {
			t.Fatal(err)
		}
		sessionID := uuid.New()
		if roles, err := authRepo.FindSessionRoles(ctx, account.ID, first, created.AuthVersion, sessionID); err != nil || len(roles) == 0 {
			t.Fatalf("session before reset = %v, %v", roles, err)
		}
		if _, err := service.ResetStaffPassword(ctx, second, created.ID, reset); !errors.Is(err, ErrNotFound) {
			t.Fatalf("cross-school reset error = %v, want not found", err)
		}
		recovered, err := service.ResetStaffPassword(ctx, first, created.ID, reset)
		if err != nil || recovered.AuthVersion != created.AuthVersion+1 {
			t.Fatalf("recovered account = %+v, %v", recovered, err)
		}
		if roles, err := authRepo.FindSessionRoles(ctx, account.ID, first, created.AuthVersion, sessionID); err != nil || len(roles) != 0 {
			t.Fatalf("old session after reset = %v, %v", roles, err)
		}
		reset.Password = "must-not-overwrite-password"
		if _, err := service.ResetStaffPassword(ctx, first, created.ID, reset); !errors.Is(err, ErrConflict) {
			t.Fatalf("replayed password reset = %v, want conflict", err)
		}
		var hash string
		if err := pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE username = $1 AND school_id = $2`,
			username, first).Scan(&hash); err != nil ||
			bcrypt.CompareHashAndPassword([]byte(hash), []byte("replacement-password-fixture")) != nil {
			t.Fatalf("saved replacement password is unusable or was overwritten: %v", err)
		}
		change := StaffAccessInput{ExpectedAuthVersion: recovered.AuthVersion, Roles: []string{"guru"}}
		if _, err := service.UpdateStaffAccess(ctx, second, created.ID, change); !errors.Is(err, ErrNotFound) {
			t.Fatalf("cross-school role edit: %v", err)
		}
		changed, err := service.UpdateStaffAccess(ctx, first, created.ID, change)
		if err != nil || !slices.Equal(changed.Roles, change.Roles) || changed.AuthVersion <= recovered.AuthVersion {
			t.Fatalf("role change: %+v, %v", changed, err)
		}
		if roles, err := authRepo.FindSessionRoles(ctx, account.ID, first, recovered.AuthVersion, sessionID); err != nil || len(roles) != 0 {
			t.Fatalf("old session after role change: %v %v", roles, err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO user_roles (user_id,role_id)
			SELECT u.id,r.id FROM users u CROSS JOIN roles r WHERE u.username=$1 AND r.kode='admin'`, username); err != nil {
			t.Fatal(err)
		}
		reset.ExpectedAuthVersion = recovered.AuthVersion
		if _, err := service.ResetStaffPassword(ctx, first, created.ID, reset); !errors.Is(err, ErrNotFound) {
			t.Fatalf("administrator account reset error = %v, want not found", err)
		}
		if _, err := service.UpdateStaffAccess(ctx, first, created.ID, StaffAccessInput{ExpectedAuthVersion: changed.AuthVersion, Deactivate: true}); !errors.Is(err, ErrNotFound) {
			t.Fatalf("admin deactivation: %v", err)
		}
		if _, err := pool.Exec(ctx, `DELETE FROM user_roles WHERE user_id=$1 AND role_id=(SELECT id FROM roles WHERE kode='admin')`, account.ID); err != nil {
			t.Fatal(err)
		}
		if err := pool.QueryRow(ctx, `SELECT auth_version FROM users WHERE id=$1`, account.ID).Scan(&changed.AuthVersion); err != nil {
			t.Fatal(err)
		}
		stopped, err := service.UpdateStaffAccess(ctx, first, created.ID, StaffAccessInput{ExpectedAuthVersion: changed.AuthVersion, Deactivate: true})
		if err != nil || stopped.IsActive {
			t.Fatalf("deactivate: %+v %v", stopped, err)
		}
		if roles, err := authRepo.FindSessionRoles(ctx, account.ID, first, changed.AuthVersion, sessionID); err != nil || len(roles) != 0 {
			t.Fatalf("old session after deactivation: %v %v", roles, err)
		}
	})

	t.Run("updates a staff profile and keeps identifiers scoped", func(t *testing.T) {
		username := fmt.Sprintf("people-profile-%d", suffix)
		created, err := service.CreateStaff(ctx, first, StaffInput{
			Username: username, Password: "integration-only-password", Nama: "Guru Profil", Roles: []string{"guru"},
		})
		if err != nil {
			t.Fatal(err)
		}
		nip := fmt.Sprint(suffix)
		updated, err := service.UpdateStaffProfile(ctx, first, created.ID, StaffProfileInput{
			Nama: "Guru Profil Baru", NIP: &nip,
		})
		if err != nil || updated.Nama != "Guru Profil Baru" || updated.NIP == nil || *updated.NIP != nip {
			t.Fatalf("update staff profile = %+v, %v", updated, err)
		}
		if _, err := service.UpdateStaffProfile(ctx, second, created.ID, StaffProfileInput{Nama: "Foreign"}); !errors.Is(err, ErrNotFound) {
			t.Fatalf("cross-school staff update error = %v, want not found", err)
		}
		if _, err := service.UpdateStaffProfile(ctx, first, created.ID, StaffProfileInput{Nama: "Dup", NIP: &nip}); err != nil {
			t.Fatalf("replaying own nip = %v", err)
		}
	})
}

func peopleFixtureSchool(t *testing.T, ctx context.Context, pool *pgxpool.Pool, npsn string) (int64, []int64) {
	t.Helper()
	var schoolID, yearID int64
	if err := pool.QueryRow(ctx, `INSERT INTO schools (npsn, nama, jenjang) VALUES ($1, 'School people fixture', 'SD') RETURNING id`,
		npsn).Scan(&schoolID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, query := range []string{
			"DELETE FROM class_enrollments WHERE student_id IN (SELECT id FROM students WHERE school_id=$1)",
			"DELETE FROM students WHERE school_id=$1",
			"DELETE FROM staff WHERE user_id IN (SELECT id FROM users WHERE school_id=$1)",
			"DELETE FROM users WHERE school_id=$1",
			"DELETE FROM classes WHERE academic_year_id IN (SELECT id FROM academic_years WHERE school_id=$1)",
			"DELETE FROM academic_years WHERE school_id=$1",
			"DELETE FROM schools WHERE id=$1",
		} {
			if _, err := pool.Exec(context.Background(), query, schoolID); err != nil {
				t.Errorf("clean fixture school: %v", err)
			}
		}
	})
	if err := pool.QueryRow(ctx, `
		INSERT INTO academic_years (school_id, nama, semester, tgl_mulai, tgl_selesai, is_active)
		VALUES ($1, '2026/2027', 'ganjil', '2026-07-01', '2026-12-31', true) RETURNING id`,
		schoolID).Scan(&yearID); err != nil {
		t.Fatal(err)
	}
	classes := make([]int64, 3)
	for i, name := range []string{"1A", "1B", "1C"} {
		if err := pool.QueryRow(ctx, `INSERT INTO classes (academic_year_id, nama_kelas, tingkat) VALUES ($1, $2, 1) RETURNING id`,
			yearID, name).Scan(&classes[i]); err != nil {
			t.Fatal(err)
		}
	}
	return schoolID, classes
}
