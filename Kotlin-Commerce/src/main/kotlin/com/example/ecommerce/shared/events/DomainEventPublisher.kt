package com.example.ecommerce.shared.events

interface DomainEventPublisher {
    fun publish(event: DomainEvent)
}
