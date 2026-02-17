package com.example.ecommerce.modules.auth.application

import com.example.ecommerce.modules.auth.api.AuthResponse
import com.example.ecommerce.modules.auth.api.LoginRequest
import com.example.ecommerce.modules.auth.api.RegisterRequest
import com.example.ecommerce.modules.auth.api.RoleUpdateRequest
import com.example.ecommerce.modules.auth.api.UserResponse
import com.example.ecommerce.modules.auth.domain.Role
import com.example.ecommerce.modules.auth.domain.User
import com.example.ecommerce.modules.auth.domain.UserRepository
import com.example.ecommerce.shared.error.AppError
import com.example.ecommerce.shared.error.AppException
import com.example.ecommerce.shared.security.AuthPrincipal
import com.example.ecommerce.shared.security.JwtProperties
import com.example.ecommerce.shared.security.JwtService
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.springframework.security.crypto.password.PasswordEncoder
import org.springframework.stereotype.Service
import org.springframework.transaction.annotation.Transactional
import java.time.Instant
import java.time.temporal.ChronoUnit

@Service
@Transactional(readOnly = true)
class AuthService(
    private val userRepository: UserRepository,
    private val passwordEncoder: PasswordEncoder,
    private val jwtService: JwtService,
    private val jwtProperties: JwtProperties,
) {

    @Transactional
    suspend fun register(request: RegisterRequest): AuthResponse {
        if (userRepository.existsByEmail(request.email)) {
            throw AppException(AppError.Conflict("Email already registered"))
        }

        val user = userRepository.save(
            User(
                email = request.email,
                fullName = request.fullName,
                passwordHash = passwordEncoder.encode(request.password),
                role = Role.CUSTOMER,
            ),
        )

        return toAuthResponse(user)
    }

    @Transactional(readOnly = true)
    suspend fun login(request: LoginRequest): AuthResponse {
        val user = userRepository.findByEmail(request.email)
            ?: throw AppException(AppError.Unauthorized)

        if (!passwordEncoder.matches(request.password, user.passwordHash)) {
            throw AppException(AppError.Unauthorized)
        }

        return toAuthResponse(user)
    }

    @Transactional
    suspend fun updateRole(userId: Long, request: RoleUpdateRequest): UserResponse {
        val user = userRepository.findById(userId)
            ?: throw AppException(AppError.NotFound("User", userId))

        val updated = userRepository.save(user.copy(role = request.role))
        return updated.toResponse()
    }

    private suspend fun toAuthResponse(user: User): AuthResponse {
        val principal = AuthPrincipal(
            userId = user.id ?: throw AppException(AppError.Conflict("User id not generated")),
            email = user.email,
            role = user.role,
        )
        val token = withContext(Dispatchers.Default) { jwtService.generateToken(principal) }
        val expiresAt = Instant.now().plus(jwtProperties.expirationMinutes, ChronoUnit.MINUTES)

        return AuthResponse(
            accessToken = token,
            expiresAt = expiresAt,
            user = user.toResponse(),
        )
    }

    private fun User.toResponse(): UserResponse = UserResponse(
        id = id ?: -1,
        email = email,
        fullName = fullName,
        role = role,
        createdAt = createdAt,
    )
}
