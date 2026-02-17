from __future__ import annotations

from typing import Protocol
from uuid import UUID

from app.core.pagination import Cursor
from app.domain.product.models import Product


class ProductRepository(Protocol):
    async def create(self, sku: str, name: str, description: str, price: str, currency: str) -> Product: ...

    async def get(self, product_id: UUID) -> Product | None: ...

    async def get_by_sku(self, sku: str) -> Product | None: ...

    async def update(self, product_id: UUID, **updates: object) -> Product | None: ...

    async def delete(self, product_id: UUID) -> None: ...

    async def list(self, limit: int, cursor: Cursor | None) -> list[Product]: ...
