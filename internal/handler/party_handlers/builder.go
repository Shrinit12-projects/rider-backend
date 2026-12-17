package partyhandler

import (
	"github.com/shrinit12-projects/rider-backend/internal/service/invite_service"
	"github.com/shrinit12-projects/rider-backend/internal/service/party_service"
)

type PartyHandler struct {
	partyService  *party_service.PartyService
	inviteService *invite_service.InviteService
}

func NewPartyHandler(parties *party_service.PartyService, invites *invite_service.InviteService) *PartyHandler {
	return &PartyHandler{partyService: parties, inviteService: invites}
}
