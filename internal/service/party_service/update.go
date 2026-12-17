package party_service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func (s *PartyService) Update(ctx context.Context, userID, partyID string, req models.UpdatePartyRequest) (*models.Parties, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.HomeRegion = strings.TrimSpace(req.HomeRegion)
	if req.Name == "" || utf8.RuneCountInString(req.Name) > 100 || req.HomeRegion == "" || utf8.RuneCountInString(req.HomeRegion) > 160 {
		return nil, enums.ErrInvalidPartyDetails
	}
	return s.Repo.Update(ctx, userID, partyID, req)
}
