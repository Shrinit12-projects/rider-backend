package bookmarkhandler

import (
	"github.com/shrinit12-projects/rider-backend/internal/service/bookmark_service"
	"go.uber.org/zap"
)

type BookmarkHandler struct {
	service *bookmark_service.BookmarkService
	logger  *zap.Logger
}

func NewBookmarkHandler(service *bookmark_service.BookmarkService, logger *zap.Logger) *BookmarkHandler {
	return &BookmarkHandler{service: service, logger: logger}
}
