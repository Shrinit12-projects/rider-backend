"""Create parties, memberships, and rider invites.

Revision ID: 0004
Revises: 0003
Create Date: 2026-12-16
"""
from alembic import op
import sqlalchemy as sa
from sqlalchemy.dialects import postgresql


revision = "0004"
down_revision = "0003"
branch_labels = None
depends_on = None


def upgrade() -> None:
    op.create_table(
        "parties",
        sa.Column("id", postgresql.UUID(as_uuid=True), server_default=sa.text("gen_random_uuid()"), nullable=False),
        sa.Column("code", sa.String(length=14), nullable=False),
        sa.Column("name", sa.String(length=100), nullable=False),
        sa.Column("home_region", sa.String(length=160), nullable=False),
        sa.Column("created_by", postgresql.UUID(as_uuid=True), nullable=False),
        sa.Column("created_at", sa.DateTime(timezone=True), server_default=sa.text("now()"), nullable=False),
        sa.ForeignKeyConstraint(["created_by"], ["users.id"], ondelete="RESTRICT"),
        sa.PrimaryKeyConstraint("id", name="pk_parties"),
        sa.UniqueConstraint("code", name="uq_parties_code"),
    )
    op.create_table(
        "party_members",
        sa.Column("party_id", postgresql.UUID(as_uuid=True), nullable=False),
        sa.Column("user_id", postgresql.UUID(as_uuid=True), nullable=False),
        sa.Column("role", sa.String(length=10), nullable=False),
        sa.Column("joined_at", sa.DateTime(timezone=True), server_default=sa.text("now()"), nullable=False),
        sa.CheckConstraint("role IN ('leader', 'member')", name="ck_party_members_role"),
        sa.ForeignKeyConstraint(["party_id"], ["parties.id"], ondelete="CASCADE"),
        sa.ForeignKeyConstraint(["user_id"], ["users.id"], ondelete="CASCADE"),
        sa.PrimaryKeyConstraint("party_id", "user_id", name="pk_party_members"),
    )
    op.create_index("ix_party_members_user_id", "party_members", ["user_id"])
    op.create_table(
        "invites",
        sa.Column("id", postgresql.UUID(as_uuid=True), server_default=sa.text("gen_random_uuid()"), nullable=False),
        sa.Column("sender_id", postgresql.UUID(as_uuid=True), nullable=False),
        sa.Column("recipient_id", postgresql.UUID(as_uuid=True), nullable=False),
        sa.Column("invite_type", sa.String(length=8), nullable=False),
        sa.Column("party_id", postgresql.UUID(as_uuid=True), nullable=True),
        # Ride storage is not part of this API yet; these fields allow ride invites to use the same inbox.
        sa.Column("ride_id", postgresql.UUID(as_uuid=True), nullable=True),
        sa.Column("ride_details", postgresql.JSONB(), nullable=True),
        sa.Column("status", sa.String(length=10), server_default=sa.text("'pending'"), nullable=False),
        sa.Column("created_at", sa.DateTime(timezone=True), server_default=sa.text("now()"), nullable=False),
        sa.Column("responded_at", sa.DateTime(timezone=True), nullable=True),
        sa.CheckConstraint("invite_type IN ('ride', 'party')", name="ck_invites_type"),
        sa.CheckConstraint("status IN ('pending', 'accepted', 'rejected')", name="ck_invites_status"),
        sa.CheckConstraint(
            "(invite_type = 'party' AND party_id IS NOT NULL AND ride_id IS NULL) OR "
            "(invite_type = 'ride' AND ride_id IS NOT NULL AND party_id IS NULL)",
            name="ck_invites_target",
        ),
        sa.ForeignKeyConstraint(["sender_id"], ["users.id"], ondelete="CASCADE"),
        sa.ForeignKeyConstraint(["recipient_id"], ["users.id"], ondelete="CASCADE"),
        sa.ForeignKeyConstraint(["party_id"], ["parties.id"], ondelete="CASCADE"),
        sa.PrimaryKeyConstraint("id", name="pk_invites"),
    )
    op.create_index("ix_invites_recipient_status", "invites", ["recipient_id", "status", "created_at"])
    op.create_index("ix_invites_sender_created", "invites", ["sender_id", "created_at"])
    op.create_index(
        "uq_invites_pending_party_recipient",
        "invites",
        ["party_id", "recipient_id"],
        unique=True,
        postgresql_where=sa.text("invite_type = 'party' AND status = 'pending'"),
    )


def downgrade() -> None:
    op.drop_index("uq_invites_pending_party_recipient", table_name="invites")
    op.drop_index("ix_invites_sender_created", table_name="invites")
    op.drop_index("ix_invites_recipient_status", table_name="invites")
    op.drop_table("invites")
    op.drop_index("ix_party_members_user_id", table_name="party_members")
    op.drop_table("party_members")
    op.drop_table("parties")
