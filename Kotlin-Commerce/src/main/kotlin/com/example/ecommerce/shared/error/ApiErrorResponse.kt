package com.example.ecommerce.shared.error

import java.time.Instant

data class ApiErrorResponse(
    val code: String,
    val message: String,
    val details: Map<String, Any?>,
    val timestamp: Instant = Instant.now(),
)
