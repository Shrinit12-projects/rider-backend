package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/models"
	"go.uber.org/zap"
)

type UserRepo struct {
	DB      *pgxpool.Pool
	Logging *zap.Logger
}

func NewUserRepo(db *pgxpool.Pool, appLogger *zap.Logger) *UserRepo {
	return &UserRepo{DB: db, Logging: appLogger}
}

// Create allocates a RiderID of the form initials+sequence (for example SP0001).
// The counter increment and user insert share a transaction so concurrent signups
// cannot receive the same RiderID.
func (r *UserRepo) Create(
	ctx context.Context,
	fullName string,
	email string,
	passwordHash string,
) (*models.User, error) {
	initials, err := nameInitials(fullName)
	if err != nil {
		return nil, err
	}

	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var sequence int
	err = tx.QueryRow(ctx, `
		INSERT INTO rider_id_counters (initials, last_value)
		VALUES ($1, 1)
		ON CONFLICT (initials) DO UPDATE
		SET last_value = rider_id_counters.last_value + 1
		WHERE rider_id_counters.last_value < 9999
		RETURNING last_value
	`, initials).Scan(&sequence)
	if err != nil {
		return nil, fmt.Errorf("allocate RiderID sequence for %s: %w", initials, err)
	}
	riderID := fmt.Sprintf("%s%04d", initials, sequence)

	user := &models.User{}
	err = tx.QueryRow(ctx, `
		INSERT INTO users (rider_id, full_name, email, password_hash)
		VALUES ($1, $2, $3, $4)
		RETURNING id, rider_id, full_name, email, password_hash, created_at
	`, riderID, fullName, email, passwordHash).Scan(
		&user.ID,
		&user.RiderID,
		&user.FullName,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "uq_users_email" {
			return nil, enums.ErrUserExists
		}
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit user creation: %w", err)
	}
	return user, nil
}

// FindForSignIn loads a user by email or RiderID, including the password hash
// needed by the service to verify the submitted password.
func (r *UserRepo) FindForSignIn(
	ctx context.Context,
	email string,
	riderID string,
) (*models.User, error) {
	query := `
		SELECT id, rider_id, full_name, email, password_hash, created_at
		FROM users
		WHERE email = $1
	`
	identifier := email
	if email == "" {
		query = `
			SELECT id, rider_id, full_name, email, password_hash, created_at
			FROM users
			WHERE rider_id = $1
		`
		identifier = riderID
	}

	user := &models.User{}
	err := r.DB.QueryRow(ctx, query, identifier).Scan(
		&user.ID,
		&user.RiderID,
		&user.FullName,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepo) FindUserForRefresh(ctx context.Context, refreshHash string) (*models.User, error) {
	user := &models.User{}
	err := r.DB.QueryRow(ctx, `
		SELECT u.id::text, u.rider_id, u.full_name, u.email, u.created_at
		FROM auth_tokens AS t
		JOIN users AS u ON u.id = t.user_id
		WHERE t.token_hash = $1 AND t.token_type = 'refresh'
	`, refreshHash).Scan(
		&user.ID,
		&user.RiderID,
		&user.FullName,
		&user.Email,
		&user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// CreateTokenPair stores hashes of an access/refresh token pair. Raw tokens
// are only returned to the client and are never persisted.
func (r *UserRepo) CreateTokenPair(
	ctx context.Context,
	userID string,
	accessHash string,
	accessExpiresAt time.Time,
	refreshHash string,
	refreshExpiresAt time.Time,
) error {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var familyID string
	if err := tx.QueryRow(ctx, `SELECT gen_random_uuid()::text`).Scan(&familyID); err != nil {
		return err
	}
	if err := insertAuthToken(ctx, tx, userID, familyID, accessHash, "access", accessExpiresAt); err != nil {
		return err
	}
	if err := insertAuthToken(ctx, tx, userID, familyID, refreshHash, "refresh", refreshExpiresAt); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// RotateRefreshToken invalidates the presented refresh token and stores a new
// pair. Reuse of a revoked token revokes the entire token family.
func (r *UserRepo) RotateRefreshToken(
	ctx context.Context,
	oldRefreshHash string,
	newAccessHash string,
	accessExpiresAt time.Time,
	newRefreshHash string,
	refreshExpiresAt time.Time,
) (*models.User, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var userID, familyID string
	var expiresAt time.Time
	var revoked bool
	user := &models.User{}
	err = tx.QueryRow(ctx, `
		SELECT t.user_id::text, t.family_id::text, t.expires_at,
		       (t.revoked_at IS NOT NULL), u.id::text, u.rider_id,
		       u.full_name, u.email, u.created_at
		FROM auth_tokens AS t
		JOIN users AS u ON u.id = t.user_id
		WHERE t.token_hash = $1 AND t.token_type = 'refresh'
		FOR UPDATE OF t
	`, oldRefreshHash).Scan(
		&userID,
		&familyID,
		&expiresAt,
		&revoked,
		&user.ID,
		&user.RiderID,
		&user.FullName,
		&user.Email,
		&user.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, enums.ErrInvalidRefreshToken
	}
	if err != nil {
		return nil, err
	}

	if revoked || !expiresAt.After(time.Now()) {
		if revoked {
			if _, err := tx.Exec(ctx, `
				UPDATE auth_tokens SET revoked_at = COALESCE(revoked_at, now())
				WHERE family_id = $1
			`, familyID); err != nil {
				return nil, err
			}
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, err
		}
		return nil, enums.ErrInvalidRefreshToken
	}

	if _, err := tx.Exec(ctx, `UPDATE auth_tokens SET revoked_at = now() WHERE token_hash = $1`, oldRefreshHash); err != nil {
		return nil, err
	}
	if err := insertAuthToken(ctx, tx, userID, familyID, newAccessHash, "access", accessExpiresAt); err != nil {
		return nil, err
	}
	if err := insertAuthToken(ctx, tx, userID, familyID, newRefreshHash, "refresh", refreshExpiresAt); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return user, nil
}

func insertAuthToken(
	ctx context.Context,
	tx pgx.Tx,
	userID string,
	familyID string,
	tokenHash string,
	tokenType string,
	expiresAt time.Time,
) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO auth_tokens (user_id, family_id, token_hash, token_type, expires_at)
		VALUES ($1, $2, $3, $4, $5)
	`, userID, familyID, tokenHash, tokenType, expiresAt)
	return err
}

func nameInitials(fullName string) (string, error) {
	parts := strings.Fields(fullName)
	if len(parts) < 2 {
		return "", fmt.Errorf("full name must include a first and last name")
	}
	first := []rune(parts[0])
	last := []rune(parts[len(parts)-1]) // Any middle names are intentionally ignored.
	if len(first) == 0 || len(last) == 0 {
		return "", fmt.Errorf("full name must include a first and last name")
	}
	return string([]rune{unicode.ToUpper(first[0]), unicode.ToUpper(last[0])}), nil
}

// FindUserForAccessToken returns the profile associated with a currently active
// access token hash. The raw bearer token is never stored in the database.
func (r *UserRepo) FindUserForAccessToken(ctx context.Context, accessHash string) (*models.User, error) {
	user := &models.User{}
	err := r.DB.QueryRow(ctx, `
		SELECT u.id::text, u.rider_id, u.full_name, u.email, u.created_at
		FROM auth_tokens AS t
		JOIN users AS u ON u.id = t.user_id
		WHERE t.token_hash = $1
		  AND t.token_type = 'access'
		  AND t.revoked_at IS NULL
		  AND t.expires_at > now()
	`, accessHash).Scan(
		&user.ID,
		&user.RiderID,
		&user.FullName,
		&user.Email,
		&user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepo) GetRiderByID(ctx context.Context, riderID string) (*models.Rider, error) {
	rider := &models.Rider{}
	err := r.DB.QueryRow(ctx, `
		SELECT full_name, rider_id FROM users WHERE rider_id = $1
	`, riderID).Scan(&rider.FullName, &rider.RiderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, enums.ErrRiderNotFound
	}
	if err != nil {
		return nil, err
	}
	return rider, nil
}
