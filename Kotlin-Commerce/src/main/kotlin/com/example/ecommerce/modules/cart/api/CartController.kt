package com.example.ecommerce.modules.cart.api

import com.example.ecommerce.modules.cart.application.CartService
import com.example.ecommerce.shared.security.CurrentUserProvider
import jakarta.validation.Valid
import jakarta.validation.constraints.Positive
import org.springframework.http.HttpStatus
import org.springframework.security.access.prepost.PreAuthorize
import org.springframework.validation.annotation.Validated
import org.springframework.web.bind.annotation.DeleteMapping
import org.springframework.web.bind.annotation.GetMapping
import org.springframework.web.bind.annotation.PathVariable
import org.springframework.web.bind.annotation.PostMapping
import org.springframework.web.bind.annotation.RequestBody
import org.springframework.web.bind.annotation.RequestMapping
import org.springframework.web.bind.annotation.ResponseStatus
import org.springframework.web.bind.annotation.RestController

@RestController
@RequestMapping("/api/v1/cart")
@Validated
class CartController(
    private val cartService: CartService,
    private val currentUserProvider: CurrentUserProvider,
) {

    @GetMapping
    @PreAuthorize("hasRole('CUSTOMER')")
    suspend fun getCart(): CartResponse =
        cartService.getCart(currentUserProvider.require().userId)

    @PostMapping("/items")
    @PreAuthorize("hasRole('CUSTOMER')")
    suspend fun addItem(
        @Valid @RequestBody request: AddCartItemRequest,
    ): CartResponse = cartService.addItem(currentUserProvider.require().userId, request)

    @DeleteMapping("/items/{productId}")
    @PreAuthorize("hasRole('CUSTOMER')")
    suspend fun removeItem(@PathVariable @Positive productId: Long): CartResponse =
        cartService.removeItem(currentUserProvider.require().userId, productId)

    @DeleteMapping
    @ResponseStatus(HttpStatus.NO_CONTENT)
    @PreAuthorize("hasRole('CUSTOMER')")
    suspend fun clear() {
        cartService.clear(currentUserProvider.require().userId)
    }
}
