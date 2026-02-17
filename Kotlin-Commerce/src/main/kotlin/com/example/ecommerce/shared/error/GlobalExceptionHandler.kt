package com.example.ecommerce.shared.error

import org.springframework.http.HttpStatus
import org.springframework.http.ResponseEntity
import org.springframework.web.bind.MethodArgumentNotValidException
import org.springframework.web.bind.annotation.ExceptionHandler
import org.springframework.web.bind.annotation.RestControllerAdvice

@RestControllerAdvice
class GlobalExceptionHandler {

    @ExceptionHandler(AppException::class)
    fun handleAppException(ex: AppException): ResponseEntity<ApiErrorResponse> {
        val error = ex.error
        return ResponseEntity.status(error.status).body(
            ApiErrorResponse(
                code = error.code,
                message = error.code.replace('_', ' '),
                details = error.details,
            ),
        )
    }

    @ExceptionHandler(MethodArgumentNotValidException::class)
    fun handleValidation(ex: MethodArgumentNotValidException): ResponseEntity<ApiErrorResponse> {
        val fields = ex.bindingResult.fieldErrors.associate { it.field to (it.defaultMessage ?: "invalid") }
        val error = AppError.Validation(fields)
        return ResponseEntity.status(error.status).body(
            ApiErrorResponse(
                code = error.code,
                message = "Validation failed",
                details = error.details,
            ),
        )
    }

    @ExceptionHandler(Exception::class)
    fun handleUnexpected(ex: Exception): ResponseEntity<ApiErrorResponse> {
        return ResponseEntity.status(HttpStatus.INTERNAL_SERVER_ERROR).body(
            ApiErrorResponse(
                code = "INTERNAL_ERROR",
                message = "Unexpected error",
                details = mapOf("cause" to (ex.message ?: "unknown")),
            ),
        )
    }
}
