package repo

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shrinit12-projects/rider-backend/enums"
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

func (r *BikeRepo) List(ctx context.Context, userID string) ([]models.Bike, error) {
	rows, err := r.DB.Query(ctx, `
		SELECT id::text, nickname, make, model, model_year,
		       fuel_tank_capacity_liters, estimated_range_km,
		       registration, is_active, created_at
		FROM bikes
		WHERE user_id = $1
		ORDER BY is_active DESC, created_at DESC, id
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bikes := make([]models.Bike, 0)
	for rows.Next() {
		bike, err := scanBike(rows)
		if err != nil {
			return nil, err
		}
		bikes = append(bikes, *bike)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return bikes, nil
}

func (r *BikeRepo) Get(ctx context.Context, userID, bikeID string) (*models.Bike, error) {
	bike, err := scanBike(r.DB.QueryRow(ctx, `
		SELECT id::text, nickname, make, model, model_year,
		       fuel_tank_capacity_liters, estimated_range_km,
		       registration, is_active, created_at
		FROM bikes
		WHERE user_id = $1 AND id = $2
	`, userID, bikeID))
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, enums.ErrBikeNotFound
		}
		return nil, err
	}
	return bike, nil
}

func (r *BikeRepo) Update(ctx context.Context, userID, bikeID string, bike *models.Bike) (*models.Bike, error) {
	updated, err := scanBike(r.DB.QueryRow(ctx, `
		UPDATE bikes
		SET nickname = $3, make = $4, model = $5, model_year = $6,
		    fuel_tank_capacity_liters = $7, estimated_range_km = $8,
		    registration = $9
		WHERE user_id = $1 AND id = $2
		RETURNING id::text, nickname, make, model, model_year,
		          fuel_tank_capacity_liters, estimated_range_km,
		          registration, is_active, created_at
	`, userID, bikeID, bike.Nickname, bike.Make, bike.Model, bike.ModelYear,
		bike.FuelTankCapacityLiters, bike.EstimatedRangeKM, bike.Registration))
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, enums.ErrBikeNotFound
		}
		return nil, err
	}
	return updated, nil
}

func (r *BikeRepo) Delete(ctx context.Context, userID, bikeID string) error {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&userID); err != nil {
		return err
	}
	var wasActive bool
	err = tx.QueryRow(ctx, `
		DELETE FROM bikes
		WHERE user_id = $1 AND id = $2
		RETURNING is_active
	`, userID, bikeID).Scan(&wasActive)
	if err == pgx.ErrNoRows {
		return enums.ErrBikeNotFound
	}
	if err != nil {
		return err
	}

	if wasActive {
		var nextBikeID string
		err := tx.QueryRow(ctx, `
			SELECT id::text FROM bikes
			WHERE user_id = $1
		ORDER BY created_at, id
		LIMIT 1
		FOR UPDATE
		`, userID).Scan(&nextBikeID)
		if err != nil && err != pgx.ErrNoRows {
			return err
		}
		if err == nil {
			if _, err := tx.Exec(ctx, `UPDATE bikes SET is_active = TRUE WHERE id = $1`, nextBikeID); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}

type bikeScanner interface {
	Scan(dest ...any) error
}

func scanBike(row bikeScanner) (*models.Bike, error) {
	bike := &models.Bike{}
	err := row.Scan(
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
	return bike, err
}
