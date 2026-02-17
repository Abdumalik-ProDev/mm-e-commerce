package com.ecommerce.cart.repository;

import com.ecommerce.cart.model.CartItem;
import java.util.Optional;
import java.util.UUID;
import org.springframework.data.jpa.repository.JpaRepository;

public interface CartItemRepository extends JpaRepository<CartItem, UUID> {

    Optional<CartItem> findByIdAndCart_Id(UUID itemId, UUID cartId);
}
