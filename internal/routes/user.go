package routes

import (
	"net/http"

	userhandler "github.com/shrinit12-projects/rider-backend/internal/handler/user_handlers"
)

func SetupRoutes(userHandler *userhandler.UserHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("POST /signup", userHandler.SignUp)
	mux.HandleFunc("POST /signin", userHandler.SignIn)
	mux.HandleFunc("POST /refresh", userHandler.Refresh)
	return mux
}
