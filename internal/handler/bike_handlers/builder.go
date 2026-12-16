package bikehandler

import "github.com/shrinit12-projects/rider-backend/internal/service/bike_service"

type BikeHandler struct {
	service *bike_service.BikeService
}

func NewBikeHandler(service *bike_service.BikeService) *BikeHandler {
	return &BikeHandler{service: service}
}
