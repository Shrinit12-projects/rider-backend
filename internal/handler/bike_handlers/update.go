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

func (h *BikeHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := requestctx.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	bikeID := r.PathValue("bike_id")
	if !validBikeID(bikeID) {
		http.Error(w, "Invalid bike_id", http.StatusBadRequest)
		return
	}
	req, err := decodeBikeRequest(w, r)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	bike, err := h.service.UpdateBike(ctx, user.ID, bikeID, req)
	if errors.Is(err, enums.ErrInvalidBikeDetails) {
		http.Error(w, "Invalid bike details", http.StatusBadRequest)
		return
	}
	if errors.Is(err, enums.ErrBikeNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		h.service.Repo.Logging.Error("Update bike failed", zap.Error(err), zap.String("user_id", user.ID), zap.String("rider_id", user.RiderID))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(bike)
}
