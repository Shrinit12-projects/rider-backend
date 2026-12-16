package bikehandler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/shrinit12-projects/rider-backend/internal/requestctx"
	"go.uber.org/zap"
)

func (h *BikeHandler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := requestctx.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	bikes, err := h.service.ListBikes(ctx, user.ID)
	if err != nil {
		h.service.Repo.Logging.Error("List bikes failed", zap.Error(err), zap.String("user_id", user.ID), zap.String("rider_id", user.RiderID))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(bikes)
}
