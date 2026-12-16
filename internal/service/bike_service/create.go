package bike_service

import (
	"context"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func (s *BikeService) CreateBike(ctx context.Context, userID string, req models.CreateBikeRequest) (*models.Bike, error) {
	bike, err := validateBikeDetails(req)
	if err != nil {
		return nil, err
	}
	return s.Repo.Create(ctx, userID, bike)
}

func validateBikeDetails(req models.CreateBikeRequest) (*models.Bike, error) {
	req.Nickname = strings.TrimSpace(req.Nickname)
	req.Make = strings.TrimSpace(req.Make)
	req.Model = strings.TrimSpace(req.Model)
	if req.Registration != nil {
		registration := strings.TrimSpace(*req.Registration)
		if registration == "" {
			req.Registration = nil
		} else {
			req.Registration = &registration
		}
	}
	if req.Nickname == "" || utf8.RuneCountInString(req.Nickname) > 100 ||
		req.Make == "" || utf8.RuneCountInString(req.Make) > 100 ||
		req.Model == "" || utf8.RuneCountInString(req.Model) > 100 ||
		req.ModelYear < 1885 || req.ModelYear > time.Now().Year()+1 ||
		math.IsNaN(req.FuelTankCapacityLiters) || math.IsInf(req.FuelTankCapacityLiters, 0) || req.FuelTankCapacityLiters <= 0 ||
		(req.EstimatedRangeKM != nil && *req.EstimatedRangeKM <= 0) ||
		(req.Registration != nil && utf8.RuneCountInString(*req.Registration) > 32) {
		return nil, enums.ErrInvalidBikeDetails
	}

	bike := &models.Bike{
		Nickname:               req.Nickname,
		Make:                   req.Make,
		Model:                  req.Model,
		ModelYear:              req.ModelYear,
		FuelTankCapacityLiters: req.FuelTankCapacityLiters,
		EstimatedRangeKM:       req.EstimatedRangeKM,
		Registration:           req.Registration,
	}
	return bike, nil
}
