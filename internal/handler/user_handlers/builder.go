package userhandler

import "github.com/shrinit12-projects/rider-backend/internal/service/user_service"

type UserHandler struct {
	userService user_service.UserService
}

func NewUserhandler(userService *user_service.UserService) *UserHandler{
	return &UserHandler{
		userService: *userService,
	}
}