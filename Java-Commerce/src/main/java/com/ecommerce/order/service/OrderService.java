package com.ecommerce.order.service;

import com.ecommerce.order.dto.OrderResponse;
import com.ecommerce.order.dto.OrderStatusUpdateRequest;
import com.ecommerce.order.dto.PlaceOrderRequest;
import com.ecommerce.order.model.Order;
import java.util.UUID;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;

public interface OrderService {

    OrderResponse placeOrder(UUID userId, PlaceOrderRequest request);

    OrderResponse getById(UUID orderId, UUID actorId, boolean elevated);

    Page<OrderResponse> listMyOrders(UUID userId, Pageable pageable);

    OrderResponse updateStatus(UUID orderId, OrderStatusUpdateRequest request);

    void markPaid(UUID orderId);

    void cancelOrder(UUID orderId, String reason);

    Order findEntityById(UUID orderId);
}
