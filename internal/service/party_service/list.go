package party_service

import (
	"context"

	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func (s *PartyService) List(ctx context.Context, userID string) ([]models.Parties, error) {
	return s.Repo.ListForUser(ctx, userID)
}
