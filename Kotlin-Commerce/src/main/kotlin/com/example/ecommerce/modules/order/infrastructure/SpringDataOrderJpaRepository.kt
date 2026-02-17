package com.example.ecommerce.modules.order.infrastructure

import org.springframework.data.jpa.repository.JpaRepository

interface SpringDataOrderJpaRepository : JpaRepository<OrderEntity, Long> {
    fun findByIdAndUserId(id: Long, userId: Long): OrderEntity?
    fun findAllByUserIdOrderByCreatedAtDesc(userId: Long): List<OrderEntity>
}
