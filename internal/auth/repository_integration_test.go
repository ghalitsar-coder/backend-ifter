package auth

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
)

func TestPostgresRevokesSessionsAfterAccountChanges(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect database: %v", err)
	}
	t.Cleanup(pool.Close)

	suffix := time.Now().UnixNano() % 100000000
	npsn := fmt.Sprintf("%08d", suffix)
	username := fmt.Sprintf("auth%d@sekolah.test", suffix)
	const password = "initial-test-password"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("generate test password hash: %v", err)
	}
	var schoolID, userID int64
	if err := database.WithTx(ctx, pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO schools (npsn, nama, jenjang) VALUES ($1, 'Auth integration school', 'SD') RETURNING id
		`, npsn).Scan(&schoolID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO users (school_id, username, password_hash) VALUES ($1, $2, $3) RETURNING id
		`, schoolID, username, string(hash)).Scan(&userID); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			INSERT INTO user_roles (user_id, role_id) SELECT $1, id FROM roles WHERE kode = 'admin'
		`, userID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return errors.New("admin role missing from test database")
		}
		return nil
	}); err != nil {
		t.Fatalf("create isolated school and admin fixture: %v", err)
	}
	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
		_, _ = pool.Exec(ctx, `DELETE FROM schools WHERE id = $1`, schoolID)
	})

	repo := NewPostgresRepository(pool)
	tokens := newTestService(time.Minute)
	sessions := NewSessionService(repo)
	login := NewLoginService(repo, tokens)
	expectSession := func(raw string, want error) {
		t.Helper()
		claims, err := tokens.Parse(raw)
		if err != nil {
			t.Fatalf("parse token: %v", err)
		}
		if err := sessions.Validate(ctx, claims); !errors.Is(err, want) {
			t.Fatalf("validate session = %v, want %v", err, want)
		}
	}
	signIn := func(password string) string {
		t.Helper()
		result, err := login.Login(ctx, username, password)
		if err != nil {
			t.Fatalf("login: %v", err)
		}
		return result.Token
	}
	updateRoles := func(query string) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, userID); err != nil {
			t.Fatalf("change account state: %v", err)
		}
	}

	firstSession := signIn(password)
	expectSession(firstSession, nil)
	otherSession := signIn(password)
	firstClaims, err := tokens.Parse(firstSession)
	if err != nil {
		t.Fatalf("parse initial session token: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM revoked_access_tokens WHERE token_id = $1::uuid`, firstClaims.ID)
	})
	if err := sessions.Revoke(ctx, firstClaims); err != nil {
		t.Fatalf("logout: %v", err)
	}
	expectSession(firstSession, ErrInvalidToken)
	expectSession(otherSession, nil)

	updateRoles(`UPDATE users SET is_active = FALSE WHERE id = $1`)
	expectSession(otherSession, ErrInvalidToken)
	updateRoles(`UPDATE users SET is_active = TRUE WHERE id = $1`)
	expectSession(otherSession, ErrInvalidToken)

	beforeRoleChange := signIn(password)
	updateRoles(`DELETE FROM user_roles WHERE user_id = $1`)
	updateRoles(`INSERT INTO user_roles (user_id, role_id) SELECT $1, id FROM roles WHERE kode = 'admin'`)
	expectSession(beforeRoleChange, ErrInvalidToken)

	beforeReset := signIn(password)
	const newPassword = "replacement-test-password"
	if err := ResetPassword(ctx, repo, npsn, username, newPassword); err != nil {
		t.Fatalf("password reset: %v", err)
	}
	expectSession(beforeReset, ErrInvalidToken)
	if _, err := login.Login(ctx, username, password); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("login with old password error = %v", err)
	}
	expectSession(signIn(newPassword), nil)
}

// Runs only when TEST_DATABASE_URL points at a migrated database with the demo
// seed loaded (db/seed/demo.sql). Locally:
//
//	TEST_DATABASE_URL='postgres://app:app@localhost:5432/app?sslmode=disable' go test ./internal/auth/
func TestPostgresRepositoryIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect database: %v", err)
	}
	t.Cleanup(pool.Close)

	var seeded bool
	if err := pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM users WHERE username = 'guru1')").Scan(&seeded); err != nil {
		t.Fatalf("check demo seed: %v", err)
	}
	if !seeded {
		t.Skip("demo seed is not loaded; run db/seed/demo.sql")
	}

	user, err := NewPostgresRepository(pool).FindByUsername(ctx, "guru1")
	if err != nil {
		t.Fatalf("FindByUsername() error = %v", err)
	}
	if user.ID != 1 || user.Username != "guru1" || user.Nama != "Ibu Sari" || !user.IsActive {
		t.Errorf("user = %+v, want the seeded guru with a staff name", user)
	}
	if len(user.Roles) != 1 || user.Roles[0] != "guru" {
		t.Errorf("roles = %v, want [guru]", user.Roles)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("guru123")); err != nil {
		t.Errorf("demo seed password is not guru123: %v", err)
	}

	if _, err := NewPostgresRepository(pool).FindByUsername(ctx, "nobody"); !database.IsNotFound(err) {
		t.Errorf("unknown username error = %v, want a no-rows error", err)
	}
}
