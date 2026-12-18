package repo

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/models"
)

type BookmarkRepo struct {
	DB *pgxpool.Pool
}

func NewBookmarkRepo(db *pgxpool.Pool) *BookmarkRepo {
	return &BookmarkRepo{DB: db}
}

func (r *BookmarkRepo) Create(ctx context.Context, userID string, bookmark *models.Bookmark) (*models.Bookmark, error) {
	return scanBookmark(r.DB.QueryRow(ctx, `
		INSERT INTO bookmarks (
			user_id, label, custom_label, bookmark_name, full_address, latitude, longitude
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id::text, label, custom_label, bookmark_name, full_address,
		          latitude, longitude, created_at, updated_at
	`, userID, bookmark.Label, bookmark.CustomLabel, bookmark.BookmarkName, bookmark.FullAddress,
		bookmark.Latitude, bookmark.Longitude))
}

func (r *BookmarkRepo) Update(ctx context.Context, userID, bookmarkID string, bookmark *models.Bookmark) (*models.Bookmark, error) {
	updated, err := scanBookmark(r.DB.QueryRow(ctx, `
		UPDATE bookmarks
		SET label = $3, custom_label = $4, bookmark_name = $5, full_address = $6,
		    latitude = $7, longitude = $8, updated_at = now()
		WHERE user_id = $1 AND id = $2
		RETURNING id::text, label, custom_label, bookmark_name, full_address,
		          latitude, longitude, created_at, updated_at
	`, userID, bookmarkID, bookmark.Label, bookmark.CustomLabel, bookmark.BookmarkName,
		bookmark.FullAddress, bookmark.Latitude, bookmark.Longitude))
	if err != nil {
		return nil, mapBookmarkNotFound(err)
	}
	return updated, nil
}

func (r *BookmarkRepo) Delete(ctx context.Context, userID, bookmarkID string) error {
	command, err := r.DB.Exec(ctx, `DELETE FROM bookmarks WHERE user_id = $1 AND id = $2`, userID, bookmarkID)
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		return enums.ErrBookmarkNotFound
	}
	return nil
}

func (r *BookmarkRepo) List(ctx context.Context, userID string) ([]models.Bookmark, error) {
	rows, err := r.DB.Query(ctx, `
		SELECT id::text, label, custom_label, bookmark_name, full_address,
		       latitude, longitude, created_at, updated_at
		FROM bookmarks
		WHERE user_id = $1
		ORDER BY created_at DESC, id
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bookmarks := make([]models.Bookmark, 0)
	for rows.Next() {
		bookmark, err := scanBookmark(rows)
		if err != nil {
			return nil, err
		}
		bookmarks = append(bookmarks, *bookmark)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return bookmarks, nil
}

type bookmarkScanner interface {
	Scan(dest ...any) error
}

func scanBookmark(row bookmarkScanner) (*models.Bookmark, error) {
	bookmark := &models.Bookmark{}
	err := row.Scan(
		&bookmark.ID,
		&bookmark.Label,
		&bookmark.CustomLabel,
		&bookmark.BookmarkName,
		&bookmark.FullAddress,
		&bookmark.Latitude,
		&bookmark.Longitude,
		&bookmark.CreatedAt,
		&bookmark.UpdatedAt,
	)
	if err != nil {
		return nil, mapBookmarkNotFound(err)
	}
	return bookmark, nil
}

func mapBookmarkNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return enums.ErrBookmarkNotFound
	}
	return err
}
