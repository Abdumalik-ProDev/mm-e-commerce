package com.example.ecommerce.modules.catalog.domain

interface ProductRepository {
    suspend fun save(product: Product): Product
    suspend fun findAll(): List<Product>
    suspend fun findById(id: Long): Product?
    suspend fun deleteById(id: Long)
}
