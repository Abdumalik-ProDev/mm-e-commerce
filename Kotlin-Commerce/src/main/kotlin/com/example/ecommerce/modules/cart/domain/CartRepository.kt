package com.example.ecommerce.modules.cart.domain

interface CartRepository {
    suspend fun getItems(userId: Long): List<CartItem>
    suspend fun upsertItem(userId: Long, item: CartItem)
    suspend fun removeItem(userId: Long, productId: Long)
    suspend fun clear(userId: Long)
}
