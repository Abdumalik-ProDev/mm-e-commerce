package com.example.ecommerce.modules.catalog.infrastructure

import com.example.ecommerce.modules.catalog.domain.Product
import com.example.ecommerce.modules.catalog.domain.ProductRepository
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.springframework.stereotype.Repository

@Repository
class ProductRepositoryAdapter(
    private val jpaRepository: SpringDataProductJpaRepository,
) : ProductRepository {

    override suspend fun save(product: Product): Product = withContext(Dispatchers.IO) {
        jpaRepository.save(product.toEntity()).toDomain()
    }

    override suspend fun findAll(): List<Product> = withContext(Dispatchers.IO) {
        jpaRepository.findAll().map { it.toDomain() }
    }

    override suspend fun findById(id: Long): Product? = withContext(Dispatchers.IO) {
        jpaRepository.findById(id).orElse(null)?.toDomain()
    }

    override suspend fun deleteById(id: Long): Unit = withContext(Dispatchers.IO) {
        jpaRepository.deleteById(id)
    }
}
