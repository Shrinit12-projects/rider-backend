package bike_service

import "context"

func (s *BikeService) DeleteBike(ctx context.Context, userID, bikeID string) error {
	return s.Repo.Delete(ctx, userID, bikeID)
}
