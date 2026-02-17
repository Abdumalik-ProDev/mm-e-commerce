use std::sync::Arc;

use uuid::Uuid;

use crate::{
    domain::{
        order::OrderStatus,
        payment::{Payment, PaymentProvider, PaymentStatus},
        repositories::{InventoryRepository, OrderRepository, PaymentRepository},
    },
    errors::{AppError, AppResult},
};

#[derive(Clone)]
pub struct PaymentService {
    payment_repo: Arc<dyn PaymentRepository>,
    order_repo: Arc<dyn OrderRepository>,
    inventory_repo: Arc<dyn InventoryRepository>,
    provider: Arc<dyn PaymentProvider>,
}

impl PaymentService {
    pub fn new(
        payment_repo: Arc<dyn PaymentRepository>,
        order_repo: Arc<dyn OrderRepository>,
        inventory_repo: Arc<dyn InventoryRepository>,
        provider: Arc<dyn PaymentProvider>,
    ) -> Self {
        Self {
            payment_repo,
            order_repo,
            inventory_repo,
            provider,
        }
    }

    pub async fn initiate(&self, order_id: Uuid) -> AppResult<Payment> {
        let order = self
            .order_repo
            .find_order(order_id)
            .await?
            .ok_or_else(|| AppError::NotFound("order".into()))?;

        if order.status != OrderStatus::PendingPayment {
            return Err(AppError::Conflict("order is not pending payment".into()));
        }

        if let Some(payment) = self.payment_repo.find_by_order_id(order_id).await? {
            return Ok(payment);
        }

        let provider_result = self
            .provider
            .initiate_payment(order_id, order.total_cents)
            .await?;

        let status = if provider_result.authorized {
            PaymentStatus::Authorized
        } else {
            PaymentStatus::Initiated
        };

        self.payment_repo
            .create_payment(
                order_id,
                order.total_cents,
                status,
                Some(&provider_result.provider_reference),
            )
            .await
    }

    pub async fn confirm(&self, order_id: Uuid) -> AppResult<Payment> {
        let payment = self
            .payment_repo
            .find_by_order_id(order_id)
            .await?
            .ok_or_else(|| AppError::NotFound("payment".into()))?;

        let provider_reference = payment
            .provider_reference
            .clone()
            .ok_or_else(|| AppError::Internal("missing provider reference".into()))?;

        let confirmed = self.provider.confirm_payment(&provider_reference).await?;
        if !confirmed {
            self.payment_repo
                .update_payment_status(order_id, PaymentStatus::Failed, Some(&provider_reference))
                .await?;
            return Err(AppError::Conflict("payment confirmation failed".into()));
        }

        self.payment_repo
            .update_payment_status(order_id, PaymentStatus::Captured, Some(&provider_reference))
            .await?;
        self.order_repo
            .update_order_status(order_id, OrderStatus::Paid)
            .await?;

        let order = self
            .order_repo
            .find_order(order_id)
            .await?
            .ok_or_else(|| AppError::NotFound("order".into()))?;

        for item in &order.items {
            self.inventory_repo
                .consume_reserved_stock(item.product_id, item.quantity)
                .await?;
        }

        self.payment_repo
            .find_by_order_id(order_id)
            .await?
            .ok_or_else(|| AppError::NotFound("payment".into()))
    }

    pub async fn get_payment(&self, order_id: Uuid) -> AppResult<Payment> {
        self.payment_repo
            .find_by_order_id(order_id)
            .await?
            .ok_or_else(|| AppError::NotFound("payment".into()))
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use chrono::Utc;
    use uuid::Uuid;

    use crate::{
        application::payment_service::PaymentService,
        domain::{
            order::{Order, OrderItem, OrderStatus},
            payment::{MockPaymentProvider, Payment, PaymentStatus, ProviderResult},
            repositories::{MockInventoryRepository, MockOrderRepository, MockPaymentRepository},
        },
    };

    #[actix_rt::test]
    async fn confirm_marks_order_paid() {
        let order_id = Uuid::new_v4();
        let user_id = Uuid::new_v4();
        let product_id = Uuid::new_v4();

        let mut payment_repo = MockPaymentRepository::new();
        let mut order_repo = MockOrderRepository::new();
        let mut inventory_repo = MockInventoryRepository::new();
        let mut provider = MockPaymentProvider::new();

        let payment = Payment {
            id: Uuid::new_v4(),
            order_id,
            status: PaymentStatus::Authorized,
            amount_cents: 1200,
            provider_reference: Some("ref123".into()),
            created_at: Utc::now(),
            updated_at: Utc::now(),
        };

        let order = Order {
            id: order_id,
            user_id,
            status: OrderStatus::PendingPayment,
            total_cents: 1200,
            created_at: Utc::now(),
            updated_at: Utc::now(),
            items: vec![OrderItem {
                id: Uuid::new_v4(),
                order_id,
                product_id,
                quantity: 1,
                unit_price_cents: 1200,
            }],
        };

        payment_repo.expect_find_by_order_id().times(2).returning({
            let payment = payment.clone();
            move |_| Ok(Some(payment.clone()))
        });
        payment_repo
            .expect_update_payment_status()
            .times(1)
            .returning(|_, _, _| Ok(()));

        provider
            .expect_confirm_payment()
            .times(1)
            .returning(|_| Ok(true));

        order_repo
            .expect_update_order_status()
            .times(1)
            .returning(|_, _| Ok(()));
        order_repo.expect_find_order().times(1).returning({
            let order = order.clone();
            move |_| Ok(Some(order.clone()))
        });

        inventory_repo
            .expect_consume_reserved_stock()
            .times(1)
            .returning(|_, _| Ok(()));

        let service = PaymentService::new(
            Arc::new(payment_repo),
            Arc::new(order_repo),
            Arc::new(inventory_repo),
            Arc::new(provider),
        );

        let result = service.confirm(order_id).await.expect("confirm payment");
        assert_eq!(result.order_id, order_id);
    }

    #[actix_rt::test]
    async fn initiate_creates_payment() {
        let order_id = Uuid::new_v4();
        let mut payment_repo = MockPaymentRepository::new();
        let mut order_repo = MockOrderRepository::new();
        let inventory_repo = MockInventoryRepository::new();
        let mut provider = MockPaymentProvider::new();

        order_repo.expect_find_order().times(1).returning(move |_| {
            Ok(Some(Order {
                id: order_id,
                user_id: Uuid::new_v4(),
                status: OrderStatus::PendingPayment,
                total_cents: 1000,
                created_at: Utc::now(),
                updated_at: Utc::now(),
                items: vec![],
            }))
        });
        payment_repo
            .expect_find_by_order_id()
            .times(1)
            .returning(|_| Ok(None));
        provider
            .expect_initiate_payment()
            .times(1)
            .returning(|_, _| {
                Ok(ProviderResult {
                    provider_reference: "fake-ref".into(),
                    authorized: true,
                })
            });
        payment_repo.expect_create_payment().times(1).returning(
            |order_id, amount, _, provider_ref| {
                Ok(Payment {
                    id: Uuid::new_v4(),
                    order_id,
                    status: PaymentStatus::Authorized,
                    amount_cents: amount,
                    provider_reference: provider_ref.map(ToString::to_string),
                    created_at: Utc::now(),
                    updated_at: Utc::now(),
                })
            },
        );

        let service = PaymentService::new(
            Arc::new(payment_repo),
            Arc::new(order_repo),
            Arc::new(inventory_repo),
            Arc::new(provider),
        );

        let payment = service.initiate(order_id).await.expect("initiate");
        assert_eq!(payment.order_id, order_id);
    }
}
