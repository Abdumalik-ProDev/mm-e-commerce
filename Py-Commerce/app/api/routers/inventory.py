from __future__ import annotations

from typing import Annotated
from uuid import UUID

from fastapi import APIRouter, Depends

from app.api.deps import get_inventory_service, require_permissions
from app.api.schemas.inventory import AdjustInventoryRequest, InventoryItemResponse
from app.application.inventory.service import InventoryService

router = APIRouter(prefix="/inventory", tags=["inventory"])


@router.get("", response_model=list[InventoryItemResponse], dependencies=[Depends(require_permissions("inventory:read"))])
async def list_inventory(
    service: Annotated[InventoryService, Depends(get_inventory_service)],
    limit: int = 100,
    offset: int = 0,
) -> list[InventoryItemResponse]:
    items = await service.list_items(limit=limit, offset=offset)
    return [InventoryItemResponse.model_validate(item) for item in items]


@router.patch("/{product_id}/adjust", response_model=InventoryItemResponse, dependencies=[Depends(require_permissions("inventory:write"))])
async def adjust_inventory(
    product_id: UUID,
    payload: AdjustInventoryRequest,
    service: Annotated[InventoryService, Depends(get_inventory_service)],
) -> InventoryItemResponse:
    item = await service.adjust(product_id=product_id, delta=payload.delta)
    return InventoryItemResponse.model_validate(item)


@router.get("/low-stock", response_model=list[InventoryItemResponse], dependencies=[Depends(require_permissions("inventory:read"))])
async def low_stock(service: Annotated[InventoryService, Depends(get_inventory_service)]) -> list[InventoryItemResponse]:
    items = await service.low_stock()
    return [InventoryItemResponse.model_validate(item) for item in items]
