package auth

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/ghalitsar-coder/backend-ifter/internal/config"
)

var ErrInvalidToken = errors.New("invalid token")

const initialAuthVersion = 1

// Claims is the access-token payload. The session service checks account,
// school, and current role assignments before authorizing a request.
type Claims struct {
	SchoolID    int64    `json:"school_id"`
	Roles       []string `json:"roles,omitempty"`
	AuthVersion int64    `json:"auth_version"`
	jwt.RegisteredClaims
}

type TokenService struct {
	secret   []byte
	issuer   string
	audience string
	ttl      time.Duration
}

func NewTokenService(cfg config.AuthConfig) *TokenService {
	return &TokenService{
		secret:   []byte(cfg.JWTSecret),
		issuer:   cfg.JWTIssuer,
		audience: cfg.JWTAudience,
		ttl:      cfg.AccessTokenTTL,
	}
}

func (s *TokenService) Issue(subject string, roles []string, schoolID int64) (string, error) {
	token, _, err := s.issue(subject, roles, schoolID, initialAuthVersion)
	return token, err
}

// IssueForUser signs a token and returns the exact expiration carried by the token.
func (s *TokenService) IssueForUser(user User) (string, time.Time, error) {
	if user.ID <= 0 || user.AuthVersion <= 0 || !user.IsActive || len(user.Roles) == 0 {
		return "", time.Time{}, errors.New("active user with roles and an auth version is required")
	}
	return s.issue(strconv.FormatInt(user.ID, 10), user.Roles, user.SchoolID, user.AuthVersion)
}

func (s *TokenService) issue(subject string, roles []string, schoolID, authVersion int64) (string, time.Time, error) {
	if subject == "" {
		return "", time.Time{}, errors.New("token subject is required")
	}
	if schoolID <= 0 {
		return "", time.Time{}, errors.New("token school is required")
	}
	now := time.Now()
	claims := Claims{
		SchoolID:    schoolID,
		Roles:       roles,
		AuthVersion: authVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subject,
			Issuer:    s.issuer,
			Audience:  claimAudience(s.audience),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
			ID:        uuid.NewString(),
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign token: %w", err)
	}
	return token, claims.ExpiresAt.Time, nil
}

func (s *TokenService) Parse(raw string) (*Claims, error) {
	claims := &Claims{}
	opts := []jwt.ParserOption{
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(s.issuer),
		jwt.WithExpirationRequired(),
	}
	if s.audience != "" {
		opts = append(opts, jwt.WithAudience(s.audience))
	}

	if _, err := jwt.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) {
		return s.secret, nil
	}, opts...); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	if claims.Subject == "" {
		return nil, fmt.Errorf("%w: missing subject", ErrInvalidToken)
	}
	if claims.SchoolID <= 0 {
		return nil, fmt.Errorf("%w: missing school", ErrInvalidToken)
	}
	return claims, nil
}

func claimAudience(audience string) jwt.ClaimStrings {
	if audience == "" {
		return nil
	}
	return jwt.ClaimStrings{audience}
}
