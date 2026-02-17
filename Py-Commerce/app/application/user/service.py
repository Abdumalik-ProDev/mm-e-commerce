from __future__ import annotations

from dataclasses import dataclass
from datetime import UTC, datetime
from uuid import UUID

from app.core.config import Settings
from app.core.exceptions import AuthError, ConflictError, NotFoundError
from app.core.security import (
    create_access_token,
    create_refresh_token,
    get_refresh_jti,
    hash_password,
    verify_password,
)
from app.domain.user.models import User
from app.domain.user.protocols import AuthRepository, UserRepository


class RefreshTokenBlocklist:
    async def add(self, jti: str, ttl_seconds: int) -> None: ...

    async def contains(self, jti: str) -> bool: ...


@dataclass(slots=True)
class AuthTokens:
    access_token: str
    refresh_token: str
    token_type: str = "bearer"


class UserService:
    def __init__(
        self,
        user_repo: UserRepository,
        auth_repo: AuthRepository,
        blocklist: RefreshTokenBlocklist,
        settings: Settings,
    ) -> None:
        self.user_repo = user_repo
        self.auth_repo = auth_repo
        self.blocklist = blocklist
        self.settings = settings

    async def register(self, email: str, password: str) -> User:
        exists = await self.user_repo.get_by_email(email)
        if exists:
            raise ConflictError("Email already registered")
        user = await self.user_repo.create(email=email, password_hash=hash_password(password))
        await self.user_repo.assign_role(user.id, "customer")
        return user

    async def login(self, email: str, password: str) -> AuthTokens:
        user = await self.user_repo.get_by_email(email)
        if not user or not verify_password(password, user.password_hash):
            raise AuthError("Invalid credentials")
        return await self._issue_tokens(user.id)

    async def refresh(self, refresh_token: str) -> AuthTokens:
        sub, old_jti = get_refresh_jti(refresh_token, self.settings)
        if await self.blocklist.contains(old_jti):
            raise AuthError("Refresh token revoked")
        if not await self.auth_repo.is_refresh_token_active(old_jti):
            raise AuthError("Refresh token inactive")

        await self.auth_repo.revoke_refresh_token(old_jti)
        await self.blocklist.add(old_jti, self.settings.refresh_blacklist_ttl_seconds)

        try:
            user_id = UUID(sub)
        except ValueError as exc:
            raise AuthError("Invalid refresh token payload") from exc

        user = await self.user_repo.get_by_id(user_id)
        if not user:
            raise NotFoundError("User not found")
        return await self._issue_tokens(user.id)

    async def logout(self, refresh_token: str) -> None:
        _, jti = get_refresh_jti(refresh_token, self.settings)
        await self.auth_repo.revoke_refresh_token(jti)
        await self.blocklist.add(jti, self.settings.refresh_blacklist_ttl_seconds)

    async def _issue_tokens(self, user_id: UUID) -> AuthTokens:
        access_token = create_access_token(subject=str(user_id), settings=self.settings)
        refresh_token, refresh_jti, expires_at = create_refresh_token(subject=str(user_id), settings=self.settings)
        await self.auth_repo.create_refresh_token(user_id=user_id, jti=refresh_jti, expires_at=expires_at)
        return AuthTokens(access_token=access_token, refresh_token=refresh_token)


class AdminUserService:
    def __init__(self, user_repo: UserRepository) -> None:
        self.user_repo = user_repo

    async def list_users(self, limit: int, offset: int) -> list[User]:
        return await self.user_repo.list_users(limit=limit, offset=offset)

    async def get_user(self, user_id: UUID) -> User:
        user = await self.user_repo.get_by_id(user_id)
        if not user:
            raise NotFoundError("User not found")
        return user

    async def update_user(self, user_id: UUID, is_active: bool) -> User:
        user = await self.user_repo.update_active(user_id=user_id, is_active=is_active)
        if not user:
            raise NotFoundError("User not found")
        return user

    async def assign_role(self, user_id: UUID, role: str) -> None:
        await self.user_repo.assign_role(user_id=user_id, role_name=role)

    async def remove_role(self, user_id: UUID, role: str) -> None:
        await self.user_repo.remove_role(user_id=user_id, role_name=role)
