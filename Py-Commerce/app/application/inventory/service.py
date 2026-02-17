from __future__ import annotations

from datetime import UTC, datetime, timedelta
from uuid import UUID

from app.core.exceptions import InventoryError
from app.domain.inventory.models import InventoryItem
from app.domain.inventory.protocols import InventoryRepository


class InventoryService:
    def __init__(self, repo: InventoryRepository, reservation_ttl_seconds: int, low_stock_threshold: int) -> None:
        self.repo = repo
        self.reservation_ttl_seconds = reservation_ttl_seconds
        self.low_stock_threshold = low_stock_threshold

    async def list_items(self, limit: int, offset: int) -> list[InventoryItem]:
        return await self.repo.list_items(limit=limit, offset=offset)

    async def adjust(self, product_id: UUID, delta: int) -> InventoryItem:
        return await self.repo.adjust(product_id=product_id, delta=delta)

    async def reserve(self, product_id: UUID, quantity: int, order_id: UUID | None = None) -> None:
        item = await self.repo.get(product_id)
        if not item or item.available_qty < quantity:
            raise InventoryError("Insufficient stock")
        expires_at = datetime.now(tz=UTC) + timedelta(seconds=self.reservation_ttl_seconds)
        await self.repo.reserve(product_id=product_id, quantity=quantity, expires_at=expires_at, order_id=order_id)

    async def release_expired(self) -> int:
        now = datetime.now(tz=UTC)
        return await self.repo.release_expired(now)

    async def low_stock(self) -> list[InventoryItem]:
        return await self.repo.low_stock(self.low_stock_threshold)
