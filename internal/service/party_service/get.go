package party_service

import (
	"context"

	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func (s *PartyService) Get(ctx context.Context, userID, partyID string) (*models.Parties, error) {
	return s.Repo.Get(ctx, userID, partyID)
}
