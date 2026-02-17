use async_trait::async_trait;
use sqlx::PgPool;
use uuid::Uuid;

use crate::{
    domain::{
        cart::{Cart, CartItem},
        repositories::CartRepository,
    },
    errors::AppResult,
};

#[derive(Debug, Clone)]
pub struct PostgresCartRepository {
    pool: PgPool,
}

impl PostgresCartRepository {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }

    async fn ensure_cart(&self, user_id: Uuid) -> AppResult<(Uuid, chrono::DateTime<chrono::Utc>)> {
        let rec = sqlx::query!(
            r#"
            INSERT INTO carts (id, user_id)
            VALUES ($1, $2)
            ON CONFLICT (user_id)
            DO UPDATE SET updated_at = NOW()
            RETURNING id, updated_at
            "#,
            Uuid::new_v4(),
            user_id,
        )
        .fetch_one(&self.pool)
        .await?;

        Ok((rec.id, rec.updated_at))
    }

    async fn load_items(&self, cart_id: Uuid) -> AppResult<Vec<CartItem>> {
        let rows = sqlx::query!(
            r#"
            SELECT id, cart_id, product_id, quantity, unit_price_cents
            FROM cart_items
            WHERE cart_id = $1
            ORDER BY id
            "#,
            cart_id
        )
        .fetch_all(&self.pool)
        .await?;

        Ok(rows
            .into_iter()
            .map(|row| CartItem {
                id: row.id,
                cart_id: row.cart_id,
                product_id: row.product_id,
                quantity: row.quantity,
                unit_price_cents: row.unit_price_cents,
            })
            .collect())
    }

    async fn load_cart(&self, user_id: Uuid) -> AppResult<Cart> {
        let (cart_id, updated_at) = self.ensure_cart(user_id).await?;
        let items = self.load_items(cart_id).await?;

        Ok(Cart {
            id: cart_id,
            user_id,
            updated_at,
            items,
        })
    }
}

#[async_trait]
impl CartRepository for PostgresCartRepository {
    async fn get_cart(&self, user_id: Uuid) -> AppResult<Cart> {
        self.load_cart(user_id).await
    }

    async fn add_item(
        &self,
        user_id: Uuid,
        product_id: Uuid,
        quantity: i32,
        unit_price_cents: i64,
    ) -> AppResult<Cart> {
        let (cart_id, _) = self.ensure_cart(user_id).await?;

        sqlx::query!(
            r#"
            INSERT INTO cart_items (id, cart_id, product_id, quantity, unit_price_cents)
            VALUES ($1, $2, $3, $4, $5)
            ON CONFLICT (cart_id, product_id)
            DO UPDATE SET
                quantity = cart_items.quantity + EXCLUDED.quantity,
                unit_price_cents = EXCLUDED.unit_price_cents
            "#,
            Uuid::new_v4(),
            cart_id,
            product_id,
            quantity,
            unit_price_cents,
        )
        .execute(&self.pool)
        .await?;

        self.load_cart(user_id).await
    }

    async fn update_item(&self, user_id: Uuid, item_id: Uuid, quantity: i32) -> AppResult<Cart> {
        sqlx::query!(
            r#"
            UPDATE cart_items
            SET quantity = $3
            WHERE id = $1
              AND cart_id = (SELECT id FROM carts WHERE user_id = $2)
            "#,
            item_id,
            user_id,
            quantity,
        )
        .execute(&self.pool)
        .await?;

        self.load_cart(user_id).await
    }

    async fn remove_item(&self, user_id: Uuid, item_id: Uuid) -> AppResult<Cart> {
        sqlx::query!(
            r#"
            DELETE FROM cart_items
            WHERE id = $1
              AND cart_id = (SELECT id FROM carts WHERE user_id = $2)
            "#,
            item_id,
            user_id,
        )
        .execute(&self.pool)
        .await?;

        self.load_cart(user_id).await
    }

    async fn clear_cart(&self, user_id: Uuid) -> AppResult<()> {
        sqlx::query!(
            r#"
            DELETE FROM cart_items
            WHERE cart_id = (SELECT id FROM carts WHERE user_id = $1)
            "#,
            user_id,
        )
        .execute(&self.pool)
        .await?;

        Ok(())
    }
}
