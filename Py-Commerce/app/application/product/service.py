from __future__ import annotations

from datetime import datetime
from decimal import Decimal
from uuid import UUID

from app.core.exceptions import ConflictError, NotFoundError
from app.core.pagination import Cursor, Page, encode_cursor
from app.domain.product.models import Product
from app.domain.product.protocols import ProductRepository


class ProductCache:
    async def get_json(self, key: str) -> dict | list | None: ...

    async def set_json(self, key: str, value: dict | list, ttl_seconds: int) -> None: ...

    async def delete(self, key: str) -> None: ...


class ProductService:
    def __init__(self, repo: ProductRepository, cache: ProductCache, cache_ttl_seconds: int) -> None:
        self.repo = repo
        self.cache = cache
        self.cache_ttl_seconds = cache_ttl_seconds

    async def list_products(self, limit: int, cursor: Cursor | None) -> Page[Product]:
        products = await self.repo.list(limit=limit + 1, cursor=cursor)
        has_more = len(products) > limit
        items = products[:limit]
        next_cursor = None
        if has_more:
            last = items[-1]
            next_cursor = encode_cursor(Cursor(created_at=last.created_at, entity_id=str(last.id)))
        return Page(items=items, limit=limit, next_cursor=next_cursor)

    async def get_product(self, product_id: UUID) -> Product:
        cache_key = f"product:{product_id}"
        cached = await self.cache.get_json(cache_key)
        if isinstance(cached, dict):
            return Product(
                id=UUID(str(cached["id"])),
                sku=str(cached["sku"]),
                name=str(cached["name"]),
                description=str(cached["description"]),
                price=Decimal(str(cached["price"])),
                currency=str(cached["currency"]),
                is_active=bool(cached["is_active"]),
                created_at=datetime.fromisoformat(str(cached["created_at"])),
                updated_at=datetime.fromisoformat(str(cached["updated_at"])),
            )

        product = await self.repo.get(product_id)
        if not product:
            raise NotFoundError("Product not found")
        await self.cache.set_json(cache_key, product.__dict__, self.cache_ttl_seconds)
        return product

    async def create_product(self, sku: str, name: str, description: str, price: str, currency: str) -> Product:
        existing = await self.repo.get_by_sku(sku)
        if existing:
            raise ConflictError("SKU already exists")
        product = await self.repo.create(sku=sku, name=name, description=description, price=price, currency=currency)
        await self.cache.delete("products:list")
        return product

    async def update_product(self, product_id: UUID, **updates: object) -> Product:
        product = await self.repo.update(product_id, **updates)
        if not product:
            raise NotFoundError("Product not found")
        await self.cache.delete(f"product:{product_id}")
        await self.cache.delete("products:list")
        return product

    async def delete_product(self, product_id: UUID) -> None:
        await self.repo.delete(product_id)
        await self.cache.delete(f"product:{product_id}")
        await self.cache.delete("products:list")
