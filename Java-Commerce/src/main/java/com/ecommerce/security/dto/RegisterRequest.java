package com.ecommerce.security.dto;

import jakarta.validation.constraints.Email;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;

public record RegisterRequest(
        @Email @NotBlank String email,
        @NotBlank @Pattern(regexp = "^(?=.*[A-Z])(?=.*[a-z])(?=.*\\d).{8,64}$", message = "Password must contain upper, lower, digit and be 8-64 chars") String password,
        @NotBlank @Size(min = 2, max = 120) String firstName,
        @NotBlank @Size(min = 2, max = 120) String lastName
) {
}
