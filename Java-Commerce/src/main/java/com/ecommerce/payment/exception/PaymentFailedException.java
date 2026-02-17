package com.ecommerce.payment.exception;

import com.ecommerce.common.exception.BaseDomainException;
import org.springframework.http.HttpStatus;

public class PaymentFailedException extends BaseDomainException {

    public PaymentFailedException(String message) {
        super("PAYMENT_FAILED", message, HttpStatus.CONFLICT);
    }
}
