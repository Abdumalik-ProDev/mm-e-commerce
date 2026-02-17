package com.ecommerce.order.exception;

import com.ecommerce.common.exception.BaseDomainException;
import org.springframework.http.HttpStatus;

public class OrderNotFoundException extends BaseDomainException {

    public OrderNotFoundException(String message) {
        super("ORDER_NOT_FOUND", message, HttpStatus.NOT_FOUND);
    }
}
