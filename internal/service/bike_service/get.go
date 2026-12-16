package bike_service

import (
	"context"

	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func (s *BikeService) GetBike(ctx context.Context, userID, bikeID string) (*models.Bike, error) {
	return s.Repo.Get(ctx, userID, bikeID)
}
