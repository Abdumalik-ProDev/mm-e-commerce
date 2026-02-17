from __future__ import annotations

from datetime import datetime
from decimal import Decimal
from uuid import UUID

from pydantic import BaseModel

from app.api.schemas.common import CursorPageSchema, ORMBaseModel


class OrderItemResponse(ORMBaseModel):
    product_id: UUID
    quantity: int
    unit_price: Decimal
    currency: str


class OrderResponse(ORMBaseModel):
    id: UUID
    user_id: UUID
    status: str
    total_amount: Decimal
    currency: str
    items: list[OrderItemResponse]
    created_at: datetime
    updated_at: datetime


class OrderListResponse(CursorPageSchema[OrderResponse]):
    pass


class CheckoutRequest(BaseModel):
    pass
