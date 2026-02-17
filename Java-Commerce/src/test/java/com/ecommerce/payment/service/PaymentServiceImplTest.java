package com.ecommerce.payment.service;

import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.Mockito.when;

import com.ecommerce.common.event.DomainEventPublisher;
import com.ecommerce.order.model.Order;
import com.ecommerce.order.model.OrderStatus;
import com.ecommerce.order.service.OrderService;
import com.ecommerce.payment.dto.PaymentRequest;
import com.ecommerce.payment.exception.PaymentFailedException;
import com.ecommerce.payment.mapper.PaymentMapper;
import com.ecommerce.payment.model.PaymentMethod;
import com.ecommerce.payment.repository.PaymentRepository;
import java.math.BigDecimal;
import java.util.Optional;
import java.util.UUID;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

@ExtendWith(MockitoExtension.class)
class PaymentServiceImplTest {

    @Mock
    private PaymentRepository paymentRepository;
    @Mock
    private PaymentGateway paymentGateway;
    @Mock
    private OrderService orderService;
    @Mock
    private DomainEventPublisher domainEventPublisher;
    @Mock
    private PaymentMapper paymentMapper;

    private PaymentServiceImpl paymentService;

    @BeforeEach
    void setUp() {
        paymentService = new PaymentServiceImpl(paymentRepository, paymentMapper, paymentGateway, orderService, domainEventPublisher);
    }

    @Test
    void processShouldFailWhenOrderNotPending() {
        UUID userId = UUID.randomUUID();
        UUID orderId = UUID.randomUUID();

        Order order = new Order();
        order.setUserId(userId);
        order.setStatus(OrderStatus.CANCELLED);
        order.setTotal(BigDecimal.TEN);

        when(paymentRepository.findByIdempotencyKey("k1")).thenReturn(Optional.empty());
        when(orderService.findEntityById(orderId)).thenReturn(order);

        assertThatThrownBy(() -> paymentService.process(userId, new PaymentRequest(orderId, PaymentMethod.CARD, "k1")))
                .isInstanceOf(PaymentFailedException.class);
    }
}
