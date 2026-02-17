from __future__ import annotations

from datetime import UTC, datetime
from decimal import Decimal
from uuid import UUID, uuid4

import pytest

from app.application.product.service import ProductService
from app.core.pagination import decode_cursor
from app.domain.product.models import Product


class FakeCache:
    def __init__(self) -> None:
        self.data: dict[str, dict | list] = {}

    async def get_json(self, key: str):
        return self.data.get(key)

    async def set_json(self, key: str, value: dict | list, ttl_seconds: int) -> None:
        self.data[key] = value

    async def delete(self, key: str) -> None:
        self.data.pop(key, None)


class FakeProductRepo:
    def __init__(self) -> None:
        now = datetime.now(tz=UTC)
        self.products: list[Product] = [
            Product(id=uuid4(), sku=f"SKU{i}", name=f"Product {i}", description="", price=Decimal("10.00"), currency="USD", is_active=True, created_at=now, updated_at=now)
            for i in range(5)
        ]

    async def create(self, sku: str, name: str, description: str, price: str, currency: str) -> Product:
        now = datetime.now(tz=UTC)
        product = Product(id=uuid4(), sku=sku, name=name, description=description, price=Decimal(price), currency=currency, is_active=True, created_at=now, updated_at=now)
        self.products.append(product)
        return product

    async def get(self, product_id: UUID):
        return next((p for p in self.products if p.id == product_id), None)

    async def get_by_sku(self, sku: str):
        return next((p for p in self.products if p.sku == sku), None)

    async def update(self, product_id: UUID, **updates: object):
        product = await self.get(product_id)
        if not product:
            return None
        for key, value in updates.items():
            setattr(product, key, value)
        return product

    async def delete(self, product_id: UUID) -> None:
        self.products = [p for p in self.products if p.id != product_id]

    async def list(self, limit: int, cursor):
        return self.products[:limit]


@pytest.mark.asyncio
async def test_product_cursor_pagination() -> None:
    service = ProductService(FakeProductRepo(), FakeCache(), cache_ttl_seconds=60)
    page = await service.list_products(limit=2, cursor=decode_cursor(None))

    assert len(page.items) == 2
    assert page.next_cursor is not None
