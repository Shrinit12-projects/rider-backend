package bikehandler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/requestctx"
	"go.uber.org/zap"
)

func (h *BikeHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := requestctx.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	req, err := decodeBikeRequest(w, r)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	bike, err := h.service.CreateBike(ctx, user.ID, req)
	if errors.Is(err, enums.ErrInvalidBikeDetails) {
		http.Error(w, "Invalid bike details", http.StatusBadRequest)
		return
	}
	if err != nil {
		h.service.Repo.Logging.Error("Create bike failed", zap.Error(err), zap.String("user_id", user.ID), zap.String("rider_id", user.RiderID))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(bike)
}
