package auth

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type DashboardProfile struct {
	Name     string `json:"name"`
	School   string `json:"school"`
	Period   string `json:"period"`
	TimeZone string `json:"time_zone"`
}

type SessionRepository interface {
	DashboardProfile(ctx context.Context, userID, schoolID int64) (DashboardProfile, error)
	FindSessionRoles(ctx context.Context, userID, schoolID, authVersion int64, tokenID uuid.UUID) ([]string, error)
	RevokeSessionToken(ctx context.Context, tokenID uuid.UUID, expiresAt time.Time) error
}

type SessionService struct {
	repo SessionRepository
}

func NewSessionService(repo SessionRepository) *SessionService {
	return &SessionService{repo: repo}
}

// Validate enforces session state and retains only roles present at sign-in
// and still assigned to the account.
func (s *SessionService) Validate(ctx context.Context, claims *Claims) error {
	userID, userErr := strconv.ParseInt(claims.Subject, 10, 64)
	tokenID, tokenErr := uuid.Parse(claims.ID)
	if userErr != nil || userID <= 0 || tokenErr != nil || claims.AuthVersion <= 0 {
		return ErrInvalidToken
	}
	current, err := s.repo.FindSessionRoles(ctx, userID, claims.SchoolID, claims.AuthVersion, tokenID)
	if err != nil {
		return fmt.Errorf("resolve session roles: %w", err)
	}

	allowed := make([]string, 0, len(current))
	for _, role := range current {
		if slices.Contains(claims.Roles, role) {
			allowed = append(allowed, role)
		}
	}
	if len(allowed) == 0 {
		return ErrInvalidToken
	}
	claims.Roles = allowed
	return nil
}

func (s *SessionService) Revoke(ctx context.Context, claims *Claims) error {
	tokenID, err := uuid.Parse(claims.ID)
	if err != nil || claims.ExpiresAt == nil {
		return ErrInvalidToken
	}
	if err := s.repo.RevokeSessionToken(ctx, tokenID, claims.ExpiresAt.Time); err != nil {
		return fmt.Errorf("revoke session token: %w", err)
	}
	return nil
}

func (s *SessionService) DashboardProfile(ctx context.Context, claims *Claims) (DashboardProfile, error) {
	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || id < 1 {
		return DashboardProfile{}, ErrInvalidToken
	}
	return s.repo.DashboardProfile(ctx, id, claims.SchoolID)
}
