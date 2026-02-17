package com.ecommerce.integration;

import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.test.web.servlet.MockMvc;

class SecurityIT extends BaseIntegrationTest {

    @Autowired
    private MockMvc mockMvc;

    @Test
    void publicProductsEndpointShouldNotRequireAuth() throws Exception {
        mockMvc.perform(get("/api/v1/products"))
                .andExpect(status().isOk());
    }

    @Test
    void privateCartEndpointShouldRequireAuth() throws Exception {
        mockMvc.perform(get("/api/v1/carts/me"))
                .andExpect(status().isUnauthorized());
    }
}
