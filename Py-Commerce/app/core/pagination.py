from __future__ import annotations

import base64
import json
from dataclasses import dataclass
from datetime import datetime
from typing import Generic, TypeVar

from app.core.exceptions import ValidationError

T = TypeVar("T")


@dataclass(slots=True)
class Cursor:
    created_at: datetime
    entity_id: str


def encode_cursor(cursor: Cursor) -> str:
    payload = {"created_at": cursor.created_at.isoformat(), "entity_id": cursor.entity_id}
    return base64.urlsafe_b64encode(json.dumps(payload).encode("utf-8")).decode("utf-8")


def decode_cursor(raw: str | None) -> Cursor | None:
    if raw is None:
        return None
    try:
        data = json.loads(base64.urlsafe_b64decode(raw.encode("utf-8")).decode("utf-8"))
        created_at = datetime.fromisoformat(data["created_at"])
        entity_id = data["entity_id"]
        if not isinstance(entity_id, str):
            raise ValueError("entity_id must be string")
    except Exception as exc:  # noqa: BLE001
        raise ValidationError("Invalid cursor") from exc
    return Cursor(created_at=created_at, entity_id=entity_id)


@dataclass(slots=True)
class Page(Generic[T]):
    items: list[T]
    limit: int
    next_cursor: str | None
