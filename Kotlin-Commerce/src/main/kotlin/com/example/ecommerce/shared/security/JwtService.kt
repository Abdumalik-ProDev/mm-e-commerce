package com.example.ecommerce.shared.security

import com.example.ecommerce.modules.auth.domain.Role
import io.jsonwebtoken.Jwts
import io.jsonwebtoken.io.Decoders
import io.jsonwebtoken.security.Keys
import org.springframework.stereotype.Component
import java.time.Instant
import java.time.temporal.ChronoUnit
import java.util.Date
import javax.crypto.SecretKey

@Component
class JwtService(
    private val jwtProperties: JwtProperties,
) {

    private val signingKey: SecretKey by lazy {
        Keys.hmacShaKeyFor(Decoders.BASE64.decode(jwtProperties.secret))
    }

    fun generateToken(principal: AuthPrincipal): String {
        val issuedAt = Instant.now()
        val expiresAt = issuedAt.plus(jwtProperties.expirationMinutes, ChronoUnit.MINUTES)

        return Jwts.builder()
            .subject(principal.userId.toString())
            .issuer(jwtProperties.issuer)
            .issuedAt(Date.from(issuedAt))
            .expiration(Date.from(expiresAt))
            .claim("email", principal.email)
            .claim("role", principal.role.name)
            .signWith(signingKey)
            .compact()
    }

    fun parseToken(token: String): AuthPrincipal? = runCatching {
        val claims = Jwts.parser()
            .verifyWith(signingKey)
            .build()
            .parseSignedClaims(token)
            .payload

        AuthPrincipal(
            userId = claims.subject.toLong(),
            email = claims["email", String::class.java],
            role = Role.valueOf(claims["role", String::class.java]),
        )
    }.getOrNull()
}
