package com.ecommerce.user.exception;

import com.ecommerce.common.exception.BaseDomainException;
import org.springframework.http.HttpStatus;

public class DuplicateEmailException extends BaseDomainException {

    public DuplicateEmailException(String email) {
        super("DUPLICATE_EMAIL", "Email already exists: " + email, HttpStatus.CONFLICT);
    }
}
