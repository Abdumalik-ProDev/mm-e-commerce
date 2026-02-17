from __future__ import annotations

from uuid import UUID, uuid4

from app.application.payment.providers import (
    PaymentProviderProtocol,
    ProviderConfirmResult,
    ProviderIntentResult,
)


class MockPaymentProvider(PaymentProviderProtocol):
    name = "mockpay"

    async def create_intent(self, payment_id: UUID, amount: str, currency: str) -> ProviderIntentResult:
        return ProviderIntentResult(external_id=f"mock_intent_{payment_id}", status="requires_confirmation")

    async def confirm(self, external_id: str) -> ProviderConfirmResult:
        return ProviderConfirmResult(
            external_id=external_id,
            status="succeeded",
            raw={"provider": self.name, "confirmation_id": str(uuid4()), "external_id": external_id},
        )

    async def handle_webhook(self, payload: dict[str, object]) -> dict[str, object]:
        return {"provider": self.name, "received": True, "payload": payload}
