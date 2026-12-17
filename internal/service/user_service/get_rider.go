package user_service

import (
	"context"
	"strings"

	"github.com/shrinit12-projects/rider-backend/internal/models"
)

func (s *UserService) GetRiderByID(ctx context.Context, riderID string) (*models.Rider, error) {
	return s.Repo.GetRiderByID(ctx, strings.ToUpper(strings.TrimSpace(riderID)))
}
