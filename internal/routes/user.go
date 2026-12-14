package routes

import (
	"net/http"

	userhandler "github.com/shrinit12-projects/rider-backend/internal/handler/user_handlers"
)
func SetupRoutes(userHandler *userhandler.UserHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /signup", userHandler.SignUp)
	return mux
}