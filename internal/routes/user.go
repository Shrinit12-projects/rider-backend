package routes

import (
	"net/http"

	bikehandler "github.com/shrinit12-projects/rider-backend/internal/handler/bike_handlers"
	userhandler "github.com/shrinit12-projects/rider-backend/internal/handler/user_handlers"
	"github.com/shrinit12-projects/rider-backend/internal/middleware"
	"go.uber.org/zap"
)

func SetupRoutes(userHandler *userhandler.UserHandler, bikeHandler *bikehandler.BikeHandler, logger *zap.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("POST /signup", userHandler.SignUp)
	mux.HandleFunc("POST /signin", userHandler.SignIn)
	mux.HandleFunc("POST /refresh", userHandler.Refresh)
	mux.Handle("GET /users/me", userHandler.RequireAuth(http.HandlerFunc(userHandler.GetUserDetails)))
	mux.Handle("POST /bikes", userHandler.RequireAuth(http.HandlerFunc(bikeHandler.Create)))
	mux.Handle("GET /bikes", userHandler.RequireAuth(http.HandlerFunc(bikeHandler.List)))
	mux.Handle("GET /bikes/{bike_id}", userHandler.RequireAuth(http.HandlerFunc(bikeHandler.Get)))
	mux.Handle("PUT /bikes/{bike_id}", userHandler.RequireAuth(http.HandlerFunc(bikeHandler.Update)))
	mux.Handle("DELETE /bikes/{bike_id}", userHandler.RequireAuth(http.HandlerFunc(bikeHandler.Delete)))
	return middleware.RequestLogger(logger, mux)
}
