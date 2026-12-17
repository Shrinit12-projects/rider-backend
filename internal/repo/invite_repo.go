package repo

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/models"
	"go.uber.org/zap"
)

type InviteRepo struct {
	DB      *pgxpool.Pool
	Logging *zap.Logger
}

func NewInviteRepo(db *pgxpool.Pool, logger *zap.Logger) *InviteRepo {
	return &InviteRepo{DB: db, Logging: logger}
}

func (r *InviteRepo) CreatePartyInvite(ctx context.Context, senderID, partyID, riderID string) (*models.Invite, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var lockedParty string
	if err := tx.QueryRow(ctx, `SELECT id::text FROM parties WHERE id = $1 FOR UPDATE`, partyID).Scan(&lockedParty); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, enums.ErrPartyNotFound
		}
		return nil, err
	}
	if err := requirePartyLeader(ctx, tx, partyID, senderID); err != nil {
		return nil, err
	}
	var recipientID string
	err = tx.QueryRow(ctx, `SELECT id::text FROM users WHERE rider_id = $1`, riderID).Scan(&recipientID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, enums.ErrRiderNotFound
	}
	if err != nil {
		return nil, err
	}
	if recipientID == senderID {
		return nil, enums.ErrCannotInviteSelf
	}
	var alreadyMember bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM party_members WHERE party_id = $1 AND user_id = $2)`, partyID, recipientID).Scan(&alreadyMember); err != nil {
		return nil, err
	}
	if alreadyMember {
		return nil, enums.ErrRiderAlreadyInParty
	}
	var inviteID string
	err = tx.QueryRow(ctx, `
		INSERT INTO invites (sender_id, recipient_id, invite_type, party_id, status)
		VALUES ($1, $2, 'party', $3, 'pending')
		RETURNING id::text
	`, senderID, recipientID, partyID).Scan(&inviteID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "uq_invites_pending_party_recipient" {
			return nil, enums.ErrPendingPartyInviteExists
		}
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.Get(ctx, recipientID, inviteID)
}

func (r *InviteRepo) ListReceived(ctx context.Context, userID, kind string) (*models.InviteListResponse, error) {
	return r.list(ctx, userID, false, kind)
}

func (r *InviteRepo) ListSent(ctx context.Context, userID, kind string) (*models.InviteListResponse, error) {
	return r.list(ctx, userID, true, kind)
}

func (r *InviteRepo) list(ctx context.Context, userID string, sent bool, kind string) (*models.InviteListResponse, error) {
	ownerColumn := "recipient_id"
	if sent {
		ownerColumn = "sender_id"
	}
	statusWhere := "AND status = 'pending'"
	if sent {
		statusWhere = ""
	}
	query := `SELECT count(*), count(*) FILTER (WHERE invite_type = 'ride'),
	                 count(*) FILTER (WHERE invite_type = 'party'),
	                 count(*) FILTER (WHERE status = 'pending')
	          FROM invites WHERE ` + ownerColumn + ` = $1 ` + statusWhere
	response := &models.InviteListResponse{Invites: make([]models.Invite, 0)}
	if err := r.DB.QueryRow(ctx, query, userID).Scan(
		&response.Counts.AllCount,
		&response.Counts.RideCount,
		&response.Counts.PartyCount,
		&response.Counts.PendingCount,
	); err != nil {
		return nil, err
	}

	query = `
		SELECT i.id::text, i.invite_type, i.status, i.created_at,
		       sender.full_name, sender.rider_id, recipient.full_name, recipient.rider_id,
		       i.party_id::text, i.ride_id::text,
		       COALESCE(p.name, i.ride_details->>'heading', ''),
		       COALESCE(i.ride_details->>'description', ''), COALESCE(p.code, ''),
	       COALESCE((SELECT count(*) FROM party_members WHERE party_id = p.id), 0),
	       i.ride_details
		FROM invites AS i
		JOIN users AS sender ON sender.id = i.sender_id
		JOIN users AS recipient ON recipient.id = i.recipient_id
		LEFT JOIN parties AS p ON p.id = i.party_id
		WHERE i.` + ownerColumn + ` = $1
		  AND ($2 = 'all' OR i.invite_type = $2)
	`
	if !sent {
		query += ` AND i.status = 'pending'`
	}
	query += ` ORDER BY i.created_at DESC, i.id`
	rows, err := r.DB.Query(ctx, query, userID, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		invite, err := scanInvite(rows)
		if err != nil {
			return nil, err
		}
		response.Invites = append(response.Invites, *invite)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return response, nil
}

func (r *InviteRepo) Get(ctx context.Context, userID, inviteID string) (*models.Invite, error) {
	invite, err := scanInvite(r.DB.QueryRow(ctx, inviteSelect+`
		WHERE i.id = $1 AND (i.sender_id = $2 OR i.recipient_id = $2)
	`, inviteID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, enums.ErrInviteNotFound
	}
	return invite, err
}

func (r *InviteRepo) Respond(ctx context.Context, userID, inviteID string, status models.InviteStatus) (*models.Invite, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var inviteType, currentStatus string
	var partyID *string
	err = tx.QueryRow(ctx, `
		SELECT invite_type, status, party_id::text FROM invites
		WHERE id = $1 AND recipient_id = $2 FOR UPDATE
	`, inviteID, userID).Scan(&inviteType, &currentStatus, &partyID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, enums.ErrInviteNotFound
	}
	if err != nil {
		return nil, err
	}
	if currentStatus != string(models.StatusPending) {
		return nil, enums.ErrInviteNotPending
	}
	if inviteType == string(models.InviteTypeParty) && status == models.StatusAccepted {
		if _, err := tx.Exec(ctx, `INSERT INTO party_members (party_id, user_id, role) VALUES ($1, $2, 'member') ON CONFLICT DO NOTHING`, *partyID, userID); err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE invites SET status = $3, responded_at = now() WHERE id = $1 AND recipient_id = $2`, inviteID, userID, status); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.Get(ctx, userID, inviteID)
}

const inviteSelect = `
	SELECT i.id::text, i.invite_type, i.status, i.created_at,
	       sender.full_name, sender.rider_id, recipient.full_name, recipient.rider_id,
	       i.party_id::text, i.ride_id::text,
	       COALESCE(p.name, i.ride_details->>'heading', ''),
	       COALESCE(i.ride_details->>'description', ''), COALESCE(p.code, ''),
	       COALESCE((SELECT count(*) FROM party_members WHERE party_id = p.id), 0),
	       i.ride_details
	FROM invites AS i
	JOIN users AS sender ON sender.id = i.sender_id
	JOIN users AS recipient ON recipient.id = i.recipient_id
	LEFT JOIN parties AS p ON p.id = i.party_id
`

type inviteScanner interface {
	Scan(dest ...any) error
}

func scanInvite(row inviteScanner) (*models.Invite, error) {
	invite := &models.Invite{}
	var inviteType, status string
	var partyID, rideID *string
	var partyCode string
	var totalRiders int
	var rideDetails []byte
	err := row.Scan(
		&invite.ID,
		&inviteType,
		&status,
		&invite.CreatedAt,
		&invite.SenderName,
		&invite.SenderRiderID,
		&invite.RecipientName,
		&invite.RecipientRiderID,
		&partyID,
		&rideID,
		&invite.Heading,
		&invite.Description,
		&partyCode,
		&totalRiders,
		&rideDetails,
	)
	if err != nil {
		return nil, err
	}
	invite.Type = models.InviteType(inviteType)
	invite.Status = models.InviteStatus(status)
	invite.PartyID = partyID
	invite.RideID = rideID
	if invite.Type == models.InviteTypeParty && partyID != nil {
		invite.Party = &models.PartyInvite{
			PartyName:        invite.Heading,
			PartyCode:        partyCode,
			InvitedByName:    invite.SenderName,
			InvitedByRiderID: invite.SenderRiderID,
			TotalRiders:      totalRiders,
		}
	}
	if invite.Type == models.InviteTypeRide && len(rideDetails) > 0 {
		invite.Ride = &models.RideInvite{}
		if err := json.Unmarshal(rideDetails, invite.Ride); err != nil {
			return nil, err
		}
	}
	return invite, nil
}
