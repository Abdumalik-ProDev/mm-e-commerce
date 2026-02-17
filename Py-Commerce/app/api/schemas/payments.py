from __future__ import annotations

from datetime import datetime
from decimal import Decimal
from uuid import UUID

from pydantic import BaseModel, Field

from app.api.schemas.common import ORMBaseModel


class CreatePaymentIntentRequest(BaseModel):
    order_id: UUID
    amount: Decimal = Field(gt=0)
    currency: str = Field(min_length=3, max_length=3)
    idempotency_key: str = Field(min_length=8, max_length=128)


class PaymentResponse(ORMBaseModel):
    id: UUID
    order_id: UUID
    provider: str
    status: str
    amount: Decimal
    currency: str
    idempotency_key: str
    external_id: str | None
    created_at: datetime
    updated_at: datetime


class WebhookRequest(BaseModel):
    payload: dict[str, object]
