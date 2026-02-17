from __future__ import annotations

from dataclasses import dataclass, field
from datetime import datetime
from uuid import UUID


@dataclass(slots=True)
class User:
    id: UUID
    email: str
    password_hash: str
    is_active: bool
    roles: set[str] = field(default_factory=set)
    created_at: datetime | None = None


@dataclass(slots=True)
class RefreshToken:
    user_id: UUID
    jti: str
    expires_at: datetime
    revoked_at: datetime | None = None
