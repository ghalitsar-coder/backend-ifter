package masterdata

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type peopleTestRepository struct {
	PeopleRepository
	provision func(context.Context, int64, StaffInput, string) (Staff, error)
	enroll    func(context.Context, int64, int64, EnrollmentInput, time.Time) (Student, error)
	update    func(context.Context, int64, int64, StudentUpdateInput) (Student, error)
	profile   func(context.Context, int64, int64, StaffProfileInput) (Staff, error)
}

func (r peopleTestRepository) UpdateStudent(ctx context.Context, schoolID, studentID int64, in StudentUpdateInput) (Student, error) {
	return r.update(ctx, schoolID, studentID, in)
}

func (r peopleTestRepository) UpdateStaffProfile(ctx context.Context, schoolID, staffID int64, in StaffProfileInput) (Staff, error) {
	return r.profile(ctx, schoolID, staffID, in)
}

func (r peopleTestRepository) CreateStaff(ctx context.Context, schoolID int64, in StaffInput, hash string) (Staff, error) {
	return r.provision(ctx, schoolID, in, hash)
}

func (r peopleTestRepository) ChangeEnrollment(ctx context.Context, schoolID, studentID int64, in EnrollmentInput, date time.Time) (Student, error) {
	return r.enroll(ctx, schoolID, studentID, in, date)
}

func TestProvisionStaffNormalizesRolesAndHashesPassword(t *testing.T) {
	const password = "operator-test-password"
	service := NewPeopleService(peopleTestRepository{
		provision: func(_ context.Context, schoolID int64, in StaffInput, hash string) (Staff, error) {
			if schoolID != 7 || in.Username != "guru@example.test" || in.Nama != "Ibu Sari" || in.Password != "" {
				t.Fatalf("normalized provisioning input = %+v for school %d", in, schoolID)
			}
			if !slices.Equal(in.Roles, []string{"guru", "tu"}) {
				t.Fatalf("roles = %v, want [guru tu]", in.Roles)
			}
			if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
				t.Fatalf("password hash could not authenticate: %v", err)
			}
			return Staff{ID: 12}, nil
		},
	})
	staff, err := service.CreateStaff(context.Background(), 7, StaffInput{
		Username: " Guru@Example.Test ", Password: password, Nama: " Ibu Sari ",
		Roles: []string{"tu", "guru"},
	})
	if err != nil || staff.ID != 12 {
		t.Fatalf("CreateStaff() = %+v, %v", staff, err)
	}
}

func TestProvisionStaffRejectsPrivilegedDuplicateAndEmptyRoles(t *testing.T) {
	service := NewPeopleService(peopleTestRepository{})
	for _, roles := range [][]string{nil, {"admin"}, {"guru", "guru"}, {"guru", "other"}} {
		_, err := service.CreateStaff(context.Background(), 7, StaffInput{
			Username: "guru", Password: "operator-test-password", Nama: "Ibu Sari", Roles: roles,
		})
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("CreateStaff(roles %v) error = %v, want invalid input", roles, err)
		}
	}
}

func TestUpdateStudentNormalizesAndRejectsBadGender(t *testing.T) {
	var seen StudentUpdateInput
	service := NewPeopleService(peopleTestRepository{
		update: func(_ context.Context, schoolID, studentID int64, in StudentUpdateInput) (Student, error) {
			if schoolID != 7 || studentID != 11 || in.NIS != "N1" || in.Nama != "Ayu" ||
				in.JenisKelamin != "P" || in.NISN != nil || in.NoHPOrtu == nil || *in.NoHPOrtu != "0812" {
				t.Fatalf("normalized student update = %+v for school %d student %d", in, schoolID, studentID)
			}
			seen = in
			return Student{ID: studentID}, nil
		},
	})
	nisn := "   "
	phone := " 0812 "
	updated, err := service.UpdateStudent(context.Background(), 7, 11, StudentUpdateInput{
		NIS: " N1 ", Nama: " Ayu ", JenisKelamin: " p ", NISN: &nisn, NoHPOrtu: &phone,
	})
	if err != nil || updated.ID != 11 || seen.NISN != nil {
		t.Fatalf("UpdateStudent() = %+v, %v (seen %+v)", updated, err, seen)
	}
	if _, err := service.UpdateStudent(context.Background(), 7, 11, StudentUpdateInput{
		NIS: "N1", Nama: "Ayu", JenisKelamin: "X",
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("UpdateStudent(bad gender) error = %v, want invalid input", err)
	}
}

func TestUpdateStaffProfileTrimsAndValidatesLength(t *testing.T) {
	var seen StaffProfileInput
	service := NewPeopleService(peopleTestRepository{
		profile: func(_ context.Context, schoolID, staffID int64, in StaffProfileInput) (Staff, error) {
			if schoolID != 7 || staffID != 12 || in.Nama != "Ibu Sari" || in.NIP == nil ||
				*in.NIP != "1987" || in.Jabatan != nil {
				t.Fatalf("normalized staff profile = %+v for school %d staff %d", in, schoolID, staffID)
			}
			seen = in
			return Staff{ID: staffID}, nil
		},
	})
	nip := " 1987 "
	jabatan := "   "
	staff, err := service.UpdateStaffProfile(context.Background(), 7, 12, StaffProfileInput{
		Nama: " Ibu Sari ", NIP: &nip, Jabatan: &jabatan,
	})
	if err != nil || staff.ID != 12 || seen.Jabatan != nil {
		t.Fatalf("UpdateStaffProfile() = %+v, %v (seen %+v)", staff, err, seen)
	}
	if _, err := service.UpdateStaffProfile(context.Background(), 7, 12, StaffProfileInput{
		Nama: strings.Repeat("x", 101),
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("UpdateStaffProfile(long name) error = %v, want invalid input", err)
	}
}

func TestChangeEnrollmentParsesDateAndPreservesExpectedClass(t *testing.T) {
	expected := int64(3)
	service := NewPeopleService(peopleTestRepository{
		enroll: func(_ context.Context, schoolID, studentID int64, in EnrollmentInput, date time.Time) (Student, error) {
			if schoolID != 7 || studentID != 11 || in.ClassID != 4 || in.ExpectedClassID == nil ||
				*in.ExpectedClassID != expected || date.Format("2006-01-02") != "2026-09-22" {
				t.Fatalf("enrollment = %+v, %v for school %d student %d", in, date, schoolID, studentID)
			}
			return Student{ID: studentID}, nil
		},
	})
	_, err := service.ChangeEnrollment(context.Background(), 7, 11, EnrollmentInput{
		ClassID: 4, TglMasuk: "2026-09-22", ExpectedClassID: &expected,
	})
	if err != nil {
		t.Fatal(err)
	}
}
