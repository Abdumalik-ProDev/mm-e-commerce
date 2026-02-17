package com.example.ecommerce.shared.events

import java.time.Instant

data class OrderPlacedEvent(
    val orderId: Long,
    val userId: Long,
    val totalAmount: String,
    override val occurredAt: Instant = Instant.now(),
) : DomainEvent
