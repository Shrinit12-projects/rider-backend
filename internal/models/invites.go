package models

import (
	"fmt"
	"time"
)

type InviteType string

const (
	InviteTypeRide  InviteType = "ride"
	InviteTypeRider InviteType = InviteTypeRide
	InviteTypeParty InviteType = "party"
)

type Invite struct {
	ID               string       `json:"id"`
	Heading          string       `json:"heading"`
	Description      string       `json:"description"`
	Type             InviteType   `json:"type"`
	Status           InviteStatus `json:"status"`
	CreatedAt        time.Time    `json:"created_at"`
	SenderName       string       `json:"sender_name"`
	SenderRiderID    string       `json:"sender_rider_id"`
	RecipientName    string       `json:"recipient_name,omitempty"`
	RecipientRiderID string       `json:"recipient_rider_id,omitempty"`
	PartyID          *string      `json:"party_id,omitempty"`
	RideID           *string      `json:"ride_id,omitempty"`

	Ride  *RideInvite  `json:"ride,omitempty"`
	Party *PartyInvite `json:"party,omitempty"`
}

type RideInvite struct {
	Date        time.Time `json:"date"`
	StartTime   string    `json:"start_time"`
	TotalKM     float64   `json:"total_km"`
	StartPlace  string    `json:"start_place"`
	Destination string    `json:"destination"`
}

type PartyInvite struct {
	PartyName        string `json:"party_name"`
	PartyCode        string `json:"party_code"`
	InvitedByName    string `json:"invited_by_name"`
	InvitedByRiderID string `json:"invited_by_rider_id"`
	TotalRiders      int    `json:"total_riders"`
}

type InviteCounts struct {
	PendingCount int `json:"pending_count"`
	RideCount    int `json:"ride_count"`
	AllCount     int `json:"all_count"`
	PartyCount   int `json:"party_count"`
}

type InviteListResponse struct {
	Invites []Invite     `json:"invites"`
	Counts  InviteCounts `json:"counts"`
}

type RespondInviteRequest struct {
	Status InviteStatus `json:"status"`
}

func (i Invite) InviteValidate() error {
	switch i.Type {
	case InviteTypeRider:
		if i.Ride == nil {
			return fmt.Errorf("ride details are required")
		}
		if i.Party != nil {
			return fmt.Errorf("party details are not allowed for rider invite")
		}

	case InviteTypeParty:
		if i.Party == nil {
			return fmt.Errorf("party details are required")
		}
		if i.Ride != nil {
			return fmt.Errorf("ride details are not allowed for party invite")
		}

	default:
		return fmt.Errorf("invalid invite type")
	}

	return nil
}
