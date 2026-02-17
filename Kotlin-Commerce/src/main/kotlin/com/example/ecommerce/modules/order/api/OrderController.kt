package com.example.ecommerce.modules.order.api

import com.example.ecommerce.modules.order.application.OrderService
import com.example.ecommerce.shared.security.CurrentUserProvider
import jakarta.validation.Valid
import jakarta.validation.constraints.Positive
import org.springframework.http.HttpStatus
import org.springframework.security.access.prepost.PreAuthorize
import org.springframework.validation.annotation.Validated
import org.springframework.web.bind.annotation.GetMapping
import org.springframework.web.bind.annotation.PathVariable
import org.springframework.web.bind.annotation.PostMapping
import org.springframework.web.bind.annotation.RequestBody
import org.springframework.web.bind.annotation.RequestMapping
import org.springframework.web.bind.annotation.ResponseStatus
import org.springframework.web.bind.annotation.RestController

@RestController
@RequestMapping("/api/v1/orders")
@Validated
class OrderController(
    private val orderService: OrderService,
    private val currentUserProvider: CurrentUserProvider,
) {

    @PostMapping
    @ResponseStatus(HttpStatus.CREATED)
    @PreAuthorize("hasRole('CUSTOMER')")
    suspend fun placeOrder(@Valid @RequestBody request: PlaceOrderRequest): OrderResponse =
        orderService.placeOrder(currentUserProvider.require().userId, request)

    @GetMapping
    @PreAuthorize("hasRole('CUSTOMER')")
    suspend fun getMyOrders(): List<OrderResponse> =
        orderService.getMyOrders(currentUserProvider.require().userId)

    @GetMapping("/{orderId}")
    @PreAuthorize("hasRole('CUSTOMER')")
    suspend fun getMyOrder(@PathVariable @Positive orderId: Long): OrderResponse =
        orderService.getOrder(orderId, currentUserProvider.require().userId)

    @GetMapping("/admin/all")
    @PreAuthorize("hasRole('ADMIN')")
    suspend fun getAllOrders(): List<OrderResponse> = orderService.getAllOrders()
}
