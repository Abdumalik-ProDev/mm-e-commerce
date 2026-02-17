package com.ecommerce.payment.service;

import com.ecommerce.payment.dto.PaymentCallbackRequest;
import com.ecommerce.payment.dto.PaymentRequest;
import com.ecommerce.payment.dto.PaymentResponse;
import java.util.UUID;

public interface PaymentService {

    PaymentResponse process(UUID userId, PaymentRequest request);

    PaymentResponse getByOrder(UUID userId, UUID orderId, boolean elevated);

    PaymentResponse callback(PaymentCallbackRequest request);
}
