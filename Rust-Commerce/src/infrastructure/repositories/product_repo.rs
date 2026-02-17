use async_trait::async_trait;
use sqlx::PgPool;
use uuid::Uuid;

use crate::{
    domain::{
        product::{NewProduct, Product, UpdateProduct},
        repositories::ProductRepository,
    },
    errors::AppResult,
};

#[derive(Debug, Clone)]
pub struct PostgresProductRepository {
    pool: PgPool,
}

impl PostgresProductRepository {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }
}

#[async_trait]
impl ProductRepository for PostgresProductRepository {
    async fn list_products(&self) -> AppResult<Vec<Product>> {
        let rows = sqlx::query!(
            r#"
            SELECT id, name, description, price_cents, active, created_at, updated_at
            FROM products
            ORDER BY created_at DESC
            "#
        )
        .fetch_all(&self.pool)
        .await?;

        Ok(rows
            .into_iter()
            .map(|rec| Product {
                id: rec.id,
                name: rec.name,
                description: rec.description,
                price_cents: rec.price_cents,
                active: rec.active,
                created_at: rec.created_at,
                updated_at: rec.updated_at,
            })
            .collect())
    }

    async fn find_product(&self, product_id: Uuid) -> AppResult<Option<Product>> {
        let row = sqlx::query!(
            r#"
            SELECT id, name, description, price_cents, active, created_at, updated_at
            FROM products
            WHERE id = $1
            "#,
            product_id
        )
        .fetch_optional(&self.pool)
        .await?;

        Ok(row.map(|rec| Product {
            id: rec.id,
            name: rec.name,
            description: rec.description,
            price_cents: rec.price_cents,
            active: rec.active,
            created_at: rec.created_at,
            updated_at: rec.updated_at,
        }))
    }

    async fn create_product(&self, payload: NewProduct) -> AppResult<Product> {
        let row = sqlx::query!(
            r#"
            INSERT INTO products (id, name, description, price_cents, active)
            VALUES ($1, $2, $3, $4, $5)
            RETURNING id, name, description, price_cents, active, created_at, updated_at
            "#,
            Uuid::new_v4(),
            payload.name,
            payload.description,
            payload.price_cents,
            payload.active,
        )
        .fetch_one(&self.pool)
        .await?;

        Ok(Product {
            id: row.id,
            name: row.name,
            description: row.description,
            price_cents: row.price_cents,
            active: row.active,
            created_at: row.created_at,
            updated_at: row.updated_at,
        })
    }

    async fn update_product(
        &self,
        product_id: Uuid,
        payload: UpdateProduct,
    ) -> AppResult<Option<Product>> {
        let row = sqlx::query!(
            r#"
            UPDATE products
            SET
                name = COALESCE($2, name),
                description = COALESCE($3, description),
                price_cents = COALESCE($4, price_cents),
                active = COALESCE($5, active),
                updated_at = NOW()
            WHERE id = $1
            RETURNING id, name, description, price_cents, active, created_at, updated_at
            "#,
            product_id,
            payload.name,
            payload.description,
            payload.price_cents,
            payload.active,
        )
        .fetch_optional(&self.pool)
        .await?;

        Ok(row.map(|rec| Product {
            id: rec.id,
            name: rec.name,
            description: rec.description,
            price_cents: rec.price_cents,
            active: rec.active,
            created_at: rec.created_at,
            updated_at: rec.updated_at,
        }))
    }

    async fn delete_product(&self, product_id: Uuid) -> AppResult<bool> {
        let result = sqlx::query!(
            r#"
            DELETE FROM products
            WHERE id = $1
            "#,
            product_id
        )
        .execute(&self.pool)
        .await?;

        Ok(result.rows_affected() > 0)
    }
}
