package com.ecommerce.product.service;

import com.ecommerce.product.dto.ProductCreateRequest;
import com.ecommerce.product.dto.ProductResponse;
import com.ecommerce.product.dto.ProductSearchRequest;
import com.ecommerce.product.dto.ProductUpdateRequest;
import com.ecommerce.product.model.Product;
import java.util.UUID;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;

public interface ProductService {

    ProductResponse create(ProductCreateRequest request);

    ProductResponse getById(UUID id);

    Page<ProductResponse> search(ProductSearchRequest request, Pageable pageable);

    ProductResponse update(UUID id, ProductUpdateRequest request);

    void delete(UUID id);

    Product findEntityById(UUID id);
}
