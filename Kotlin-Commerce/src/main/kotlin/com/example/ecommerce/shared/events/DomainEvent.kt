package com.example.ecommerce.shared.events

import java.time.Instant

interface DomainEvent {
    val occurredAt: Instant
}
