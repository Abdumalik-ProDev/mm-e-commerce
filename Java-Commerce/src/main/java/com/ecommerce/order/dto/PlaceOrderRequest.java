package com.ecommerce.order.dto;

import jakarta.validation.constraints.DecimalMin;
import jakarta.validation.constraints.NotNull;
import java.math.BigDecimal;

public record PlaceOrderRequest(
        @NotNull @DecimalMin("0.00") BigDecimal shippingFee,
        @NotNull @DecimalMin("0.00") BigDecimal tax
) {
}
