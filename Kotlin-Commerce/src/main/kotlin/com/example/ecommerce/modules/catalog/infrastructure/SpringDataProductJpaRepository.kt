package com.example.ecommerce.modules.catalog.infrastructure

import org.springframework.data.jpa.repository.JpaRepository

interface SpringDataProductJpaRepository : JpaRepository<ProductEntity, Long>
