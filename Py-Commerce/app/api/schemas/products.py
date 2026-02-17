from __future__ import annotations

from datetime import datetime
from decimal import Decimal
from uuid import UUID

from pydantic import BaseModel, Field

from app.api.schemas.common import CursorPageSchema, ORMBaseModel


class ProductResponse(ORMBaseModel):
    id: UUID
    sku: str
    name: str
    description: str
    price: Decimal
    currency: str
    is_active: bool
    created_at: datetime
    updated_at: datetime


class ProductListResponse(CursorPageSchema[ProductResponse]):
    pass


class CreateProductRequest(BaseModel):
    sku: str = Field(min_length=3, max_length=64)
    name: str = Field(min_length=1, max_length=255)
    description: str = ""
    price: Decimal = Field(gt=0)
    currency: str = Field(min_length=3, max_length=3)


class UpdateProductRequest(BaseModel):
    name: str | None = Field(default=None, min_length=1, max_length=255)
    description: str | None = None
    price: Decimal | None = Field(default=None, gt=0)
    currency: str | None = Field(default=None, min_length=3, max_length=3)
    is_active: bool | None = None
