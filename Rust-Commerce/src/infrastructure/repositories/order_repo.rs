use async_trait::async_trait;
use chrono::{DateTime, Utc};
use sqlx::PgPool;
use uuid::Uuid;

use crate::{
    domain::{
        order::{Order, OrderItem, OrderStatus},
        repositories::OrderRepository,
    },
    errors::{AppError, AppResult},
};

#[derive(Debug, Clone)]
pub struct PostgresOrderRepository {
    pool: PgPool,
}

impl PostgresOrderRepository {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }

    fn parse_status(raw: &str) -> AppResult<OrderStatus> {
        OrderStatus::from_str(raw)
            .ok_or_else(|| AppError::Internal(format!("invalid order status in db: {raw}")))
    }

    async fn load_items_for_order(&self, order_id: Uuid) -> AppResult<Vec<OrderItem>> {
        let rows = sqlx::query!(
            r#"
            SELECT id, order_id, product_id, quantity, unit_price_cents
            FROM order_items
            WHERE order_id = $1
            ORDER BY id
            "#,
            order_id
        )
        .fetch_all(&self.pool)
        .await?;

        Ok(rows
            .into_iter()
            .map(|item| OrderItem {
                id: item.id,
                order_id: item.order_id,
                product_id: item.product_id,
                quantity: item.quantity,
                unit_price_cents: item.unit_price_cents,
            })
            .collect())
    }
}

#[async_trait]
impl OrderRepository for PostgresOrderRepository {
    async fn create_order(
        &self,
        user_id: Uuid,
        status: OrderStatus,
        items: &[OrderItem],
        total_cents: i64,
    ) -> AppResult<Order> {
        let mut tx = self.pool.begin().await?;
        let order_id = Uuid::new_v4();

        let order_row = sqlx::query!(
            r#"
            INSERT INTO orders (id, user_id, status, total_cents)
            VALUES ($1, $2, $3, $4)
            RETURNING id, user_id, status, total_cents, created_at, updated_at
            "#,
            order_id,
            user_id,
            status.as_str(),
            total_cents,
        )
        .fetch_one(&mut *tx)
        .await?;

        for item in items {
            sqlx::query!(
                r#"
                INSERT INTO order_items (id, order_id, product_id, quantity, unit_price_cents)
                VALUES ($1, $2, $3, $4, $5)
                "#,
                Uuid::new_v4(),
                order_id,
                item.product_id,
                item.quantity,
                item.unit_price_cents,
            )
            .execute(&mut *tx)
            .await?;
        }

        tx.commit().await?;

        let loaded_items = self.load_items_for_order(order_id).await?;

        Ok(Order {
            id: order_row.id,
            user_id: order_row.user_id,
            status: Self::parse_status(&order_row.status)?,
            total_cents: order_row.total_cents,
            created_at: order_row.created_at,
            updated_at: order_row.updated_at,
            items: loaded_items,
        })
    }

    async fn find_order(&self, order_id: Uuid) -> AppResult<Option<Order>> {
        let row = sqlx::query!(
            r#"
            SELECT id, user_id, status, total_cents, created_at, updated_at
            FROM orders
            WHERE id = $1
            "#,
            order_id
        )
        .fetch_optional(&self.pool)
        .await?;

        let Some(row) = row else {
            return Ok(None);
        };

        let items = self.load_items_for_order(order_id).await?;

        Ok(Some(Order {
            id: row.id,
            user_id: row.user_id,
            status: Self::parse_status(&row.status)?,
            total_cents: row.total_cents,
            created_at: row.created_at,
            updated_at: row.updated_at,
            items,
        }))
    }

    async fn list_orders_by_user(&self, user_id: Uuid) -> AppResult<Vec<Order>> {
        let rows = sqlx::query!(
            r#"
            SELECT id, user_id, status, total_cents, created_at, updated_at
            FROM orders
            WHERE user_id = $1
            ORDER BY created_at DESC
            "#,
            user_id
        )
        .fetch_all(&self.pool)
        .await?;

        let mut out = Vec::with_capacity(rows.len());
        for row in rows {
            let items = self.load_items_for_order(row.id).await?;
            out.push(Order {
                id: row.id,
                user_id: row.user_id,
                status: Self::parse_status(&row.status)?,
                total_cents: row.total_cents,
                created_at: row.created_at,
                updated_at: row.updated_at,
                items,
            });
        }

        Ok(out)
    }

    async fn list_orders(&self) -> AppResult<Vec<Order>> {
        let rows = sqlx::query!(
            r#"
            SELECT id, user_id, status, total_cents, created_at, updated_at
            FROM orders
            ORDER BY created_at DESC
            "#
        )
        .fetch_all(&self.pool)
        .await?;

        let mut out = Vec::with_capacity(rows.len());
        for row in rows {
            let items = self.load_items_for_order(row.id).await?;
            out.push(Order {
                id: row.id,
                user_id: row.user_id,
                status: Self::parse_status(&row.status)?,
                total_cents: row.total_cents,
                created_at: row.created_at,
                updated_at: row.updated_at,
                items,
            });
        }

        Ok(out)
    }

    async fn update_order_status(&self, order_id: Uuid, status: OrderStatus) -> AppResult<()> {
        sqlx::query!(
            r#"
            UPDATE orders
            SET status = $2, updated_at = NOW()
            WHERE id = $1
            "#,
            order_id,
            status.as_str(),
        )
        .execute(&self.pool)
        .await?;

        Ok(())
    }

    async fn list_stale_pending_orders(&self, before: DateTime<Utc>) -> AppResult<Vec<Order>> {
        let rows = sqlx::query!(
            r#"
            SELECT id, user_id, status, total_cents, created_at, updated_at
            FROM orders
            WHERE status = 'pending_payment' AND created_at < $1
            ORDER BY created_at ASC
            "#,
            before
        )
        .fetch_all(&self.pool)
        .await?;

        let mut out = Vec::with_capacity(rows.len());
        for row in rows {
            let items = self.load_items_for_order(row.id).await?;
            out.push(Order {
                id: row.id,
                user_id: row.user_id,
                status: Self::parse_status(&row.status)?,
                total_cents: row.total_cents,
                created_at: row.created_at,
                updated_at: row.updated_at,
                items,
            });
        }

        Ok(out)
    }
}
