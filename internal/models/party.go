package models

import "time"

type InviteStatus string

const (
	StatusPending  InviteStatus = "pending"
	StatusAccepted InviteStatus = "accepted"
	StatusRejected InviteStatus = "rejected"
)

type PartyRole string

const (
	PartyRoleLeader PartyRole = "leader"
	PartyRoleMember PartyRole = "member"
)

type Members struct {
	Name    string       `json:"name"`
	RiderID string       `json:"rider_id"`
	Status  InviteStatus `json:"status"`
	Role    PartyRole    `json:"role"`
}

type Parties struct {
	ID         string    `json:"id"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	HomeRegion string    `json:"home_region"`
	CreatedBy  string    `json:"created_by"`
	CreatedAt  time.Time `json:"created_at"`
	Members    []Members `json:"members,omitempty"`
}

type CreatePartyRequest struct {
	Name       string                     `json:"name"`
	HomeRegion string                     `json:"home_region"`
	Members    []CreatePartyMemberRequest `json:"members"`
}

// CreatePartyMemberRequest identifies a rider to invite while creating a party.
// Membership is only granted after the rider accepts the generated invite.
type CreatePartyMemberRequest struct {
	RiderID string `json:"rider_id"`
}

type UpdatePartyRequest struct {
	Name       string `json:"name"`
	HomeRegion string `json:"home_region"`
}

type InviteRiderRequest struct {
	RiderID string `json:"rider_id"`
}

type UpdateMemberRoleRequest struct {
	Role PartyRole `json:"role"`
}
