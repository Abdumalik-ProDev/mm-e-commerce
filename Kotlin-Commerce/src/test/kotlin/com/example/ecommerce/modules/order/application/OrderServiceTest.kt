package com.example.ecommerce.modules.order.application

import com.example.ecommerce.modules.cart.domain.CartRepository
import com.example.ecommerce.modules.catalog.domain.Product
import com.example.ecommerce.modules.catalog.domain.ProductRepository
import com.example.ecommerce.modules.order.api.PlaceOrderItemRequest
import com.example.ecommerce.modules.order.api.PlaceOrderRequest
import com.example.ecommerce.modules.order.domain.Order
import com.example.ecommerce.modules.order.domain.OrderRepository
import com.example.ecommerce.modules.order.domain.OrderStatus
import com.example.ecommerce.shared.events.DomainEventPublisher
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.just
import io.mockk.mockk
import io.mockk.runs
import kotlinx.coroutines.test.runTest
import org.junit.jupiter.api.Assertions.assertEquals
import org.junit.jupiter.api.Test
import java.math.BigDecimal

class OrderServiceTest {

    private val orderRepository = mockk<OrderRepository>()
    private val productRepository = mockk<ProductRepository>()
    private val cartRepository = mockk<CartRepository>()
    private val domainEventPublisher = mockk<DomainEventPublisher>()

    private val orderService = OrderService(
        orderRepository = orderRepository,
        productRepository = productRepository,
        cartRepository = cartRepository,
        domainEventPublisher = domainEventPublisher,
    )

    @Test
    fun `placeOrder should persist order clear cart and publish event`() = runTest {
        val request = PlaceOrderRequest(
            items = listOf(
                PlaceOrderItemRequest(productId = 10L, quantity = 2),
                PlaceOrderItemRequest(productId = 10L, quantity = 1),
            ),
        )

        coEvery { productRepository.findById(10L) } returns Product(
            id = 10L,
            name = "Keyboard",
            description = "Mechanical keyboard",
            price = BigDecimal("50.00"),
            stock = 10,
        )
        coEvery { productRepository.save(any()) } answers { firstArg() }
        coEvery { orderRepository.save(any()) } answers {
            firstArg<Order>().copy(id = 99L, status = OrderStatus.PLACED)
        }
        coEvery { cartRepository.clear(5L) } just runs
        io.mockk.every { domainEventPublisher.publish(any()) } just runs

        val response = orderService.placeOrder(5L, request)

        assertEquals(99L, response.id)
        assertEquals(BigDecimal("150.00"), response.totalAmount)
        assertEquals(1, response.items.size)
        assertEquals(3, response.items.first().quantity)

        coVerify(exactly = 1) { cartRepository.clear(5L) }
        coVerify(exactly = 1) { orderRepository.save(any()) }
        io.mockk.verify(exactly = 1) { domainEventPublisher.publish(any()) }
    }
}
