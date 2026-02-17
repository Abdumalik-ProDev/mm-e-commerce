package com.ecommerce.order.service;

import com.ecommerce.cart.model.Cart;
import com.ecommerce.cart.model.CartItem;
import com.ecommerce.cart.service.CartService;
import com.ecommerce.common.event.DomainEventPublisher;
import com.ecommerce.common.event.OrderCancelledEvent;
import com.ecommerce.common.event.OrderLineReservation;
import com.ecommerce.common.event.OrderPlacedEvent;
import com.ecommerce.inventory.service.InventoryService;
import com.ecommerce.order.dto.OrderResponse;
import com.ecommerce.order.dto.OrderStatusUpdateRequest;
import com.ecommerce.order.dto.PlaceOrderRequest;
import com.ecommerce.order.exception.InvalidOrderStateException;
import com.ecommerce.order.exception.OrderNotFoundException;
import com.ecommerce.order.mapper.OrderMapper;
import com.ecommerce.order.model.Order;
import com.ecommerce.order.model.OrderItem;
import com.ecommerce.order.model.OrderStatus;
import com.ecommerce.order.repository.OrderRepository;
import com.ecommerce.product.model.Product;
import com.ecommerce.product.service.ProductService;
import java.math.BigDecimal;
import java.time.OffsetDateTime;
import java.util.List;
import java.util.UUID;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.security.access.AccessDeniedException;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
public class OrderServiceImpl implements OrderService {

    private static final Logger LOGGER = LoggerFactory.getLogger(OrderServiceImpl.class);

    private final OrderRepository orderRepository;
    private final CartService cartService;
    private final ProductService productService;
    private final OrderMapper orderMapper;
    private final DomainEventPublisher domainEventPublisher;
    private final InventoryService inventoryService;

    public OrderServiceImpl(
            OrderRepository orderRepository,
            CartService cartService,
            ProductService productService,
            OrderMapper orderMapper,
            DomainEventPublisher domainEventPublisher,
            InventoryService inventoryService
    ) {
        this.orderRepository = orderRepository;
        this.cartService = cartService;
        this.productService = productService;
        this.orderMapper = orderMapper;
        this.domainEventPublisher = domainEventPublisher;
        this.inventoryService = inventoryService;
    }

    @Override
    @Transactional
    public OrderResponse placeOrder(UUID userId, PlaceOrderRequest request) {
        Cart cart = cartService.findEntityByUserId(userId);
        if (cart.getItems().isEmpty()) {
            throw new InvalidOrderStateException("Cannot place order with empty cart");
        }

        Order order = new Order();
        order.setUserId(userId);
        order.setStatus(OrderStatus.PENDING_PAYMENT);
        order.setShippingFee(request.shippingFee());
        order.setTax(request.tax());
        order.setPlacedAt(OffsetDateTime.now());

        BigDecimal subtotal = BigDecimal.ZERO;

        for (CartItem cartItem : cart.getItems()) {
            Product product = productService.findEntityById(cartItem.getProductId());
            OrderItem orderItem = new OrderItem();
            orderItem.setOrder(order);
            orderItem.setProductId(product.getId());
            orderItem.setSkuSnapshot(product.getSku());
            orderItem.setNameSnapshot(product.getName());
            orderItem.setUnitPrice(cartItem.getUnitPriceSnapshot());
            orderItem.setQuantity(cartItem.getQuantity());
            orderItem.setLineTotal(cartItem.getUnitPriceSnapshot().multiply(BigDecimal.valueOf(cartItem.getQuantity())));
            subtotal = subtotal.add(orderItem.getLineTotal());
            order.getItems().add(orderItem);
        }

        order.setSubtotal(subtotal);
        order.setTotal(subtotal.add(request.shippingFee()).add(request.tax()));

        Order saved = orderRepository.save(order);

        List<OrderLineReservation> lines = saved.getItems().stream()
                .map(item -> new OrderLineReservation(item.getProductId(), item.getQuantity()))
                .toList();

        domainEventPublisher.publish(new OrderPlacedEvent(saved.getId(), saved.getUserId(), lines, OffsetDateTime.now()));
        cartService.clear(userId);

        LOGGER.info("Placed order id={} userId={} total={}", saved.getId(), userId, saved.getTotal());
        return orderMapper.toResponse(saved);
    }

    @Override
    @Transactional(readOnly = true)
    public OrderResponse getById(UUID orderId, UUID actorId, boolean elevated) {
        Order order = findEntityById(orderId);
        if (!elevated && !order.getUserId().equals(actorId)) {
            throw new AccessDeniedException("Cannot read another user's order");
        }
        return orderMapper.toResponse(order);
    }

    @Override
    @Transactional(readOnly = true)
    public Page<OrderResponse> listMyOrders(UUID userId, Pageable pageable) {
        return orderRepository.findByUserId(userId, pageable).map(orderMapper::toResponse);
    }

    @Override
    @Transactional
    public OrderResponse updateStatus(UUID orderId, OrderStatusUpdateRequest request) {
        Order order = findEntityById(orderId);
        if (order.getStatus() == OrderStatus.CANCELLED || order.getStatus() == OrderStatus.CONFIRMED) {
            throw new InvalidOrderStateException("Order is in terminal state and cannot be updated");
        }
        order.setStatus(request.status());
        return orderMapper.toResponse(orderRepository.save(order));
    }

    @Override
    @Transactional
    public void markPaid(UUID orderId) {
        Order order = findEntityById(orderId);
        if (order.getStatus() != OrderStatus.PENDING_PAYMENT) {
            throw new InvalidOrderStateException("Only pending orders can be confirmed");
        }
        inventoryService.commitReservation(orderId);
        order.setStatus(OrderStatus.CONFIRMED);
        orderRepository.save(order);
    }

    @Override
    @Transactional
    public void cancelOrder(UUID orderId, String reason) {
        Order order = findEntityById(orderId);
        if (order.getStatus() == OrderStatus.CANCELLED) {
            return;
        }
        order.setStatus(OrderStatus.CANCELLED);
        orderRepository.save(order);
        domainEventPublisher.publish(new OrderCancelledEvent(orderId, reason, OffsetDateTime.now()));
    }

    @Override
    @Transactional(readOnly = true)
    public Order findEntityById(UUID orderId) {
        return orderRepository.findById(orderId)
                .orElseThrow(() -> new OrderNotFoundException("Order not found: " + orderId));
    }
}
