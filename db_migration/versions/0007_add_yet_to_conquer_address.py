"""Add address to yet-to-conquer places.

Revision ID: 0007
Revises: 0006
Create Date: 2026-12-18
"""
from alembic import op
import sqlalchemy as sa

revision = "0007"
down_revision = "0006"
branch_labels = None
depends_on = None


def upgrade() -> None:
    op.add_column("yet_to_conquer_places", sa.Column("address", sa.String(length=500), nullable=True))
    op.execute("UPDATE yet_to_conquer_places SET address = name WHERE address IS NULL")
    op.alter_column("yet_to_conquer_places", "address", nullable=False)
    op.create_check_constraint(
        "ck_yet_to_conquer_address",
        "yet_to_conquer_places",
        "length(btrim(address)) BETWEEN 1 AND 500",
    )


def downgrade() -> None:
    op.drop_constraint("ck_yet_to_conquer_address", "yet_to_conquer_places", type_="check")
    op.drop_column("yet_to_conquer_places", "address")
