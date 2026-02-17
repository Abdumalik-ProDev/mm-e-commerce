package com.ecommerce.common.event;

import java.time.OffsetDateTime;
import java.util.UUID;

public record PaymentSucceededEvent(
        UUID orderId,
        UUID paymentId,
        OffsetDateTime occurredAt
) implements DomainEvent {
}
