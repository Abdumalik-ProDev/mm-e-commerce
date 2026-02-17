from __future__ import annotations

from decimal import Decimal
from typing import Generic, TypeVar

from pydantic import BaseModel, ConfigDict, Field
from pydantic.generics import GenericModel

T = TypeVar("T")


class MoneySchema(BaseModel):
    amount: Decimal
    currency: str = Field(min_length=3, max_length=3)


class ErrorResponseSchema(BaseModel):
    code: str
    message: str
    details: dict[str, object] = Field(default_factory=dict)
    trace_id: str


class CursorPageSchema(GenericModel, Generic[T]):
    items: list[T]
    next_cursor: str | None
    limit: int


class ORMBaseModel(BaseModel):
    model_config = ConfigDict(from_attributes=True)
