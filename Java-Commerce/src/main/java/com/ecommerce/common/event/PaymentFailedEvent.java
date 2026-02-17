package com.ecommerce.common.event;

import java.time.OffsetDateTime;
import java.util.UUID;

public record PaymentFailedEvent(
        UUID orderId,
        UUID paymentId,
        String reason,
        OffsetDateTime occurredAt
) implements DomainEvent {
}
