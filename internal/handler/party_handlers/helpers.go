package partyhandler

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/models"
	"github.com/shrinit12-projects/rider-backend/internal/requestctx"
	"go.uber.org/zap"
)

func decodeJSON(w http.ResponseWriter, r *http.Request, dest any) error {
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

func currentUser(r *http.Request) (*models.User, bool) {
	return requestctx.UserFromContext(r.Context())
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

func partyError(w http.ResponseWriter, r *http.Request, err error, logger *zap.Logger, message string) {
	switch {
	case errors.Is(err, enums.ErrPartyNotFound):
		http.Error(w, "Invalid party ID: party not found", http.StatusNotFound)
	case errors.Is(err, enums.ErrPartyNotMember):
		http.Error(w, "Party membership not found", http.StatusNotFound)
	case errors.Is(err, enums.ErrRiderNotFound):
		http.Error(w, "Rider not found", http.StatusNotFound)
	case errors.Is(err, enums.ErrPartyNotLeader):
		http.Error(w, "Party leader role required", http.StatusForbidden)
	case errors.Is(err, enums.ErrLastPartyLeader), errors.Is(err, enums.ErrRiderAlreadyInParty), errors.Is(err, enums.ErrPendingPartyInviteExists):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, enums.ErrInvalidPartyDetails), errors.Is(err, enums.ErrCannotInviteSelf):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		if user, ok := currentUser(r); ok {
			logger.Error(message, zap.Error(err), zap.String("user_id", user.ID), zap.String("rider_id", user.RiderID))
		} else {
			logger.Error(message, zap.Error(err))
		}
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
