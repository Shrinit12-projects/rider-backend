package party_service

import (
	"context"

	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func (s *PartyService) Delete(ctx context.Context, userID, partyID string) error {
	return s.Repo.Delete(ctx, userID, partyID)
}

func (s *PartyService) Leave(ctx context.Context, userID, partyID string) error {
	return s.Repo.Leave(ctx, userID, partyID)
}

func (s *PartyService) SetMemberRole(ctx context.Context, userID, partyID, riderID string, role models.PartyRole) error {
	return s.Repo.SetMemberRole(ctx, userID, partyID, riderID, role)
}

func (s *PartyService) RemoveMember(ctx context.Context, userID, partyID, riderID string) error {
	return s.Repo.RemoveMember(ctx, userID, partyID, riderID)
}
