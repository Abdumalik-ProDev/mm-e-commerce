from __future__ import annotations

from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession

from app.core.rbac import DEFAULT_ROLE_PERMISSIONS
from app.infrastructure.db.models.user import PermissionModel, RoleModel, RolePermissionModel


async def seed_rbac(session: AsyncSession) -> None:
    for role_name in DEFAULT_ROLE_PERMISSIONS:
        exists = await session.scalar(select(RoleModel).where(RoleModel.name == role_name))
        if not exists:
            session.add(RoleModel(name=role_name))

    permission_codes = {permission.value for permissions in DEFAULT_ROLE_PERMISSIONS.values() for permission in permissions}
    for code in permission_codes:
        exists = await session.scalar(select(PermissionModel).where(PermissionModel.code == code))
        if not exists:
            session.add(PermissionModel(code=code))

    await session.flush()

    for role_name, permissions in DEFAULT_ROLE_PERMISSIONS.items():
        for permission in permissions:
            exists = await session.scalar(
                select(RolePermissionModel).where(
                    RolePermissionModel.role_name == role_name,
                    RolePermissionModel.permission_code == permission.value,
                )
            )
            if not exists:
                session.add(RolePermissionModel(role_name=role_name, permission_code=permission.value))

    await session.flush()
