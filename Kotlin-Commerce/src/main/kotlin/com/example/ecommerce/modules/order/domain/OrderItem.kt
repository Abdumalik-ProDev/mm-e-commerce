package com.example.ecommerce.modules.order.domain

import java.math.BigDecimal

data class OrderItem(
    val id: Long? = null,
    val productId: Long,
    val quantity: Int,
    val unitPrice: BigDecimal,
)
