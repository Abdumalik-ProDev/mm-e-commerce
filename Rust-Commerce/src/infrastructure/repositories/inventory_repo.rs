use async_trait::async_trait;
use sqlx::PgPool;
use uuid::Uuid;

use crate::{
    domain::{inventory::Inventory, repositories::InventoryRepository},
    errors::AppResult,
};

#[derive(Debug, Clone)]
pub struct PostgresInventoryRepository {
    pool: PgPool,
}

impl PostgresInventoryRepository {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }
}

#[async_trait]
impl InventoryRepository for PostgresInventoryRepository {
    async fn find_inventory(&self, product_id: Uuid) -> AppResult<Option<Inventory>> {
        let row = sqlx::query!(
            r#"
            SELECT product_id, available, reserved, updated_at
            FROM inventory
            WHERE product_id = $1
            "#,
            product_id
        )
        .fetch_optional(&self.pool)
        .await?;

        Ok(row.map(|rec| Inventory {
            product_id: rec.product_id,
            available: rec.available,
            reserved: rec.reserved,
            updated_at: rec.updated_at,
        }))
    }

    async fn set_inventory(&self, product_id: Uuid, available: i32) -> AppResult<Inventory> {
        let row = sqlx::query!(
            r#"
            INSERT INTO inventory (product_id, available, reserved)
            VALUES ($1, $2, 0)
            ON CONFLICT (product_id)
            DO UPDATE SET available = $2, updated_at = NOW()
            RETURNING product_id, available, reserved, updated_at
            "#,
            product_id,
            available,
        )
        .fetch_one(&self.pool)
        .await?;

        Ok(Inventory {
            product_id: row.product_id,
            available: row.available,
            reserved: row.reserved,
            updated_at: row.updated_at,
        })
    }

    async fn reserve_stock(&self, product_id: Uuid, quantity: i32) -> AppResult<bool> {
        let result = sqlx::query!(
            r#"
            UPDATE inventory
            SET reserved = reserved + $2,
                updated_at = NOW()
            WHERE product_id = $1
              AND (available - reserved) >= $2
            "#,
            product_id,
            quantity,
        )
        .execute(&self.pool)
        .await?;

        Ok(result.rows_affected() > 0)
    }

    async fn release_stock(&self, product_id: Uuid, quantity: i32) -> AppResult<()> {
        sqlx::query!(
            r#"
            UPDATE inventory
            SET reserved = GREATEST(reserved - $2, 0),
                updated_at = NOW()
            WHERE product_id = $1
            "#,
            product_id,
            quantity,
        )
        .execute(&self.pool)
        .await?;

        Ok(())
    }

    async fn consume_reserved_stock(&self, product_id: Uuid, quantity: i32) -> AppResult<()> {
        sqlx::query!(
            r#"
            UPDATE inventory
            SET available = available - $2,
                reserved = reserved - $2,
                updated_at = NOW()
            WHERE product_id = $1
              AND reserved >= $2
            "#,
            product_id,
            quantity,
        )
        .execute(&self.pool)
        .await?;

        Ok(())
    }
}
