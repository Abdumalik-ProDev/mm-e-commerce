package com.example.ecommerce.shared.security

import com.example.ecommerce.modules.auth.domain.Role

data class AuthPrincipal(
    val userId: Long,
    val email: String,
    val role: Role,
)
