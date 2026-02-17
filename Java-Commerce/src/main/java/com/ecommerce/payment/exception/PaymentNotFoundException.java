package com.ecommerce.payment.exception;

import com.ecommerce.common.exception.BaseDomainException;
import org.springframework.http.HttpStatus;

public class PaymentNotFoundException extends BaseDomainException {

    public PaymentNotFoundException(String message) {
        super("PAYMENT_NOT_FOUND", message, HttpStatus.NOT_FOUND);
    }
}
