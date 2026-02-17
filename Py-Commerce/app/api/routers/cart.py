from __future__ import annotations

from typing import Annotated
from uuid import UUID

from fastapi import APIRouter, Depends, status

from app.api.deps import CurrentUser, get_cart_service
from app.api.schemas.cart import AddCartItemRequest, CartResponse, UpdateCartItemRequest
from app.application.cart.service import CartService

router = APIRouter(prefix="/cart", tags=["cart"])


@router.get("", response_model=CartResponse)
async def get_cart(user: CurrentUser, service: Annotated[CartService, Depends(get_cart_service)]) -> CartResponse:
    cart = await service.get_cart(user.id)
    return CartResponse.model_validate(cart)


@router.post("/items", response_model=CartResponse, status_code=status.HTTP_201_CREATED)
async def add_item(
    payload: AddCartItemRequest,
    user: CurrentUser,
    service: Annotated[CartService, Depends(get_cart_service)],
) -> CartResponse:
    cart = await service.add_item(user_id=user.id, product_id=payload.product_id, quantity=payload.quantity)
    return CartResponse.model_validate(cart)


@router.patch("/items/{item_id}", response_model=CartResponse)
async def update_item(
    item_id: UUID,
    payload: UpdateCartItemRequest,
    user: CurrentUser,
    service: Annotated[CartService, Depends(get_cart_service)],
) -> CartResponse:
    cart = await service.update_item(user_id=user.id, item_id=item_id, quantity=payload.quantity)
    return CartResponse.model_validate(cart)


@router.delete("/items/{item_id}", response_model=CartResponse)
async def remove_item(
    item_id: UUID,
    user: CurrentUser,
    service: Annotated[CartService, Depends(get_cart_service)],
) -> CartResponse:
    cart = await service.remove_item(user_id=user.id, item_id=item_id)
    return CartResponse.model_validate(cart)


@router.delete("/items", status_code=status.HTTP_204_NO_CONTENT)
async def clear_items(user: CurrentUser, service: Annotated[CartService, Depends(get_cart_service)]) -> None:
    await service.clear(user.id)
