package models

import "time"

type Bike struct {
	ID                     string    `json:"id"`
	Nickname               string    `json:"nickname"`
	Make                   string    `json:"make"`
	Model                  string    `json:"model"`
	ModelYear              int       `json:"model_year"`
	FuelTankCapacityLiters float64   `json:"fuel_tank_capacity_liters"`
	EstimatedRangeKM       *int      `json:"estimated_range_km,omitempty"`
	Registration           *string   `json:"registration,omitempty"`
	IsActive               bool      `json:"is_active"`
	CreatedAt              time.Time `json:"created_at"`
}

type CreateBikeRequest struct {
	Nickname               string  `json:"nickname"`
	Make                   string  `json:"make"`
	Model                  string  `json:"model"`
	ModelYear              int     `json:"model_year"`
	FuelTankCapacityLiters float64 `json:"fuel_tank_capacity_liters"`
	EstimatedRangeKM       *int    `json:"estimated_range_km,omitempty"`
	Registration           *string `json:"registration,omitempty"`
}
