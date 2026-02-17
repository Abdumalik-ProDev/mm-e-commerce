package com.example.ecommerce.modules.catalog.application

import com.example.ecommerce.modules.catalog.api.CreateProductRequest
import com.example.ecommerce.modules.catalog.api.ProductResponse
import com.example.ecommerce.modules.catalog.api.UpdateProductRequest
import com.example.ecommerce.modules.catalog.domain.Product
import com.example.ecommerce.modules.catalog.domain.ProductRepository
import com.example.ecommerce.shared.error.AppError
import com.example.ecommerce.shared.error.AppException
import org.springframework.cache.annotation.CacheEvict
import org.springframework.cache.annotation.Cacheable
import org.springframework.stereotype.Service
import org.springframework.transaction.annotation.Transactional
import java.time.Instant

@Service
@Transactional(readOnly = true)
class CatalogService(
    private val productRepository: ProductRepository,
) {

    @Transactional(readOnly = true)
    @Cacheable(cacheNames = ["products"], key = "'all'")
    suspend fun listProducts(): List<ProductResponse> =
        productRepository.findAll().map { it.toResponse() }

    @Transactional(readOnly = true)
    @Cacheable(cacheNames = ["products"], key = "#productId")
    suspend fun getProduct(productId: Long): ProductResponse {
        val product = productRepository.findById(productId)
            ?: throw AppException(AppError.NotFound("Product", productId))
        return product.toResponse()
    }

    @Transactional
    @CacheEvict(cacheNames = ["products"], allEntries = true)
    suspend fun createProduct(request: CreateProductRequest): ProductResponse {
        val now = Instant.now()
        val created = productRepository.save(
            Product(
                name = request.name,
                description = request.description,
                price = request.price,
                stock = request.stock,
                createdAt = now,
                updatedAt = now,
            ),
        )
        return created.toResponse()
    }

    @Transactional
    @CacheEvict(cacheNames = ["products"], allEntries = true)
    suspend fun updateProduct(productId: Long, request: UpdateProductRequest): ProductResponse {
        val existing = productRepository.findById(productId)
            ?: throw AppException(AppError.NotFound("Product", productId))

        val updated = productRepository.save(
            existing.copy(
                name = request.name,
                description = request.description,
                price = request.price,
                stock = request.stock,
                updatedAt = Instant.now(),
            ),
        )
        return updated.toResponse()
    }

    @Transactional
    @CacheEvict(cacheNames = ["products"], allEntries = true)
    suspend fun deleteProduct(productId: Long) {
        val existing = productRepository.findById(productId)
            ?: throw AppException(AppError.NotFound("Product", productId))
        productRepository.deleteById(existing.id ?: productId)
    }

    private fun Product.toResponse(): ProductResponse = ProductResponse(
        id = id ?: -1,
        name = name,
        description = description,
        price = price,
        stock = stock,
        createdAt = createdAt,
        updatedAt = updatedAt,
    )
}
