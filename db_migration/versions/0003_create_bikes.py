"""Create bikes owned by users.

Revision ID: 0003
Revises: 0002
Create Date: 2026-12-16
"""
from alembic import op
import sqlalchemy as sa
from sqlalchemy.dialects import postgresql


revision = "0003"
down_revision = "0002"
branch_labels = None
depends_on = None


def upgrade() -> None:
    op.create_table(
        "bikes",
        sa.Column(
            "id",
            postgresql.UUID(as_uuid=True),
            server_default=sa.text("gen_random_uuid()"),
            nullable=False,
        ),
        sa.Column("user_id", postgresql.UUID(as_uuid=True), nullable=False),
        sa.Column("nickname", sa.String(length=100), nullable=False),
        sa.Column("make", sa.String(length=100), nullable=False),
        sa.Column("model", sa.String(length=100), nullable=False),
        sa.Column("model_year", sa.Integer(), nullable=False),
        sa.Column("fuel_tank_capacity_liters", sa.Float(), nullable=False),
        sa.Column("estimated_range_km", sa.Integer(), nullable=True),
        sa.Column("registration", sa.String(length=32), nullable=True),
        sa.Column("is_active", sa.Boolean(), server_default=sa.false(), nullable=False),
        sa.Column("created_at", sa.DateTime(timezone=True), server_default=sa.text("now()"), nullable=False),
        sa.ForeignKeyConstraint(["user_id"], ["users.id"], ondelete="CASCADE"),
        sa.PrimaryKeyConstraint("id", name="pk_bikes"),
        sa.CheckConstraint("model_year >= 1885", name="ck_bikes_model_year"),
        sa.CheckConstraint("fuel_tank_capacity_liters > 0", name="ck_bikes_fuel_capacity"),
        sa.CheckConstraint("estimated_range_km IS NULL OR estimated_range_km > 0", name="ck_bikes_estimated_range"),
    )
    op.create_index("ix_bikes_user_id", "bikes", ["user_id"])
    op.create_index(
        "uq_bikes_one_active_per_user",
        "bikes",
        ["user_id"],
        unique=True,
        postgresql_where=sa.text("is_active"),
    )


def downgrade() -> None:
    op.drop_index("uq_bikes_one_active_per_user", table_name="bikes")
    op.drop_index("ix_bikes_user_id", table_name="bikes")
    op.drop_table("bikes")
