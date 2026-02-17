package com.ecommerce.user.service;

import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.when;

import com.ecommerce.user.dto.UserCreateRequest;
import com.ecommerce.user.exception.DuplicateEmailException;
import com.ecommerce.user.mapper.UserMapper;
import com.ecommerce.user.model.RoleName;
import com.ecommerce.user.repository.RoleRepository;
import com.ecommerce.user.repository.UserRepository;
import java.util.Optional;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.security.crypto.password.PasswordEncoder;

@ExtendWith(MockitoExtension.class)
class UserServiceImplTest {

    @Mock
    private UserRepository userRepository;
    @Mock
    private RoleRepository roleRepository;
    @Mock
    private PasswordEncoder passwordEncoder;
    @Mock
    private UserMapper userMapper;

    private UserServiceImpl userService;

    @BeforeEach
    void setUp() {
        userService = new UserServiceImpl(userRepository, roleRepository, passwordEncoder, userMapper);
    }

    @Test
    void registerShouldThrowWhenEmailExists() {
        when(userRepository.existsByEmail("a@b.com")).thenReturn(true);

        assertThatThrownBy(() -> userService.register(new UserCreateRequest("a@b.com", "Password1", "John", "Doe")))
                .isInstanceOf(DuplicateEmailException.class);
    }

    @Test
    void registerShouldThrowWhenDefaultRoleMissing() {
        when(userRepository.existsByEmail(any())).thenReturn(false);
        when(roleRepository.findByName(RoleName.ROLE_CUSTOMER)).thenReturn(Optional.empty());

        assertThatThrownBy(() -> userService.register(new UserCreateRequest("a@b.com", "Password1", "John", "Doe")))
                .isInstanceOf(IllegalStateException.class);
    }
}
