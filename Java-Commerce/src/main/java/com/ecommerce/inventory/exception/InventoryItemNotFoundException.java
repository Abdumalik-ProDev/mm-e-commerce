package com.ecommerce.inventory.exception;

import com.ecommerce.common.exception.BaseDomainException;
import org.springframework.http.HttpStatus;

public class InventoryItemNotFoundException extends BaseDomainException {

    public InventoryItemNotFoundException(String message) {
        super("INVENTORY_ITEM_NOT_FOUND", message, HttpStatus.NOT_FOUND);
    }
}
