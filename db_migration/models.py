from datetime import datetime

from sqlalchemy import Boolean, CheckConstraint, DateTime, Float, ForeignKey, Index, Integer, String, text
from sqlalchemy.dialects.postgresql import UUID
from sqlalchemy.dialects.postgresql import JSONB
from sqlalchemy.orm import DeclarativeBase, Mapped, mapped_column


class Base(DeclarativeBase):
    pass


class User(Base):
    __tablename__ = "users"

    id: Mapped[str] = mapped_column(
        UUID(as_uuid=False), primary_key=True, server_default=text("gen_random_uuid()")
    )
    rider_id: Mapped[str] = mapped_column(String(6), nullable=False, unique=True)
    full_name: Mapped[str] = mapped_column(String(200), nullable=False)
    email: Mapped[str] = mapped_column(String(320), nullable=False, unique=True)
    password_hash: Mapped[str] = mapped_column(String(255), nullable=False)
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), nullable=False, server_default=text("now()")
    )


class RiderIDCounter(Base):
    __tablename__ = "rider_id_counters"
    __table_args__ = (
        CheckConstraint("last_value BETWEEN 1 AND 9999", name="ck_rider_id_counters_range"),
    )

    initials: Mapped[str] = mapped_column(String(2), primary_key=True)
    last_value: Mapped[int] = mapped_column(Integer, nullable=False)


class AuthToken(Base):
    __tablename__ = "auth_tokens"
    __table_args__ = (
        CheckConstraint("token_type IN ('access', 'refresh')", name="ck_auth_tokens_type"),
    )

    id: Mapped[str] = mapped_column(
        UUID(as_uuid=False), primary_key=True, server_default=text("gen_random_uuid()")
    )
    user_id: Mapped[str] = mapped_column(
        UUID(as_uuid=False), ForeignKey("users.id", ondelete="CASCADE"), nullable=False
    )
    family_id: Mapped[str] = mapped_column(UUID(as_uuid=False), nullable=False, index=True)
    token_hash: Mapped[str] = mapped_column(String(64), nullable=False, unique=True)
    token_type: Mapped[str] = mapped_column(String(8), nullable=False)
    expires_at: Mapped[datetime] = mapped_column(DateTime(timezone=True), nullable=False)
    revoked_at: Mapped[datetime | None] = mapped_column(DateTime(timezone=True))
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), nullable=False, server_default=text("now()")
    )


class Bike(Base):
    __tablename__ = "bikes"
    __table_args__ = (
        CheckConstraint("model_year >= 1885", name="ck_bikes_model_year"),
        CheckConstraint("fuel_tank_capacity_liters > 0", name="ck_bikes_fuel_capacity"),
        CheckConstraint(
            "estimated_range_km IS NULL OR estimated_range_km > 0",
            name="ck_bikes_estimated_range",
        ),
        Index(
            "uq_bikes_one_active_per_user",
            "user_id",
            unique=True,
            postgresql_where=text("is_active"),
        ),
    )

    id: Mapped[str] = mapped_column(
        UUID(as_uuid=False), primary_key=True, server_default=text("gen_random_uuid()")
    )
    user_id: Mapped[str] = mapped_column(
        UUID(as_uuid=False), ForeignKey("users.id", ondelete="CASCADE"), nullable=False, index=True
    )
    nickname: Mapped[str] = mapped_column(String(100), nullable=False)
    make: Mapped[str] = mapped_column(String(100), nullable=False)
    model: Mapped[str] = mapped_column(String(100), nullable=False)
    model_year: Mapped[int] = mapped_column(Integer, nullable=False)
    fuel_tank_capacity_liters: Mapped[float] = mapped_column(Float, nullable=False)
    estimated_range_km: Mapped[int | None] = mapped_column(Integer)
    registration: Mapped[str | None] = mapped_column(String(32))
    is_active: Mapped[bool] = mapped_column(Boolean, nullable=False, server_default=text("false"))
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), nullable=False, server_default=text("now()")
    )


class Party(Base):
    __tablename__ = "parties"

    id: Mapped[str] = mapped_column(
        UUID(as_uuid=False), primary_key=True, server_default=text("gen_random_uuid()")
    )
    code: Mapped[str] = mapped_column(String(14), nullable=False, unique=True)
    name: Mapped[str] = mapped_column(String(100), nullable=False)
    home_region: Mapped[str] = mapped_column(String(160), nullable=False)
    created_by: Mapped[str] = mapped_column(
        UUID(as_uuid=False), ForeignKey("users.id", ondelete="RESTRICT"), nullable=False
    )
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), nullable=False, server_default=text("now()")
    )


class PartyMember(Base):
    __tablename__ = "party_members"
    __table_args__ = (
        CheckConstraint("role IN ('leader', 'member')", name="ck_party_members_role"),
    )

    party_id: Mapped[str] = mapped_column(
        UUID(as_uuid=False), ForeignKey("parties.id", ondelete="CASCADE"), primary_key=True
    )
    user_id: Mapped[str] = mapped_column(
        UUID(as_uuid=False), ForeignKey("users.id", ondelete="CASCADE"), primary_key=True, index=True
    )
    role: Mapped[str] = mapped_column(String(10), nullable=False)
    joined_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), nullable=False, server_default=text("now()")
    )


class Invite(Base):
    __tablename__ = "invites"
    __table_args__ = (
        CheckConstraint("invite_type IN ('ride', 'party')", name="ck_invites_type"),
        CheckConstraint("status IN ('pending', 'accepted', 'rejected')", name="ck_invites_status"),
        CheckConstraint(
            "(invite_type = 'party' AND party_id IS NOT NULL AND ride_id IS NULL) OR "
            "(invite_type = 'ride' AND ride_id IS NOT NULL AND party_id IS NULL)",
            name="ck_invites_target",
        ),
        Index(
            "uq_invites_pending_party_recipient",
            "party_id",
            "recipient_id",
            unique=True,
            postgresql_where=text("invite_type = 'party' AND status = 'pending'"),
        ),
        Index("ix_invites_recipient_status", "recipient_id", "status", "created_at"),
        Index("ix_invites_sender_created", "sender_id", "created_at"),
    )

    id: Mapped[str] = mapped_column(
        UUID(as_uuid=False), primary_key=True, server_default=text("gen_random_uuid()")
    )
    sender_id: Mapped[str] = mapped_column(
        UUID(as_uuid=False), ForeignKey("users.id", ondelete="CASCADE"), nullable=False
    )
    recipient_id: Mapped[str] = mapped_column(
        UUID(as_uuid=False), ForeignKey("users.id", ondelete="CASCADE"), nullable=False
    )
    invite_type: Mapped[str] = mapped_column(String(8), nullable=False)
    party_id: Mapped[str | None] = mapped_column(
        UUID(as_uuid=False), ForeignKey("parties.id", ondelete="CASCADE")
    )
    ride_id: Mapped[str | None] = mapped_column(UUID(as_uuid=False))
    ride_details: Mapped[dict | None] = mapped_column(JSONB)
    status: Mapped[str] = mapped_column(String(10), nullable=False, server_default=text("'pending'"))
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), nullable=False, server_default=text("now()")
    )
    responded_at: Mapped[datetime | None] = mapped_column(DateTime(timezone=True))


class Bookmark(Base):
    __tablename__ = "bookmarks"
    __table_args__ = (
        CheckConstraint(
            "label IN ('home', 'pg', 'rent_room', 'work', 'other')",
            name="ck_bookmarks_label",
        ),
        CheckConstraint(
            "(label = 'other' AND custom_label IS NOT NULL AND length(btrim(custom_label)) BETWEEN 1 AND 60) OR "
            "(label <> 'other' AND custom_label IS NULL)",
            name="ck_bookmarks_custom_label",
        ),
        CheckConstraint("length(btrim(bookmark_name)) BETWEEN 1 AND 100", name="ck_bookmarks_name"),
        CheckConstraint("length(btrim(full_address)) BETWEEN 1 AND 500", name="ck_bookmarks_address"),
        CheckConstraint("latitude BETWEEN -90 AND 90", name="ck_bookmarks_latitude"),
        CheckConstraint("longitude BETWEEN -180 AND 180", name="ck_bookmarks_longitude"),
        Index("ix_bookmarks_user_created", "user_id", "created_at"),
    )

    id: Mapped[str] = mapped_column(
        UUID(as_uuid=False), primary_key=True, server_default=text("gen_random_uuid()")
    )
    user_id: Mapped[str] = mapped_column(
        UUID(as_uuid=False), ForeignKey("users.id", ondelete="CASCADE"), nullable=False
    )
    label: Mapped[str] = mapped_column(String(20), nullable=False)
    custom_label: Mapped[str | None] = mapped_column(String(60))
    bookmark_name: Mapped[str] = mapped_column(String(100), nullable=False)
    full_address: Mapped[str] = mapped_column(String(500), nullable=False)
    latitude: Mapped[float] = mapped_column(Float, nullable=False)
    longitude: Mapped[float] = mapped_column(Float, nullable=False)
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), nullable=False, server_default=text("now()")
    )
    updated_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), nullable=False, server_default=text("now()")
    )


class YetToConquerPlace(Base):
    __tablename__ = "yet_to_conquer_places"
    __table_args__ = (
        CheckConstraint("length(btrim(name)) BETWEEN 1 AND 150", name="ck_yet_to_conquer_name"),
        CheckConstraint("length(btrim(address)) BETWEEN 1 AND 500", name="ck_yet_to_conquer_address"),
        CheckConstraint("latitude BETWEEN -90 AND 90", name="ck_yet_to_conquer_latitude"),
        CheckConstraint("longitude BETWEEN -180 AND 180", name="ck_yet_to_conquer_longitude"),
        CheckConstraint("status IN ('planned', 'conquered')", name="ck_yet_to_conquer_status"),
        Index("ix_yet_to_conquer_user_status_created", "user_id", "status", "created_at"),
    )

    id: Mapped[str] = mapped_column(
        UUID(as_uuid=False), primary_key=True, server_default=text("gen_random_uuid()")
    )
    user_id: Mapped[str] = mapped_column(
        UUID(as_uuid=False), ForeignKey("users.id", ondelete="CASCADE"), nullable=False
    )
    name: Mapped[str] = mapped_column(String(150), nullable=False)
    address: Mapped[str] = mapped_column(String(500), nullable=False)
    latitude: Mapped[float] = mapped_column(Float, nullable=False)
    longitude: Mapped[float] = mapped_column(Float, nullable=False)
    route_notes: Mapped[str | None] = mapped_column(String(2000))
    status: Mapped[str] = mapped_column(String(12), nullable=False, server_default=text("'planned'"))
    created_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), nullable=False, server_default=text("now()")
    )
    updated_at: Mapped[datetime] = mapped_column(
        DateTime(timezone=True), nullable=False, server_default=text("now()")
    )
