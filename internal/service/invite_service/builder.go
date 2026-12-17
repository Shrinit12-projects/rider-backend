package invite_service

import "github.com/shrinit12-projects/rider-backend/internal/repo"

type InviteService struct {
	Repo *repo.InviteRepo
}

func NewInviteService(inviteRepo *repo.InviteRepo) *InviteService {
	return &InviteService{Repo: inviteRepo}
}
