package userhandler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/requestctx"
	"go.uber.org/zap"
)

// RequireAuth validates the Bearer token and makes the verified user
// available to the downstream handler and request logger.
func (h *UserHandler) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			w.Header().Set("WWW-Authenticate", `Bearer`)
			http.Error(w, "Bearer access token required", http.StatusUnauthorized)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		user, err := h.userService.AuthenticateAccessToken(ctx, parts[1])
		if errors.Is(err, enums.ErrInvalidAccessToken) {
			w.Header().Set("WWW-Authenticate", `Bearer`)
			http.Error(w, "Invalid or expired access token", http.StatusUnauthorized)
			return
		}
		if err != nil {
			h.userService.Repo.Logging.Error("Authenticate request failed", zap.Error(err))
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		next.ServeHTTP(w, r.WithContext(requestctx.WithUser(r.Context(), user)))
	})
}

// GetUserDetails returns the authenticated caller's current profile.
func (h *UserHandler) GetUserDetails(w http.ResponseWriter, r *http.Request) {
	user, ok := requestctx.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(user)
}
