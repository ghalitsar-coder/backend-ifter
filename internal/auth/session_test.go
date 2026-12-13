package auth

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
)

type sessionTestRepository struct {
	roles       []string
	authVersion int64
	revoked     map[uuid.UUID]bool
	err         error
}

func (r *sessionTestRepository) FindSessionRoles(_ context.Context, userID, schoolID, authVersion int64, tokenID uuid.UUID) ([]string, error) {
	if r.err != nil {
		return nil, r.err
	}
	if userID != 12 || schoolID != 3 || authVersion != r.authVersion || r.revoked[tokenID] {
		return nil, nil
	}
	return r.roles, nil
}

func (r *sessionTestRepository) RevokeSessionToken(_ context.Context, tokenID uuid.UUID, _ time.Time) error {
	if r.err != nil {
		return r.err
	}
	r.revoked[tokenID] = true
	return nil
}

func TestSessionRefreshesRolesAndRevokesLogout(t *testing.T) {
	ctx := context.Background()
	tokens := newTestService(time.Minute)
	repo := &sessionTestRepository{authVersion: 1, roles: []string{"guru", "tu"}, revoked: map[uuid.UUID]bool{}}
	sessions := NewSessionService(repo)
	raw, err := tokens.Issue("12", []string{"admin", "guru"}, 3)
	if err != nil {
		t.Fatal(err)
	}
	parse := func() *Claims {
		t.Helper()
		claims, err := tokens.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		return claims
	}

	claims := parse()
	if err := sessions.Validate(ctx, claims); err != nil || !slices.Equal(claims.Roles, []string{"guru"}) {
		t.Fatalf("Validate() roles = %v, error = %v, want guru only", claims.Roles, err)
	}
	if err := sessions.Revoke(ctx, claims); err != nil {
		t.Fatal(err)
	}
	if err := sessions.Validate(ctx, parse()); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("Validate(revoked) error = %v, want ErrInvalidToken", err)
	}
}

func TestSessionRejectsVersionChangeAndReportsStoreFailure(t *testing.T) {
	ctx := context.Background()
	tokens := newTestService(time.Minute)
	repo := &sessionTestRepository{authVersion: 2, roles: []string{"guru"}}
	sessions := NewSessionService(repo)
	raw, err := tokens.Issue("12", []string{"guru"}, 3)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := tokens.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := sessions.Validate(ctx, claims); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("Validate(old version) error = %v, want ErrInvalidToken", err)
	}
	repo.err = errors.New("store offline")
	if err := sessions.Validate(ctx, claims); !errors.Is(err, repo.err) || errors.Is(err, ErrInvalidToken) {
		t.Fatalf("Validate(offline) error = %v, want store failure", err)
	}
	if err := sessions.Revoke(ctx, claims); !errors.Is(err, repo.err) {
		t.Fatalf("Revoke(offline) error = %v, want store failure", err)
	}
}

func (*sessionTestRepository) DashboardProfile(context.Context, int64, int64) (DashboardProfile, error) {
	return DashboardProfile{}, nil
}
