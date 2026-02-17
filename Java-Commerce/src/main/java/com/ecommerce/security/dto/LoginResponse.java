package com.ecommerce.security.dto;

import java.time.OffsetDateTime;
import java.util.Set;
import java.util.UUID;

public record LoginResponse(
        String accessToken,
        String tokenType,
        OffsetDateTime expiresAt,
        UUID userId,
        String email,
        Set<String> roles
) {
}
