package cmd

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	logger "github.com/shrinit12-projects/rider-backend/internal/config"
	bikehandler "github.com/shrinit12-projects/rider-backend/internal/handler/bike_handlers"
	bookmarkhandler "github.com/shrinit12-projects/rider-backend/internal/handler/bookmark_handlers"
	invitehandler "github.com/shrinit12-projects/rider-backend/internal/handler/invite_handlers"
	partyhandler "github.com/shrinit12-projects/rider-backend/internal/handler/party_handlers"
	userhandler "github.com/shrinit12-projects/rider-backend/internal/handler/user_handlers"
	yetToConquerHandler "github.com/shrinit12-projects/rider-backend/internal/handler/yet_to_conquer_handlers"
	"github.com/shrinit12-projects/rider-backend/internal/repo"
	"github.com/shrinit12-projects/rider-backend/internal/routes"
	"github.com/shrinit12-projects/rider-backend/internal/service/bike_service"
	"github.com/shrinit12-projects/rider-backend/internal/service/bookmark_service"
	"github.com/shrinit12-projects/rider-backend/internal/service/invite_service"
	"github.com/shrinit12-projects/rider-backend/internal/service/party_service"
	"github.com/shrinit12-projects/rider-backend/internal/service/user_service"
	"github.com/shrinit12-projects/rider-backend/internal/service/yet_to_conquer_service"
	"go.uber.org/zap"
)

type Server struct {
	db                *pgxpool.Pool
	redis             *redis.Client
	router            http.Handler
	logging           *zap.Logger
	accessTokenSecret string
}

func NewServer(ctx context.Context, connStr string, accessTokenSecret, redisAddr string) (*Server, error) {
	appLogger, err := logger.New(logger.Config{
		Environment: "development",
		Level:       "debug",
	})
	if err != nil {
		return nil, err
	}
	config, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return nil, err
	}

	config.MaxConns = 25
	config.MaxConnLifetime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr})
	s := &Server{
		db:                pool,
		redis:             redisClient,
		logging:           appLogger.Logger,
		accessTokenSecret: accessTokenSecret,
	}
	s.router = s.registerRoutes()
	appLogger.Info("starting server")
	return s, nil
}

func (s *Server) registerRoutes() http.Handler {
	userRepo := repo.NewUserRepo(s.db, s.logging)
	userService := user_service.NewUserService(userRepo, s.accessTokenSecret)
	userHandler := userhandler.NewUserhandler(userService)
	bikeRepo := repo.NewBikeRepo(s.db, s.logging)
	bikeService := bike_service.NewBikeService(bikeRepo)
	bikeHandler := bikehandler.NewBikeHandler(bikeService)
	partyRepo := repo.NewPartyRepo(s.db, s.logging)
	partyService := party_service.NewPartyService(partyRepo)
	inviteRepo := repo.NewInviteRepo(s.db, s.logging)
	inviteService := invite_service.NewInviteService(inviteRepo)
	partyHandler := partyhandler.NewPartyHandler(partyService, inviteService)
	inviteHandler := invitehandler.NewInviteHandler(inviteService)
	bookmarkRepo := repo.NewBookmarkRepo(s.db)
	bookmarkService := bookmark_service.NewBookmarkService(bookmarkRepo, s.redis, s.logging)
	bookmarkHandler := bookmarkhandler.NewBookmarkHandler(bookmarkService, s.logging)
	yetToConquerRepo := repo.NewYetToConquerRepo(s.db)
	yetToConquerService := yet_to_conquer_service.New(yetToConquerRepo, s.redis, s.logging)
	yetToConquerHTTPHandler := yetToConquerHandler.New(yetToConquerService, s.logging)

	return routes.SetupRoutes(userHandler, bikeHandler, partyHandler, inviteHandler, bookmarkHandler, yetToConquerHTTPHandler, s.logging)
}

func (s *Server) Handler() http.Handler {
	return s.router
}
func (s *Server) Close() {
	_ = s.redis.Close()
	s.db.Close()
	_ = s.logging.Sync()
}
