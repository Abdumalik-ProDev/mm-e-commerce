package com.ecommerce.order.dto;

import com.ecommerce.order.model.OrderStatus;
import java.math.BigDecimal;
import java.time.OffsetDateTime;
import java.util.List;
import java.util.UUID;

public record OrderResponse(
        UUID id,
        UUID userId,
        OrderStatus status,
        BigDecimal subtotal,
        BigDecimal shippingFee,
        BigDecimal tax,
        BigDecimal total,
        OffsetDateTime placedAt,
        List<OrderItemResponse> items
) {
}
