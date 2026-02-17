from __future__ import annotations

from collections.abc import Callable
from typing import Annotated
from uuid import UUID

from arq.connections import ArqRedis
from fastapi import Depends, HTTPException, Request, status
from fastapi.security import HTTPAuthorizationCredentials, HTTPBearer
from redis.asyncio.client import Redis
from sqlalchemy.ext.asyncio import AsyncSession

from app.application.cart.service import CartService
from app.application.inventory.service import InventoryService
from app.application.order.service import OrderService
from app.application.payment.service import PaymentService
from app.application.product.service import ProductService
from app.application.user.service import AdminUserService, UserService
from app.core.config import Settings, get_settings
from app.core.dependencies import (
    provide_admin_user_service,
    provide_cart_service,
    provide_inventory_service,
    provide_order_service,
    provide_payment_service,
    provide_product_service,
    provide_user_service,
)
from app.core.exceptions import AuthError, PermissionDeniedError
from app.core.security import decode_token
from app.domain.user.models import User
from app.infrastructure.db.session import get_session, get_session_factory
from app.infrastructure.redis.client import redis_dependency
from app.infrastructure.repositories.user_repository import SQLAlchemyUserRepository

bearer = HTTPBearer(auto_error=False)


async def get_db_session() -> AsyncSession:
    async for session in get_session():
        yield session


async def get_redis() -> Redis:
    async for redis in redis_dependency():
        yield redis


def get_arq_redis(request: Request) -> ArqRedis:
    return request.app.state.arq_redis


def get_app_settings() -> Settings:
    return get_settings()


async def get_user_service(
    session: Annotated[AsyncSession, Depends(get_db_session)],
    redis: Annotated[Redis, Depends(get_redis)],
    settings: Annotated[Settings, Depends(get_app_settings)],
) -> UserService:
    return provide_user_service(session, redis, settings)


async def get_admin_user_service(session: Annotated[AsyncSession, Depends(get_db_session)]) -> AdminUserService:
    return provide_admin_user_service(session)


async def get_product_service(
    session: Annotated[AsyncSession, Depends(get_db_session)],
    redis: Annotated[Redis, Depends(get_redis)],
    settings: Annotated[Settings, Depends(get_app_settings)],
) -> ProductService:
    return provide_product_service(session, redis, settings)


async def get_cart_service(session: Annotated[AsyncSession, Depends(get_db_session)]) -> CartService:
    return provide_cart_service(session)


async def get_inventory_service(
    session: Annotated[AsyncSession, Depends(get_db_session)],
    settings: Annotated[Settings, Depends(get_app_settings)],
) -> InventoryService:
    return provide_inventory_service(session, settings)


async def get_order_service(
    session: Annotated[AsyncSession, Depends(get_db_session)],
    settings: Annotated[Settings, Depends(get_app_settings)],
    arq_redis: Annotated[ArqRedis, Depends(get_arq_redis)],
) -> OrderService:
    return provide_order_service(session, arq_redis, settings)


async def get_payment_service(session: Annotated[AsyncSession, Depends(get_db_session)]) -> PaymentService:
    return provide_payment_service(session)


async def get_current_user(
    creds: Annotated[HTTPAuthorizationCredentials | None, Depends(bearer)],
    settings: Annotated[Settings, Depends(get_app_settings)],
) -> User:
    if creds is None:
        raise AuthError("Missing authentication header")
    payload = decode_token(creds.credentials, settings)
    if payload.get("type") != "access":
        raise AuthError("Invalid access token")

    user_id = payload.get("sub")
    if not isinstance(user_id, str):
        raise AuthError("Invalid access token payload")

    async with get_session_factory()() as session:
        repo = SQLAlchemyUserRepository(session)
        user = await repo.get_by_id(UUID(user_id))
    if not user:
        raise AuthError("User not found")
    return user


CurrentUser = Annotated[User, Depends(get_current_user)]


def require_permissions(*permission_codes: str) -> Callable:
    async def dependency(
        user: CurrentUser,
        session: Annotated[AsyncSession, Depends(get_db_session)],
    ) -> None:
        repo = SQLAlchemyUserRepository(session)
        permissions = await repo.list_permissions(user.id)
        missing = set(permission_codes) - permissions
        if missing:
            raise PermissionDeniedError(details={"missing_permissions": sorted(missing)})

    return dependency
