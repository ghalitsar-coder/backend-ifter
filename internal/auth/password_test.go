package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type passwordSetter func(ctx context.Context, npsn, username, hash string) (int64, error)

func (f passwordSetter) SetPassword(ctx context.Context, npsn, username, hash string) (int64, error) {
	return f(ctx, npsn, username, hash)
}

func TestResetPasswordStoresBcryptHashForSpecifiedAccount(t *testing.T) {
	const password = "some-long-operator-password"
	repo := passwordSetter(func(_ context.Context, npsn, username, hash string) (int64, error) {
		if npsn != "12345678" || username != "teacher@example.test" {
			t.Fatalf("target = %s/%s", npsn, username)
		}
		if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
			t.Fatalf("stored value is not a bcrypt hash of the supplied password: %v", err)
		}
		return 12, nil
	})
	if err := ResetPassword(context.Background(), repo, "12345678", " Teacher@Example.Test ", password); err != nil {
		t.Fatal(err)
	}
}

func TestResetPasswordRejectsInvalidInputAndWrongSchool(t *testing.T) {
	ctx := context.Background()
	repo := passwordSetter(func(_ context.Context, _, _, _ string) (int64, error) {
		return 0, pgx.ErrNoRows
	})
	if err := ResetPassword(ctx, repo, "12345678", "teacher", "short"); !errors.Is(err, ErrInvalidPasswordReset) {
		t.Fatalf("ResetPassword(short) = %v, want ErrInvalidPasswordReset", err)
	}
	if err := ResetPassword(ctx, repo, "12345678", "teacher", "some-long-operator-password"); !errors.Is(err, ErrPasswordResetAccountNotFound) {
		t.Fatalf("ResetPassword(wrong school) = %v, want ErrPasswordResetAccountNotFound", err)
	}
}
