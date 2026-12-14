package userhandler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/models"
	"github.com/shrinit12-projects/rider-backend/internal/utils"
)

func (h *UserHandler)SignUp(w http.ResponseWriter, r *http.Request) {
	var req models.SignUpRequest
	ctx, cancel := context.WithTimeout(r.Context(), 3 * time.Second)

	defer cancel()
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request Body", http.StatusBadRequest)
		return
	}
	req.FullName = strings.Join(strings.Fields(req.FullName), " ")
	if len(strings.Fields(req.FullName)) < 2 {
		http.Error(w, "Full name must include first and last name", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(req.FullName) > 200 {
		http.Error(w, "Full name must be 200 characters or fewer", http.StatusBadRequest)
		return
	}
	req.Email = strings.TrimSpace(req.Email)

	if req.Email == "" {
		http.Error(w, "Invalid Email", http.StatusBadRequest)
		return
	}

	if err := utils.ValidatePassword(req.Password); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if check := utils.ConfirmPasswordCheck(req.Password, req.ConfirmPassword); !check {
		http.Error(w, "confirm password and password dont match", http.StatusBadRequest)
		return
	}

	user, err:= h.userService.SignUp(ctx, req)
	if err != nil{
		if errors.Is(err, enums.ErrUserExists) {
			http.Error(w, "An account with this email already exists", http.StatusConflict)
			return
		}
		h.userService.Repo.Logging.Info(err.Error())
		http.Error(w, "Internal Server Error",http.StatusInternalServerError)
		return
	}
	w.Header().Set("content-type","application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)

}
