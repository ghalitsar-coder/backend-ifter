package auth

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
)

var (
	ErrInvalidPasswordReset         = errors.New("password reset requires a valid NPSN, username, and password between 12 and 72 bytes")
	ErrPasswordResetAccountNotFound = errors.New("active account not found in the specified school")
	npsnPattern                     = regexp.MustCompile(`^[0-9]{8}$`)
)

type PasswordResetRepository interface {
	SetPassword(ctx context.Context, npsn, username, passwordHash string) (int64, error)
}

// ResetPassword sets a verified account's new password and invalidates its
// earlier access tokens in the same database change.
func ResetPassword(ctx context.Context, repo PasswordResetRepository, npsn, username, password string) error {
	username = strings.ToLower(strings.TrimSpace(username))
	if !npsnPattern.MatchString(npsn) || username == "" || len(username) > 254 {
		return ErrInvalidPasswordReset
	}

	hash, err := HashReplacementPassword(password)
	if err != nil {
		return err
	}
	if _, err := repo.SetPassword(ctx, npsn, username, hash); err != nil {
		if database.IsNotFound(err) {
			return ErrPasswordResetAccountNotFound
		}
		return fmt.Errorf("store replacement password: %w", err)
	}
	return nil
}

// HashReplacementPassword applies the password-reset policy and returns a bcrypt hash.
func HashReplacementPassword(password string) (string, error) {
	if len(password) < 12 || len(password) > 72 || strings.TrimSpace(password) == "" {
		return "", ErrInvalidPasswordReset
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash replacement password: %w", err)
	}
	return string(hash), nil
}
