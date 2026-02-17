package com.example.ecommerce.modules.auth.application

import com.example.ecommerce.modules.auth.api.LoginRequest
import com.example.ecommerce.modules.auth.api.RegisterRequest
import com.example.ecommerce.modules.auth.domain.Role
import com.example.ecommerce.modules.auth.domain.User
import com.example.ecommerce.modules.auth.domain.UserRepository
import com.example.ecommerce.shared.error.AppException
import com.example.ecommerce.shared.security.JwtProperties
import com.example.ecommerce.shared.security.JwtService
import io.mockk.coEvery
import io.mockk.every
import io.mockk.mockk
import kotlinx.coroutines.test.runTest
import org.junit.jupiter.api.Assertions.assertEquals
import org.junit.jupiter.api.Test
import org.springframework.security.crypto.password.PasswordEncoder
import java.time.Instant

class AuthServiceTest {

    private val userRepository = mockk<UserRepository>()
    private val passwordEncoder = mockk<PasswordEncoder>()
    private val jwtService = mockk<JwtService>()
    private val jwtProperties = JwtProperties(
        secret = "MDEyMzQ1Njc4OUFCQ0RFRjAxMjM0NTY3ODlBQkNERUY=",
        issuer = "test",
        expirationMinutes = 60,
    )

    private val authService = AuthService(
        userRepository = userRepository,
        passwordEncoder = passwordEncoder,
        jwtService = jwtService,
        jwtProperties = jwtProperties,
    )

    @Test
    fun `register should create customer and return auth response`() = runTest {
        val now = Instant.now()
        val request = RegisterRequest(
            email = "jane@shop.com",
            fullName = "Jane Doe",
            password = "VerySecret1",
        )

        coEvery { userRepository.existsByEmail(request.email) } returns false
        every { passwordEncoder.encode(request.password) } returns "hashed"
        coEvery {
            userRepository.save(
                match {
                    it.email == request.email &&
                        it.fullName == request.fullName &&
                        it.passwordHash == "hashed" &&
                        it.role == Role.CUSTOMER
                },
            )
        } returns User(
            id = 1L,
            email = request.email,
            fullName = request.fullName,
            passwordHash = "hashed",
            role = Role.CUSTOMER,
            createdAt = now,
        )
        every { jwtService.generateToken(any()) } returns "jwt-token"

        val result = authService.register(request)

        assertEquals("jwt-token", result.accessToken)
        assertEquals(Role.CUSTOMER, result.user.role)
        assertEquals("jane@shop.com", result.user.email)
    }

    @Test
    fun `login should fail for invalid password`() = runTest {
        val request = LoginRequest(email = "user@shop.com", password = "wrong")

        coEvery { userRepository.findByEmail(request.email) } returns User(
            id = 1L,
            email = request.email,
            fullName = "User",
            passwordHash = "stored-hash",
            role = Role.CUSTOMER,
        )
        every { passwordEncoder.matches(request.password, "stored-hash") } returns false

        try {
            authService.login(request)
            throw AssertionError("Expected AppException to be thrown")
        } catch (exception: AppException) {
            assertEquals("UNAUTHORIZED", exception.error.code)
        }
    }
}
