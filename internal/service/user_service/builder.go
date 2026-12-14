package user_service

import (
	"github.com/shrinit12-projects/rider-backend/internal/repo"
)

type UserService struct {
	Repo *repo.UserRepo
}

func NewUserService(userRepo *repo.UserRepo) *UserService {
	return &UserService{
		Repo: userRepo,
	}
}
