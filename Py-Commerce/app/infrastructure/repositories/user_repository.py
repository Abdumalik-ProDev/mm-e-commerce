from __future__ import annotations

from datetime import UTC, datetime
from uuid import UUID

from sqlalchemy import delete, select, update
from sqlalchemy.ext.asyncio import AsyncSession
from sqlalchemy.orm import selectinload

from app.domain.user.models import User
from app.infrastructure.db.models.user import (
    RefreshTokenModel,
    RoleModel,
    RolePermissionModel,
    UserModel,
    UserRoleModel,
)


class SQLAlchemyUserRepository:
    def __init__(self, session: AsyncSession) -> None:
        self.session = session

    async def get_by_email(self, email: str) -> User | None:
        stmt = select(UserModel).options(selectinload(UserModel.roles)).where(UserModel.email == email)
        model = await self.session.scalar(stmt)
        return _to_domain(model) if model else None

    async def get_by_id(self, user_id: UUID) -> User | None:
        stmt = select(UserModel).options(selectinload(UserModel.roles)).where(UserModel.id == user_id)
        model = await self.session.scalar(stmt)
        return _to_domain(model) if model else None

    async def create(self, email: str, password_hash: str) -> User:
        model = UserModel(email=email, password_hash=password_hash, is_active=True)
        self.session.add(model)
        await self.session.flush()
        await self.session.refresh(model)
        return _to_domain(model)

    async def assign_role(self, user_id: UUID, role_name: str) -> None:
        role_exists = await self.session.scalar(select(RoleModel).where(RoleModel.name == role_name))
        if role_exists is None:
            self.session.add(RoleModel(name=role_name))
            await self.session.flush()
        link_exists = await self.session.scalar(
            select(UserRoleModel).where(UserRoleModel.user_id == user_id, UserRoleModel.role_name == role_name)
        )
        if link_exists is None:
            self.session.add(UserRoleModel(user_id=user_id, role_name=role_name))
            await self.session.flush()

    async def remove_role(self, user_id: UUID, role_name: str) -> None:
        stmt = delete(UserRoleModel).where(UserRoleModel.user_id == user_id, UserRoleModel.role_name == role_name)
        await self.session.execute(stmt)

    async def list_users(self, limit: int, offset: int) -> list[User]:
        stmt = (
            select(UserModel)
            .options(selectinload(UserModel.roles))
            .order_by(UserModel.created_at.desc(), UserModel.id.desc())
            .offset(offset)
            .limit(limit)
        )
        rows = (await self.session.scalars(stmt)).all()
        return [_to_domain(row) for row in rows]

    async def update_active(self, user_id: UUID, is_active: bool) -> User | None:
        stmt = (
            update(UserModel)
            .where(UserModel.id == user_id)
            .values(is_active=is_active, updated_at=datetime.now(tz=UTC))
            .returning(UserModel)
        )
        result = await self.session.execute(stmt)
        model = result.scalar_one_or_none()
        if not model:
            return None
        await self.session.refresh(model)
        return _to_domain(model)

    async def list_permissions(self, user_id: UUID) -> set[str]:
        stmt = (
            select(RolePermissionModel.permission_code)
            .join(UserRoleModel, UserRoleModel.role_name == RolePermissionModel.role_name)
            .where(UserRoleModel.user_id == user_id)
        )
        rows = (await self.session.scalars(stmt)).all()
        return set(rows)


class SQLAlchemyAuthRepository:
    def __init__(self, session: AsyncSession) -> None:
        self.session = session

    async def create_refresh_token(self, user_id: UUID, jti: str, expires_at: datetime) -> None:
        self.session.add(
            RefreshTokenModel(
                user_id=user_id,
                jti=jti,
                expires_at=expires_at,
                created_at=datetime.now(tz=UTC),
            )
        )
        await self.session.flush()

    async def revoke_refresh_token(self, jti: str) -> None:
        stmt = (
            update(RefreshTokenModel)
            .where(RefreshTokenModel.jti == jti, RefreshTokenModel.revoked_at.is_(None))
            .values(revoked_at=datetime.now(tz=UTC))
        )
        await self.session.execute(stmt)

    async def is_refresh_token_active(self, jti: str) -> bool:
        stmt = select(RefreshTokenModel).where(
            RefreshTokenModel.jti == jti,
            RefreshTokenModel.revoked_at.is_(None),
            RefreshTokenModel.expires_at > datetime.now(tz=UTC),
        )
        token = await self.session.scalar(stmt)
        return token is not None


def _to_domain(model: UserModel) -> User:
    try:
        roles = {role.name for role in model.roles}
    except Exception:  # noqa: BLE001
        roles = set()
    return User(
        id=model.id,
        email=model.email,
        password_hash=model.password_hash,
        is_active=model.is_active,
        roles=roles,
        created_at=model.created_at,
    )
