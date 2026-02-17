from __future__ import annotations

from dataclasses import dataclass
from typing import Protocol
from uuid import UUID


@dataclass(slots=True)
class ProviderIntentResult:
    external_id: str
    status: str


@dataclass(slots=True)
class ProviderConfirmResult:
    external_id: str
    status: str
    raw: dict[str, object]


class PaymentProviderProtocol(Protocol):
    name: str

    async def create_intent(self, payment_id: UUID, amount: str, currency: str) -> ProviderIntentResult: ...

    async def confirm(self, external_id: str) -> ProviderConfirmResult: ...

    async def handle_webhook(self, payload: dict[str, object]) -> dict[str, object]: ...
