use async_trait::async_trait;
use uuid::Uuid;

use crate::{domain::product::Product, errors::AppResult};

#[cfg_attr(test, mockall::automock)]
#[async_trait]
pub trait ProductCache: Send + Sync {
    async fn get_product(&self, product_id: Uuid) -> AppResult<Option<Product>>;
    async fn set_product(&self, product: &Product) -> AppResult<()>;
    async fn get_product_list(&self) -> AppResult<Option<Vec<Product>>>;
    async fn set_product_list(&self, products: &[Product]) -> AppResult<()>;
    async fn invalidate_product(&self, product_id: Uuid) -> AppResult<()>;
    async fn invalidate_product_list(&self) -> AppResult<()>;
}
