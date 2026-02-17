package com.ecommerce.inventory.mapper;

import com.ecommerce.inventory.dto.InventoryResponse;
import com.ecommerce.inventory.model.InventoryItem;
import org.mapstruct.Mapper;

@Mapper(componentModel = "spring")
public interface InventoryMapper {

    InventoryResponse toResponse(InventoryItem item);
}
