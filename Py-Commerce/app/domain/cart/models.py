from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime
from decimal import Decimal
from uuid import UUID


@dataclass(slots=True)
class CartItem:
    id: UUID
    product_id: UUID
    quantity: int
    unit_price: Decimal
    currency: str


@dataclass(slots=True)
class Cart:
    id: UUID
    user_id: UUID
    items: list[CartItem]
    created_at: datetime
