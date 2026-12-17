package partyhandler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func (h *PartyHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	var req models.CreatePartyRequest
	if err := decodeJSON(w, r, &req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	party, err := h.partyService.Create(ctx, user.ID, req)
	if err != nil {
		partyError(w, r, err, h.partyService.Repo.Logging, "Create party failed")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(party)
}
