package repo

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shrinit12-projects/rider-backend/enums"
	"github.com/shrinit12-projects/rider-backend/internal/models"
	"go.uber.org/zap"
)

type PartyRepo struct {
	DB      *pgxpool.Pool
	Logging *zap.Logger
}

func NewPartyRepo(db *pgxpool.Pool, logger *zap.Logger) *PartyRepo {
	return &PartyRepo{DB: db, Logging: logger}
}

func (r *PartyRepo) Create(ctx context.Context, userID string, req models.CreatePartyRequest) (*models.Parties, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	party := &models.Parties{}
	const maxCodeAttempts = 5
	for attempt := 0; attempt < maxCodeAttempts; attempt++ {
		err = tx.QueryRow(ctx, `
			INSERT INTO parties (code, name, home_region, created_by)
			VALUES (
				'GRP-' || upper(substr(replace(gen_random_uuid()::text, '-', ''), 1, 10)),
				$1, $2, $3
			)
			ON CONFLICT (code) DO NOTHING
			RETURNING id::text, code, name, home_region, created_at
		`, req.Name, req.HomeRegion, userID).Scan(
			&party.ID, &party.Code, &party.Name, &party.HomeRegion, &party.CreatedAt,
		)
		if err == nil {
			break
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		if attempt == maxCodeAttempts-1 {
			return nil, errors.New("could not generate a unique party code after retries")
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO party_members (party_id, user_id, role) VALUES ($1, $2, 'leader')`, party.ID, userID); err != nil {
		return nil, err
	}
	for _, member := range req.Members {
		var recipientID string
		if err := tx.QueryRow(ctx, `SELECT id::text FROM users WHERE rider_id = $1`, member.RiderID).Scan(&recipientID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, enums.ErrRiderNotFound
			}
			return nil, err
		}
		if recipientID == userID {
			return nil, enums.ErrCannotInviteSelf
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO invites (sender_id, recipient_id, invite_type, party_id, status)
			VALUES ($1, $2, 'party', $3, 'pending')
		`, userID, recipientID, party.ID); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.Get(ctx, userID, party.ID)
}

func (r *PartyRepo) Get(ctx context.Context, userID, partyID string) (*models.Parties, error) {
	party := &models.Parties{}
	err := r.DB.QueryRow(ctx, `
		SELECT p.id::text, p.code, p.name, p.home_region, creator.rider_id, p.created_at
		FROM parties AS p
		JOIN users AS creator ON creator.id = p.created_by
		JOIN party_members AS mine ON mine.party_id = p.id AND mine.user_id = $2
		WHERE p.id = $1
	`, partyID, userID).Scan(&party.ID, &party.Code, &party.Name, &party.HomeRegion, &party.CreatedBy, &party.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, enums.ErrPartyNotFound
	}
	if err != nil {
		return nil, err
	}
	party.Members, err = r.getMembers(ctx, partyID, userID)
	if err != nil {
		return nil, err
	}
	return party, nil
}

func (r *PartyRepo) ListForUser(ctx context.Context, userID string) ([]models.Parties, error) {
	rows, err := r.DB.Query(ctx, `
		SELECT p.id::text, p.code, p.name, p.home_region, creator.rider_id, p.created_at
		FROM party_members AS mine
		JOIN parties AS p ON p.id = mine.party_id
		JOIN users AS creator ON creator.id = p.created_by
		WHERE mine.user_id = $1
		ORDER BY p.created_at DESC, p.id
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	parties := make([]models.Parties, 0)
	for rows.Next() {
		var p models.Parties
		if err := rows.Scan(&p.ID, &p.Code, &p.Name, &p.HomeRegion, &p.CreatedBy, &p.CreatedAt); err != nil {
			return nil, err
		}
		parties = append(parties, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return parties, nil
}

func (r *PartyRepo) Update(ctx context.Context, userID, partyID string, req models.UpdatePartyRequest) (*models.Parties, error) {
	party := &models.Parties{}
	err := r.DB.QueryRow(ctx, `
		UPDATE parties AS p
		SET name = $3, home_region = $4
		FROM users AS creator
		WHERE p.id = $1 AND creator.id = p.created_by AND EXISTS (
			SELECT 1 FROM party_members
			WHERE party_id = p.id AND user_id = $2 AND role = 'leader'
		)
		RETURNING p.id::text, p.code, p.name, p.home_region, creator.rider_id, p.created_at
	`, partyID, userID, req.Name, req.HomeRegion).Scan(
		&party.ID, &party.Code, &party.Name, &party.HomeRegion, &party.CreatedBy, &party.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, r.partyLeaderError(ctx, userID, partyID)
	}
	if err != nil {
		return nil, err
	}
	party.Members, err = r.getMembers(ctx, partyID, userID)
	return party, err
}

func (r *PartyRepo) Delete(ctx context.Context, userID, partyID string) error {
	command, err := r.DB.Exec(ctx, `
		DELETE FROM parties AS p
		WHERE p.id = $1 AND EXISTS (
			SELECT 1 FROM party_members
			WHERE party_id = p.id AND user_id = $2 AND role = 'leader'
		)
	`, partyID, userID)
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		return r.partyLeaderError(ctx, userID, partyID)
	}
	return nil
}

func (r *PartyRepo) Leave(ctx context.Context, userID, partyID string) error {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var lockedPartyID string
	if err := tx.QueryRow(ctx, `SELECT id::text FROM parties WHERE id = $1 FOR UPDATE`, partyID).Scan(&lockedPartyID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return enums.ErrPartyNotFound
		}
		return err
	}
	var role string
	err = tx.QueryRow(ctx, `SELECT role FROM party_members WHERE party_id = $1 AND user_id = $2 FOR UPDATE`, partyID, userID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return enums.ErrPartyNotMember
	}
	if err != nil {
		return err
	}
	if role == string(models.PartyRoleLeader) {
		var leaders int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM party_members WHERE party_id = $1 AND role = 'leader'`, partyID).Scan(&leaders); err != nil {
			return err
		}
		if leaders <= 1 {
			if _, err := tx.Exec(ctx, `DELETE FROM parties WHERE id = $1`, partyID); err != nil {
				return err
			}
			return tx.Commit(ctx)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM party_members WHERE party_id = $1 AND user_id = $2`, partyID, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PartyRepo) SetMemberRole(ctx context.Context, actorID, partyID, riderID string, role models.PartyRole) error {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var lockedPartyID string
	if err := tx.QueryRow(ctx, `SELECT id::text FROM parties WHERE id = $1 FOR UPDATE`, partyID).Scan(&lockedPartyID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return enums.ErrPartyNotFound
		}
		return err
	}
	if err := requirePartyLeaderOrCreator(ctx, tx, partyID, actorID); err != nil {
		return err
	}
	var currentRole string
	err = tx.QueryRow(ctx, `
		SELECT pm.role FROM party_members AS pm JOIN users AS u ON u.id = pm.user_id
		WHERE pm.party_id = $1 AND u.rider_id = $2 FOR UPDATE OF pm
	`, partyID, riderID).Scan(&currentRole)
	if errors.Is(err, pgx.ErrNoRows) {
		return enums.ErrPartyNotMember
	}
	if err != nil {
		return err
	}
	if currentRole == string(models.PartyRoleLeader) && role == models.PartyRoleMember {
		var leaders int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM party_members WHERE party_id = $1 AND role = 'leader'`, partyID).Scan(&leaders); err != nil {
			return err
		}
		if leaders <= 1 {
			return enums.ErrLastPartyLeader
		}
	}
	if _, err := tx.Exec(ctx, `
		UPDATE party_members SET role = $3
		FROM users AS u
		WHERE party_members.party_id = $1 AND party_members.user_id = u.id AND u.rider_id = $2
	`, partyID, riderID, role); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PartyRepo) RemoveMember(ctx context.Context, actorID, partyID, riderID string) error {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var lockedPartyID string
	if err := tx.QueryRow(ctx, `SELECT id::text FROM parties WHERE id = $1 FOR UPDATE`, partyID).Scan(&lockedPartyID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return enums.ErrPartyNotFound
		}
		return err
	}
	if err := requirePartyLeader(ctx, tx, partyID, actorID); err != nil {
		return err
	}
	var targetID, role string
	err = tx.QueryRow(ctx, `
		SELECT pm.user_id::text, pm.role FROM party_members AS pm JOIN users AS u ON u.id = pm.user_id
		WHERE pm.party_id = $1 AND u.rider_id = $2 FOR UPDATE OF pm
	`, partyID, riderID).Scan(&targetID, &role)
	if errors.Is(err, pgx.ErrNoRows) {
		return enums.ErrPartyNotMember
	}
	if err != nil {
		return err
	}
	if role == string(models.PartyRoleLeader) {
		var leaders int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM party_members WHERE party_id = $1 AND role = 'leader'`, partyID).Scan(&leaders); err != nil {
			return err
		}
		if leaders <= 1 {
			return enums.ErrLastPartyLeader
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM party_members WHERE party_id = $1 AND user_id = $2`, partyID, targetID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PartyRepo) RequireLeader(ctx context.Context, partyID, userID string) error {
	var role string
	err := r.DB.QueryRow(ctx, `SELECT role FROM party_members WHERE party_id = $1 AND user_id = $2`, partyID, userID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return r.partyLeaderError(ctx, userID, partyID)
	}
	if err != nil {
		return err
	}
	if role != string(models.PartyRoleLeader) {
		return enums.ErrPartyNotLeader
	}
	return nil
}

func (r *PartyRepo) getMembers(ctx context.Context, partyID, requesterID string) ([]models.Members, error) {
	rows, err := r.DB.Query(ctx, `
		SELECT full_name, rider_id, role, status
		FROM (
			SELECT u.full_name, u.rider_id, pm.role, 'accepted'::text AS status,
			       (pm.role = 'leader') AS is_leader, pm.joined_at AS sort_time
			FROM party_members AS pm
			JOIN users AS u ON u.id = pm.user_id
			WHERE pm.party_id = $1
			UNION ALL
			SELECT u.full_name, u.rider_id, 'member'::text AS role, 'pending'::text AS status,
			       FALSE AS is_leader, i.created_at AS sort_time
			FROM invites AS i
			JOIN users AS u ON u.id = i.recipient_id
			WHERE i.party_id = $1
			  AND i.invite_type = 'party'
			  AND i.status = 'pending'
			  AND EXISTS (
			      SELECT 1 FROM party_members AS leader
			      WHERE leader.party_id = i.party_id
			        AND leader.user_id = $2
			        AND leader.role = 'leader'
			  )
		) AS party_members_with_invites
		ORDER BY is_leader DESC, sort_time, rider_id
	`, partyID, requesterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	members := make([]models.Members, 0)
	for rows.Next() {
		var member models.Members
		if err := rows.Scan(&member.Name, &member.RiderID, &member.Role, &member.Status); err != nil {
			return nil, err
		}
		members = append(members, member)
	}
	return members, rows.Err()
}

func (r *PartyRepo) partyLeaderError(ctx context.Context, userID, partyID string) error {
	var exists bool
	if err := r.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM parties WHERE id = $1)`, partyID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return enums.ErrPartyNotFound
	}
	var role string
	err := r.DB.QueryRow(ctx, `SELECT role FROM party_members WHERE party_id = $1 AND user_id = $2`, partyID, userID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return enums.ErrPartyNotMember
	}
	if err != nil {
		return err
	}
	return enums.ErrPartyNotLeader
}

func requirePartyLeader(ctx context.Context, tx pgx.Tx, partyID, userID string) error {
	var role string
	err := tx.QueryRow(ctx, `SELECT role FROM party_members WHERE party_id = $1 AND user_id = $2 FOR UPDATE`, partyID, userID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return enums.ErrPartyNotLeader
	}
	if err != nil {
		return err
	}
	if role != string(models.PartyRoleLeader) {
		return enums.ErrPartyNotLeader
	}
	return nil
}

func requirePartyLeaderOrCreator(ctx context.Context, tx pgx.Tx, partyID, userID string) error {
	var role string
	var isCreator bool
	err := tx.QueryRow(ctx, `
		SELECT pm.role, p.created_by = pm.user_id
		FROM party_members AS pm
		JOIN parties AS p ON p.id = pm.party_id
		WHERE pm.party_id = $1 AND pm.user_id = $2
		FOR UPDATE OF pm
	`, partyID, userID).Scan(&role, &isCreator)
	if errors.Is(err, pgx.ErrNoRows) {
		return enums.ErrPartyNotMember
	}
	if err != nil {
		return err
	}
	if role != string(models.PartyRoleLeader) && !isCreator {
		return enums.ErrPartyNotLeader
	}
	return nil
}
