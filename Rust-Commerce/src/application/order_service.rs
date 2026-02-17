use std::sync::Arc;

use chrono::Utc;
use uuid::Uuid;

use crate::{
    domain::{
        order::{Order, OrderItem, OrderStatus},
        repositories::{CartRepository, InventoryRepository, OrderRepository},
    },
    errors::{AppError, AppResult},
};

#[derive(Clone)]
pub struct OrderService {
    order_repo: Arc<dyn OrderRepository>,
    cart_repo: Arc<dyn CartRepository>,
    inventory_repo: Arc<dyn InventoryRepository>,
}

impl OrderService {
    pub fn new(
        order_repo: Arc<dyn OrderRepository>,
        cart_repo: Arc<dyn CartRepository>,
        inventory_repo: Arc<dyn InventoryRepository>,
    ) -> Self {
        Self {
            order_repo,
            cart_repo,
            inventory_repo,
        }
    }

    pub async fn checkout(&self, user_id: Uuid) -> AppResult<Order> {
        let cart = self.cart_repo.get_cart(user_id).await?;
        if cart.items.is_empty() {
            return Err(AppError::Validation("cart is empty".into()));
        }

        let mut reserved = Vec::new();
        for item in &cart.items {
            let ok = self
                .inventory_repo
                .reserve_stock(item.product_id, item.quantity)
                .await?;
            if !ok {
                for (product_id, qty) in reserved {
                    self.inventory_repo.release_stock(product_id, qty).await?;
                }
                return Err(AppError::Conflict("insufficient inventory".into()));
            }
            reserved.push((item.product_id, item.quantity));
        }

        let order_items: Vec<OrderItem> = cart
            .items
            .iter()
            .map(|item| OrderItem {
                id: Uuid::new_v4(),
                order_id: Uuid::nil(),
                product_id: item.product_id,
                quantity: item.quantity,
                unit_price_cents: item.unit_price_cents,
            })
            .collect();

        let total_cents = order_items
            .iter()
            .map(|item| item.unit_price_cents * i64::from(item.quantity))
            .sum();

        let create_result = self
            .order_repo
            .create_order(
                user_id,
                OrderStatus::PendingPayment,
                &order_items,
                total_cents,
            )
            .await;

        match create_result {
            Ok(order) => {
                self.cart_repo.clear_cart(user_id).await?;
                Ok(order)
            }
            Err(err) => {
                for (product_id, qty) in reserved {
                    self.inventory_repo.release_stock(product_id, qty).await?;
                }
                Err(err)
            }
        }
    }

    pub async fn get_order(&self, user_id: Uuid, order_id: Uuid, admin: bool) -> AppResult<Order> {
        let order = self
            .order_repo
            .find_order(order_id)
            .await?
            .ok_or_else(|| AppError::NotFound("order".into()))?;
        if !admin && order.user_id != user_id {
            return Err(AppError::Forbidden);
        }
        Ok(order)
    }

    pub async fn list_user_orders(&self, user_id: Uuid) -> AppResult<Vec<Order>> {
        self.order_repo.list_orders_by_user(user_id).await
    }

    pub async fn list_all_orders(&self) -> AppResult<Vec<Order>> {
        self.order_repo.list_orders().await
    }

    pub async fn cancel_stale_orders(&self, stale_seconds: i64) -> AppResult<u64> {
        let before = Utc::now() - chrono::Duration::seconds(stale_seconds);
        let stale = self.order_repo.list_stale_pending_orders(before).await?;

        for order in &stale {
            self.order_repo
                .update_order_status(order.id, OrderStatus::Cancelled)
                .await?;
            for item in &order.items {
                self.inventory_repo
                    .release_stock(item.product_id, item.quantity)
                    .await?;
            }
        }

        Ok(stale.len() as u64)
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use chrono::Utc;
    use uuid::Uuid;

    use crate::{
        application::order_service::OrderService,
        domain::{
            cart::{Cart, CartItem},
            repositories::{MockCartRepository, MockInventoryRepository, MockOrderRepository},
        },
        errors::AppError,
    };

    #[actix_rt::test]
    async fn checkout_rejects_empty_cart() {
        let user_id = Uuid::new_v4();
        let mut cart_repo = MockCartRepository::new();
        let order_repo = MockOrderRepository::new();
        let inventory_repo = MockInventoryRepository::new();

        cart_repo.expect_get_cart().times(1).returning(move |_| {
            Ok(Cart {
                id: Uuid::new_v4(),
                user_id,
                updated_at: Utc::now(),
                items: vec![],
            })
        });

        let service = OrderService::new(
            Arc::new(order_repo),
            Arc::new(cart_repo),
            Arc::new(inventory_repo),
        );
        let result = service.checkout(user_id).await;
        assert!(matches!(result, Err(AppError::Validation(_))));
    }

    #[actix_rt::test]
    async fn checkout_rejects_when_stock_not_available() {
        let user_id = Uuid::new_v4();
        let product_id = Uuid::new_v4();
        let mut cart_repo = MockCartRepository::new();
        let order_repo = MockOrderRepository::new();
        let mut inventory_repo = MockInventoryRepository::new();

        cart_repo.expect_get_cart().times(1).returning(move |_| {
            Ok(Cart {
                id: Uuid::new_v4(),
                user_id,
                updated_at: Utc::now(),
                items: vec![CartItem {
                    id: Uuid::new_v4(),
                    cart_id: Uuid::new_v4(),
                    product_id,
                    quantity: 2,
                    unit_price_cents: 500,
                }],
            })
        });
        inventory_repo
            .expect_reserve_stock()
            .times(1)
            .returning(|_, _| Ok(false));

        let service = OrderService::new(
            Arc::new(order_repo),
            Arc::new(cart_repo),
            Arc::new(inventory_repo),
        );
        let result = service.checkout(user_id).await;
        assert!(matches!(result, Err(AppError::Conflict(_))));
    }
}
