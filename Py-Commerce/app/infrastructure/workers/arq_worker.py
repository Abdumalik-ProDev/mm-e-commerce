from __future__ import annotations

import logging
from uuid import UUID

from arq.connections import RedisSettings, create_pool

from app.application.inventory.service import InventoryService
from app.application.order.service import OrderService
from app.application.payment.service import PaymentService
from app.core.config import get_settings
from app.domain.order.models import OrderStatus
from app.infrastructure.db.session import get_session_factory, init_engine
from app.infrastructure.payments.mock_provider import MockPaymentProvider
from app.infrastructure.redis.client import init_redis
from app.infrastructure.repositories import (
    SQLAlchemyCartRepository,
    SQLAlchemyInventoryRepository,
    SQLAlchemyOrderRepository,
    SQLAlchemyPaymentRepository,
)

logger = logging.getLogger(__name__)
settings = get_settings()


async def startup(ctx: dict) -> None:
    init_engine(settings)
    redis = init_redis(settings)
    ctx["arq_redis"] = await create_pool(RedisSettings.from_dsn(settings.redis_url))
    ctx["redis"] = redis


async def shutdown(ctx: dict) -> None:
    await ctx["arq_redis"].close()
    await ctx["redis"].close()


async def process_order_checkout(ctx: dict, order_id: str) -> None:
    async with get_session_factory()() as session:
        order_repo = SQLAlchemyOrderRepository(session)
        inventory_repo = SQLAlchemyInventoryRepository(session)
        cart_repo = SQLAlchemyCartRepository(session)
        service = OrderService(
            order_repo=order_repo,
            cart_repo=cart_repo,
            inventory_repo=inventory_repo,
            arq_redis=ctx["arq_redis"],
            reservation_ttl_seconds=settings.reservation_ttl_seconds,
        )
        await service.get_order(UUID(order_id))
        logger.info("Processed checkout workflow for order %s", order_id)
        await session.commit()


async def expire_order(ctx: dict, order_id: str) -> None:
    async with get_session_factory()() as session:
        order_repo = SQLAlchemyOrderRepository(session)
        order = await order_repo.get(UUID(order_id))
        if order and order.status.value == "pending_payment":
            await order_repo.transition(order.id, order.status, OrderStatus.CANCELED)
            await order_repo.append_event(order.id, "order_expired", {})
            await session.commit()


async def release_expired_reservations(ctx: dict) -> int:
    async with get_session_factory()() as session:
        inventory_service = InventoryService(
            repo=SQLAlchemyInventoryRepository(session),
            reservation_ttl_seconds=settings.reservation_ttl_seconds,
            low_stock_threshold=settings.low_stock_threshold,
        )
        released = await inventory_service.release_expired()
        await session.commit()
        return released


async def sync_payment_status(ctx: dict, payment_id: str) -> None:
    async with get_session_factory()() as session:
        service = PaymentService(
            payment_repo=SQLAlchemyPaymentRepository(session),
            order_repo=SQLAlchemyOrderRepository(session),
            inventory_repo=SQLAlchemyInventoryRepository(session),
            provider=MockPaymentProvider(),
        )
        await service.confirm(UUID(payment_id))
        await session.commit()


class WorkerSettings:
    functions = [process_order_checkout, expire_order, release_expired_reservations, sync_payment_status]
    on_startup = startup
    on_shutdown = shutdown
    redis_settings = RedisSettings.from_dsn(settings.redis_url)
