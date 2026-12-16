package bike_service

import "github.com/shrinit12-projects/rider-backend/internal/repo"

type BikeService struct {
	Repo *repo.BikeRepo
}

func NewBikeService(bikeRepo *repo.BikeRepo) *BikeService {
	return &BikeService{Repo: bikeRepo}
}
