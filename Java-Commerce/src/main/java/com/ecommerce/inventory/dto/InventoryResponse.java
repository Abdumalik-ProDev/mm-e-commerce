package com.ecommerce.inventory.dto;

import java.time.OffsetDateTime;
import java.util.UUID;

public record InventoryResponse(
        UUID productId,
        int availableQty,
        int reservedQty,
        int reorderLevel,
        OffsetDateTime updatedAt
) {
}
