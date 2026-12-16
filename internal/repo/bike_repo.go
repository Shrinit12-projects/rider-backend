package repo

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shrinit12-projects/rider-backend/internal/models"
	"go.uber.org/zap"
)

type BikeRepo struct {
	DB      *pgxpool.Pool
	Logging *zap.Logger
}

func NewBikeRepo(db *pgxpool.Pool, logger *zap.Logger) *BikeRepo {
	return &BikeRepo{DB: db, Logging: logger}
}

// Create stores a bike for its owner. The first bike in a user's garage is
// selected as active; subsequent bikes start inactive.
func (r *BikeRepo) Create(ctx context.Context, userID string, bike *models.Bike) (*models.Bike, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Locking the owner serializes concurrent creates for this user's garage.
	if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&userID); err != nil {
		return nil, err
	}
	if err := tx.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM bikes WHERE user_id = $1 AND is_active)`, userID).Scan(&bike.IsActive); err != nil {
		return nil, err
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO bikes (
			user_id, nickname, make, model, model_year,
			fuel_tank_capacity_liters, estimated_range_km, registration, is_active
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id::text, nickname, make, model, model_year,
		          fuel_tank_capacity_liters, estimated_range_km,
		          registration, is_active, created_at
	`, userID, bike.Nickname, bike.Make, bike.Model, bike.ModelYear,
		bike.FuelTankCapacityLiters, bike.EstimatedRangeKM, bike.Registration, bike.IsActive).Scan(
		&bike.ID,
		&bike.Nickname,
		&bike.Make,
		&bike.Model,
		&bike.ModelYear,
		&bike.FuelTankCapacityLiters,
		&bike.EstimatedRangeKM,
		&bike.Registration,
		&bike.IsActive,
		&bike.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return bike, nil
}
