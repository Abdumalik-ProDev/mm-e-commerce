package com.ecommerce.user.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

public record UserUpdateRequest(
        @NotBlank @Size(min = 2, max = 120) String firstName,
        @NotBlank @Size(min = 2, max = 120) String lastName,
        boolean enabled
) {
}
