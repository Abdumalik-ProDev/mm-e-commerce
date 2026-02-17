package com.ecommerce.order.service;

import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.Mockito.when;

import com.ecommerce.cart.model.Cart;
import com.ecommerce.cart.service.CartService;
import com.ecommerce.common.event.DomainEventPublisher;
import com.ecommerce.inventory.service.InventoryService;
import com.ecommerce.order.mapper.OrderMapper;
import com.ecommerce.order.dto.PlaceOrderRequest;
import com.ecommerce.order.exception.InvalidOrderStateException;
import com.ecommerce.order.repository.OrderRepository;
import com.ecommerce.product.service.ProductService;
import java.math.BigDecimal;
import java.util.UUID;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

@ExtendWith(MockitoExtension.class)
class OrderServiceImplTest {

    @Mock
    private OrderRepository orderRepository;
    @Mock
    private CartService cartService;
    @Mock
    private ProductService productService;
    @Mock
    private DomainEventPublisher domainEventPublisher;
    @Mock
    private InventoryService inventoryService;
    @Mock
    private OrderMapper orderMapper;

    private OrderServiceImpl orderService;

    @BeforeEach
    void setUp() {
        orderService = new OrderServiceImpl(orderRepository, cartService, productService, orderMapper, domainEventPublisher, inventoryService);
    }

    @Test
    void placeOrderShouldFailForEmptyCart() {
        UUID userId = UUID.randomUUID();
        when(cartService.findEntityByUserId(userId)).thenReturn(new Cart());

        assertThatThrownBy(() -> orderService.placeOrder(userId, new PlaceOrderRequest(BigDecimal.ZERO, BigDecimal.ZERO)))
                .isInstanceOf(InvalidOrderStateException.class);
    }
}
