from __future__ import annotations

from datetime import UTC, datetime
from decimal import Decimal
from uuid import UUID, uuid4

import pytest

from app.application.order.service import OrderService
from app.core.exceptions import ConflictError
from app.domain.cart.models import Cart, CartItem
from app.domain.order.models import Order, OrderItem, OrderStatus


class FakeARQ:
    def __init__(self) -> None:
        self.jobs: list[tuple[str, str]] = []

    async def enqueue_job(self, fn: str, arg: str):
        self.jobs.append((fn, arg))


class FakeCartRepo:
    def __init__(self, cart: Cart | None) -> None:
        self.cart = cart

    async def get_by_user(self, user_id: UUID):
        return self.cart

    async def clear(self, user_id: UUID) -> None:
        self.cart = None


class FakeInventoryRepo:
    async def reserve(self, product_id: UUID, quantity: int, expires_at, order_id: UUID | None = None) -> None:
        return None


class FakeOrderRepo:
    def __init__(self) -> None:
        self.order: Order | None = None

    async def create_from_cart(self, user_id: UUID, cart: Cart) -> Order:
        now = datetime.now(tz=UTC)
        self.order = Order(
            id=uuid4(),
            user_id=user_id,
            status=OrderStatus.PENDING_PAYMENT,
            total_amount=Decimal("20.00"),
            currency="USD",
            items=[OrderItem(product_id=cart.items[0].product_id, quantity=1, unit_price=Decimal("20.00"), currency="USD")],
            created_at=now,
            updated_at=now,
        )
        return self.order

    async def get(self, order_id: UUID):
        return self.order

    async def list_for_user(self, user_id: UUID, limit: int, cursor):
        return [self.order] if self.order else []

    async def transition(self, order_id: UUID, from_status: OrderStatus, to_status: OrderStatus):
        assert self.order is not None
        self.order.status = to_status
        return self.order

    async def append_event(self, order_id: UUID, event_type: str, payload: dict[str, object]):
        return None


@pytest.mark.asyncio
async def test_checkout_creates_order_and_enqueue() -> None:
    user_id = uuid4()
    cart = Cart(
        id=uuid4(),
        user_id=user_id,
        items=[CartItem(id=uuid4(), product_id=uuid4(), quantity=1, unit_price=Decimal("20.00"), currency="USD")],
        created_at=datetime.now(tz=UTC),
    )
    arq = FakeARQ()
    service = OrderService(
        order_repo=FakeOrderRepo(),
        cart_repo=FakeCartRepo(cart),
        inventory_repo=FakeInventoryRepo(),
        arq_redis=arq,  # type: ignore[arg-type]
        reservation_ttl_seconds=900,
    )

    order = await service.checkout(user_id)
    assert order.status == OrderStatus.PENDING_PAYMENT
    assert arq.jobs[0][0] == "process_order_checkout"


@pytest.mark.asyncio
async def test_checkout_rejects_empty_cart() -> None:
    service = OrderService(
        order_repo=FakeOrderRepo(),
        cart_repo=FakeCartRepo(None),
        inventory_repo=FakeInventoryRepo(),
        arq_redis=FakeARQ(),  # type: ignore[arg-type]
        reservation_ttl_seconds=900,
    )

    with pytest.raises(ConflictError):
        await service.checkout(uuid4())
