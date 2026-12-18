"""Create rider's yet-to-conquer places.

Revision ID: 0006
Revises: 0005
Create Date: 2026-12-18
"""
from alembic import op
import sqlalchemy as sa
from sqlalchemy.dialects import postgresql

revision = "0006"
down_revision = "0005"
branch_labels = None
depends_on = None


def upgrade() -> None:
    op.create_table(
        "yet_to_conquer_places",
        sa.Column("id", postgresql.UUID(as_uuid=True), server_default=sa.text("gen_random_uuid()"), nullable=False),
        sa.Column("user_id", postgresql.UUID(as_uuid=True), nullable=False),
        sa.Column("name", sa.String(length=150), nullable=False),
        sa.Column("latitude", sa.Float(), nullable=False),
        sa.Column("longitude", sa.Float(), nullable=False),
        sa.Column("route_notes", sa.String(length=2000), nullable=True),
        sa.Column("status", sa.String(length=12), server_default=sa.text("'planned'"), nullable=False),
        sa.Column("created_at", sa.DateTime(timezone=True), server_default=sa.text("now()"), nullable=False),
        sa.Column("updated_at", sa.DateTime(timezone=True), server_default=sa.text("now()"), nullable=False),
        sa.CheckConstraint("length(btrim(name)) BETWEEN 1 AND 150", name="ck_yet_to_conquer_name"),
        sa.CheckConstraint("latitude BETWEEN -90 AND 90", name="ck_yet_to_conquer_latitude"),
        sa.CheckConstraint("longitude BETWEEN -180 AND 180", name="ck_yet_to_conquer_longitude"),
        sa.CheckConstraint("status IN ('planned', 'conquered')", name="ck_yet_to_conquer_status"),
        sa.ForeignKeyConstraint(["user_id"], ["users.id"], ondelete="CASCADE"),
        sa.PrimaryKeyConstraint("id", name="pk_yet_to_conquer_places"),
    )
    op.create_index("ix_yet_to_conquer_user_status_created", "yet_to_conquer_places", ["user_id", "status", "created_at"])


def downgrade() -> None:
    op.drop_index("ix_yet_to_conquer_user_status_created", table_name="yet_to_conquer_places")
    op.drop_table("yet_to_conquer_places")
