package user_service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/models"
	"github.com/shrinit12-projects/rider-backend/internal/utils"
	"go.uber.org/zap"
)

func (s *UserService) SignUp(
	ctx context.Context,
	req models.SignUpRequest,
) (*models.User, error) {
	if check := utils.ValidatePassword(req.Password); check != nil {
		s.Repo.Logging.Error("Invalid Password: %s", zap.Error(check))
		return nil, check
	}
	hashPassword, err := utils.GeneratePasswordHash(req.Password)
	if err != nil {
		s.Repo.Logging.Error("Error while generating Password Hash")
		return nil, err
	}
	user, err := s.Repo.Create(ctx, req.FullName, req.Email, hashPassword)
	if err != nil {
		s.Repo.Logging.Error("Error while Inserting the User")
		return nil, err
	}

	return user, nil

}

func (s *UserService) SignIn(
	ctx context.Context,
	req models.SigninRequest,
) (*models.AuthResponse, error) {
	user, err := s.Repo.FindForSignIn(ctx, req.Email, req.RiderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, enums.ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	if err := utils.ComparePassword(user.PasswordHash, req.Password); err != nil {
		return nil, enums.ErrInvalidCredentials
	}
	response, err := s.issueTokenPair(ctx, user, "")
	if err != nil {
		return nil, err
	}
	return response, nil
}

func (s *UserService) RefreshTokens(
	ctx context.Context,
	refreshToken string,
) (*models.AuthResponse, error) {
	user, err := s.Repo.FindUserForRefresh(ctx, hashToken(refreshToken))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, enums.ErrInvalidRefreshToken
	}
	if err != nil {
		return nil, err
	}
	return s.issueTokenPair(ctx, user, refreshToken)
}

const (
	accessTokenTTL  = 30 * 24 * time.Hour
	refreshTokenTTL = 60 * 24 * time.Hour
)

func (s *UserService) issueTokenPair(
	ctx context.Context,
	user *models.User,
	oldRefreshToken string,
) (*models.AuthResponse, error) {
	now := time.Now().UTC()
	accessToken, err := s.generateAccessToken(user, now)
	if err != nil {
		return nil, err
	}
	refreshToken, err := generateOpaqueToken()
	if err != nil {
		return nil, err
	}

	accessExpiresAt := now.Add(accessTokenTTL)
	refreshExpiresAt := now.Add(refreshTokenTTL)
	accessHash := hashToken(accessToken)
	refreshHash := hashToken(refreshToken)

	if oldRefreshToken == "" {
		err = s.Repo.CreateTokenPair(
			ctx,
			user.ID,
			accessHash,
			accessExpiresAt,
			refreshHash,
			refreshExpiresAt,
		)
	} else {
		rotatedUser, rotateErr := s.Repo.RotateRefreshToken(
			ctx,
			hashToken(oldRefreshToken),
			accessHash,
			accessExpiresAt,
			refreshHash,
			refreshExpiresAt,
		)
		if rotateErr == nil {
			user = rotatedUser
		}
		err = rotateErr
	}
	if err != nil {
		return nil, err
	}

	return &models.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(accessTokenTTL.Seconds()),
		User:         *user,
	}, nil
}

type accessClaims struct {
	RiderID  string `json:"rider_id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	jwt.RegisteredClaims
}

func (s *UserService) generateAccessToken(user *models.User, now time.Time) (string, error) {
	tokenID, err := generateOpaqueToken()
	if err != nil {
		return "", err
	}
	claims := accessClaims{
		RiderID:  user.RiderID,
		Email:    user.Email,
		FullName: user.FullName,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "rider-backend",
			Subject:   user.ID,
			ID:        tokenID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.AccessTokenSecret))
}

func generateOpaqueToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
