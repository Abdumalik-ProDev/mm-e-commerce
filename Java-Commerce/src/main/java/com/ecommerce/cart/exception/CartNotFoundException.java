package com.ecommerce.cart.exception;

import com.ecommerce.common.exception.BaseDomainException;
import org.springframework.http.HttpStatus;

public class CartNotFoundException extends BaseDomainException {

    public CartNotFoundException(String message) {
        super("CART_NOT_FOUND", message, HttpStatus.NOT_FOUND);
    }
}
