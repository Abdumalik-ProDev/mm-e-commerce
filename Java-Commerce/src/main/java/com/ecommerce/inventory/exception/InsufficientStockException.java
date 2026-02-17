package com.ecommerce.inventory.exception;

import com.ecommerce.common.exception.BaseDomainException;
import org.springframework.http.HttpStatus;

public class InsufficientStockException extends BaseDomainException {

    public InsufficientStockException(String message) {
        super("INSUFFICIENT_STOCK", message, HttpStatus.CONFLICT);
    }
}
