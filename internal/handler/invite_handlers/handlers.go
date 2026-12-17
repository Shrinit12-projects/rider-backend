package invitehandler

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/models"
	"github.com/shrinit12-projects/rider-backend/internal/requestctx"
	"go.uber.org/zap"
)

func (h *InviteHandler) ListReceived(w http.ResponseWriter, r *http.Request) {
	h.list(w, r, false)
}

func (h *InviteHandler) ListSent(w http.ResponseWriter, r *http.Request) {
	h.list(w, r, true)
}

func (h *InviteHandler) list(w http.ResponseWriter, r *http.Request, sent bool) {
	user, ok := requestctx.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	var response *models.InviteListResponse
	var err error
	if sent {
		response, err = h.service.ListSent(ctx, user.ID, r.URL.Query().Get("type"))
	} else {
		response, err = h.service.ListReceived(ctx, user.ID, r.URL.Query().Get("type"))
	}
	if err != nil {
		h.handleError(w, r, err, "List invites failed")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

func (h *InviteHandler) Get(w http.ResponseWriter, r *http.Request) {
	user, ok := requestctx.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	id := r.PathValue("invite_id")
	if !validUUID(id) {
		http.Error(w, "Invalid invite_id", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	invite, err := h.service.Get(ctx, user.ID, id)
	if err != nil {
		h.handleError(w, r, err, "Get invite failed")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(invite)
}

func (h *InviteHandler) Respond(w http.ResponseWriter, r *http.Request) {
	user, ok := requestctx.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	id := r.PathValue("invite_id")
	if !validUUID(id) {
		http.Error(w, "Invalid invite_id", http.StatusBadRequest)
		return
	}
	var req models.RespondInviteRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		http.Error(w, "Request body must contain one JSON object", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	invite, err := h.service.Respond(ctx, user.ID, id, req.Status)
	if err != nil {
		h.handleError(w, r, err, "Respond to invite failed")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(invite)
}

func (h *InviteHandler) handleError(w http.ResponseWriter, r *http.Request, err error, message string) {
	switch {
	case errors.Is(err, enums.ErrInviteNotFound):
		http.NotFound(w, r)
	case errors.Is(err, enums.ErrInviteNotPending):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, enums.ErrInvalidInviteStatus), errors.Is(err, enums.ErrInvalidInviteFilter):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		if user, ok := requestctx.UserFromContext(r.Context()); ok {
			h.service.Repo.Logging.Error(message, zap.Error(err), zap.String("user_id", user.ID), zap.String("rider_id", user.RiderID))
		} else {
			h.service.Repo.Logging.Error(message, zap.Error(err))
		}
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func validUUID(id string) bool {
	if len(id) != 36 || id[8] != '-' || id[13] != '-' || id[18] != '-' || id[23] != '-' {
		return false
	}
	compact := strings.ReplaceAll(id, "-", "")
	decoded := make([]byte, 16)
	_, err := hex.Decode(decoded, []byte(compact))
	return err == nil
}
