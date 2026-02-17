package com.ecommerce.common.event;

import java.time.OffsetDateTime;
import java.util.UUID;

public record OrderCancelledEvent(
        UUID orderId,
        String reason,
        OffsetDateTime occurredAt
) implements DomainEvent {
}
