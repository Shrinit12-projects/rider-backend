package partyhandler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

func (h *PartyHandler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	parties, err := h.partyService.List(ctx, user.ID)
	if err != nil {
		partyError(w, r, err, h.partyService.Repo.Logging, "List parties failed")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(parties)
}
