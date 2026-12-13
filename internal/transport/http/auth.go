package httptransport

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ghalitsar-coder/backend-ifter/internal/auth"
	"github.com/ghalitsar-coder/backend-ifter/internal/transport/http/middleware"
	"github.com/ghalitsar-coder/backend-ifter/internal/transport/http/response"
)

type authHandler struct {
	service  *auth.LoginService
	sessions *auth.SessionService
	log      *slog.Logger
}

func newAuthHandler(service *auth.LoginService, sessions *auth.SessionService, log *slog.Logger) *authHandler {
	return &authHandler{service: service, sessions: sessions, log: log}
}

func (h *authHandler) Session(c *gin.Context) {
	claims, _ := middleware.CurrentClaims(c)
	c.Header("Cache-Control", "no-store")
	if c.Query("profile") != "1" {
		response.JSON(c, http.StatusOK, gin.H{"roles": claims.Roles})
		return
	}
	profile, err := h.sessions.DashboardProfile(c.Request.Context(), claims)
	if err != nil {
		response.Error(c, http.StatusServiceUnavailable, "profile_unavailable", "profile unavailable")
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"roles": claims.Roles, "profile": profile})
}

func (h *authHandler) Logout(c *gin.Context) {
	claims, _ := middleware.CurrentClaims(c)
	if err := h.sessions.Revoke(c.Request.Context(), claims); err != nil {
		h.log.Error("logout_failed", "request_id", response.RequestID(c), "error", err)
		response.Error(c, http.StatusServiceUnavailable, "auth_unavailable", "session service unavailable")
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"revoked": true})
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *authHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "invalid_request", "username and password are required")
		return
	}

	result, err := h.service.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		h.writeError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, result)
}

func (h *authHandler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials):
		response.Error(c, http.StatusUnauthorized, "invalid_credentials", "username or password is incorrect")
	case errors.Is(err, auth.ErrAccountDisabled):
		response.Error(c, http.StatusForbidden, "account_disabled", "account is disabled")
	case errors.Is(err, auth.ErrNoRole):
		response.Error(c, http.StatusForbidden, "no_role", "account has no role assigned")
	default:
		h.log.Error("login_request_failed", "request_id", response.RequestID(c), "error", err)
		response.Error(c, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}
