from __future__ import annotations

from typing import Annotated
from uuid import UUID

from fastapi import APIRouter, Depends, status

from app.api.deps import get_admin_user_service, require_permissions
from app.api.schemas.users import AssignRoleRequest, UpdateUserRequest, UserResponse
from app.application.user.service import AdminUserService

router = APIRouter(prefix="/users", tags=["users"])


@router.get("", response_model=list[UserResponse], dependencies=[Depends(require_permissions("users:read"))])
async def list_users(
    service: Annotated[AdminUserService, Depends(get_admin_user_service)],
    limit: int = 50,
    offset: int = 0,
) -> list[UserResponse]:
    users = await service.list_users(limit=limit, offset=offset)
    return [UserResponse.model_validate(user) for user in users]


@router.get("/{user_id}", response_model=UserResponse, dependencies=[Depends(require_permissions("users:read"))])
async def get_user(user_id: UUID, service: Annotated[AdminUserService, Depends(get_admin_user_service)]) -> UserResponse:
    user = await service.get_user(user_id)
    return UserResponse.model_validate(user)


@router.patch("/{user_id}", response_model=UserResponse, dependencies=[Depends(require_permissions("users:write"))])
async def update_user(
    user_id: UUID,
    payload: UpdateUserRequest,
    service: Annotated[AdminUserService, Depends(get_admin_user_service)],
) -> UserResponse:
    user = await service.update_user(user_id, payload.is_active)
    return UserResponse.model_validate(user)


@router.post("/{user_id}/roles", status_code=status.HTTP_204_NO_CONTENT, dependencies=[Depends(require_permissions("users:write"))])
async def assign_role(
    user_id: UUID,
    payload: AssignRoleRequest,
    service: Annotated[AdminUserService, Depends(get_admin_user_service)],
) -> None:
    await service.assign_role(user_id, payload.role)


@router.delete(
    "/{user_id}/roles/{role}",
    status_code=status.HTTP_204_NO_CONTENT,
    dependencies=[Depends(require_permissions("users:write"))],
)
async def remove_role(user_id: UUID, role: str, service: Annotated[AdminUserService, Depends(get_admin_user_service)]) -> None:
    await service.remove_role(user_id, role)
