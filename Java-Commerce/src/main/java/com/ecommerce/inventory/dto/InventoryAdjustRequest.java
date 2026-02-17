package com.ecommerce.inventory.dto;

import jakarta.validation.constraints.NotNull;

public record InventoryAdjustRequest(
        @NotNull Integer delta,
        @NotNull Integer reorderLevel
) {
}
