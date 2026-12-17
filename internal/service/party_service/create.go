package party_service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func (s *PartyService) Create(ctx context.Context, userID string, req models.CreatePartyRequest) (*models.Parties, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.HomeRegion = strings.TrimSpace(req.HomeRegion)
	if req.Name == "" || utf8.RuneCountInString(req.Name) > 100 || req.HomeRegion == "" || utf8.RuneCountInString(req.HomeRegion) > 160 || len(req.Members) < 1 {
		return nil, enums.ErrInvalidPartyDetails
	}
	seen := make(map[string]struct{}, len(req.Members))
	for i := range req.Members {
		req.Members[i].RiderID = strings.TrimSpace(req.Members[i].RiderID)
		if req.Members[i].RiderID == "" {
			return nil, enums.ErrInvalidPartyDetails
		}
		if _, exists := seen[req.Members[i].RiderID]; exists {
			return nil, enums.ErrInvalidPartyDetails
		}
		seen[req.Members[i].RiderID] = struct{}{}
	}
	return s.Repo.Create(ctx, userID, req)
}
