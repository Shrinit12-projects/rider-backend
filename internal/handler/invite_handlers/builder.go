package invitehandler

import "github.com/shrinit12-projects/rider-backend/internal/service/invite_service"

type InviteHandler struct {
	service *invite_service.InviteService
}

func NewInviteHandler(service *invite_service.InviteService) *InviteHandler {
	return &InviteHandler{service: service}
}
