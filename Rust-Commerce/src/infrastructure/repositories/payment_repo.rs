use async_trait::async_trait;
use sqlx::PgPool;
use uuid::Uuid;

use crate::{
    domain::{
        payment::{Payment, PaymentStatus},
        repositories::PaymentRepository,
    },
    errors::{AppError, AppResult},
};

#[derive(Debug, Clone)]
pub struct PostgresPaymentRepository {
    pool: PgPool,
}

impl PostgresPaymentRepository {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }

    fn parse_status(raw: &str) -> AppResult<PaymentStatus> {
        PaymentStatus::from_str(raw)
            .ok_or_else(|| AppError::Internal(format!("invalid payment status in db: {raw}")))
    }
}

#[async_trait]
impl PaymentRepository for PostgresPaymentRepository {
    async fn create_payment(
        &self,
        order_id: Uuid,
        amount_cents: i64,
        status: PaymentStatus,
        provider_reference: Option<&str>,
    ) -> AppResult<Payment> {
        let row = sqlx::query!(
            r#"
            INSERT INTO payments (id, order_id, status, amount_cents, provider_reference)
            VALUES ($1, $2, $3, $4, $5)
            ON CONFLICT (order_id)
            DO UPDATE SET status = EXCLUDED.status, provider_reference = EXCLUDED.provider_reference, updated_at = NOW()
            RETURNING id, order_id, status, amount_cents, provider_reference, created_at, updated_at
            "#,
            Uuid::new_v4(),
            order_id,
            status.as_str(),
            amount_cents,
            provider_reference,
        )
        .fetch_one(&self.pool)
        .await?;

        Ok(Payment {
            id: row.id,
            order_id: row.order_id,
            status: Self::parse_status(&row.status)?,
            amount_cents: row.amount_cents,
            provider_reference: row.provider_reference,
            created_at: row.created_at,
            updated_at: row.updated_at,
        })
    }

    async fn find_by_order_id(&self, order_id: Uuid) -> AppResult<Option<Payment>> {
        let row = sqlx::query!(
            r#"
            SELECT id, order_id, status, amount_cents, provider_reference, created_at, updated_at
            FROM payments
            WHERE order_id = $1
            "#,
            order_id
        )
        .fetch_optional(&self.pool)
        .await?;

        Ok(row.map(|rec| Payment {
            id: rec.id,
            order_id: rec.order_id,
            status: Self::parse_status(&rec.status).unwrap_or(PaymentStatus::Failed),
            amount_cents: rec.amount_cents,
            provider_reference: rec.provider_reference,
            created_at: rec.created_at,
            updated_at: rec.updated_at,
        }))
    }

    async fn update_payment_status(
        &self,
        order_id: Uuid,
        status: PaymentStatus,
        provider_reference: Option<&str>,
    ) -> AppResult<()> {
        sqlx::query!(
            r#"
            UPDATE payments
            SET status = $2, provider_reference = COALESCE($3, provider_reference), updated_at = NOW()
            WHERE order_id = $1
            "#,
            order_id,
            status.as_str(),
            provider_reference,
        )
        .execute(&self.pool)
        .await?;

        Ok(())
    }
}
