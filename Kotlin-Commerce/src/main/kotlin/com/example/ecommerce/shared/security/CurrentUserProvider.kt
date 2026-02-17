package com.example.ecommerce.shared.security

import com.example.ecommerce.shared.error.AppError
import com.example.ecommerce.shared.error.AppException
import org.springframework.security.core.context.SecurityContextHolder
import org.springframework.stereotype.Component

@Component
class CurrentUserProvider {

    fun require(): AuthPrincipal {
        val principal = SecurityContextHolder.getContext().authentication?.principal as? AuthPrincipal
        return principal ?: throw AppException(AppError.Unauthorized)
    }
}
