from __future__ import annotations

from uuid import UUID

from app.application.payment.providers import PaymentProviderProtocol
from app.core.exceptions import NotFoundError, PaymentError
from app.domain.inventory.protocols import InventoryRepository
from app.domain.order.models import ALLOWED_TRANSITIONS, OrderStatus
from app.domain.order.protocols import OrderRepository
from app.domain.payment.models import Payment, PaymentStatus
from app.domain.payment.protocols import PaymentRepository


class PaymentService:
    def __init__(
        self,
        payment_repo: PaymentRepository,
        order_repo: OrderRepository,
        inventory_repo: InventoryRepository,
        provider: PaymentProviderProtocol,
    ) -> None:
        self.payment_repo = payment_repo
        self.order_repo = order_repo
        self.inventory_repo = inventory_repo
        self.provider = provider

    async def create_intent(self, order_id: UUID, amount: str, currency: str, idempotency_key: str) -> Payment:
        existing = await self.payment_repo.get_by_idempotency_key(idempotency_key)
        if existing:
            return existing

        payment = await self.payment_repo.create_intent(
            order_id=order_id,
            provider=self.provider.name,
            amount=amount,
            currency=currency,
            idempotency_key=idempotency_key,
        )
        provider_intent = await self.provider.create_intent(payment.id, amount=amount, currency=currency)
        payment = await self.payment_repo.set_status(payment.id, provider_intent.status, provider_intent.external_id)
        return payment

    async def confirm(self, payment_id: UUID) -> Payment:
        payment = await self.payment_repo.get(payment_id)
        if not payment:
            raise NotFoundError("Payment not found")
        if not payment.external_id:
            raise PaymentError("Payment intent is not initialized")

        result = await self.provider.confirm(payment.external_id)
        await self.payment_repo.append_attempt(payment.id, result.status, result.raw)
        payment = await self.payment_repo.set_status(payment.id, result.status, result.external_id)

        order = await self.order_repo.get(payment.order_id)
        if not order:
            raise NotFoundError("Order not found")

        if result.status == PaymentStatus.SUCCEEDED.value and OrderStatus.PAID in ALLOWED_TRANSITIONS[order.status]:
            await self.order_repo.transition(order.id, order.status, OrderStatus.PAID)
            await self.inventory_repo.finalize_reservations_for_order(order.id)
            await self.order_repo.append_event(order.id, "payment_succeeded", {"payment_id": str(payment.id)})
        elif result.status == PaymentStatus.FAILED.value:
            await self.order_repo.append_event(order.id, "payment_failed", {"payment_id": str(payment.id)})
        return payment

    async def handle_webhook(self, payload: dict[str, object]) -> dict[str, object]:
        return await self.provider.handle_webhook(payload)
