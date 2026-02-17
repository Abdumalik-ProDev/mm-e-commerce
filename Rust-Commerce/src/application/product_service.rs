use std::sync::Arc;

use uuid::Uuid;

use crate::{
    application::ports::ProductCache,
    domain::{
        product::{NewProduct, Product, UpdateProduct},
        repositories::ProductRepository,
    },
    errors::{AppError, AppResult},
};

#[derive(Clone)]
pub struct ProductService {
    repo: Arc<dyn ProductRepository>,
    cache: Arc<dyn ProductCache>,
}

impl ProductService {
    pub fn new(repo: Arc<dyn ProductRepository>, cache: Arc<dyn ProductCache>) -> Self {
        Self { repo, cache }
    }

    pub async fn list_products(&self) -> AppResult<Vec<Product>> {
        if let Some(products) = self.cache.get_product_list().await? {
            return Ok(products);
        }

        let products = self.repo.list_products().await?;
        self.cache.set_product_list(&products).await?;
        Ok(products)
    }

    pub async fn get_product(&self, product_id: Uuid) -> AppResult<Product> {
        if let Some(product) = self.cache.get_product(product_id).await? {
            return Ok(product);
        }

        let product = self
            .repo
            .find_product(product_id)
            .await?
            .ok_or_else(|| AppError::NotFound("product".into()))?;
        self.cache.set_product(&product).await?;
        Ok(product)
    }

    pub async fn create_product(&self, payload: NewProduct) -> AppResult<Product> {
        if payload.price_cents < 0 {
            return Err(AppError::Validation("price_cents must be >= 0".into()));
        }

        let product = self.repo.create_product(payload).await?;
        self.cache.invalidate_product_list().await?;
        Ok(product)
    }

    pub async fn update_product(
        &self,
        product_id: Uuid,
        payload: UpdateProduct,
    ) -> AppResult<Product> {
        let product = self
            .repo
            .update_product(product_id, payload)
            .await?
            .ok_or_else(|| AppError::NotFound("product".into()))?;

        self.cache.invalidate_product(product_id).await?;
        self.cache.invalidate_product_list().await?;
        Ok(product)
    }

    pub async fn delete_product(&self, product_id: Uuid) -> AppResult<()> {
        let deleted = self.repo.delete_product(product_id).await?;
        if !deleted {
            return Err(AppError::NotFound("product".into()));
        }

        self.cache.invalidate_product(product_id).await?;
        self.cache.invalidate_product_list().await?;
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use crate::{
        application::{ports::MockProductCache, product_service::ProductService},
        domain::{product::Product, repositories::MockProductRepository},
    };
    use chrono::Utc;
    use uuid::Uuid;

    #[actix_rt::test]
    async fn list_products_reads_from_cache_first() {
        let mut repo = MockProductRepository::new();
        let mut cache = MockProductCache::new();
        let product = Product {
            id: Uuid::new_v4(),
            name: "Phone".into(),
            description: "Desc".into(),
            price_cents: 100,
            active: true,
            created_at: Utc::now(),
            updated_at: Utc::now(),
        };

        cache.expect_get_product_list().times(1).returning({
            let product = product.clone();
            move || Ok(Some(vec![product.clone()]))
        });
        repo.expect_list_products().times(0);

        let service = ProductService::new(Arc::new(repo), Arc::new(cache));
        let got = service.list_products().await.expect("list products");

        assert_eq!(got.len(), 1);
        assert_eq!(got[0].name, "Phone");
    }
}
