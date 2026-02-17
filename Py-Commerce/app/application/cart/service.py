from __future__ import annotations

from uuid import UUID

from app.core.exceptions import ValidationError
from app.domain.cart.models import Cart
from app.domain.cart.protocols import CartRepository
from app.domain.product.protocols import ProductRepository


class CartService:
    def __init__(self, cart_repo: CartRepository, product_repo: ProductRepository) -> None:
        self.cart_repo = cart_repo
        self.product_repo = product_repo

    async def get_cart(self, user_id: UUID) -> Cart:
        return await self.cart_repo.get_or_create_for_user(user_id)

    async def add_item(self, user_id: UUID, product_id: UUID, quantity: int) -> Cart:
        if quantity < 1:
            raise ValidationError("Quantity must be >= 1")
        product = await self.product_repo.get(product_id)
        if not product or not product.is_active:
            raise ValidationError("Product unavailable")
        return await self.cart_repo.add_item(
            user_id=user_id,
            product_id=product_id,
            quantity=quantity,
            unit_price=str(product.price),
            currency=product.currency,
        )

    async def update_item(self, user_id: UUID, item_id: UUID, quantity: int) -> Cart:
        if quantity < 1:
            raise ValidationError("Quantity must be >= 1")
        return await self.cart_repo.update_item(user_id=user_id, item_id=item_id, quantity=quantity)

    async def remove_item(self, user_id: UUID, item_id: UUID) -> Cart:
        return await self.cart_repo.remove_item(user_id=user_id, item_id=item_id)

    async def clear(self, user_id: UUID) -> None:
        await self.cart_repo.clear(user_id)
