from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime
from decimal import Decimal
from enum import StrEnum
from uuid import UUID


class OrderStatus(StrEnum):
    DRAFT = "draft"
    PENDING_PAYMENT = "pending_payment"
    PAID = "paid"
    FULFILLMENT = "fulfillment"
    COMPLETED = "completed"
    CANCELED = "canceled"
    REFUNDED = "refunded"


ALLOWED_TRANSITIONS: dict[OrderStatus, set[OrderStatus]] = {
    OrderStatus.DRAFT: {OrderStatus.PENDING_PAYMENT, OrderStatus.CANCELED},
    OrderStatus.PENDING_PAYMENT: {OrderStatus.PAID, OrderStatus.CANCELED},
    OrderStatus.PAID: {OrderStatus.FULFILLMENT, OrderStatus.REFUNDED},
    OrderStatus.FULFILLMENT: {OrderStatus.COMPLETED, OrderStatus.REFUNDED},
    OrderStatus.COMPLETED: set(),
    OrderStatus.CANCELED: set(),
    OrderStatus.REFUNDED: set(),
}


@dataclass(slots=True)
class OrderItem:
    product_id: UUID
    quantity: int
    unit_price: Decimal
    currency: str


@dataclass(slots=True)
class Order:
    id: UUID
    user_id: UUID
    status: OrderStatus
    total_amount: Decimal
    currency: str
    items: list[OrderItem]
    created_at: datetime
    updated_at: datetime
