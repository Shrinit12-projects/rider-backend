package invite_service

import (
	"context"

	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func (s *InviteService) Get(ctx context.Context, userID, inviteID string) (*models.Invite, error) {
	return s.Repo.Get(ctx, userID, inviteID)
}
