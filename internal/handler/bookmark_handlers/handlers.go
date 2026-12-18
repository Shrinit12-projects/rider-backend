package bookmarkhandler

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

func (h *BookmarkHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := requestctx.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	var req models.SaveBookmarkRequest
	if err := decodeBookmarkJSON(w, r, &req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	bookmark, err := h.service.Create(ctx, user.ID, req)
	if errors.Is(err, enums.ErrInvalidBookmarkDetails) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err != nil {
		h.logError("Create bookmark failed", err, user.ID, user.RiderID)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	writeBookmarkJSON(w, http.StatusCreated, bookmark)
}

func (h *BookmarkHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := requestctx.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	bookmarkID := r.PathValue("bookmark_id")
	if !validBookmarkUUID(bookmarkID) {
		http.Error(w, "Invalid bookmark_id", http.StatusBadRequest)
		return
	}
	var req models.SaveBookmarkRequest
	if err := decodeBookmarkJSON(w, r, &req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	bookmark, err := h.service.Update(ctx, user.ID, bookmarkID, req)
	if errors.Is(err, enums.ErrInvalidBookmarkDetails) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if errors.Is(err, enums.ErrBookmarkNotFound) {
		http.Error(w, "Bookmark not found", http.StatusNotFound)
		return
	}
	if err != nil {
		h.logError("Update bookmark failed", err, user.ID, user.RiderID)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	writeBookmarkJSON(w, http.StatusOK, bookmark)
}

func (h *BookmarkHandler) Delete(w http.ResponseWriter, r *http.Request) {
	user, ok := requestctx.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	bookmarkID := r.PathValue("bookmark_id")
	if !validBookmarkUUID(bookmarkID) {
		http.Error(w, "Invalid bookmark_id", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := h.service.Delete(ctx, user.ID, bookmarkID); errors.Is(err, enums.ErrBookmarkNotFound) {
		http.Error(w, "Bookmark not found", http.StatusNotFound)
		return
	} else if err != nil {
		h.logError("Delete bookmark failed", err, user.ID, user.RiderID)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *BookmarkHandler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := requestctx.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	bookmarks, err := h.service.List(ctx, user.ID)
	if err != nil {
		h.logError("List bookmarks failed", err, user.ID, user.RiderID)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	writeBookmarkJSON(w, http.StatusOK, bookmarks)
}

func (h *BookmarkHandler) logError(message string, err error, userID, riderID string) {
	h.logger.Error(message, zap.Error(err), zap.String("user_id", userID), zap.String("rider_id", riderID))
}

func decodeBookmarkJSON(w http.ResponseWriter, r *http.Request, dest any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain one JSON value")
	}
	return nil
}

func writeBookmarkJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func validBookmarkUUID(id string) bool {
	if len(id) != 36 || id[8] != '-' || id[13] != '-' || id[18] != '-' || id[23] != '-' {
		return false
	}
	compact := strings.ReplaceAll(id, "-", "")
	decoded := make([]byte, 16)
	_, err := hex.Decode(decoded, []byte(compact))
	return err == nil
}
