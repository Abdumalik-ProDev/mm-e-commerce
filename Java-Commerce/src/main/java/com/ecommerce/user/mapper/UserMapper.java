package com.ecommerce.user.mapper;

import com.ecommerce.user.dto.UserResponse;
import com.ecommerce.user.model.User;
import java.util.Set;
import java.util.stream.Collectors;
import org.mapstruct.Mapper;
import org.mapstruct.Mapping;

@Mapper(componentModel = "spring")
public interface UserMapper {

    @Mapping(target = "roles", expression = "java(toRoleNames(user))")
    UserResponse toResponse(User user);

    default Set<String> toRoleNames(User user) {
        return user.getRoles().stream().map(role -> role.getName().name()).collect(Collectors.toSet());
    }
}
