package cmd

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	logger "github.com/shrinit12-projects/rider-backend/internal/config"
	userhandler "github.com/shrinit12-projects/rider-backend/internal/handler/user_handlers"
	"github.com/shrinit12-projects/rider-backend/internal/repo"
	"github.com/shrinit12-projects/rider-backend/internal/routes"
	"github.com/shrinit12-projects/rider-backend/internal/service/user_service"
	"go.uber.org/zap"
)

type Server struct {
	db      *pgxpool.Pool
	router  http.Handler
	logging *zap.Logger
}

func NewServer(ctx context.Context, connStr string) (*Server, error) {
	appLogger, err := logger.New(logger.Config{
		Environment: "development",
		Level:       "debug",
	})
	if err != nil {
		return nil, err
	}
	defer appLogger.Sync()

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
	s := &Server{
		db:      pool,
		logging: appLogger.Logger,
	}
	s.router = s.registerRoutes()
	appLogger.Info("starting server")
	s.registerRoutes()
	return s, nil
}

func (s *Server) registerRoutes() http.Handler {
	userRepo := repo.NewUserRepo(s.db, s.logging)
	userService := user_service.NewUserService(userRepo)
	userHandler := userhandler.NewUserhandler(userService)

	return routes.SetupRoutes(userHandler)
}

func (s *Server) Handler() http.Handler {
	return s.router
}
func (s *Server) Close() {
	s.db.Close()
	_ = s.logging.Sync()
}

