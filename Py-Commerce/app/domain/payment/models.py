from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime
from decimal import Decimal
from enum import StrEnum
from uuid import UUID


class PaymentStatus(StrEnum):
    REQUIRES_CONFIRMATION = "requires_confirmation"
    PROCESSING = "processing"
    SUCCEEDED = "succeeded"
    FAILED = "failed"


@dataclass(slots=True)
class Payment:
    id: UUID
    order_id: UUID
    provider: str
    status: PaymentStatus
    amount: Decimal
    currency: str
    idempotency_key: str
    external_id: str | None
    created_at: datetime
    updated_at: datetime
