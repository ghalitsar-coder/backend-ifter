package masterdata

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type peopleTestRepository struct {
	PeopleRepository
	provision func(context.Context, int64, StaffInput, string) (Staff, error)
	enroll    func(context.Context, int64, int64, EnrollmentInput, time.Time) (Student, error)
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
