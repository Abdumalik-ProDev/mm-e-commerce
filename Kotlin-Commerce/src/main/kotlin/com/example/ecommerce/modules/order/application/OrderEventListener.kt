package com.example.ecommerce.modules.order.application

import com.example.ecommerce.shared.events.OrderPlacedEvent
import org.slf4j.LoggerFactory
import org.springframework.context.event.EventListener
import org.springframework.stereotype.Component

@Component
class OrderEventListener {
    private val log = LoggerFactory.getLogger(javaClass)

    @EventListener
    fun handleOrderPlaced(event: OrderPlacedEvent) {
        log.info(
            "OrderPlacedEvent received: orderId={}, userId={}, totalAmount={}",
            event.orderId,
            event.userId,
            event.totalAmount,
        )
    }
}
