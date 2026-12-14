package user_service

import (
	"context"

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
