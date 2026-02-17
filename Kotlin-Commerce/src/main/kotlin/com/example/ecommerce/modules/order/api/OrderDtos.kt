package com.example.ecommerce.modules.order.api

import com.example.ecommerce.modules.order.domain.OrderStatus
import jakarta.validation.Valid
import jakarta.validation.constraints.NotEmpty
import jakarta.validation.constraints.Positive
import java.math.BigDecimal
import java.time.Instant

data class PlaceOrderRequest(
    @field:Valid
    @field:NotEmpty
    val items: List<PlaceOrderItemRequest>,
)

data class PlaceOrderItemRequest(
    @field:Positive
    val productId: Long,

    @field:Positive
    val quantity: Int,
)

data class OrderItemResponse(
    val productId: Long,
    val quantity: Int,
    val unitPrice: BigDecimal,
)

data class OrderResponse(
    val id: Long,
    val userId: Long,
    val status: OrderStatus,
    val totalAmount: BigDecimal,
    val items: List<OrderItemResponse>,
    val createdAt: Instant,
)
