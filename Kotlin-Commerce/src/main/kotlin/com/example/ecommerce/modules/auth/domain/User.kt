package com.example.ecommerce.modules.auth.domain

import java.time.Instant

data class User(
    val id: Long? = null,
    val email: String,
    val fullName: String,
    val passwordHash: String,
    val role: Role,
    val createdAt: Instant = Instant.now(),
)
