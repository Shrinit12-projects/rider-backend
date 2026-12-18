package bookmark_service

import (
	"github.com/redis/go-redis/v9"
	"github.com/shrinit12-projects/rider-backend/internal/repo"
	"go.uber.org/zap"
)

type BookmarkService struct {
	Repo   *repo.BookmarkRepo
	Cache  redis.UniversalClient
	Logger *zap.Logger
}

func NewBookmarkService(bookmarkRepo *repo.BookmarkRepo, cache redis.UniversalClient, logger *zap.Logger) *BookmarkService {
	return &BookmarkService{Repo: bookmarkRepo, Cache: cache, Logger: logger}
}
