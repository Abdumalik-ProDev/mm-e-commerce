from __future__ import annotations

from typing import Annotated
from uuid import UUID

from fastapi import APIRouter, Depends, status

from app.api.deps import CurrentUser, get_order_service
from app.api.schemas.orders import OrderListResponse, OrderResponse
from app.application.order.service import OrderService
from app.core.pagination import decode_cursor

router = APIRouter(prefix="/orders", tags=["orders"])


@router.post("/checkout", response_model=OrderResponse, status_code=status.HTTP_201_CREATED)
async def checkout(user: CurrentUser, service: Annotated[OrderService, Depends(get_order_service)]) -> OrderResponse:
    order = await service.checkout(user.id)
    return OrderResponse.model_validate(order)


@router.get("", response_model=OrderListResponse)
async def list_orders(
    user: CurrentUser,
    service: Annotated[OrderService, Depends(get_order_service)],
    limit: int = 20,
    cursor: str | None = None,
) -> OrderListResponse:
    page = await service.list_orders(user.id, limit=limit, cursor=decode_cursor(cursor))
    return OrderListResponse(
        items=[OrderResponse.model_validate(order) for order in page.items],
        next_cursor=page.next_cursor,
        limit=page.limit,
    )


@router.get("/{order_id}", response_model=OrderResponse)
async def get_order(order_id: UUID, service: Annotated[OrderService, Depends(get_order_service)]) -> OrderResponse:
    order = await service.get_order(order_id)
    return OrderResponse.model_validate(order)


@router.post("/{order_id}/cancel", response_model=OrderResponse)
async def cancel_order(order_id: UUID, service: Annotated[OrderService, Depends(get_order_service)]) -> OrderResponse:
    order = await service.cancel_order(order_id)
    return OrderResponse.model_validate(order)
