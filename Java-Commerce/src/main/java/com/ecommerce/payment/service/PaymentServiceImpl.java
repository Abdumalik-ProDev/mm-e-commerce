package com.ecommerce.payment.service;

import com.ecommerce.common.event.DomainEventPublisher;
import com.ecommerce.common.event.PaymentFailedEvent;
import com.ecommerce.common.event.PaymentSucceededEvent;
import com.ecommerce.order.model.Order;
import com.ecommerce.order.model.OrderStatus;
import com.ecommerce.order.service.OrderService;
import com.ecommerce.payment.dto.PaymentCallbackRequest;
import com.ecommerce.payment.dto.PaymentRequest;
import com.ecommerce.payment.dto.PaymentResponse;
import com.ecommerce.payment.exception.PaymentFailedException;
import com.ecommerce.payment.exception.PaymentNotFoundException;
import com.ecommerce.payment.mapper.PaymentMapper;
import com.ecommerce.payment.model.Payment;
import com.ecommerce.payment.model.PaymentStatus;
import com.ecommerce.payment.repository.PaymentRepository;
import java.time.OffsetDateTime;
import java.util.UUID;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.security.access.AccessDeniedException;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
public class PaymentServiceImpl implements PaymentService {

    private static final Logger LOGGER = LoggerFactory.getLogger(PaymentServiceImpl.class);

    private final PaymentRepository paymentRepository;
    private final PaymentMapper paymentMapper;
    private final PaymentGateway paymentGateway;
    private final OrderService orderService;
    private final DomainEventPublisher domainEventPublisher;

    public PaymentServiceImpl(
            PaymentRepository paymentRepository,
            PaymentMapper paymentMapper,
            PaymentGateway paymentGateway,
            OrderService orderService,
            DomainEventPublisher domainEventPublisher
    ) {
        this.paymentRepository = paymentRepository;
        this.paymentMapper = paymentMapper;
        this.paymentGateway = paymentGateway;
        this.orderService = orderService;
        this.domainEventPublisher = domainEventPublisher;
    }

    @Override
    @Transactional
    public PaymentResponse process(UUID userId, PaymentRequest request) {
        paymentRepository.findByIdempotencyKey(request.idempotencyKey())
                .ifPresent(existing -> {
                    throw new PaymentFailedException("Duplicate idempotency key");
                });

        Order order = orderService.findEntityById(request.orderId());
        if (!order.getUserId().equals(userId)) {
            throw new AccessDeniedException("Cannot pay another user's order");
        }
        if (order.getStatus() != OrderStatus.PENDING_PAYMENT) {
            throw new PaymentFailedException("Order is not pending payment");
        }

        PaymentGatewayResult gatewayResult = paymentGateway.charge(order.getId(), order.getTotal(), request.method(), request.idempotencyKey());

        Payment payment = new Payment();
        payment.setOrderId(order.getId());
        payment.setMethod(request.method());
        payment.setAmount(order.getTotal());
        payment.setIdempotencyKey(request.idempotencyKey());
        payment.setTransactionRef(gatewayResult.transactionRef());
        payment.setProcessedAt(OffsetDateTime.now());

        if (gatewayResult.succeeded()) {
            payment.setStatus(PaymentStatus.SUCCEEDED);
            payment.setFailureReason(null);
        } else {
            payment.setStatus(PaymentStatus.FAILED);
            payment.setFailureReason(gatewayResult.failureReason());
        }

        Payment saved = paymentRepository.save(payment);

        if (saved.getStatus() == PaymentStatus.SUCCEEDED) {
            domainEventPublisher.publish(new PaymentSucceededEvent(order.getId(), saved.getId(), OffsetDateTime.now()));
        } else {
            domainEventPublisher.publish(new PaymentFailedEvent(order.getId(), saved.getId(), saved.getFailureReason(), OffsetDateTime.now()));
            throw new PaymentFailedException(saved.getFailureReason());
        }

        LOGGER.info("Processed payment id={} orderId={} status={}", saved.getId(), saved.getOrderId(), saved.getStatus());
        return paymentMapper.toResponse(saved);
    }

    @Override
    @Transactional(readOnly = true)
    public PaymentResponse getByOrder(UUID userId, UUID orderId, boolean elevated) {
        Order order = orderService.findEntityById(orderId);
        if (!elevated && !order.getUserId().equals(userId)) {
            throw new AccessDeniedException("Cannot access another user's payment");
        }
        Payment payment = paymentRepository.findByOrderId(orderId)
                .orElseThrow(() -> new PaymentNotFoundException("Payment not found for order " + orderId));
        return paymentMapper.toResponse(payment);
    }

    @Override
    @Transactional
    public PaymentResponse callback(PaymentCallbackRequest request) {
        Payment payment = paymentRepository.findByTransactionRef(request.transactionRef())
                .orElseThrow(() -> new PaymentNotFoundException("Payment not found by transaction reference"));

        payment.setStatus(request.status());
        payment.setFailureReason(request.reason());
        payment.setProcessedAt(OffsetDateTime.now());
        Payment saved = paymentRepository.save(payment);

        if (saved.getStatus() == PaymentStatus.SUCCEEDED) {
            domainEventPublisher.publish(new PaymentSucceededEvent(saved.getOrderId(), saved.getId(), OffsetDateTime.now()));
        }
        if (saved.getStatus() == PaymentStatus.FAILED) {
            domainEventPublisher.publish(new PaymentFailedEvent(saved.getOrderId(), saved.getId(), request.reason(), OffsetDateTime.now()));
        }

        return paymentMapper.toResponse(saved);
    }
}
