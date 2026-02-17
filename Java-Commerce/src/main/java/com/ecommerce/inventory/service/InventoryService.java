package com.ecommerce.inventory.service;

import com.ecommerce.common.event.OrderLineReservation;
import com.ecommerce.inventory.dto.InventoryAdjustRequest;
import com.ecommerce.inventory.dto.InventoryResponse;
import java.util.List;
import java.util.UUID;

public interface InventoryService {

    InventoryResponse getByProductId(UUID productId);

    InventoryResponse adjust(UUID productId, InventoryAdjustRequest request);

    void reserveForOrder(UUID orderId, List<OrderLineReservation> lines);

    void releaseReservation(UUID orderId);

    void commitReservation(UUID orderId);
}
