"""Create users and RiderID counters.

Revision ID: 0001
Revises:
Create Date: 2026-12-10
"""
from alembic import op
import sqlalchemy as sa
from sqlalchemy.dialects import postgresql


revision = "0001"
down_revision = None
branch_labels = None
depends_on = None


def upgrade() -> None:
    op.create_table(
        "users",
        sa.Column(
            "id",
            postgresql.UUID(as_uuid=True),
            server_default=sa.text("gen_random_uuid()"),
            nullable=False,
        ),
        sa.Column("rider_id", sa.String(length=6), nullable=False),
        sa.Column("full_name", sa.String(length=200), nullable=False),
        sa.Column("email", sa.String(length=320), nullable=False),
        sa.Column("password_hash", sa.String(length=255), nullable=False),
        sa.Column("created_at", sa.DateTime(timezone=True), server_default=sa.text("now()"), nullable=False),
        sa.PrimaryKeyConstraint("id", name="pk_users"),
        sa.UniqueConstraint("rider_id", name="uq_users_rider_id"),
        sa.UniqueConstraint("email", name="uq_users_email"),
    )
    op.create_table(
        "rider_id_counters",
        sa.Column("initials", sa.String(length=2), nullable=False),
        sa.Column("last_value", sa.Integer(), nullable=False),
        sa.CheckConstraint("last_value BETWEEN 1 AND 9999", name="ck_rider_id_counters_range"),
        sa.PrimaryKeyConstraint("initials", name="pk_rider_id_counters"),
    )


def downgrade() -> None:
    op.drop_table("rider_id_counters")
    op.drop_table("users")
