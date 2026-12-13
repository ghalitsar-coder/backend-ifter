package discipline

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type disciplineFixture struct {
	actor                            Actor
	classID, otherClassID, studentID int64
	typeID                           int64
}

func insertDisciplineFixture(t *testing.T, pool *pgxpool.Pool) disciplineFixture {
	t.Helper()
	ctx := context.Background()
	insert := func(query string, args ...any) int64 {
		var id int64
		if err := pool.QueryRow(ctx, query, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	npsn := fmt.Sprintf("%08d", 10000000+rand.IntN(90000000))
	school := insert(`INSERT INTO schools (npsn, nama, jenjang) VALUES ($1, 'Discipline fixture', 'SD') RETURNING id`, npsn)
	year := insert(`INSERT INTO academic_years (school_id, nama, semester, tgl_mulai, tgl_selesai) VALUES ($1, '2026/2027', 'ganjil', '2026-07-01', '2026-12-31') RETURNING id`, school)
	class := insert(`INSERT INTO classes (academic_year_id, nama_kelas, tingkat) VALUES ($1, '1A', 1) RETURNING id`, year)
	otherClass := insert(`INSERT INTO classes (academic_year_id, nama_kelas, tingkat) VALUES ($1, '1B', 1) RETURNING id`, year)
	student := insert(`INSERT INTO students (school_id, nama, jenis_kelamin) VALUES ($1, 'Fixture student', 'P') RETURNING id`, school)
	insert(`INSERT INTO class_enrollments (class_id, student_id, tgl_masuk) VALUES ($1, $2, '2026-07-01') RETURNING id`, class, student)
	user := insert(`INSERT INTO users (school_id, username, password_hash) VALUES ($1, $2, 'fixture') RETURNING id`, school, "discipline-"+npsn)
	insert(`INSERT INTO staff (user_id, nama) VALUES ($1, 'Inspector fixture') RETURNING id`, user)
	typeID := insert(`INSERT INTO violation_types (school_id, kode, nama, kategori, poin_default) VALUES ($1, 'TEST-01', 'Fixture violation', 'atribut', 3) RETURNING id`, school)
	t.Cleanup(func() {
		statements := []struct {
			query string
			id    int64
		}{
			{`DELETE FROM parent_summons WHERE school_id = $1`, school},
			{`DELETE FROM student_violations WHERE school_id = $1`, school},
			{`DELETE FROM discipline_inspections WHERE school_id = $1`, school},
			{`DELETE FROM violation_types WHERE school_id = $1`, school},
			{`DELETE FROM class_enrollments WHERE student_id = $1`, student},
			{`DELETE FROM students WHERE id = $1`, student},
			{`DELETE FROM classes WHERE academic_year_id = $1`, year},
			{`DELETE FROM academic_years WHERE id = $1`, year},
			{`DELETE FROM staff WHERE user_id = $1`, user},
			{`DELETE FROM users WHERE id = $1`, user},
			{`DELETE FROM schools WHERE id = $1`, school},
		}
		for _, cleanup := range statements {
			if _, err := pool.Exec(ctx, cleanup.query, cleanup.id); err != nil {
				t.Error(err)
			}
		}
	})
	return disciplineFixture{actor: Actor{UserID: user, SchoolID: school, Roles: []string{"kesiswaan"}}, classID: class, otherClassID: otherClass, studentID: student, typeID: typeID}
}

func TestPostgresInspectionIntegrity(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	local := insertDisciplineFixture(t, pool)
	other := insertDisciplineFixture(t, pool)
	svc := NewService(NewPostgresRepository(pool))
	const day = "2026-11-23"
	item := CreateInspectionViolationItem{StudentID: local.studentID, ViolationTypeID: local.typeID}
	input := CreateInspectionInput{ClassID: local.classID, Tanggal: day, JumlahDiperiksa: 1, Violations: []CreateInspectionViolationItem{item}}
	inspection, err := svc.CreateInspection(ctx, local.actor, input)
	if err != nil || len(inspection.Violations) != 1 {
		t.Fatalf("initial inspection: %+v, %v", inspection, err)
	}
	original := inspection.Violations[0]
	if _, err := svc.UpdateFollowup(ctx, local.actor, original.ID, "Dipantau BK"); err != nil {
		t.Fatal(err)
	}

	t.Run("retains known violations on retry and edit", func(t *testing.T) {
		retried, err := svc.CreateInspection(ctx, local.actor, input)
		assertRetainedViolation(t, retried, original, err)

		changedPoints := int32(99)
		item.Poin = &changedPoints
		conflicting := input
		conflicting.Violations = []CreateInspectionViolationItem{item}
		if _, err := svc.CreateInspection(ctx, local.actor, conflicting); !errors.Is(err, ErrConflict) {
			t.Fatalf("retry with changed points: got %v, want conflict", err)
		}
		updated, err := svc.UpdateInspection(ctx, local.actor, inspection.ID, UpdateInspectionInput{
			Tanggal: "2026-11-24", JumlahDiperiksa: 1, Violations: []CreateInspectionViolationItem{item},
		})
		assertRetainedViolation(t, updated, original, err)
		if updated.Violations[0].Tanggal.Time().Format(dateLayout) != "2026-11-24" {
			t.Fatalf("linked violation did not follow changed inspection date: %+v", updated.Violations[0])
		}
	})

	t.Run("requires checked students to belong to the class", func(t *testing.T) {
		wrongClass := CreateInspectionInput{ClassID: local.otherClassID, Tanggal: day, JumlahDiperiksa: 1, Violations: []CreateInspectionViolationItem{item}}
		if _, err := svc.CreateInspection(ctx, local.actor, wrongClass); !errors.Is(err, ErrInvalidStudent) {
			t.Errorf("wrong class create: got %v, want invalid student", err)
		}
		wrongSchool := CreateInspectionViolationItem{StudentID: other.studentID, ViolationTypeID: local.typeID}
		if _, err := svc.UpdateInspection(ctx, local.actor, inspection.ID, UpdateInspectionInput{
			Tanggal: day, JumlahDiperiksa: 1, Violations: []CreateInspectionViolationItem{wrongSchool},
		}); !errors.Is(err, ErrInvalidStudent) {
			t.Errorf("wrong school update: got %v, want invalid student", err)
		}
	})

	t.Run("requires inspection context to match the direct violation", func(t *testing.T) {
		otherInspection, err := svc.CreateInspection(ctx, other.actor, CreateInspectionInput{ClassID: other.classID, Tanggal: day, JumlahDiperiksa: 1})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := svc.RecordViolation(ctx, local.actor, RecordViolationInput{
			InspectionID: &otherInspection.ID, StudentID: local.studentID, ViolationTypeID: local.typeID, Tanggal: day,
		}); err == nil {
			t.Fatal("accepted a direct violation without a matching inspection context")
		}
		if _, err := svc.UpdateViolation(ctx, local.actor, original.ID, UpdateViolationInput{
			ViolationTypeID: local.typeID, Tanggal: day,
		}); !errors.Is(err, ErrInvalidInspection) {
			t.Errorf("changed child date independently of its inspection: %v", err)
		}
	})

	t.Run("refuses to clear a recorded follow-up through checklist editing", func(t *testing.T) {
		extraType, err := svc.CreateViolationType(ctx, local.actor, UpsertViolationTypeInput{
			Kode: "TEST-02", Nama: "Second violation", Kategori: "atribut", PoinDefault: 2,
		})
		if err != nil {
			t.Fatal(err)
		}
		extra := CreateInspectionViolationItem{StudentID: local.studentID, ViolationTypeID: extraType.ID}
		input := UpdateInspectionInput{Tanggal: "2026-11-24", JumlahDiperiksa: 1, Violations: []CreateInspectionViolationItem{item, extra}}
		withExtra, err := svc.UpdateInspection(ctx, local.actor, inspection.ID, input)
		if err != nil || len(withExtra.Violations) != 2 {
			t.Fatalf("could not add untracked violation: %+v, %v", withExtra, err)
		}
		input.Violations = []CreateInspectionViolationItem{}
		if _, err := svc.UpdateInspection(ctx, local.actor, inspection.ID, input); !errors.Is(err, ErrConflict) {
			t.Errorf("clearing a checklist with follow-up: got %v, want conflict", err)
		}
		all, err := svc.ListInspections(ctx, local.actor, ListInspectionsFilter{ClassID: &local.classID})
		if err != nil || len(all) != 1 || len(all[0].Violations) != 2 {
			t.Fatalf("failed clear must leave both violations intact: %+v, %v", all, err)
		}
		input.Violations = []CreateInspectionViolationItem{item}
		withoutExtra, err := svc.UpdateInspection(ctx, local.actor, inspection.ID, input)
		assertRetainedViolation(t, withoutExtra, original, err)
	})

	t.Run("keeps historical inspections after a transfer", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `UPDATE class_enrollments SET status = 'pindah' WHERE student_id = $1`, local.studentID); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO class_enrollments (class_id, student_id, tgl_masuk) VALUES ($1, $2, '2026-12-01')`, other.otherClassID, local.studentID); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := pool.Exec(ctx, `DELETE FROM class_enrollments WHERE class_id = $1 AND student_id = $2`, other.otherClassID, local.studentID); err != nil {
				t.Error(err)
			}
		})
		note := "Catatan pemeriksaan diperbarui"
		updated, err := svc.UpdateInspection(ctx, local.actor, inspection.ID, UpdateInspectionInput{
			Tanggal: "2026-11-24", JumlahDiperiksa: 1, Catatan: &note,
		})
		assertRetainedViolation(t, updated, original, err)
		if label := updated.Violations[0].NamaKelas; label == nil || *label != "1A" {
			t.Errorf("historical class: %v, want original class", label)
		}
		if _, err := svc.CreateInspection(ctx, local.actor, CreateInspectionInput{
			ClassID: local.classID, Tanggal: "2026-12-02", JumlahDiperiksa: 1,
			Violations: []CreateInspectionViolationItem{item},
		}); !errors.Is(err, ErrInvalidStudent) {
			t.Errorf("added a violation for a transferred student: %v", err)
		}
		if _, err := svc.RecordViolation(ctx, local.actor, RecordViolationInput{
			StudentID: local.studentID, ViolationTypeID: local.typeID, Tanggal: "2026-12-02",
		}); !errors.Is(err, ErrInvalidStudent) {
			t.Errorf("recorded a direct violation after the student transferred schools: %v", err)
		}
	})
}

func TestPostgresViolationRetainsIncidentClassAfterTransfer(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	fixture := insertDisciplineFixture(t, pool)
	svc := NewService(NewPostgresRepository(pool))
	violation, err := svc.RecordViolation(ctx, fixture.actor, RecordViolationInput{
		StudentID: fixture.studentID, ViolationTypeID: fixture.typeID, Tanggal: "2026-11-23",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE class_enrollments SET status = 'pindah' WHERE student_id = $1`, fixture.studentID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO class_enrollments (class_id, student_id, tgl_masuk)
		VALUES ($1, $2, '2026-12-01')`, fixture.otherClassID, fixture.studentID); err != nil {
		t.Fatal(err)
	}
	got, err := svc.ListViolations(ctx, fixture.actor, ListViolationsFilter{ClassID: &fixture.classID})
	if err != nil || len(got) != 1 || got[0].ID != violation.ID || got[0].IncidentClassID == nil || *got[0].IncidentClassID != fixture.classID || got[0].IncidentGrade == nil || *got[0].IncidentGrade != 1 || got[0].NamaKelas == nil || *got[0].NamaKelas != "1A" {
		t.Fatalf("historical violations for class 1A = %+v, %v", got, err)
	}
}

func assertRetainedViolation(t *testing.T, inspection DisciplineInspection, original StudentViolation, err error) {
	t.Helper()
	if err != nil || len(inspection.Violations) != 1 {
		t.Fatalf("inspection with one retained violation: %+v, %v", inspection, err)
	}
	got := inspection.Violations[0]
	if got.ID != original.ID || got.Poin != original.Poin || got.TindakLanjut == nil || *got.TindakLanjut != "Dipantau BK" {
		t.Fatalf("retained violation changed identity, points or follow-up: %+v", got)
	}
}

func TestPostgresViolationMutationRollsBackWhenDetailReadFails(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	svc := NewService(NewPostgresRepository(pool))
	const day = "2026-11-25"

	for _, test := range []struct {
		name        string
		detailReads int
		mutate      func(context.Context, *Service, disciplineFixture, int64) error
	}{
		{"record", 1, func(ctx context.Context, svc *Service, fixture disciplineFixture, _ int64) error {
			_, err := svc.RecordViolation(ctx, fixture.actor, RecordViolationInput{
				StudentID: fixture.studentID, ViolationTypeID: fixture.typeID, Tanggal: day,
			})
			return err
		}},
		{"update", 2, func(ctx context.Context, svc *Service, fixture disciplineFixture, id int64) error {
			points := int32(8)
			_, err := svc.UpdateViolation(ctx, fixture.actor, id, UpdateViolationInput{
				ViolationTypeID: fixture.typeID, Poin: &points, Tanggal: day,
			})
			return err
		}},
		{"follow-up", 1, func(ctx context.Context, svc *Service, fixture disciplineFixture, id int64) error {
			_, err := svc.UpdateFollowup(ctx, fixture.actor, id, "Follow-up update")
			return err
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := insertDisciplineFixture(t, pool)
			baseline, err := svc.RecordViolation(ctx, fixture.actor, RecordViolationInput{
				StudentID: fixture.studentID, ViolationTypeID: fixture.typeID, Tanggal: day,
			})
			if err != nil {
				t.Fatal(err)
			}
			writeCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			config, err := pgxpool.ParseConfig(dsn)
			if err != nil {
				t.Fatal(err)
			}
			config.ConnConfig.Tracer = &cancelViolationDetailRead{remaining: test.detailReads, cancel: cancel}
			faultPool, err := pgxpool.NewWithConfig(ctx, config)
			if err != nil {
				t.Fatal(err)
			}
			defer faultPool.Close()
			if err := test.mutate(writeCtx, NewService(NewPostgresRepository(faultPool)), fixture, baseline.ID); !errors.Is(err, context.Canceled) {
				t.Errorf("mutation error: got %v, want canceled detail read", err)
			}
			rows, err := svc.ListViolations(ctx, fixture.actor, ListViolationsFilter{})
			if err != nil || len(rows) != 1 || rows[0].ID != baseline.ID || rows[0].Poin != baseline.Poin || rows[0].TindakLanjut != nil {
				t.Fatalf("mutation persisted despite canceled detail read: %+v, %v", rows, err)
			}
		})
	}
}

type cancelViolationDetailRead struct {
	remaining int
	cancel    context.CancelFunc
}

func (t *cancelViolationDetailRead) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if strings.Contains(data.SQL, "-- name: GetStudentViolationByID :one") {
		t.remaining--
		if t.remaining == 0 {
			t.cancel()
		}
	}
	return ctx
}

func (*cancelViolationDetailRead) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func TestConcurrentSummonsNumbers(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	local := insertDisciplineFixture(t, pool)
	svc := NewService(NewPostgresRepository(pool))
	key := "b8bebf96-d244-4192-b7db-327668f80763"
	input := CreateParentSummonsInput{StudentID: local.studentID, TanggalSurat: "2026-11-23", JadwalPertemuan: "2026-11-25T09:00", Ruangan: "Ruang BK", Alasan: "Konsultasi", RequestKey: &key}
	type result struct {
		letter ParentSummons
		err    error
	}
	results := make(chan result, 2)
	for i := 0; i < 2; i++ {
		go func() { v, e := svc.CreateParentSummons(ctx, local.actor, input); results <- result{v, e} }()
	}
	a, b := <-results, <-results
	if a.err != nil || b.err != nil || a.letter.ID != b.letter.ID || a.letter.NomorSurat != "001/KESISWAAN/11/2026" {
		t.Fatalf("concurrent submissions: %+v, %+v", a, b)
	}
	input.Alasan = "Changed"
	if _, err := svc.CreateParentSummons(ctx, local.actor, input); !errors.Is(err, ErrConflict) {
		t.Fatalf("changed replay: %v", err)
	}
	next := "a0dfab06-b692-4bb0-9861-f97236c5948e"
	input.RequestKey = &next
	v, err := svc.CreateParentSummons(ctx, local.actor, input)
	if err != nil || v.NomorSurat != "002/KESISWAAN/11/2026" {
		t.Fatalf("next number: %+v %v", v, err)
	}
}

func TestCounselingRejectsStaleEditor(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires test database")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	f := insertDisciplineFixture(t, pool)
	svc := NewService(NewPostgresRepository(pool))
	row, err := svc.CreateCounselingRecord(ctx, f.actor, CreateCounselingInput{StudentID: f.studentID, Tanggal: "2026-11-23", Topik: "Awal", Status: "scheduled"})
	if err != nil || row.Revision != 1 {
		t.Fatalf("create: %+v %v", row, err)
	}
	edit := UpdateCounselingInput{Tanggal: "2026-11-23", Topik: "Pertemuan", Status: "ongoing", ExpectedRevision: row.Revision}
	saved, err := svc.UpdateCounselingRecord(ctx, f.actor, row.ID, edit)
	if err != nil || saved.Revision != 2 {
		t.Fatalf("save: %+v %v", saved, err)
	}
	edit.Topik = "Stale"
	if _, err = svc.UpdateCounselingRecord(ctx, f.actor, row.ID, edit); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale update: %v", err)
	}
	if err = svc.DeleteCounselingRecord(ctx, f.actor, row.ID, row.Revision); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale delete: %v", err)
	}
	if err = svc.DeleteCounselingRecord(ctx, f.actor, row.ID, saved.Revision); err != nil {
		t.Fatal(err)
	}
}
