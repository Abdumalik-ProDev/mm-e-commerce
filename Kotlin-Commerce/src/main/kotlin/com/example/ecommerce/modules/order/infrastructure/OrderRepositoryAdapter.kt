package com.example.ecommerce.modules.order.infrastructure

import com.example.ecommerce.modules.order.domain.Order
import com.example.ecommerce.modules.order.domain.OrderRepository
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.springframework.stereotype.Repository

@Repository
class OrderRepositoryAdapter(
    private val jpaRepository: SpringDataOrderJpaRepository,
) : OrderRepository {

    override suspend fun save(order: Order): Order = withContext(Dispatchers.IO) {
        jpaRepository.save(order.toEntity()).toDomain()
    }

    override suspend fun findByIdAndUserId(orderId: Long, userId: Long): Order? = withContext(Dispatchers.IO) {
        jpaRepository.findByIdAndUserId(orderId, userId)?.toDomain()
    }

    override suspend fun findAllByUserId(userId: Long): List<Order> = withContext(Dispatchers.IO) {
        jpaRepository.findAllByUserIdOrderByCreatedAtDesc(userId).map { it.toDomain() }
    }

    override suspend fun findAll(): List<Order> = withContext(Dispatchers.IO) {
        jpaRepository.findAll().sortedByDescending { it.createdAt }.map { it.toDomain() }
    }
}
