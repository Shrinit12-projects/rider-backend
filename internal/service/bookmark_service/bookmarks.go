package bookmark_service

import (
	"context"
	"encoding/json"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/redis/go-redis/v9"
	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/models"
	"go.uber.org/zap"
)

const bookmarkListCacheTTL = 10 * time.Minute
const bookmarkCacheOperationTimeout = 500 * time.Millisecond

func (s *BookmarkService) Create(ctx context.Context, userID string, req models.SaveBookmarkRequest) (*models.Bookmark, error) {
	bookmark, err := validateBookmark(req)
	if err != nil {
		return nil, err
	}
	created, err := s.Repo.Create(ctx, userID, bookmark)
	if err != nil {
		return nil, err
	}
	s.invalidateList(ctx, userID)
	return created, nil
}

func (s *BookmarkService) Update(ctx context.Context, userID, bookmarkID string, req models.SaveBookmarkRequest) (*models.Bookmark, error) {
	bookmark, err := validateBookmark(req)
	if err != nil {
		return nil, err
	}
	updated, err := s.Repo.Update(ctx, userID, bookmarkID, bookmark)
	if err != nil {
		return nil, err
	}
	s.invalidateList(ctx, userID)
	return updated, nil
}

func (s *BookmarkService) Delete(ctx context.Context, userID, bookmarkID string) error {
	if err := s.Repo.Delete(ctx, userID, bookmarkID); err != nil {
		return err
	}
	s.invalidateList(ctx, userID)
	return nil
}

func (s *BookmarkService) List(ctx context.Context, userID string) ([]models.Bookmark, error) {
	key := bookmarkListCacheKey(userID)
	if s.Cache != nil {
		cacheCtx, cancel := context.WithTimeout(ctx, bookmarkCacheOperationTimeout)
		cached, err := s.Cache.Get(cacheCtx, key).Bytes()
		cancel()
		switch {
		case err == nil:
			var bookmarks []models.Bookmark
			if err := json.Unmarshal(cached, &bookmarks); err == nil && bookmarks != nil {
				return bookmarks, nil
			}
			s.Logger.Warn("Cached bookmark list is invalid; loading from database", zap.String("user_id", userID))
			cacheCtx, cancel := context.WithTimeout(ctx, bookmarkCacheOperationTimeout)
			err := s.Cache.Del(cacheCtx, key).Err()
			cancel()
			if err != nil {
				s.Logger.Warn("Could not remove invalid bookmark cache", zap.Error(err), zap.String("user_id", userID))
			}
		case err != redis.Nil:
			s.Logger.Warn("Bookmark cache read failed; loading from database", zap.Error(err), zap.String("user_id", userID))
		}
	}

	bookmarks, err := s.Repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	if s.Cache != nil {
		if cached, err := json.Marshal(bookmarks); err != nil {
			s.Logger.Warn("Could not encode bookmark list for cache", zap.Error(err), zap.String("user_id", userID))
		} else {
			cacheCtx, cancel := context.WithTimeout(ctx, bookmarkCacheOperationTimeout)
			err := s.Cache.Set(cacheCtx, key, cached, bookmarkListCacheTTL).Err()
			cancel()
			if err != nil {
				s.Logger.Warn("Bookmark cache write failed", zap.Error(err), zap.String("user_id", userID))
			}
		}
	}
	return bookmarks, nil
}

func (s *BookmarkService) invalidateList(ctx context.Context, userID string) {
	if s.Cache == nil {
		return
	}
	cacheCtx, cancel := context.WithTimeout(ctx, bookmarkCacheOperationTimeout)
	err := s.Cache.Del(cacheCtx, bookmarkListCacheKey(userID)).Err()
	cancel()
	if err != nil {
		s.Logger.Warn("Bookmark cache invalidation failed", zap.Error(err), zap.String("user_id", userID))
	}
}

func bookmarkListCacheKey(userID string) string {
	return "rider-backend:bookmarks:list:" + userID
}

func validateBookmark(req models.SaveBookmarkRequest) (*models.Bookmark, error) {
	req.BookmarkName = strings.TrimSpace(req.BookmarkName)
	req.FullAddress = strings.TrimSpace(req.FullAddress)
	if req.CustomLabel != nil {
		customLabel := strings.TrimSpace(*req.CustomLabel)
		req.CustomLabel = &customLabel
	}

	switch req.Label {
	case models.BookmarkLabelHome, models.BookmarkLabelPG, models.BookmarkLabelRentRoom, models.BookmarkLabelWork:
		if req.CustomLabel != nil {
			return nil, enums.ErrInvalidBookmarkDetails
		}
	case models.BookmarkLabelOther:
		if req.CustomLabel == nil || *req.CustomLabel == "" || utf8.RuneCountInString(*req.CustomLabel) > 60 {
			return nil, enums.ErrInvalidBookmarkDetails
		}
	default:
		return nil, enums.ErrInvalidBookmarkDetails
	}

	if req.BookmarkName == "" || utf8.RuneCountInString(req.BookmarkName) > 100 ||
		req.FullAddress == "" || utf8.RuneCountInString(req.FullAddress) > 500 ||
		math.IsNaN(req.Latitude) || math.IsInf(req.Latitude, 0) || req.Latitude < -90 || req.Latitude > 90 ||
		math.IsNaN(req.Longitude) || math.IsInf(req.Longitude, 0) || req.Longitude < -180 || req.Longitude > 180 {
		return nil, enums.ErrInvalidBookmarkDetails
	}

	return &models.Bookmark{
		Label:        req.Label,
		CustomLabel:  req.CustomLabel,
		BookmarkName: req.BookmarkName,
		FullAddress:  req.FullAddress,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
	}, nil
}
