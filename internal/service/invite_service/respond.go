package invite_service

import (
	"context"

	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func (s *InviteService) Respond(ctx context.Context, userID, inviteID string, status models.InviteStatus) (*models.Invite, error) {
	if status != models.StatusAccepted && status != models.StatusRejected {
		return nil, enums.ErrInvalidInviteStatus
	}
	return s.Repo.Respond(ctx, userID, inviteID, status)
}
