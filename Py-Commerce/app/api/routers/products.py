from __future__ import annotations

from typing import Annotated
from uuid import UUID

from fastapi import APIRouter, Depends, status

from app.api.deps import get_product_service, require_permissions
from app.api.schemas.products import (
    CreateProductRequest,
    ProductListResponse,
    ProductResponse,
    UpdateProductRequest,
)
from app.application.product.service import ProductService
from app.core.pagination import decode_cursor

router = APIRouter(prefix="/products", tags=["products"])


@router.get("", response_model=ProductListResponse)
async def list_products(
    service: Annotated[ProductService, Depends(get_product_service)],
    limit: int = 20,
    cursor: str | None = None,
) -> ProductListResponse:
    page = await service.list_products(limit=limit, cursor=decode_cursor(cursor))
    return ProductListResponse(
        items=[ProductResponse.model_validate(product) for product in page.items],
        next_cursor=page.next_cursor,
        limit=page.limit,
    )


@router.get("/{product_id}", response_model=ProductResponse)
async def get_product(product_id: UUID, service: Annotated[ProductService, Depends(get_product_service)]) -> ProductResponse:
    product = await service.get_product(product_id)
    return ProductResponse.model_validate(product)


@router.post(
    "",
    response_model=ProductResponse,
    status_code=status.HTTP_201_CREATED,
    dependencies=[Depends(require_permissions("products:write"))],
)
async def create_product(
    payload: CreateProductRequest,
    service: Annotated[ProductService, Depends(get_product_service)],
) -> ProductResponse:
    product = await service.create_product(
        sku=payload.sku,
        name=payload.name,
        description=payload.description,
        price=str(payload.price),
        currency=payload.currency,
    )
    return ProductResponse.model_validate(product)


@router.patch("/{product_id}", response_model=ProductResponse, dependencies=[Depends(require_permissions("products:write"))])
async def update_product(
    product_id: UUID,
    payload: UpdateProductRequest,
    service: Annotated[ProductService, Depends(get_product_service)],
) -> ProductResponse:
    updates = payload.model_dump(exclude_none=True)
    if "price" in updates:
        updates["price"] = str(updates["price"])
    product = await service.update_product(product_id, **updates)
    return ProductResponse.model_validate(product)


@router.delete("/{product_id}", status_code=status.HTTP_204_NO_CONTENT, dependencies=[Depends(require_permissions("products:write"))])
async def delete_product(product_id: UUID, service: Annotated[ProductService, Depends(get_product_service)]) -> None:
    await service.delete_product(product_id)
