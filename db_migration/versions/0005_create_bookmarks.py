"""Create user bookmarks.

Revision ID: 0005
Revises: 0004
Create Date: 2026-12-17
"""
from alembic import op
import sqlalchemy as sa
from sqlalchemy.dialects import postgresql


revision = "0005"
down_revision = "0004"
branch_labels = None
depends_on = None


def upgrade() -> None:
    op.create_table(
        "bookmarks",
        sa.Column(
            "id",
            postgresql.UUID(as_uuid=True),
            server_default=sa.text("gen_random_uuid()"),
            nullable=False,
        ),
        sa.Column("user_id", postgresql.UUID(as_uuid=True), nullable=False),
        sa.Column("label", sa.String(length=20), nullable=False),
        sa.Column("custom_label", sa.String(length=60), nullable=True),
        sa.Column("bookmark_name", sa.String(length=100), nullable=False),
        sa.Column("full_address", sa.String(length=500), nullable=False),
        sa.Column("latitude", sa.Float(), nullable=False),
        sa.Column("longitude", sa.Float(), nullable=False),
        sa.Column(
            "created_at", sa.DateTime(timezone=True), server_default=sa.text("now()"), nullable=False
        ),
        sa.Column(
            "updated_at", sa.DateTime(timezone=True), server_default=sa.text("now()"), nullable=False
        ),
        sa.CheckConstraint(
            "label IN ('home', 'pg', 'rent_room', 'work', 'other')",
            name="ck_bookmarks_label",
        ),
        sa.CheckConstraint(
            "(label = 'other' AND custom_label IS NOT NULL AND length(btrim(custom_label)) BETWEEN 1 AND 60) OR "
            "(label <> 'other' AND custom_label IS NULL)",
            name="ck_bookmarks_custom_label",
        ),
        sa.CheckConstraint("length(btrim(bookmark_name)) BETWEEN 1 AND 100", name="ck_bookmarks_name"),
        sa.CheckConstraint("length(btrim(full_address)) BETWEEN 1 AND 500", name="ck_bookmarks_address"),
        sa.CheckConstraint("latitude BETWEEN -90 AND 90", name="ck_bookmarks_latitude"),
        sa.CheckConstraint("longitude BETWEEN -180 AND 180", name="ck_bookmarks_longitude"),
        sa.ForeignKeyConstraint(["user_id"], ["users.id"], ondelete="CASCADE"),
        sa.PrimaryKeyConstraint("id", name="pk_bookmarks"),
    )
    op.create_index("ix_bookmarks_user_created", "bookmarks", ["user_id", "created_at"])


def downgrade() -> None:
    op.drop_index("ix_bookmarks_user_created", table_name="bookmarks")
    op.drop_table("bookmarks")
