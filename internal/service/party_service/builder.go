package party_service

import "github.com/shrinit12-projects/rider-backend/internal/repo"

type PartyService struct {
	Repo *repo.PartyRepo
}

func NewPartyService(partyRepo *repo.PartyRepo) *PartyService {
	return &PartyService{Repo: partyRepo}
}
