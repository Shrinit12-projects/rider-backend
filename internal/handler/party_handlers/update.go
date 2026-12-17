package partyhandler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func (h *PartyHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	partyID := r.PathValue("party_id")
	if !validUUID(partyID) {
		http.Error(w, "Invalid party_id", http.StatusBadRequest)
		return
	}
	var req models.UpdatePartyRequest
	if err := decodeJSON(w, r, &req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	party, err := h.partyService.Update(ctx, user.ID, partyID, req)
	if err != nil {
		partyError(w, r, err, h.partyService.Repo.Logging, "Update party failed")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(party)
}
