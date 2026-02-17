package com.ecommerce.common.event;

import java.time.OffsetDateTime;

public interface DomainEvent {

    OffsetDateTime occurredAt();
}
