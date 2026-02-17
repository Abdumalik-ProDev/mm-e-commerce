package com.example.ecommerce.modules.auth.infrastructure

import com.example.ecommerce.modules.auth.domain.User

fun UserEntity.toDomain(): User =
    User(
        id = id,
        email = email,
        fullName = fullName,
        passwordHash = passwordHash,
        role = role,
        createdAt = createdAt,
    )

fun User.toEntity(): UserEntity =
    UserEntity(
        id = id,
        email = email,
        fullName = fullName,
        passwordHash = passwordHash,
        role = role,
        createdAt = createdAt,
    )
