from __future__ import annotations

from uuid import UUID

from app.core.pagination import Cursor
from app.domain.product.models import Product
from app.infrastructure.db.models.product import ProductModel
from sqlalchemy import and_, delete, select, update
from sqlalchemy.ext.asyncio import AsyncSession


class SQLAlchemyProductRepository:
    def __init__(self, session: AsyncSession) -> None:
        self.session = session

    async def create(self, sku: str, name: str, description: str, price: str, currency: str) -> Product:
        model = ProductModel(sku=sku, name=name, description=description, price=price, currency=currency)
        self.session.add(model)
        await self.session.flush()
        await self.session.refresh(model)
        return _to_domain(model)

    async def get(self, product_id):
        model = await self.session.scalar(select(ProductModel).where(ProductModel.id == product_id))
        return _to_domain(model) if model else None

    async def get_by_sku(self, sku: str):
        model = await self.session.scalar(select(ProductModel).where(ProductModel.sku == sku))
        return _to_domain(model) if model else None

    async def update(self, product_id, **updates):
        stmt = update(ProductModel).where(ProductModel.id == product_id).values(**updates).returning(ProductModel)
        model = (await self.session.execute(stmt)).scalar_one_or_none()
        return _to_domain(model) if model else None

    async def delete(self, product_id) -> None:
        await self.session.execute(delete(ProductModel).where(ProductModel.id == product_id))

    async def list(self, limit: int, cursor: Cursor | None):
        stmt = select(ProductModel)
        if cursor:
            cursor_id = UUID(cursor.entity_id)
            stmt = stmt.where(
                (
                    ProductModel.created_at < cursor.created_at
                )
                | (
                    and_(
                        ProductModel.created_at == cursor.created_at,
                        ProductModel.id < cursor_id,
                    )
                )
            )
        stmt = stmt.order_by(ProductModel.created_at.desc(), ProductModel.id.desc()).limit(limit)
        rows = (await self.session.scalars(stmt)).all()
        return [_to_domain(row) for row in rows]


def _to_domain(model: ProductModel) -> Product:
    return Product(
        id=model.id,
        sku=model.sku,
        name=model.name,
        description=model.description,
        price=model.price,
        currency=model.currency,
        is_active=model.is_active,
        created_at=model.created_at,
        updated_at=model.updated_at,
    )
