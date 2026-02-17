package com.example.ecommerce.modules.auth.application

import com.example.ecommerce.modules.auth.domain.Role
import com.example.ecommerce.modules.auth.domain.User
import com.example.ecommerce.modules.auth.domain.UserRepository
import kotlinx.coroutines.runBlocking
import org.slf4j.LoggerFactory
import org.springframework.boot.ApplicationRunner
import org.springframework.boot.context.properties.ConfigurationProperties
import org.springframework.boot.context.properties.EnableConfigurationProperties
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration
import org.springframework.security.crypto.password.PasswordEncoder

@ConfigurationProperties(prefix = "app.bootstrap-admin")
data class BootstrapAdminProperties(
    var enabled: Boolean = true,
    var email: String = "admin@shop.local",
    var fullName: String = "Platform Admin",
    var password: String = "Admin@12345",
)

@Configuration
@EnableConfigurationProperties(BootstrapAdminProperties::class)
class AdminBootstrapConfiguration {

    @Bean
    fun bootstrapAdmin(
        props: BootstrapAdminProperties,
        userRepository: UserRepository,
        passwordEncoder: PasswordEncoder,
    ): ApplicationRunner = ApplicationRunner {
        if (!props.enabled) return@ApplicationRunner

        runBlocking {
            if (!userRepository.existsByEmail(props.email)) {
                userRepository.save(
                    User(
                        email = props.email,
                        fullName = props.fullName,
                        passwordHash = passwordEncoder.encode(props.password),
                        role = Role.ADMIN,
                    ),
                )
                log.info("Bootstrap admin created with email={}", props.email)
            }
        }
    }

    private companion object {
        private val log = LoggerFactory.getLogger(AdminBootstrapConfiguration::class.java)
    }
}
