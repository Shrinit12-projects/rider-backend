package routes

import (
	"net/http"

	bikehandler "github.com/shrinit12-projects/rider-backend/internal/handler/bike_handlers"
	invitehandler "github.com/shrinit12-projects/rider-backend/internal/handler/invite_handlers"
	partyhandler "github.com/shrinit12-projects/rider-backend/internal/handler/party_handlers"
	userhandler "github.com/shrinit12-projects/rider-backend/internal/handler/user_handlers"
	"github.com/shrinit12-projects/rider-backend/internal/middleware"
	"go.uber.org/zap"
)

func SetupRoutes(userHandler *userhandler.UserHandler, bikeHandler *bikehandler.BikeHandler, partyHandler *partyhandler.PartyHandler, inviteHandler *invitehandler.InviteHandler, logger *zap.Logger) http.Handler {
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
	mux.Handle("GET /riders/{rider_id}", userHandler.RequireAuth(http.HandlerFunc(userHandler.GetRiderByID)))
	mux.Handle("POST /parties", userHandler.RequireAuth(http.HandlerFunc(partyHandler.Create)))
	mux.Handle("GET /parties", userHandler.RequireAuth(http.HandlerFunc(partyHandler.List)))
	mux.Handle("GET /parties/{party_id}", userHandler.RequireAuth(http.HandlerFunc(partyHandler.Get)))
	mux.Handle("PUT /parties/{party_id}", userHandler.RequireAuth(http.HandlerFunc(partyHandler.Update)))
	mux.Handle("DELETE /parties/{party_id}", userHandler.RequireAuth(http.HandlerFunc(partyHandler.Delete)))
	mux.Handle("POST /parties/{party_id}/leave", userHandler.RequireAuth(http.HandlerFunc(partyHandler.Leave)))
	mux.Handle("POST /parties/{party_id}/invites", userHandler.RequireAuth(http.HandlerFunc(partyHandler.InviteRider)))
	mux.Handle("PUT /parties/{party_id}/members/{rider_id}/role", userHandler.RequireAuth(http.HandlerFunc(partyHandler.SetRole)))
	mux.Handle("DELETE /parties/{party_id}/members/{rider_id}", userHandler.RequireAuth(http.HandlerFunc(partyHandler.RemoveMember)))
	mux.Handle("GET /invites", userHandler.RequireAuth(http.HandlerFunc(inviteHandler.ListReceived)))
	mux.Handle("GET /invites/sent", userHandler.RequireAuth(http.HandlerFunc(inviteHandler.ListSent)))
	mux.Handle("GET /invites/{invite_id}", userHandler.RequireAuth(http.HandlerFunc(inviteHandler.Get)))
	mux.Handle("PATCH /invites/{invite_id}", userHandler.RequireAuth(http.HandlerFunc(inviteHandler.Respond)))
	return middleware.RequestLogger(logger, mux)
}
