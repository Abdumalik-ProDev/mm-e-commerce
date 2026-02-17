package com.ecommerce.cart.controller;

import com.ecommerce.cart.dto.AddCartItemRequest;
import com.ecommerce.cart.dto.CartResponse;
import com.ecommerce.cart.dto.UpdateCartItemRequest;
import com.ecommerce.cart.service.CartService;
import com.ecommerce.security.CurrentUser;
import jakarta.validation.Valid;
import java.util.UUID;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/v1/carts/me")
public class CartController {

    private final CartService cartService;

    public CartController(CartService cartService) {
        this.cartService = cartService;
    }

    @GetMapping
    public CartResponse getMyCart(@AuthenticationPrincipal CurrentUser currentUser) {
        return cartService.getMyCart(currentUser.userId());
    }

    @PostMapping("/items")
    public CartResponse addItem(
            @AuthenticationPrincipal CurrentUser currentUser,
            @Valid @RequestBody AddCartItemRequest request
    ) {
        return cartService.addItem(currentUser.userId(), request);
    }

    @PutMapping("/items/{itemId}")
    public CartResponse updateItem(
            @AuthenticationPrincipal CurrentUser currentUser,
            @PathVariable UUID itemId,
            @Valid @RequestBody UpdateCartItemRequest request
    ) {
        return cartService.updateItem(currentUser.userId(), itemId, request);
    }

    @DeleteMapping("/items/{itemId}")
    public void removeItem(@AuthenticationPrincipal CurrentUser currentUser, @PathVariable UUID itemId) {
        cartService.removeItem(currentUser.userId(), itemId);
    }

    @DeleteMapping("/items")
    public void clear(@AuthenticationPrincipal CurrentUser currentUser) {
        cartService.clear(currentUser.userId());
    }
}
