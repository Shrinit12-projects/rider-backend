package invite_service

import (
	"context"
	"strings"

	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func normalizeFilter(filter string) (string, error) {
	filter = strings.ToLower(strings.TrimSpace(filter))
	if filter == "" {
		filter = "all"
	}
	if filter != "all" && filter != "ride" && filter != "party" {
		return "", enums.ErrInvalidInviteFilter
	}
	return filter, nil
}

func (s *InviteService) ListReceived(ctx context.Context, userID, filter string) (*models.InviteListResponse, error) {
	filter, err := normalizeFilter(filter)
	if err != nil {
		return nil, err
	}
	return s.Repo.ListReceived(ctx, userID, filter)
}

func (s *InviteService) ListSent(ctx context.Context, userID, filter string) (*models.InviteListResponse, error) {
	filter, err := normalizeFilter(filter)
	if err != nil {
		return nil, err
	}
	return s.Repo.ListSent(ctx, userID, filter)
}
