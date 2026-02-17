package com.ecommerce.payment.service;

public record PaymentGatewayResult(
        boolean succeeded,
        String transactionRef,
        String failureReason
) {
}
