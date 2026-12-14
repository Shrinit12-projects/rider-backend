package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"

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
