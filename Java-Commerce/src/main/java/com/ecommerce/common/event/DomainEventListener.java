package com.ecommerce.common.event;

import com.ecommerce.inventory.service.InventoryService;
import com.ecommerce.order.service.OrderService;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.context.event.EventListener;
import org.springframework.retry.annotation.Backoff;
import org.springframework.retry.annotation.Retryable;
import org.springframework.scheduling.annotation.Async;
import org.springframework.stereotype.Component;

@Component
public class DomainEventListener {

    private static final Logger LOGGER = LoggerFactory.getLogger(DomainEventListener.class);

    private final InventoryService inventoryService;
    private final OrderService orderService;

    public DomainEventListener(InventoryService inventoryService, OrderService orderService) {
        this.inventoryService = inventoryService;
        this.orderService = orderService;
    }

    @Async("domainEventExecutor")
    @Retryable(maxAttempts = 3, backoff = @Backoff(delay = 200, multiplier = 2.0))
    @EventListener
    public void onOrderPlaced(OrderPlacedEvent event) {
        LOGGER.info("Processing OrderPlacedEvent for orderId={}", event.orderId());
        inventoryService.reserveForOrder(event.orderId(), event.lines());
    }

    @Async("domainEventExecutor")
    @Retryable(maxAttempts = 3, backoff = @Backoff(delay = 200, multiplier = 2.0))
    @EventListener
    public void onPaymentSucceeded(PaymentSucceededEvent event) {
        LOGGER.info("Processing PaymentSucceededEvent for orderId={}", event.orderId());
        orderService.markPaid(event.orderId());
    }

    @Async("domainEventExecutor")
    @Retryable(maxAttempts = 3, backoff = @Backoff(delay = 200, multiplier = 2.0))
    @EventListener
    public void onPaymentFailed(PaymentFailedEvent event) {
        LOGGER.info("Processing PaymentFailedEvent for orderId={}", event.orderId());
        orderService.cancelOrder(event.orderId(), event.reason());
    }

    @Async("domainEventExecutor")
    @Retryable(maxAttempts = 3, backoff = @Backoff(delay = 200, multiplier = 2.0))
    @EventListener
    public void onOrderCancelled(OrderCancelledEvent event) {
        LOGGER.info("Processing OrderCancelledEvent for orderId={}", event.orderId());
        inventoryService.releaseReservation(event.orderId());
    }
}
