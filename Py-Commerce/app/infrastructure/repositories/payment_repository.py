from __future__ import annotations

from datetime import UTC, datetime
from uuid import UUID

from sqlalchemy import select, update
from sqlalchemy.ext.asyncio import AsyncSession

from app.domain.payment.models import Payment, PaymentStatus
from app.infrastructure.db.models.payment import PaymentAttemptModel, PaymentModel


class SQLAlchemyPaymentRepository:
    def __init__(self, session: AsyncSession) -> None:
        self.session = session

    async def create_intent(
        self,
        order_id: UUID,
        provider: str,
        amount: str,
        currency: str,
        idempotency_key: str,
    ) -> Payment:
        model = PaymentModel(
            order_id=order_id,
            provider=provider,
            status=PaymentStatus.REQUIRES_CONFIRMATION,
            amount=amount,
            currency=currency,
            idempotency_key=idempotency_key,
        )
        self.session.add(model)
        await self.session.flush()
        await self.session.refresh(model)
        return _to_domain(model)

    async def get(self, payment_id: UUID) -> Payment | None:
        model = await self.session.scalar(select(PaymentModel).where(PaymentModel.id == payment_id))
        return _to_domain(model) if model else None

    async def get_by_idempotency_key(self, idempotency_key: str) -> Payment | None:
        model = await self.session.scalar(select(PaymentModel).where(PaymentModel.idempotency_key == idempotency_key))
        return _to_domain(model) if model else None

    async def set_status(self, payment_id: UUID, status: str, external_id: str | None = None) -> Payment:
        stmt = (
            update(PaymentModel)
            .where(PaymentModel.id == payment_id)
            .values(status=PaymentStatus(status), external_id=external_id, updated_at=datetime.now(tz=UTC))
            .returning(PaymentModel)
        )
        model = (await self.session.execute(stmt)).scalar_one()
        return _to_domain(model)

    async def append_attempt(self, payment_id: UUID, status: str, response: dict[str, object]) -> None:
        self.session.add(
            PaymentAttemptModel(
                payment_id=payment_id,
                status=status,
                response=response,
                created_at=datetime.now(tz=UTC),
            )
        )
        await self.session.flush()



def _to_domain(model: PaymentModel) -> Payment:
    return Payment(
        id=model.id,
        order_id=model.order_id,
        provider=model.provider,
        status=model.status,
        amount=model.amount,
        currency=model.currency,
        idempotency_key=model.idempotency_key,
        external_id=model.external_id,
        created_at=model.created_at,
        updated_at=model.updated_at,
    )
