package com.example.ecommerce.modules.auth.infrastructure

import org.springframework.data.jpa.repository.JpaRepository

interface SpringDataUserJpaRepository : JpaRepository<UserEntity, Long> {
    fun findByEmail(email: String): UserEntity?
    fun existsByEmail(email: String): Boolean
}
