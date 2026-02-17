from __future__ import annotations

from typing import Protocol
from uuid import UUID

from app.core.pagination import Cursor
from app.domain.cart.models import Cart
from app.domain.order.models import Order, OrderStatus


class OrderRepository(Protocol):
    async def create_from_cart(self, user_id: UUID, cart: Cart) -> Order: ...

    async def get(self, order_id: UUID) -> Order | None: ...

    async def list_for_user(self, user_id: UUID, limit: int, cursor: Cursor | None) -> list[Order]: ...

    async def transition(self, order_id: UUID, from_status: OrderStatus, to_status: OrderStatus) -> Order: ...

    async def append_event(self, order_id: UUID, event_type: str, payload: dict[str, object]) -> None: ...
