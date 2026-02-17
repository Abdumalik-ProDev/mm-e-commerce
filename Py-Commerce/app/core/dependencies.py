from __future__ import annotations

from arq.connections import ArqRedis
from redis.asyncio.client import Redis
from sqlalchemy.ext.asyncio import AsyncSession

from app.application.cart.service import CartService
from app.application.inventory.service import InventoryService
from app.application.order.service import OrderService
from app.application.payment.service import PaymentService
from app.application.product.service import ProductService
from app.application.user.service import AdminUserService, UserService
from app.core.config import Settings
from app.infrastructure.payments.mock_provider import MockPaymentProvider
from app.infrastructure.redis.cache import RedisJSONCache, RedisRefreshTokenBlocklist
from app.infrastructure.repositories import (
    SQLAlchemyAuthRepository,
    SQLAlchemyCartRepository,
    SQLAlchemyInventoryRepository,
    SQLAlchemyOrderRepository,
    SQLAlchemyPaymentRepository,
    SQLAlchemyProductRepository,
    SQLAlchemyUserRepository,
)


def provide_user_service(session: AsyncSession, redis: Redis, settings: Settings) -> UserService:
    return UserService(
        user_repo=SQLAlchemyUserRepository(session),
        auth_repo=SQLAlchemyAuthRepository(session),
        blocklist=RedisRefreshTokenBlocklist(redis),
        settings=settings,
    )


def provide_admin_user_service(session: AsyncSession) -> AdminUserService:
    return AdminUserService(user_repo=SQLAlchemyUserRepository(session))


def provide_product_service(session: AsyncSession, redis: Redis, settings: Settings) -> ProductService:
    return ProductService(
        repo=SQLAlchemyProductRepository(session),
        cache=RedisJSONCache(redis),
        cache_ttl_seconds=settings.product_cache_ttl_seconds,
    )


def provide_cart_service(session: AsyncSession) -> CartService:
    return CartService(cart_repo=SQLAlchemyCartRepository(session), product_repo=SQLAlchemyProductRepository(session))


def provide_inventory_service(session: AsyncSession, settings: Settings) -> InventoryService:
    return InventoryService(
        repo=SQLAlchemyInventoryRepository(session),
        reservation_ttl_seconds=settings.reservation_ttl_seconds,
        low_stock_threshold=settings.low_stock_threshold,
    )


def provide_order_service(session: AsyncSession, arq_redis: ArqRedis, settings: Settings) -> OrderService:
    return OrderService(
        order_repo=SQLAlchemyOrderRepository(session),
        cart_repo=SQLAlchemyCartRepository(session),
        inventory_repo=SQLAlchemyInventoryRepository(session),
        arq_redis=arq_redis,
        reservation_ttl_seconds=settings.reservation_ttl_seconds,
    )


def provide_payment_service(session: AsyncSession) -> PaymentService:
    return PaymentService(
        payment_repo=SQLAlchemyPaymentRepository(session),
        order_repo=SQLAlchemyOrderRepository(session),
        inventory_repo=SQLAlchemyInventoryRepository(session),
        provider=MockPaymentProvider(),
    )
