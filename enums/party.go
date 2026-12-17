package enums

import "errors"

var ErrPartyNotFound = errors.New("party not found")
var ErrPartyNotLeader = errors.New("party leader permission required")
var ErrPartyNotMember = errors.New("party membership not found")
var ErrLastPartyLeader = errors.New("party must retain at least one leader")
var ErrRiderNotFound = errors.New("rider not found")
var ErrRiderAlreadyInParty = errors.New("rider is already in party")
var ErrPendingPartyInviteExists = errors.New("pending party invite already exists")
var ErrInviteNotFound = errors.New("invite not found")
var ErrInviteNotPending = errors.New("invite is no longer pending")
var ErrInvalidPartyDetails = errors.New("invalid party details")
var ErrCannotInviteSelf = errors.New("cannot invite yourself")
var ErrInvalidInviteStatus = errors.New("invalid invite status")
var ErrInvalidInviteFilter = errors.New("invalid invite filter")
