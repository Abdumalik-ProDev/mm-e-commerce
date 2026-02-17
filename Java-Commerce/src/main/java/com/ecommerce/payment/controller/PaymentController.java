package com.ecommerce.payment.controller;

import com.ecommerce.payment.dto.PaymentCallbackRequest;
import com.ecommerce.payment.dto.PaymentRequest;
import com.ecommerce.payment.dto.PaymentResponse;
import com.ecommerce.payment.service.PaymentService;
import com.ecommerce.security.CurrentUser;
import jakarta.validation.Valid;
import java.util.UUID;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/v1/payments")
public class PaymentController {

    private final PaymentService paymentService;

    public PaymentController(PaymentService paymentService) {
        this.paymentService = paymentService;
    }

    @PostMapping
    public PaymentResponse process(@AuthenticationPrincipal CurrentUser currentUser, @Valid @RequestBody PaymentRequest request) {
        return paymentService.process(currentUser.userId(), request);
    }

    @GetMapping("/{orderId}")
    public PaymentResponse getByOrder(@AuthenticationPrincipal CurrentUser currentUser, @PathVariable UUID orderId) {
        boolean elevated = currentUser.roles().contains("ROLE_ADMIN") || currentUser.roles().contains("ROLE_STAFF");
        return paymentService.getByOrder(currentUser.userId(), orderId, elevated);
    }

    @PostMapping("/callback")
    public PaymentResponse callback(@Valid @RequestBody PaymentCallbackRequest request) {
        return paymentService.callback(request);
    }
}
