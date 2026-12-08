package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
)

var (
	ErrInvalidPasswordReset         = errors.New("password reset requires a valid NPSN, username, and password between 12 and 72 bytes")
	ErrPasswordResetAccountNotFound = errors.New("active account not found in the specified school")
)

type PasswordResetRepository interface {
	SetPassword(ctx context.Context, npsn, username, passwordHash string) (int64, error)
}

// ResetPassword sets a verified account's new password and invalidates its
// earlier access tokens in the same database change.
func ResetPassword(ctx context.Context, repo PasswordResetRepository, npsn, username, password string) error {
	username = strings.ToLower(strings.TrimSpace(username))
	if !npsnPattern.MatchString(npsn) || username == "" || len(username) > 254 ||
		len(password) < 12 || len(password) > 72 || strings.TrimSpace(password) == "" {
		return ErrInvalidPasswordReset
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash replacement password: %w", err)
	}
	if _, err := repo.SetPassword(ctx, npsn, username, string(hash)); err != nil {
		if database.IsNotFound(err) {
			return ErrPasswordResetAccountNotFound
		}
		return fmt.Errorf("store replacement password: %w", err)
	}
	return nil
}
