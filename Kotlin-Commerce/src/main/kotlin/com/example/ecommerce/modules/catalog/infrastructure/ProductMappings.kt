package com.example.ecommerce.modules.catalog.infrastructure

import com.example.ecommerce.modules.catalog.domain.Product

fun ProductEntity.toDomain(): Product =
    Product(
        id = id,
        name = name,
        description = description,
        price = price,
        stock = stock,
        createdAt = createdAt,
        updatedAt = updatedAt,
    )

fun Product.toEntity(): ProductEntity =
    ProductEntity(
        id = id,
        name = name,
        description = description,
        price = price,
        stock = stock,
        createdAt = createdAt,
        updatedAt = updatedAt,
    )
