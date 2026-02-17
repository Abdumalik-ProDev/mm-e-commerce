package com.ecommerce.payment.dto;

import com.ecommerce.payment.model.PaymentStatus;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;

public record PaymentCallbackRequest(
        @NotBlank String transactionRef,
        @NotNull PaymentStatus status,
        String reason
) {
}
