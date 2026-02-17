package com.ecommerce.common.exception;

import org.springframework.http.HttpStatus;

public abstract class BaseDomainException extends RuntimeException {

    private final String code;
    private final HttpStatus status;

    protected BaseDomainException(String code, String message, HttpStatus status) {
        super(message);
        this.code = code;
        this.status = status;
    }

    public String getCode() {
        return code;
    }

    public HttpStatus getStatus() {
        return status;
    }
}
