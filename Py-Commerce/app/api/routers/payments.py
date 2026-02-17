from __future__ import annotations

from typing import Annotated
from uuid import UUID

from fastapi import APIRouter, Depends

from app.api.deps import CurrentUser, get_payment_service
from app.api.schemas.payments import CreatePaymentIntentRequest, PaymentResponse, WebhookRequest
from app.application.payment.service import PaymentService

router = APIRouter(prefix="/payments", tags=["payments"])


@router.post("/intents", response_model=PaymentResponse)
async def create_intent(
    payload: CreatePaymentIntentRequest,
    _: CurrentUser,
    service: Annotated[PaymentService, Depends(get_payment_service)],
) -> PaymentResponse:
    payment = await service.create_intent(
        order_id=payload.order_id,
        amount=str(payload.amount),
        currency=payload.currency,
        idempotency_key=payload.idempotency_key,
    )
    return PaymentResponse.model_validate(payment)


@router.post("/{payment_id}/confirm", response_model=PaymentResponse)
async def confirm_payment(
    payment_id: UUID,
    _: CurrentUser,
    service: Annotated[PaymentService, Depends(get_payment_service)],
) -> PaymentResponse:
    payment = await service.confirm(payment_id)
    return PaymentResponse.model_validate(payment)


@router.post("/webhooks/{provider}")
async def webhook(provider: str, payload: WebhookRequest, service: Annotated[PaymentService, Depends(get_payment_service)]) -> dict[str, object]:
    return await service.handle_webhook({"provider": provider, **payload.payload})
