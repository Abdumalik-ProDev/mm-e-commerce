from __future__ import annotations

from datetime import UTC, datetime
from decimal import Decimal
from uuid import UUID

from sqlalchemy import and_, insert, select, update
from sqlalchemy.ext.asyncio import AsyncSession
from sqlalchemy.orm import selectinload

from app.core.exceptions import ConflictError
from app.core.pagination import Cursor
from app.domain.cart.models import Cart
from app.domain.order.models import Order, OrderItem, OrderStatus
from app.infrastructure.db.models.order import OrderEventModel, OrderItemModel, OrderModel


class SQLAlchemyOrderRepository:
    def __init__(self, session: AsyncSession) -> None:
        self.session = session

    async def create_from_cart(self, user_id: UUID, cart: Cart) -> Order:
        total_amount = sum((item.unit_price * item.quantity for item in cart.items), Decimal("0.00"))
        currency = cart.items[0].currency if cart.items else "USD"
        model = OrderModel(
            user_id=user_id,
            status=OrderStatus.PENDING_PAYMENT,
            total_amount=total_amount,
            currency=currency,
        )
        self.session.add(model)
        await self.session.flush()

        for item in cart.items:
            self.session.add(
                OrderItemModel(
                    order_id=model.id,
                    product_id=item.product_id,
                    quantity=item.quantity,
                    unit_price=item.unit_price,
                    currency=item.currency,
                )
            )
        await self.session.flush()
        loaded = await self.session.scalar(select(OrderModel).options(selectinload(OrderModel.items)).where(OrderModel.id == model.id))
        return _to_domain(loaded)

    async def get(self, order_id: UUID) -> Order | None:
        stmt = select(OrderModel).options(selectinload(OrderModel.items)).where(OrderModel.id == order_id)
        model = await self.session.scalar(stmt)
        return _to_domain(model) if model else None

    async def list_for_user(self, user_id: UUID, limit: int, cursor: Cursor | None) -> list[Order]:
        stmt = select(OrderModel).options(selectinload(OrderModel.items)).where(OrderModel.user_id == user_id)
        if cursor:
            cursor_id = UUID(cursor.entity_id)
            stmt = stmt.where(
                (OrderModel.created_at < cursor.created_at)
                | (and_(OrderModel.created_at == cursor.created_at, OrderModel.id < cursor_id))
            )
        stmt = stmt.order_by(OrderModel.created_at.desc(), OrderModel.id.desc()).limit(limit)
        rows = (await self.session.scalars(stmt)).all()
        return [_to_domain(row) for row in rows]

    async def transition(self, order_id: UUID, from_status: OrderStatus, to_status: OrderStatus) -> Order:
        stmt = (
            update(OrderModel)
            .where(OrderModel.id == order_id, OrderModel.status == from_status)
            .values(status=to_status, updated_at=datetime.now(tz=UTC))
            .returning(OrderModel)
        )
        updated = (await self.session.execute(stmt)).scalar_one_or_none()
        if not updated:
            raise ConflictError("Order transition conflict")
        await self.session.flush()
        loaded = await self.session.scalar(select(OrderModel).options(selectinload(OrderModel.items)).where(OrderModel.id == order_id))
        return _to_domain(loaded)

    async def append_event(self, order_id: UUID, event_type: str, payload: dict[str, object]) -> None:
        self.session.add(
            OrderEventModel(
                order_id=order_id,
                event_type=event_type,
                payload=payload,
                created_at=datetime.now(tz=UTC),
            )
        )
        await self.session.flush()



def _to_domain(model: OrderModel) -> Order:
    items = [
        OrderItem(
            product_id=item.product_id,
            quantity=item.quantity,
            unit_price=item.unit_price,
            currency=item.currency,
        )
        for item in model.items
    ]
    return Order(
        id=model.id,
        user_id=model.user_id,
        status=model.status,
        total_amount=model.total_amount,
        currency=model.currency,
        items=items,
        created_at=model.created_at,
        updated_at=model.updated_at,
    )
