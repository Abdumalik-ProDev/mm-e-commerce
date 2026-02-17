package com.example.ecommerce.modules.auth.api

import com.example.ecommerce.modules.auth.domain.Role
import jakarta.validation.constraints.Email
import jakarta.validation.constraints.NotBlank
import jakarta.validation.constraints.NotNull
import jakarta.validation.constraints.Pattern
import jakarta.validation.constraints.Size
import java.time.Instant

data class RegisterRequest(
    @field:Email
    @field:NotBlank
    val email: String,

    @field:NotBlank
    @field:Size(min = 2, max = 120)
    val fullName: String,

    @field:NotBlank
    @field:Size(min = 8, max = 72)
    @field:Pattern(
        regexp = "^(?=.*[a-z])(?=.*[A-Z])(?=.*\\d).+$",
        message = "password must contain upper, lower, and numeric characters",
    )
    val password: String,
)

data class LoginRequest(
    @field:Email
    @field:NotBlank
    val email: String,

    @field:NotBlank
    val password: String,
)

data class RoleUpdateRequest(
    @field:NotNull
    val role: Role,
)

data class AuthResponse(
    val tokenType: String = "Bearer",
    val accessToken: String,
    val expiresAt: Instant,
    val user: UserResponse,
)

data class UserResponse(
    val id: Long,
    val email: String,
    val fullName: String,
    val role: Role,
    val createdAt: Instant,
)
