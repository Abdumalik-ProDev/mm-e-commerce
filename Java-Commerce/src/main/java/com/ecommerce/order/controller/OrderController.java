package com.ecommerce.order.controller;

import com.ecommerce.order.dto.OrderResponse;
import com.ecommerce.order.dto.OrderStatusUpdateRequest;
import com.ecommerce.order.dto.PlaceOrderRequest;
import com.ecommerce.order.service.OrderService;
import com.ecommerce.security.CurrentUser;
import jakarta.validation.Valid;
import java.util.UUID;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.data.web.PageableDefault;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PatchMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/v1/orders")
public class OrderController {

    private final OrderService orderService;

    public OrderController(OrderService orderService) {
        this.orderService = orderService;
    }

    @PostMapping
    public OrderResponse placeOrder(
            @AuthenticationPrincipal CurrentUser currentUser,
            @Valid @RequestBody PlaceOrderRequest request
    ) {
        return orderService.placeOrder(currentUser.userId(), request);
    }

    @GetMapping("/{id}")
    public OrderResponse getById(@PathVariable UUID id, @AuthenticationPrincipal CurrentUser currentUser) {
        boolean elevated = currentUser.roles().contains("ROLE_ADMIN") || currentUser.roles().contains("ROLE_STAFF");
        return orderService.getById(id, currentUser.userId(), elevated);
    }

    @GetMapping("/me")
    public Page<OrderResponse> listMyOrders(
            @AuthenticationPrincipal CurrentUser currentUser,
            @PageableDefault(size = 20) Pageable pageable
    ) {
        return orderService.listMyOrders(currentUser.userId(), pageable);
    }

    @PatchMapping("/{id}/status")
    @PreAuthorize("hasAnyRole('ADMIN','STAFF')")
    public OrderResponse updateStatus(@PathVariable UUID id, @Valid @RequestBody OrderStatusUpdateRequest request) {
        return orderService.updateStatus(id, request);
    }
}
