from __future__ import annotations

from typing import Annotated

from fastapi import APIRouter, Depends, status

from app.api.deps import CurrentUser, get_user_service
from app.api.schemas.auth import (
    LoginRequest,
    LogoutRequest,
    MeResponse,
    RefreshRequest,
    RegisterRequest,
    TokenResponse,
)
from app.application.user.service import UserService

router = APIRouter(prefix="/auth", tags=["auth"])


@router.post("/register", response_model=MeResponse, status_code=status.HTTP_201_CREATED)
async def register(payload: RegisterRequest, service: Annotated[UserService, Depends(get_user_service)]) -> MeResponse:
    user = await service.register(email=payload.email, password=payload.password)
    return MeResponse(id=user.id, email=user.email, is_active=user.is_active, roles=sorted(user.roles))


@router.post("/login", response_model=TokenResponse)
async def login(payload: LoginRequest, service: Annotated[UserService, Depends(get_user_service)]) -> TokenResponse:
    tokens = await service.login(email=payload.email, password=payload.password)
    return TokenResponse.model_validate(tokens)


@router.post("/refresh", response_model=TokenResponse)
async def refresh(payload: RefreshRequest, service: Annotated[UserService, Depends(get_user_service)]) -> TokenResponse:
    tokens = await service.refresh(payload.refresh_token)
    return TokenResponse.model_validate(tokens)


@router.post("/logout", status_code=status.HTTP_204_NO_CONTENT)
async def logout(payload: LogoutRequest, service: Annotated[UserService, Depends(get_user_service)]) -> None:
    await service.logout(payload.refresh_token)


@router.get("/me", response_model=MeResponse)
async def me(user: CurrentUser) -> MeResponse:
    return MeResponse(id=user.id, email=user.email, is_active=user.is_active, roles=sorted(user.roles))
