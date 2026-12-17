package invite_service

import (
	"context"
	"strings"

	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func (s *InviteService) InviteRiderToParty(ctx context.Context, senderID, partyID, riderID string) (*models.Invite, error) {
	riderID = strings.ToUpper(strings.TrimSpace(riderID))
	return s.Repo.CreatePartyInvite(ctx, senderID, partyID, riderID)
}
