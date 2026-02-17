package com.example.ecommerce.modules.order.application

import com.example.ecommerce.modules.cart.domain.CartRepository
import com.example.ecommerce.modules.catalog.domain.ProductRepository
import com.example.ecommerce.modules.order.api.OrderItemResponse
import com.example.ecommerce.modules.order.api.OrderResponse
import com.example.ecommerce.modules.order.api.PlaceOrderRequest
import com.example.ecommerce.modules.order.domain.Order
import com.example.ecommerce.modules.order.domain.OrderItem
import com.example.ecommerce.modules.order.domain.OrderRepository
import com.example.ecommerce.modules.order.domain.OrderStatus
import com.example.ecommerce.shared.error.AppError
import com.example.ecommerce.shared.error.AppException
import com.example.ecommerce.shared.events.DomainEventPublisher
import com.example.ecommerce.shared.events.OrderPlacedEvent
import org.springframework.stereotype.Service
import org.springframework.transaction.annotation.Transactional
import java.math.BigDecimal

@Service
@Transactional(readOnly = true)
class OrderService(
    private val orderRepository: OrderRepository,
    private val productRepository: ProductRepository,
    private val cartRepository: CartRepository,
    private val domainEventPublisher: DomainEventPublisher,
) {

    @Transactional
    suspend fun placeOrder(userId: Long, request: PlaceOrderRequest): OrderResponse {
        val requestedItems = request.items.groupBy { it.productId }
            .map { (productId, entries) -> productId to entries.sumOf { it.quantity } }

        val orderItems = requestedItems.map { (productId, quantity) ->
            val product = productRepository.findById(productId)
                ?: throw AppException(AppError.NotFound("Product", productId))

            if (quantity > product.stock) {
                throw AppException(AppError.Conflict("Insufficient stock for product $productId"))
            }

            productRepository.save(product.copy(stock = product.stock - quantity))

            OrderItem(
                productId = productId,
                quantity = quantity,
                unitPrice = product.price,
            )
        }

        val total = orderItems.fold(BigDecimal.ZERO) { acc, item ->
            acc + item.unitPrice.multiply(item.quantity.toBigDecimal())
        }

        val saved = orderRepository.save(
            Order(
                userId = userId,
                status = OrderStatus.PLACED,
                totalAmount = total,
                items = orderItems,
            ),
        )

        cartRepository.clear(userId)

        val orderId = saved.id ?: throw AppException(AppError.Conflict("Order id not generated"))
        domainEventPublisher.publish(
            OrderPlacedEvent(
                orderId = orderId,
                userId = userId,
                totalAmount = total.toPlainString(),
            ),
        )

        return saved.toResponse()
    }

    @Transactional(readOnly = true)
    suspend fun getMyOrders(userId: Long): List<OrderResponse> =
        orderRepository.findAllByUserId(userId).map { it.toResponse() }

    @Transactional(readOnly = true)
    suspend fun getOrder(orderId: Long, userId: Long): OrderResponse {
        val order = orderRepository.findByIdAndUserId(orderId, userId)
            ?: throw AppException(AppError.NotFound("Order", orderId))
        return order.toResponse()
    }

    @Transactional(readOnly = true)
    suspend fun getAllOrders(): List<OrderResponse> =
        orderRepository.findAll().map { it.toResponse() }

    private fun Order.toResponse(): OrderResponse = OrderResponse(
        id = id ?: -1,
        userId = userId,
        status = status,
        totalAmount = totalAmount,
        items = items.map {
            OrderItemResponse(
                productId = it.productId,
                quantity = it.quantity,
                unitPrice = it.unitPrice,
            )
        },
        createdAt = createdAt,
    )
}
