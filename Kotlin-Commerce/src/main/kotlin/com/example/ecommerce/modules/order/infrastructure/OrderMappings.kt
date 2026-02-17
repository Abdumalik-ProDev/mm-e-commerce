package com.example.ecommerce.modules.order.infrastructure

import com.example.ecommerce.modules.order.domain.Order
import com.example.ecommerce.modules.order.domain.OrderItem

fun OrderEntity.toDomain(): Order =
    Order(
        id = id,
        userId = userId,
        status = status,
        totalAmount = totalAmount,
        items = items.map {
            OrderItem(
                id = it.id,
                productId = it.productId,
                quantity = it.quantity,
                unitPrice = it.unitPrice,
            )
        },
        createdAt = createdAt,
    )

fun Order.toEntity(): OrderEntity {
    val entity = OrderEntity(
        id = id,
        userId = userId,
        status = status,
        totalAmount = totalAmount,
        createdAt = createdAt,
    )

    entity.items = items.map {
        OrderItemEntity(
            id = it.id,
            productId = it.productId,
            quantity = it.quantity,
            unitPrice = it.unitPrice,
            order = entity,
        )
    }.toMutableList()

    return entity
}
