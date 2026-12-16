package bike_service

import (
	"context"

	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func (s *BikeService) UpdateBike(ctx context.Context, userID, bikeID string, req models.CreateBikeRequest) (*models.Bike, error) {
	bike, err := validateBikeDetails(req)
	if err != nil {
		return nil, err
	}
	return s.Repo.Update(ctx, userID, bikeID, bike)
}
