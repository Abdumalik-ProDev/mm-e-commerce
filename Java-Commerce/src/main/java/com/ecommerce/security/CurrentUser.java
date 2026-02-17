package com.ecommerce.security;

import java.util.Set;
import java.util.UUID;

public record CurrentUser(
        UUID userId,
        String email,
        Set<String> roles
) {
}
