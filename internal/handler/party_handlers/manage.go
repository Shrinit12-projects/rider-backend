package partyhandler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func (h *PartyHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
	if err := h.partyService.Delete(ctx, user.ID, partyID); err != nil {
		partyError(w, r, err, h.partyService.Repo.Logging, "Delete party failed")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *PartyHandler) Leave(w http.ResponseWriter, r *http.Request) {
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
	if err := h.partyService.Leave(ctx, user.ID, partyID); err != nil {
		partyError(w, r, err, h.partyService.Repo.Logging, "Leave party failed")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *PartyHandler) SetRole(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	partyID := r.PathValue("party_id")
	riderID := r.PathValue("rider_id")
	if !validUUID(partyID) || riderID == "" {
		http.Error(w, "Invalid party_id or rider_id", http.StatusBadRequest)
		return
	}
	var req models.UpdateMemberRoleRequest
	if err := decodeJSON(w, r, &req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if req.Role != models.PartyRoleLeader && req.Role != models.PartyRoleMember {
		http.Error(w, "role must be leader or member", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := h.partyService.SetMemberRole(ctx, user.ID, partyID, riderID, req.Role); err != nil {
		partyError(w, r, err, h.partyService.Repo.Logging, "Update party member role failed")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *PartyHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	partyID := r.PathValue("party_id")
	riderID := r.PathValue("rider_id")
	if !validUUID(partyID) || riderID == "" {
		http.Error(w, "Invalid party_id or rider_id", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := h.partyService.RemoveMember(ctx, user.ID, partyID, riderID); err != nil {
		partyError(w, r, err, h.partyService.Repo.Logging, "Remove party member failed")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *PartyHandler) InviteRider(w http.ResponseWriter, r *http.Request) {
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
	var req models.InviteRiderRequest
	if err := decodeJSON(w, r, &req); err != nil || req.RiderID == "" {
		http.Error(w, "rider_id is required", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	invite, err := h.inviteService.InviteRiderToParty(ctx, user.ID, partyID, req.RiderID)
	if err != nil {
		partyError(w, r, err, h.inviteService.Repo.Logging, "Invite rider to party failed")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(invite)
}
