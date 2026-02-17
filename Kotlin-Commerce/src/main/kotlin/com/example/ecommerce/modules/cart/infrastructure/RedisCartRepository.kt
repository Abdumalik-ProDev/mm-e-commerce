package com.example.ecommerce.modules.cart.infrastructure

import com.example.ecommerce.modules.cart.domain.CartItem
import com.example.ecommerce.modules.cart.domain.CartRepository
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.springframework.data.redis.core.StringRedisTemplate
import org.springframework.stereotype.Repository

@Repository
class RedisCartRepository(
    private val redisTemplate: StringRedisTemplate,
) : CartRepository {

    override suspend fun getItems(userId: Long): List<CartItem> = withContext(Dispatchers.IO) {
        val entries = redisTemplate.opsForHash<String, String>().entries(cartKey(userId))
        entries.mapNotNull { (productId, quantity) ->
            productId.toLongOrNull()?.let { pid ->
                quantity.toIntOrNull()?.let { qty -> CartItem(pid, qty) }
            }
        }
    }

    override suspend fun upsertItem(userId: Long, item: CartItem): Unit = withContext(Dispatchers.IO) {
        redisTemplate.opsForHash<String, String>().put(
            cartKey(userId),
            item.productId.toString(),
            item.quantity.toString(),
        )
    }

    override suspend fun removeItem(userId: Long, productId: Long): Unit = withContext(Dispatchers.IO) {
        redisTemplate.opsForHash<String, String>().delete(cartKey(userId), productId.toString())
    }

    override suspend fun clear(userId: Long): Unit = withContext(Dispatchers.IO) {
        redisTemplate.delete(cartKey(userId))
    }

    private fun cartKey(userId: Long): String = "cart:$userId"
}
