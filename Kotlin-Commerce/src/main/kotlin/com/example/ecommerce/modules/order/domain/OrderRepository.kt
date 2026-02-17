package com.example.ecommerce.modules.order.domain

interface OrderRepository {
    suspend fun save(order: Order): Order
    suspend fun findByIdAndUserId(orderId: Long, userId: Long): Order?
    suspend fun findAllByUserId(userId: Long): List<Order>
    suspend fun findAll(): List<Order>
}
