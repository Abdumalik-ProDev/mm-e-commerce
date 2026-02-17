from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime
from uuid import UUID


@dataclass(slots=True)
class InventoryItem:
    product_id: UUID
    available_qty: int
    reserved_qty: int
    version: int


@dataclass(slots=True)
class InventoryReservation:
    id: UUID
    product_id: UUID
    quantity: int
    expires_at: datetime
    order_id: UUID | None
    released_at: datetime | None
