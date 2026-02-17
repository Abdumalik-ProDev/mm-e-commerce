package com.ecommerce.cart.exception;

import com.ecommerce.common.exception.BaseDomainException;
import org.springframework.http.HttpStatus;

public class CartItemNotFoundException extends BaseDomainException {

    public CartItemNotFoundException(String message) {
        super("CART_ITEM_NOT_FOUND", message, HttpStatus.NOT_FOUND);
    }
}
