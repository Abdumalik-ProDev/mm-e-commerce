package com.example.ecommerce.modules.cart.api

import jakarta.validation.constraints.Positive
import java.math.BigDecimal

data class AddCartItemRequest(
    @field:Positive
    val productId: Long,

    @field:Positive
    val quantity: Int,
)

data class CartItemResponse(
    val productId: Long,
    val name: String,
    val quantity: Int,
    val unitPrice: BigDecimal,
    val lineTotal: BigDecimal,
)

data class CartResponse(
    val items: List<CartItemResponse>,
    val total: BigDecimal,
)
