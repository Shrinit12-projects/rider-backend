package user_service

import (
	"github.com/shrinit12-projects/rider-backend/internal/repo"
)

type UserService struct {
	Repo              *repo.UserRepo
	AccessTokenSecret string
}

func NewUserService(userRepo *repo.UserRepo, accessTokenSecret string) *UserService {
	return &UserService{
		Repo:              userRepo,
		AccessTokenSecret: accessTokenSecret,
	}
}
