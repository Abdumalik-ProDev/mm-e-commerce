package com.ecommerce.cart.service;

import static org.assertj.core.api.Assertions.assertThat;
import static org.mockito.Mockito.when;

import com.ecommerce.cart.dto.AddCartItemRequest;
import com.ecommerce.cart.dto.CartResponse;
import com.ecommerce.cart.mapper.CartMapper;
import com.ecommerce.cart.model.Cart;
import com.ecommerce.cart.repository.CartItemRepository;
import com.ecommerce.cart.repository.CartRepository;
import com.ecommerce.product.model.Product;
import com.ecommerce.product.service.ProductService;
import java.math.BigDecimal;
import java.util.Optional;
import java.util.UUID;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

@ExtendWith(MockitoExtension.class)
class CartServiceImplTest {

    @Mock
    private CartRepository cartRepository;
    @Mock
    private CartItemRepository cartItemRepository;
    @Mock
    private ProductService productService;
    @Mock
    private CartMapper cartMapper;

    private CartServiceImpl cartService;

    @BeforeEach
    void setUp() {
        cartService = new CartServiceImpl(cartRepository, cartItemRepository, productService, cartMapper);
    }

    @Test
    void addItemShouldCreateCartAndLine() {
        UUID userId = UUID.randomUUID();
        UUID productId = UUID.randomUUID();
        Cart newCart = new Cart();
        newCart.setUserId(userId);

        Product product = new Product();
        product.setPrice(BigDecimal.TEN);

        when(cartRepository.findByUserId(userId)).thenReturn(Optional.empty());
        when(cartRepository.save(org.mockito.ArgumentMatchers.any(Cart.class))).thenAnswer(invocation -> invocation.getArgument(0));
        when(productService.findEntityById(productId)).thenReturn(product);
        when(cartMapper.toResponse(org.mockito.ArgumentMatchers.any(Cart.class)))
                .thenReturn(new CartResponse(UUID.randomUUID(), userId, java.util.List.of(), BigDecimal.ZERO));

        var response = cartService.addItem(userId, new AddCartItemRequest(productId, 2));

        assertThat(response.userId()).isEqualTo(userId);
    }
}
