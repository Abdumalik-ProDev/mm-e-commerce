package com.ecommerce.product.dto;

import java.math.BigDecimal;
import java.util.UUID;

public record ProductSearchRequest(
        String keyword,
        UUID categoryId,
        BigDecimal minPrice,
        BigDecimal maxPrice,
        Boolean active
) {
}
