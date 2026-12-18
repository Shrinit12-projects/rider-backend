package yet_to_conquer_handlers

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
	"github.com/shrinit12-projects/rider-backend/internal/service/yet_to_conquer_service"
	"go.uber.org/zap"
)

type Handler struct {
	service *yet_to_conquer_service.Service
	logger  *zap.Logger
}

func New(service *yet_to_conquer_service.Service, logger *zap.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := requestctx.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Authentication required", 401)
		return
	}
	var req models.SaveYetToConquerRequest
	if decode(w, r, &req) != nil {
		http.Error(w, "Invalid request body", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	place, err := h.service.Create(ctx, user.ID, req)
	if errors.Is(err, enums.ErrInvalidYetToConquerDetails) {
		http.Error(w, err.Error(), 400)
		return
	}
	if err != nil {
		h.log("Create yet-to-conquer place failed", err, user.ID, user.RiderID)
		http.Error(w, "Internal Server Error", 500)
		return
	}
	write(w, 201, place)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	user, ok := requestctx.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Authentication required", 401)
		return
	}
	id := r.PathValue("place_id")
	if !validUUID(id) {
		http.Error(w, "Invalid place_id", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	place, err := h.service.Get(ctx, user.ID, id)
	h.respondError(w, err, user.ID, user.RiderID, "Get yet-to-conquer place failed")
	if err == nil {
		write(w, 200, place)
	}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := requestctx.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Authentication required", 401)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	places, err := h.service.List(ctx, user.ID, r.URL.Query().Get("status"))
	if errors.Is(err, enums.ErrInvalidYetToConquerDetails) {
		http.Error(w, "status must be planned or conquered", 400)
		return
	}
	if err != nil {
		h.log("List yet-to-conquer places failed", err, user.ID, user.RiderID)
		http.Error(w, "Internal Server Error", 500)
		return
	}
	write(w, 200, places)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := requestctx.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Authentication required", 401)
		return
	}
	id := r.PathValue("place_id")
	if !validUUID(id) {
		http.Error(w, "Invalid place_id", 400)
		return
	}
	var req models.SaveYetToConquerRequest
	if decode(w, r, &req) != nil {
		http.Error(w, "Invalid request body", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	place, err := h.service.Update(ctx, user.ID, id, req)
	if errors.Is(err, enums.ErrInvalidYetToConquerDetails) {
		http.Error(w, err.Error(), 400)
		return
	}
	if h.respondError(w, err, user.ID, user.RiderID, "Update yet-to-conquer place failed") {
		return
	}
	write(w, 200, place)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	user, ok := requestctx.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Authentication required", 401)
		return
	}
	id := r.PathValue("place_id")
	if !validUUID(id) {
		http.Error(w, "Invalid place_id", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := h.service.Delete(ctx, user.ID, id); h.respondError(w, err, user.ID, user.RiderID, "Delete yet-to-conquer place failed") {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) respondError(w http.ResponseWriter, err error, userID, riderID, message string) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, enums.ErrYetToConquerNotFound):
		http.Error(w, "Place not found", 404)
	default:
		h.log(message, err, userID, riderID)
		http.Error(w, "Internal Server Error", 500)
	}
	return true
}
func (h *Handler) log(message string, err error, userID, riderID string) {
	h.logger.Error(message, zap.Error(err), zap.String("user_id", userID), zap.String("rider_id", riderID))
}
func decode(w http.ResponseWriter, r *http.Request, dest any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(dest); err != nil {
		return err
	}
	var trailing any
	if err := d.Decode(&trailing); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain one JSON value")
	}
	return nil
}
func write(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func validUUID(id string) bool {
	if len(id) != 36 || id[8] != '-' || id[13] != '-' || id[18] != '-' || id[23] != '-' {
		return false
	}
	_, err := hex.DecodeString(strings.ReplaceAll(id, "-", ""))
	return err == nil
}
