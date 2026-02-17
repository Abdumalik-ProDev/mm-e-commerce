from __future__ import annotations

from typing import Protocol
from uuid import UUID

from app.domain.payment.models import Payment


class PaymentRepository(Protocol):
    async def create_intent(
        self,
        order_id: UUID,
        provider: str,
        amount: str,
        currency: str,
        idempotency_key: str,
    ) -> Payment: ...

    async def get(self, payment_id: UUID) -> Payment | None: ...

    async def get_by_idempotency_key(self, idempotency_key: str) -> Payment | None: ...

    async def set_status(self, payment_id: UUID, status: str, external_id: str | None = None) -> Payment: ...

    async def append_attempt(self, payment_id: UUID, status: str, response: dict[str, object]) -> None: ...
