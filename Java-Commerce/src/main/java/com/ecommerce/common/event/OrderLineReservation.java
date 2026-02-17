package com.ecommerce.common.event;

import java.util.UUID;

public record OrderLineReservation(UUID productId, int quantity) {
}
