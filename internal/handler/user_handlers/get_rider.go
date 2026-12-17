package userhandler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/shrinit12-projects/rider-backend/enums"
	"go.uber.org/zap"
)

func (h *UserHandler) GetRiderByID(w http.ResponseWriter, r *http.Request) {
	riderID := strings.TrimSpace(r.PathValue("rider_id"))
	if riderID == "" {
		http.Error(w, "rider_id is required", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	rider, err := h.userService.GetRiderByID(ctx, riderID)
	if errors.Is(err, enums.ErrRiderNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		h.userService.Repo.Logging.Error("Get rider by ID failed", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(rider)
}
