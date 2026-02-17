package com.ecommerce.product.exception;

import com.ecommerce.common.exception.BaseDomainException;
import org.springframework.http.HttpStatus;

public class ProductNotFoundException extends BaseDomainException {

    public ProductNotFoundException(String message) {
        super("PRODUCT_NOT_FOUND", message, HttpStatus.NOT_FOUND);
    }
}
