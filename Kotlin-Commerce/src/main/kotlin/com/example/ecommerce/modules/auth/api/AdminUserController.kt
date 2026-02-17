package com.example.ecommerce.modules.auth.api

import com.example.ecommerce.modules.auth.application.AuthService
import jakarta.validation.Valid
import jakarta.validation.constraints.Positive
import org.springframework.security.access.prepost.PreAuthorize
import org.springframework.validation.annotation.Validated
import org.springframework.web.bind.annotation.PathVariable
import org.springframework.web.bind.annotation.PatchMapping
import org.springframework.web.bind.annotation.RequestBody
import org.springframework.web.bind.annotation.RequestMapping
import org.springframework.web.bind.annotation.RestController

@RestController
@RequestMapping("/api/v1/admin/users")
@Validated
class AdminUserController(
    private val authService: AuthService,
) {

    @PatchMapping("/{userId}/role")
    @PreAuthorize("hasRole('ADMIN')")
    suspend fun updateRole(
        @PathVariable @Positive userId: Long,
        @Valid @RequestBody request: RoleUpdateRequest,
    ): UserResponse = authService.updateRole(userId, request)
}
