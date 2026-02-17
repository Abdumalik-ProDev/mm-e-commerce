package com.example.ecommerce.modules.order.domain

import java.math.BigDecimal
import java.time.Instant

data class Order(
    val id: Long? = null,
    val userId: Long,
    val status: OrderStatus,
    val totalAmount: BigDecimal,
    val items: List<OrderItem>,
    val createdAt: Instant = Instant.now(),
)
