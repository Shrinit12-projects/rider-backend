package repo

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/models"
)

type YetToConquerRepo struct{ DB *pgxpool.Pool }

func NewYetToConquerRepo(db *pgxpool.Pool) *YetToConquerRepo { return &YetToConquerRepo{DB: db} }

func (r *YetToConquerRepo) Create(ctx context.Context, userID string, place *models.YetToConquerPlace) (*models.YetToConquerPlace, error) {
	return scanYetToConquer(r.DB.QueryRow(ctx, `
		INSERT INTO yet_to_conquer_places (user_id, name, address, latitude, longitude, route_notes, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id::text, name, address, latitude, longitude, route_notes, status, created_at, updated_at
	`, userID, place.Name, place.Address, place.Latitude, place.Longitude, place.RouteNotes, place.Status))
}

func (r *YetToConquerRepo) Get(ctx context.Context, userID, placeID string) (*models.YetToConquerPlace, error) {
	place, err := scanYetToConquer(r.DB.QueryRow(ctx, `
		SELECT id::text, name, address, latitude, longitude, route_notes, status, created_at, updated_at
		FROM yet_to_conquer_places WHERE user_id = $1 AND id = $2
	`, userID, placeID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, enums.ErrYetToConquerNotFound
	}
	return place, err
}

func (r *YetToConquerRepo) List(ctx context.Context, userID, status string) ([]models.YetToConquerPlace, error) {
	rows, err := r.DB.Query(ctx, `
		SELECT id::text, name, address, latitude, longitude, route_notes, status, created_at, updated_at
		FROM yet_to_conquer_places
		WHERE user_id = $1 AND ($2 = '' OR status = $2)
		ORDER BY created_at DESC, id
	`, userID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	places := make([]models.YetToConquerPlace, 0)
	for rows.Next() {
		place, err := scanYetToConquer(rows)
		if err != nil {
			return nil, err
		}
		places = append(places, *place)
	}
	return places, rows.Err()
}

func (r *YetToConquerRepo) Update(ctx context.Context, userID, placeID string, place *models.YetToConquerPlace) (*models.YetToConquerPlace, error) {
	updated, err := scanYetToConquer(r.DB.QueryRow(ctx, `
		UPDATE yet_to_conquer_places
		SET name = $3, address = $4, latitude = $5, longitude = $6, route_notes = $7, status = $8, updated_at = now()
		WHERE user_id = $1 AND id = $2
		RETURNING id::text, name, address, latitude, longitude, route_notes, status, created_at, updated_at
	`, userID, placeID, place.Name, place.Address, place.Latitude, place.Longitude, place.RouteNotes, place.Status))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, enums.ErrYetToConquerNotFound
	}
	return updated, err
}

func (r *YetToConquerRepo) Delete(ctx context.Context, userID, placeID string) error {
	result, err := r.DB.Exec(ctx, `DELETE FROM yet_to_conquer_places WHERE user_id = $1 AND id = $2`, userID, placeID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return enums.ErrYetToConquerNotFound
	}
	return nil
}

type yetToConquerScanner interface{ Scan(...any) error }

func scanYetToConquer(row yetToConquerScanner) (*models.YetToConquerPlace, error) {
	place := &models.YetToConquerPlace{}
	err := row.Scan(&place.ID, &place.Name, &place.Address, &place.Latitude, &place.Longitude, &place.RouteNotes, &place.Status, &place.CreatedAt, &place.UpdatedAt)
	return place, err
}
