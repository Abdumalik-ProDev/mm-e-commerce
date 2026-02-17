package com.example.ecommerce.shared.error

import org.springframework.http.HttpStatus

sealed class AppError(
    val code: String,
    val status: HttpStatus,
    open val details: Map<String, Any?> = emptyMap(),
) {
    data class NotFound(
        val resource: String,
        val id: Any,
    ) : AppError(
        code = "NOT_FOUND",
        status = HttpStatus.NOT_FOUND,
        details = mapOf("resource" to resource, "id" to id),
    )

    data class Conflict(
        val reason: String,
    ) : AppError(
        code = "CONFLICT",
        status = HttpStatus.CONFLICT,
        details = mapOf("reason" to reason),
    )

    data class Validation(
        val fields: Map<String, String>,
    ) : AppError(
        code = "VALIDATION_ERROR",
        status = HttpStatus.BAD_REQUEST,
        details = mapOf("fields" to fields),
    )

    data object Unauthorized : AppError(
        code = "UNAUTHORIZED",
        status = HttpStatus.UNAUTHORIZED,
    )

    data object Forbidden : AppError(
        code = "FORBIDDEN",
        status = HttpStatus.FORBIDDEN,
    )
}
