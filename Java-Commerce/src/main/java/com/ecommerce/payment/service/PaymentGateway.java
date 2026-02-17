package com.ecommerce.payment.service;

import com.ecommerce.payment.model.PaymentMethod;
import java.math.BigDecimal;
import java.util.UUID;

public interface PaymentGateway {

    PaymentGatewayResult charge(UUID orderId, BigDecimal amount, PaymentMethod method, String idempotencyKey);
}
