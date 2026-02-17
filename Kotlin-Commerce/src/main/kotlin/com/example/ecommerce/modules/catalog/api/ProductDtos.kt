package com.example.ecommerce.modules.catalog.api

import jakarta.validation.constraints.DecimalMin
import jakarta.validation.constraints.Digits
import jakarta.validation.constraints.Min
import jakarta.validation.constraints.NotBlank
import jakarta.validation.constraints.Size
import java.math.BigDecimal
import java.time.Instant

data class CreateProductRequest(
    @field:NotBlank
    @field:Size(min = 2, max = 160)
    val name: String,

    @field:NotBlank
    @field:Size(max = 2_000)
    val description: String,

    @field:DecimalMin("0.01")
    @field:Digits(integer = 12, fraction = 2)
    val price: BigDecimal,

    @field:Min(0)
    val stock: Int,
)

data class UpdateProductRequest(
    @field:NotBlank
    @field:Size(min = 2, max = 160)
    val name: String,

    @field:NotBlank
    @field:Size(max = 2_000)
    val description: String,

    @field:DecimalMin("0.01")
    @field:Digits(integer = 12, fraction = 2)
    val price: BigDecimal,

    @field:Min(0)
    val stock: Int,
)

data class ProductResponse(
    val id: Long,
    val name: String,
    val description: String,
    val price: BigDecimal,
    val stock: Int,
    val createdAt: Instant,
    val updatedAt: Instant,
)
