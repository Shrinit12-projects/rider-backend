package bike_service

import (
	"context"

	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func (s *BikeService) ListBikes(ctx context.Context, userID string) ([]models.Bike, error) {
	return s.Repo.List(ctx, userID)
}
