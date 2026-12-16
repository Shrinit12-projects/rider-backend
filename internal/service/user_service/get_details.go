package user_service

import (
	"context"
	"errors"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/models"
)

// AuthenticateAccessToken validates a signed access token and confirms that
// its corresponding database record is still active before returning the user.
func (s *UserService) AuthenticateAccessToken(ctx context.Context, rawToken string) (*models.User, error) {
	claims := &accessClaims{}
	token, err := jwt.ParseWithClaims(rawToken, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, enums.ErrInvalidAccessToken
		}
		return []byte(s.AccessTokenSecret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithIssuer("rider-backend"))
	if err != nil || token == nil || !token.Valid || claims.Subject == "" {
		return nil, enums.ErrInvalidAccessToken
	}

	user, err := s.Repo.FindUserForAccessToken(ctx, hashToken(rawToken))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, enums.ErrInvalidAccessToken
	}
	if err != nil {
		return nil, err
	}
	if user.ID != claims.Subject {
		return nil, enums.ErrInvalidAccessToken
	}
	return user, nil
}
