from __future__ import annotations

from uuid import UUID

from sqlalchemy import delete, select
from sqlalchemy.ext.asyncio import AsyncSession
from sqlalchemy.orm import selectinload

from app.domain.cart.models import Cart, CartItem
from app.infrastructure.db.models.cart import CartItemModel, CartModel


class SQLAlchemyCartRepository:
    def __init__(self, session: AsyncSession) -> None:
        self.session = session

    async def get_or_create_for_user(self, user_id: UUID) -> Cart:
        cart = await self._get_model_by_user(user_id)
        if not cart:
            cart = CartModel(user_id=user_id)
            self.session.add(cart)
            await self.session.flush()
            await self.session.refresh(cart)
            cart = await self._get_model_by_user(user_id)
        return _to_domain(cart)

    async def get_by_user(self, user_id: UUID) -> Cart | None:
        model = await self._get_model_by_user(user_id)
        return _to_domain(model) if model else None

    async def add_item(self, user_id: UUID, product_id: UUID, quantity: int, unit_price: str, currency: str) -> Cart:
        cart = await self.get_or_create_for_user(user_id)
        stmt = select(CartItemModel).where(CartItemModel.cart_id == cart.id, CartItemModel.product_id == product_id)
        item = await self.session.scalar(stmt)
        if item:
            item.quantity += quantity
        else:
            self.session.add(
                CartItemModel(
                    cart_id=cart.id,
                    product_id=product_id,
                    quantity=quantity,
                    unit_price=unit_price,
                    currency=currency,
                )
            )
        await self.session.flush()
        updated = await self._get_model_by_user(user_id)
        return _to_domain(updated)

    async def update_item(self, user_id: UUID, item_id: UUID, quantity: int) -> Cart:
        cart = await self.get_or_create_for_user(user_id)
        item = await self.session.scalar(select(CartItemModel).where(CartItemModel.id == item_id, CartItemModel.cart_id == cart.id))
        if item:
            item.quantity = quantity
            await self.session.flush()
        updated = await self._get_model_by_user(user_id)
        return _to_domain(updated)

    async def remove_item(self, user_id: UUID, item_id: UUID) -> Cart:
        cart = await self.get_or_create_for_user(user_id)
        await self.session.execute(delete(CartItemModel).where(CartItemModel.id == item_id, CartItemModel.cart_id == cart.id))
        updated = await self._get_model_by_user(user_id)
        return _to_domain(updated)

    async def clear(self, user_id: UUID) -> None:
        cart = await self._get_model_by_user(user_id)
        if not cart:
            return
        await self.session.execute(delete(CartItemModel).where(CartItemModel.cart_id == cart.id))

    async def _get_model_by_user(self, user_id: UUID) -> CartModel | None:
        stmt = select(CartModel).options(selectinload(CartModel.items)).where(CartModel.user_id == user_id)
        return await self.session.scalar(stmt)


def _to_domain(model: CartModel) -> Cart:
    items = [
        CartItem(
            id=item.id,
            product_id=item.product_id,
            quantity=item.quantity,
            unit_price=item.unit_price,
            currency=item.currency,
        )
        for item in model.items
    ]
    return Cart(id=model.id, user_id=model.user_id, items=items, created_at=model.created_at)
