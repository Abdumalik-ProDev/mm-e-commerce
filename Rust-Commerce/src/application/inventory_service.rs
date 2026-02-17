use std::sync::Arc;

use uuid::Uuid;

use crate::{
    domain::{inventory::Inventory, repositories::InventoryRepository},
    errors::{AppError, AppResult},
};

#[derive(Clone)]
pub struct InventoryService {
    repo: Arc<dyn InventoryRepository>,
}

impl InventoryService {
    pub fn new(repo: Arc<dyn InventoryRepository>) -> Self {
        Self { repo }
    }

    pub async fn get_inventory(&self, product_id: Uuid) -> AppResult<Inventory> {
        self.repo
            .find_inventory(product_id)
            .await?
            .ok_or_else(|| AppError::NotFound("inventory".into()))
    }

    pub async fn set_inventory(&self, product_id: Uuid, available: i32) -> AppResult<Inventory> {
        if available < 0 {
            return Err(AppError::Validation("available must be >= 0".into()));
        }

        self.repo.set_inventory(product_id, available).await
    }
}
