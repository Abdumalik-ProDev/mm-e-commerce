from __future__ import annotations

from typing import Protocol
from uuid import UUID

from app.domain.cart.models import Cart


class CartRepository(Protocol):
    async def get_or_create_for_user(self, user_id: UUID) -> Cart: ...

    async def get_by_user(self, user_id: UUID) -> Cart | None: ...

    async def add_item(self, user_id: UUID, product_id: UUID, quantity: int, unit_price: str, currency: str) -> Cart: ...

    async def update_item(self, user_id: UUID, item_id: UUID, quantity: int) -> Cart: ...

    async def remove_item(self, user_id: UUID, item_id: UUID) -> Cart: ...

    async def clear(self, user_id: UUID) -> None: ...
