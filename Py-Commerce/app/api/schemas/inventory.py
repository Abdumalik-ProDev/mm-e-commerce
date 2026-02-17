from __future__ import annotations

from uuid import UUID

from pydantic import BaseModel

from app.api.schemas.common import ORMBaseModel


class InventoryItemResponse(ORMBaseModel):
    product_id: UUID
    available_qty: int
    reserved_qty: int
    version: int


class AdjustInventoryRequest(BaseModel):
    delta: int
