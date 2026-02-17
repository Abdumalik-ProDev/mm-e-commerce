from __future__ import annotations

from datetime import UTC, datetime, timedelta
from uuid import UUID

from arq.connections import ArqRedis

from app.core.exceptions import ConflictError, NotFoundError
from app.core.pagination import Cursor, Page, encode_cursor
from app.domain.cart.protocols import CartRepository
from app.domain.inventory.protocols import InventoryRepository
from app.domain.order.models import ALLOWED_TRANSITIONS, Order, OrderStatus
from app.domain.order.protocols import OrderRepository


class OrderService:
    def __init__(
        self,
        order_repo: OrderRepository,
        cart_repo: CartRepository,
        inventory_repo: InventoryRepository,
        arq_redis: ArqRedis,
        reservation_ttl_seconds: int,
    ) -> None:
        self.order_repo = order_repo
        self.cart_repo = cart_repo
        self.inventory_repo = inventory_repo
        self.arq_redis = arq_redis
        self.reservation_ttl_seconds = reservation_ttl_seconds

    async def checkout(self, user_id: UUID) -> Order:
        cart = await self.cart_repo.get_by_user(user_id)
        if not cart or not cart.items:
            raise ConflictError("Cart is empty")
        order = await self.order_repo.create_from_cart(user_id=user_id, cart=cart)
        expires_at = datetime.now(tz=UTC) + timedelta(seconds=self.reservation_ttl_seconds)
        for item in cart.items:
            await self.inventory_repo.reserve(
                product_id=item.product_id,
                quantity=item.quantity,
                expires_at=expires_at,
                order_id=order.id,
            )
        await self.cart_repo.clear(user_id)
        await self.order_repo.append_event(order.id, "order_created", {"status": order.status.value})
        await self.arq_redis.enqueue_job("process_order_checkout", str(order.id))
        return order

    async def list_orders(self, user_id: UUID, limit: int, cursor: Cursor | None) -> Page[Order]:
        orders = await self.order_repo.list_for_user(user_id=user_id, limit=limit + 1, cursor=cursor)
        has_more = len(orders) > limit
        items = orders[:limit]
        next_cursor = None
        if has_more:
            last = items[-1]
            next_cursor = encode_cursor(Cursor(created_at=last.created_at, entity_id=str(last.id)))
        return Page(items=items, limit=limit, next_cursor=next_cursor)

    async def get_order(self, order_id: UUID) -> Order:
        order = await self.order_repo.get(order_id)
        if not order:
            raise NotFoundError("Order not found")
        return order

    async def cancel_order(self, order_id: UUID) -> Order:
        order = await self.get_order(order_id)
        to_status = OrderStatus.CANCELED
        if to_status not in ALLOWED_TRANSITIONS[order.status]:
            raise ConflictError("Invalid order transition")
        updated = await self.order_repo.transition(order_id, order.status, to_status)
        await self.order_repo.append_event(order_id, "order_canceled", {"from": order.status.value, "to": to_status.value})
        return updated
