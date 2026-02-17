package com.ecommerce.user.service;

import com.ecommerce.user.dto.UserCreateRequest;
import com.ecommerce.user.dto.UserResponse;
import com.ecommerce.user.dto.UserUpdateRequest;
import com.ecommerce.user.model.User;
import java.util.UUID;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;

public interface UserService {

    UserResponse register(UserCreateRequest request);

    UserResponse getById(UUID id);

    UserResponse getByEmail(String email);

    Page<UserResponse> list(Pageable pageable);

    UserResponse update(UUID id, UserUpdateRequest request, UUID actorId, boolean isAdmin);

    void delete(UUID id);

    User findEntityByEmail(String email);

    User findEntityById(UUID id);
}
