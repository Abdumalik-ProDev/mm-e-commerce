from __future__ import annotations

from datetime import UTC, datetime, timedelta
from uuid import UUID, uuid4

import pytest

from app.application.user.service import UserService
from app.core.config import Settings
from app.core.exceptions import AuthError, ConflictError
from app.domain.user.models import User


class FakeUserRepo:
    def __init__(self) -> None:
        self.users: dict[UUID, User] = {}
        self.by_email: dict[str, UUID] = {}

    async def get_by_email(self, email: str) -> User | None:
        user_id = self.by_email.get(email)
        return self.users.get(user_id) if user_id else None

    async def get_by_id(self, user_id: UUID) -> User | None:
        return self.users.get(user_id)

    async def create(self, email: str, password_hash: str) -> User:
        user = User(id=uuid4(), email=email, password_hash=password_hash, is_active=True, roles=set())
        self.users[user.id] = user
        self.by_email[email] = user.id
        return user

    async def assign_role(self, user_id: UUID, role_name: str) -> None:
        self.users[user_id].roles.add(role_name)

    async def remove_role(self, user_id: UUID, role_name: str) -> None:
        self.users[user_id].roles.discard(role_name)

    async def list_users(self, limit: int, offset: int) -> list[User]:
        return list(self.users.values())[offset : offset + limit]

    async def update_active(self, user_id: UUID, is_active: bool) -> User | None:
        user = self.users.get(user_id)
        if not user:
            return None
        user.is_active = is_active
        return user

    async def list_permissions(self, user_id: UUID) -> set[str]:
        return set()


class FakeAuthRepo:
    def __init__(self) -> None:
        self.tokens: dict[str, datetime] = {}
        self.revoked: set[str] = set()

    async def create_refresh_token(self, user_id: UUID, jti: str, expires_at: datetime) -> None:
        self.tokens[jti] = expires_at

    async def revoke_refresh_token(self, jti: str) -> None:
        self.revoked.add(jti)

    async def is_refresh_token_active(self, jti: str) -> bool:
        exp = self.tokens.get(jti)
        return exp is not None and exp > datetime.now(tz=UTC) and jti not in self.revoked


class FakeBlocklist:
    def __init__(self) -> None:
        self.values: set[str] = set()

    async def add(self, jti: str, ttl_seconds: int) -> None:
        self.values.add(jti)

    async def contains(self, jti: str) -> bool:
        return jti in self.values


@pytest.fixture
def settings() -> Settings:
    return Settings(
        jwt_secret_key="test-secret-key-123456",
        database_url="postgresql+asyncpg://x:y@localhost:5432/z",
        redis_url="redis://localhost:6379/0",
    )


@pytest.mark.asyncio
async def test_register_and_duplicate_rejection(settings: Settings) -> None:
    user_repo = FakeUserRepo()
    service = UserService(user_repo, FakeAuthRepo(), FakeBlocklist(), settings)

    user = await service.register("user@example.com", "StrongPass123")
    assert "customer" in user.roles

    with pytest.raises(ConflictError):
        await service.register("user@example.com", "StrongPass123")


@pytest.mark.asyncio
async def test_login_and_refresh_rotation(settings: Settings) -> None:
    user_repo = FakeUserRepo()
    auth_repo = FakeAuthRepo()
    blocklist = FakeBlocklist()
    service = UserService(user_repo, auth_repo, blocklist, settings)

    await service.register("user@example.com", "StrongPass123")
    tokens = await service.login("user@example.com", "StrongPass123")
    assert tokens.access_token
    assert tokens.refresh_token

    refreshed = await service.refresh(tokens.refresh_token)
    assert refreshed.access_token != ""
    assert refreshed.refresh_token != ""


@pytest.mark.asyncio
async def test_login_invalid_password(settings: Settings) -> None:
    user_repo = FakeUserRepo()
    service = UserService(user_repo, FakeAuthRepo(), FakeBlocklist(), settings)
    await service.register("user@example.com", "StrongPass123")

    with pytest.raises(AuthError):
        await service.login("user@example.com", "wrong-password")
