package com.example.ecommerce.modules.auth.infrastructure

import com.example.ecommerce.modules.auth.domain.User
import com.example.ecommerce.modules.auth.domain.UserRepository
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.springframework.stereotype.Repository

@Repository
class UserRepositoryAdapter(
    private val jpaRepository: SpringDataUserJpaRepository,
) : UserRepository {

    override suspend fun save(user: User): User = withContext(Dispatchers.IO) {
        jpaRepository.save(user.toEntity()).toDomain()
    }

    override suspend fun findById(id: Long): User? = withContext(Dispatchers.IO) {
        jpaRepository.findById(id).orElse(null)?.toDomain()
    }

    override suspend fun findByEmail(email: String): User? = withContext(Dispatchers.IO) {
        jpaRepository.findByEmail(email)?.toDomain()
    }

    override suspend fun existsByEmail(email: String): Boolean = withContext(Dispatchers.IO) {
        jpaRepository.existsByEmail(email)
    }
}
