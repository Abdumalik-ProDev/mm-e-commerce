package com.ecommerce.common.event;

import java.time.OffsetDateTime;
import java.util.List;
import java.util.UUID;

public record OrderPlacedEvent(
        UUID orderId,
        UUID userId,
        List<OrderLineReservation> lines,
        OffsetDateTime occurredAt
) implements DomainEvent {
}
