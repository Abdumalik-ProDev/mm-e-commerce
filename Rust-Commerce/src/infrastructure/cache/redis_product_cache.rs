use async_trait::async_trait;
use redis::{aio::ConnectionManager, AsyncCommands};
use tokio::sync::Mutex;
use uuid::Uuid;

use crate::{
    application::ports::ProductCache,
    config::RedisSettings,
    domain::product::Product,
    errors::{AppError, AppResult},
};

pub struct RedisProductCache {
    connection: Mutex<ConnectionManager>,
    ttl_seconds: u64,
}

impl RedisProductCache {
    pub async fn new(settings: &RedisSettings) -> AppResult<Self> {
        let client = redis::Client::open(settings.url.clone())?;
        let connection = client.get_connection_manager().await?;

        Ok(Self {
            connection: Mutex::new(connection),
            ttl_seconds: settings.ttl_seconds,
        })
    }

    fn key_product(product_id: Uuid) -> String {
        format!("product:{product_id}")
    }

    fn key_list() -> &'static str {
        "product:list"
    }
}

#[async_trait]
impl ProductCache for RedisProductCache {
    async fn get_product(&self, product_id: Uuid) -> AppResult<Option<Product>> {
        let mut conn = self.connection.lock().await;
        let data: Option<String> = conn.get(Self::key_product(product_id)).await?;
        match data {
            Some(raw) => {
                let product = serde_json::from_str(&raw).map_err(|err| {
                    AppError::Internal(format!("invalid cached product json: {err}"))
                })?;
                Ok(Some(product))
            }
            None => Ok(None),
        }
    }

    async fn set_product(&self, product: &Product) -> AppResult<()> {
        let mut conn = self.connection.lock().await;
        let key = Self::key_product(product.id);
        let value = serde_json::to_string(product)
            .map_err(|err| AppError::Internal(format!("serialize cache product failed: {err}")))?;
        let _: () = conn.set_ex(key, value, self.ttl_seconds).await?;
        Ok(())
    }

    async fn get_product_list(&self) -> AppResult<Option<Vec<Product>>> {
        let mut conn = self.connection.lock().await;
        let data: Option<String> = conn.get(Self::key_list()).await?;
        match data {
            Some(raw) => {
                let products = serde_json::from_str(&raw).map_err(|err| {
                    AppError::Internal(format!("invalid cached product list json: {err}"))
                })?;
                Ok(Some(products))
            }
            None => Ok(None),
        }
    }

    async fn set_product_list(&self, products: &[Product]) -> AppResult<()> {
        let mut conn = self.connection.lock().await;
        let value = serde_json::to_string(products).map_err(|err| {
            AppError::Internal(format!("serialize cache product list failed: {err}"))
        })?;
        let _: () = conn
            .set_ex(Self::key_list(), value, self.ttl_seconds)
            .await?;
        Ok(())
    }

    async fn invalidate_product(&self, product_id: Uuid) -> AppResult<()> {
        let mut conn = self.connection.lock().await;
        let _: () = conn.del(Self::key_product(product_id)).await?;
        Ok(())
    }

    async fn invalidate_product_list(&self) -> AppResult<()> {
        let mut conn = self.connection.lock().await;
        let _: () = conn.del(Self::key_list()).await?;
        Ok(())
    }
}
