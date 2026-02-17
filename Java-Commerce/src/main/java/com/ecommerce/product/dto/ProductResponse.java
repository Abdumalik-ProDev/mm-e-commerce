package com.ecommerce.product.dto;

import java.math.BigDecimal;
import java.time.OffsetDateTime;
import java.util.UUID;

public record ProductResponse(
        UUID id,
        String sku,
        String name,
        String description,
        BigDecimal price,
        boolean active,
        UUID categoryId,
        String categoryName,
        OffsetDateTime createdAt,
        OffsetDateTime updatedAt
) {
}
