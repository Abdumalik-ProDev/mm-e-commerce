package com.ecommerce.payment.service;

import com.ecommerce.payment.model.PaymentMethod;
import java.math.BigDecimal;
import java.util.UUID;
import org.springframework.stereotype.Component;

@Component
public class MockPaymentGatewayAdapter implements PaymentGateway {

    @Override
    public PaymentGatewayResult charge(UUID orderId, BigDecimal amount, PaymentMethod method, String idempotencyKey) {
        if (idempotencyKey.toLowerCase().contains("fail")) {
            return new PaymentGatewayResult(false, "MOCK-" + orderId, "Mocked gateway rejection");
        }
        return new PaymentGatewayResult(true, "MOCK-" + UUID.randomUUID(), null);
    }
}
