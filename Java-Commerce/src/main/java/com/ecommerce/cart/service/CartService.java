package com.ecommerce.cart.service;

import com.ecommerce.cart.dto.AddCartItemRequest;
import com.ecommerce.cart.dto.CartResponse;
import com.ecommerce.cart.dto.UpdateCartItemRequest;
import com.ecommerce.cart.model.Cart;
import java.util.UUID;

public interface CartService {

    CartResponse getMyCart(UUID userId);

    CartResponse addItem(UUID userId, AddCartItemRequest request);

    CartResponse updateItem(UUID userId, UUID itemId, UpdateCartItemRequest request);

    void removeItem(UUID userId, UUID itemId);

    void clear(UUID userId);

    Cart findEntityByUserId(UUID userId);
}
