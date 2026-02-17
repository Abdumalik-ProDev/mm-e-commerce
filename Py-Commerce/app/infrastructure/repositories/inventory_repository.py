from __future__ import annotations

from datetime import UTC, datetime
from uuid import UUID

from sqlalchemy import and_, select
from sqlalchemy.ext.asyncio import AsyncSession

from app.core.exceptions import InventoryError
from app.domain.inventory.models import InventoryItem
from app.infrastructure.db.models.inventory import InventoryItemModel, InventoryReservationModel


class SQLAlchemyInventoryRepository:
    def __init__(self, session: AsyncSession) -> None:
        self.session = session

    async def get(self, product_id: UUID) -> InventoryItem | None:
        model = await self.session.scalar(select(InventoryItemModel).where(InventoryItemModel.product_id == product_id))
        return _to_domain(model) if model else None

    async def list_items(self, limit: int, offset: int) -> list[InventoryItem]:
        rows = (
            await self.session.scalars(
                select(InventoryItemModel).order_by(InventoryItemModel.product_id).offset(offset).limit(limit)
            )
        ).all()
        return [_to_domain(row) for row in rows]

    async def adjust(self, product_id: UUID, delta: int) -> InventoryItem:
        model = await self.session.scalar(
            select(InventoryItemModel).where(InventoryItemModel.product_id == product_id).with_for_update()
        )
        if not model:
            model = InventoryItemModel(product_id=product_id, available_qty=0, reserved_qty=0, version=1)
            self.session.add(model)
            await self.session.flush()
        new_qty = model.available_qty + delta
        if new_qty < 0:
            raise InventoryError("Insufficient available inventory")
        model.available_qty = new_qty
        model.version += 1
        await self.session.flush()
        return _to_domain(model)

    async def reserve(self, product_id: UUID, quantity: int, expires_at: datetime, order_id: UUID | None = None) -> None:
        model = await self.session.scalar(
            select(InventoryItemModel).where(InventoryItemModel.product_id == product_id).with_for_update()
        )
        if not model or model.available_qty < quantity:
            raise InventoryError("Insufficient available inventory")

        model.available_qty -= quantity
        model.reserved_qty += quantity
        model.version += 1
        self.session.add(
            InventoryReservationModel(
                product_id=product_id,
                order_id=order_id,
                quantity=quantity,
                expires_at=expires_at,
                released_at=None,
                created_at=datetime.now(tz=UTC),
            )
        )
        await self.session.flush()

    async def release_reservation(self, reservation_id: UUID) -> None:
        reservation = await self.session.scalar(
            select(InventoryReservationModel)
            .where(InventoryReservationModel.id == reservation_id, InventoryReservationModel.released_at.is_(None))
            .with_for_update()
        )
        if not reservation:
            return

        item = await self.session.scalar(
            select(InventoryItemModel).where(InventoryItemModel.product_id == reservation.product_id).with_for_update()
        )
        if item:
            item.available_qty += reservation.quantity
            item.reserved_qty = max(0, item.reserved_qty - reservation.quantity)
            item.version += 1
        reservation.released_at = datetime.now(tz=UTC)
        await self.session.flush()

    async def finalize_reservations_for_order(self, order_id: UUID) -> None:
        reservations = (
            await self.session.scalars(
                select(InventoryReservationModel)
                .where(InventoryReservationModel.order_id == order_id, InventoryReservationModel.released_at.is_(None))
                .with_for_update()
            )
        ).all()

        for reservation in reservations:
            item = await self.session.scalar(
                select(InventoryItemModel).where(InventoryItemModel.product_id == reservation.product_id).with_for_update()
            )
            if item:
                item.reserved_qty = max(0, item.reserved_qty - reservation.quantity)
                item.version += 1
            reservation.released_at = datetime.now(tz=UTC)
        await self.session.flush()

    async def release_expired(self, now: datetime) -> int:
        reservations = (
            await self.session.scalars(
                select(InventoryReservationModel)
                .where(
                    and_(
                        InventoryReservationModel.expires_at <= now,
                        InventoryReservationModel.released_at.is_(None),
                    )
                )
                .with_for_update()
            )
        ).all()

        for reservation in reservations:
            item = await self.session.scalar(
                select(InventoryItemModel).where(InventoryItemModel.product_id == reservation.product_id).with_for_update()
            )
            if item:
                item.available_qty += reservation.quantity
                item.reserved_qty = max(0, item.reserved_qty - reservation.quantity)
                item.version += 1
            reservation.released_at = now

        await self.session.flush()
        return len(reservations)

    async def low_stock(self, threshold: int) -> list[InventoryItem]:
        rows = (await self.session.scalars(select(InventoryItemModel).where(InventoryItemModel.available_qty <= threshold))).all()
        return [_to_domain(row) for row in rows]



def _to_domain(model: InventoryItemModel) -> InventoryItem:
    return InventoryItem(
        product_id=model.product_id,
        available_qty=model.available_qty,
        reserved_qty=model.reserved_qty,
        version=model.version,
    )
