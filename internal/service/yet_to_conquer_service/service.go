package yet_to_conquer_service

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
	"github.com/shrinit12-projects/rider-backend/internal/repo"
	"go.uber.org/zap"
)

const cacheTTL = 5 * time.Minute
const cacheTimeout = 500 * time.Millisecond

type Service struct {
	Repo   *repo.YetToConquerRepo
	Cache  redis.UniversalClient
	Logger *zap.Logger
}

func New(r *repo.YetToConquerRepo, cache redis.UniversalClient, logger *zap.Logger) *Service {
	return &Service{Repo: r, Cache: cache, Logger: logger}
}

func (s *Service) Create(ctx context.Context, userID string, req models.SaveYetToConquerRequest) (*models.YetToConquerPlace, error) {
	place, err := validate(req, true)
	if err != nil {
		return nil, err
	}
	created, err := s.Repo.Create(ctx, userID, place)
	if err == nil {
		s.invalidateLists(ctx, userID)
	}
	return created, err
}

func (s *Service) Get(ctx context.Context, userID, placeID string) (*models.YetToConquerPlace, error) {
	key := detailKey(userID, placeID)
	if cached, ok := s.readCache(ctx, key); ok {
		var place models.YetToConquerPlace
		if json.Unmarshal(cached, &place) == nil {
			return &place, nil
		}
		s.deleteCache(ctx, key, userID)
	}
	place, err := s.Repo.Get(ctx, userID, placeID)
	if err == nil {
		s.writeCache(ctx, key, place, userID)
	}
	return place, err
}

func (s *Service) List(ctx context.Context, userID, status string) ([]models.YetToConquerPlace, error) {
	if status != "" && status != string(models.YetToConquerPlanned) && status != string(models.YetToConquerConquered) {
		return nil, enums.ErrInvalidYetToConquerDetails
	}
	key := listKey(userID, status)
	if cached, ok := s.readCache(ctx, key); ok {
		var places []models.YetToConquerPlace
		if json.Unmarshal(cached, &places) == nil && places != nil {
			return places, nil
		}
		s.deleteCache(ctx, key, userID)
	}
	places, err := s.Repo.List(ctx, userID, status)
	if err == nil {
		s.writeCache(ctx, key, places, userID)
	}
	return places, err
}

func (s *Service) Update(ctx context.Context, userID, placeID string, req models.SaveYetToConquerRequest) (*models.YetToConquerPlace, error) {
	place, err := validate(req, false)
	if err != nil {
		return nil, err
	}
	updated, err := s.Repo.Update(ctx, userID, placeID, place)
	if err == nil {
		s.invalidateLists(ctx, userID)
		s.writeCache(ctx, detailKey(userID, placeID), updated, userID)
	}
	return updated, err
}

func (s *Service) Delete(ctx context.Context, userID, placeID string) error {
	if err := s.Repo.Delete(ctx, userID, placeID); err != nil {
		return err
	}
	s.invalidateLists(ctx, userID)
	s.deleteCache(ctx, detailKey(userID, placeID), userID)
	return nil
}

func listKey(userID, status string) string {
	if status == "" {
		status = "all"
	}
	return "rider-backend:yet-to-conquer:list:" + userID + ":" + status
}

func detailKey(userID, placeID string) string {
	return "rider-backend:yet-to-conquer:detail:" + userID + ":" + placeID
}

func (s *Service) readCache(ctx context.Context, key string) ([]byte, bool) {
	if s.Cache == nil {
		return nil, false
	}
	cacheCtx, cancel := context.WithTimeout(ctx, cacheTimeout)
	defer cancel()
	value, err := s.Cache.Get(cacheCtx, key).Bytes()
	if err == nil {
		return value, true
	}
	if err != redis.Nil {
		s.warn("Yet-to-conquer Redis read failed; loading from database", err, "")
	}
	return nil, false
}

func (s *Service) writeCache(ctx context.Context, key string, value any, userID string) {
	if s.Cache == nil {
		return
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		s.warn("Could not encode yet-to-conquer cache value", err, userID)
		return
	}
	cacheCtx, cancel := context.WithTimeout(ctx, cacheTimeout)
	defer cancel()
	if err := s.Cache.Set(cacheCtx, key, encoded, cacheTTL).Err(); err != nil {
		s.warn("Yet-to-conquer Redis write failed", err, userID)
	}
}

func (s *Service) deleteCache(ctx context.Context, key, userID string) {
	if s.Cache == nil {
		return
	}
	cacheCtx, cancel := context.WithTimeout(ctx, cacheTimeout)
	defer cancel()
	if err := s.Cache.Del(cacheCtx, key).Err(); err != nil {
		s.warn("Yet-to-conquer Redis invalidation failed", err, userID)
	}
}

func (s *Service) invalidateLists(ctx context.Context, userID string) {
	for _, status := range []string{"", string(models.YetToConquerPlanned), string(models.YetToConquerConquered)} {
		s.deleteCache(ctx, listKey(userID, status), userID)
	}
}

func (s *Service) warn(message string, err error, userID string) {
	if s.Logger == nil {
		return
	}
	fields := []zap.Field{zap.Error(err)}
	if userID != "" {
		fields = append(fields, zap.String("user_id", userID))
	}
	s.Logger.Warn(message, fields...)
}

func validate(req models.SaveYetToConquerRequest, creating bool) (*models.YetToConquerPlace, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Address = strings.TrimSpace(req.Address)
	if req.RouteNotes != nil {
		notes := strings.TrimSpace(*req.RouteNotes)
		if notes == "" {
			req.RouteNotes = nil
		} else {
			req.RouteNotes = &notes
		}
	}
	status := models.YetToConquerPlanned
	if req.Status != "" {
		status = models.YetToConquerStatus(req.Status)
	} else if !creating {
		return nil, enums.ErrInvalidYetToConquerDetails
	}
	if (status != models.YetToConquerPlanned && status != models.YetToConquerConquered) ||
		req.Name == "" || utf8.RuneCountInString(req.Name) > 150 ||
		req.Address == "" || utf8.RuneCountInString(req.Address) > 500 ||
		math.IsNaN(req.Latitude) || math.IsInf(req.Latitude, 0) || req.Latitude < -90 || req.Latitude > 90 ||
		math.IsNaN(req.Longitude) || math.IsInf(req.Longitude, 0) || req.Longitude < -180 || req.Longitude > 180 ||
		(req.RouteNotes != nil && utf8.RuneCountInString(*req.RouteNotes) > 2000) {
		return nil, enums.ErrInvalidYetToConquerDetails
	}
	return &models.YetToConquerPlace{Name: req.Name, Address: req.Address, Latitude: req.Latitude, Longitude: req.Longitude, RouteNotes: req.RouteNotes, Status: status}, nil
}
