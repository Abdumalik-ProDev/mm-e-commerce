package com.example.ecommerce.shared.security

import org.springframework.boot.context.properties.ConfigurationProperties

@ConfigurationProperties(prefix = "security.jwt")
data class JwtProperties(
    var secret: String = "",
    var issuer: String = "kotlin-commerce",
    var expirationMinutes: Long = 60,
)
