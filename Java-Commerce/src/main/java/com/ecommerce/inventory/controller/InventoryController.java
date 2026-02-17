package com.ecommerce.inventory.controller;

import com.ecommerce.inventory.dto.InventoryAdjustRequest;
import com.ecommerce.inventory.dto.InventoryResponse;
import com.ecommerce.inventory.service.InventoryService;
import jakarta.validation.Valid;
import java.util.UUID;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/v1/inventory")
public class InventoryController {

    private final InventoryService inventoryService;

    public InventoryController(InventoryService inventoryService) {
        this.inventoryService = inventoryService;
    }

    @GetMapping("/{productId}")
    public InventoryResponse getByProductId(@PathVariable UUID productId) {
        return inventoryService.getByProductId(productId);
    }

    @PostMapping("/{productId}/adjust")
    @PreAuthorize("hasRole('ADMIN')")
    public InventoryResponse adjust(@PathVariable UUID productId, @Valid @RequestBody InventoryAdjustRequest request) {
        return inventoryService.adjust(productId, request);
    }
}
