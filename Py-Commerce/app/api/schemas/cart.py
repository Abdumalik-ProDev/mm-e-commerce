from __future__ import annotations

from decimal import Decimal
from uuid import UUID

from pydantic import BaseModel, Field

from app.api.schemas.common import ORMBaseModel


class CartItemResponse(ORMBaseModel):
    id: UUID
    product_id: UUID
    quantity: int
    unit_price: Decimal
    currency: str


class CartResponse(ORMBaseModel):
    id: UUID
    user_id: UUID
    items: list[CartItemResponse]


class AddCartItemRequest(BaseModel):
    product_id: UUID
    quantity: int = Field(ge=1)


class UpdateCartItemRequest(BaseModel):
    quantity: int = Field(ge=1)
