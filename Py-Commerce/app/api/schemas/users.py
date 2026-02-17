from __future__ import annotations

from uuid import UUID

from pydantic import BaseModel, EmailStr

from app.api.schemas.common import ORMBaseModel


class UserResponse(ORMBaseModel):
    id: UUID
    email: EmailStr
    is_active: bool
    roles: set[str]


class UpdateUserRequest(BaseModel):
    is_active: bool


class AssignRoleRequest(BaseModel):
    role: str
