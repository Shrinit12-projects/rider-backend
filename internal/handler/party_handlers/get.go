package partyhandler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

func (h *PartyHandler) Get(w http.ResponseWriter, r *http.Request) {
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
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	party, err := h.partyService.Get(ctx, user.ID, partyID)
	if err != nil {
		partyError(w, r, err, h.partyService.Repo.Logging, "Get party failed")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(party)
}
