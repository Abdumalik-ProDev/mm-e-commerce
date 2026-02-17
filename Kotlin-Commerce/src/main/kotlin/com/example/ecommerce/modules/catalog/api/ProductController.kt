package com.example.ecommerce.modules.catalog.api

import com.example.ecommerce.modules.catalog.application.CatalogService
import jakarta.validation.Valid
import jakarta.validation.constraints.Positive
import org.springframework.http.HttpStatus
import org.springframework.security.access.prepost.PreAuthorize
import org.springframework.validation.annotation.Validated
import org.springframework.web.bind.annotation.DeleteMapping
import org.springframework.web.bind.annotation.GetMapping
import org.springframework.web.bind.annotation.PathVariable
import org.springframework.web.bind.annotation.PostMapping
import org.springframework.web.bind.annotation.PutMapping
import org.springframework.web.bind.annotation.RequestBody
import org.springframework.web.bind.annotation.RequestMapping
import org.springframework.web.bind.annotation.ResponseStatus
import org.springframework.web.bind.annotation.RestController

@RestController
@RequestMapping("/api/v1/products")
@Validated
class ProductController(
    private val catalogService: CatalogService,
) {

    @GetMapping
    suspend fun listProducts(): List<ProductResponse> = catalogService.listProducts()

    @GetMapping("/{productId}")
    suspend fun getProduct(@PathVariable @Positive productId: Long): ProductResponse =
        catalogService.getProduct(productId)

    @PostMapping
    @ResponseStatus(HttpStatus.CREATED)
    @PreAuthorize("hasRole('ADMIN')")
    suspend fun createProduct(
        @Valid @RequestBody request: CreateProductRequest,
    ): ProductResponse = catalogService.createProduct(request)

    @PutMapping("/{productId}")
    @PreAuthorize("hasRole('ADMIN')")
    suspend fun updateProduct(
        @PathVariable @Positive productId: Long,
        @Valid @RequestBody request: UpdateProductRequest,
    ): ProductResponse = catalogService.updateProduct(productId, request)

    @DeleteMapping("/{productId}")
    @ResponseStatus(HttpStatus.NO_CONTENT)
    @PreAuthorize("hasRole('ADMIN')")
    suspend fun deleteProduct(@PathVariable @Positive productId: Long) {
        catalogService.deleteProduct(productId)
    }
}
