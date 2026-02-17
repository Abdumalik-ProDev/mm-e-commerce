package com.example.ecommerce.modules.cart.application

import com.example.ecommerce.modules.cart.api.AddCartItemRequest
import com.example.ecommerce.modules.cart.api.CartItemResponse
import com.example.ecommerce.modules.cart.api.CartResponse
import com.example.ecommerce.modules.cart.domain.CartItem
import com.example.ecommerce.modules.cart.domain.CartRepository
import com.example.ecommerce.modules.catalog.domain.ProductRepository
import com.example.ecommerce.shared.error.AppError
import com.example.ecommerce.shared.error.AppException
import org.springframework.stereotype.Service
import org.springframework.transaction.annotation.Transactional
import java.math.BigDecimal

@Service
@Transactional(readOnly = true)
class CartService(
    private val cartRepository: CartRepository,
    private val productRepository: ProductRepository,
) {

    @Transactional(readOnly = true)
    suspend fun getCart(userId: Long): CartResponse {
        val items = cartRepository.getItems(userId)

        val responseItems = items.map { item ->
            val product = productRepository.findById(item.productId)
                ?: throw AppException(AppError.NotFound("Product", item.productId))

            val lineTotal = product.price.multiply(item.quantity.toBigDecimal())
            CartItemResponse(
                productId = product.id ?: item.productId,
                name = product.name,
                quantity = item.quantity,
                unitPrice = product.price,
                lineTotal = lineTotal,
            )
        }

        val total = responseItems.fold(BigDecimal.ZERO) { acc, item -> acc + item.lineTotal }
        return CartResponse(items = responseItems, total = total)
    }

    @Transactional
    suspend fun addItem(userId: Long, request: AddCartItemRequest): CartResponse {
        val product = productRepository.findById(request.productId)
            ?: throw AppException(AppError.NotFound("Product", request.productId))

        if (product.stock < request.quantity) {
            throw AppException(AppError.Conflict("Insufficient stock for product ${request.productId}"))
        }

        val currentItems = cartRepository.getItems(userId).associateBy { it.productId }
        val existingQty = currentItems[request.productId]?.quantity ?: 0
        val nextQty = existingQty + request.quantity

        if (product.stock < nextQty) {
            throw AppException(AppError.Conflict("Requested quantity exceeds stock for product ${request.productId}"))
        }

        cartRepository.upsertItem(
            userId,
            CartItem(productId = request.productId, quantity = nextQty),
        )

        return getCart(userId)
    }

    @Transactional
    suspend fun removeItem(userId: Long, productId: Long): CartResponse {
        cartRepository.removeItem(userId, productId)
        return getCart(userId)
    }

    @Transactional
    suspend fun clear(userId: Long) {
        cartRepository.clear(userId)
    }
}
