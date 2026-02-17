use async_trait::async_trait;
use chrono::{DateTime, Utc};
use uuid::Uuid;

use crate::{
    domain::{
        cart::Cart,
        inventory::Inventory,
        order::{Order, OrderItem, OrderStatus},
        payment::{Payment, PaymentStatus},
        product::{NewProduct, Product, UpdateProduct},
        user::{RefreshToken, Role, User},
    },
    errors::AppResult,
};

#[cfg_attr(test, mockall::automock)]
#[async_trait]
pub trait UserRepository: Send + Sync {
    async fn create_user(&self, email: &str, password_hash: &str, role: Role) -> AppResult<User>;
    async fn find_by_email(&self, email: &str) -> AppResult<Option<User>>;
    async fn find_by_id(&self, user_id: Uuid) -> AppResult<Option<User>>;
    async fn list_users(&self) -> AppResult<Vec<User>>;
}

#[cfg_attr(test, mockall::automock)]
#[async_trait]
pub trait RefreshTokenRepository: Send + Sync {
    async fn save(&self, token: &RefreshToken) -> AppResult<()>;
    async fn find_valid_by_hash(&self, token_hash: &str) -> AppResult<Option<RefreshToken>>;
    async fn revoke_by_jti(&self, jti: Uuid) -> AppResult<()>;
    async fn revoke_all_for_user(&self, user_id: Uuid) -> AppResult<()>;
    async fn delete_expired(&self, before: DateTime<Utc>) -> AppResult<u64>;
}

#[cfg_attr(test, mockall::automock)]
#[async_trait]
pub trait ProductRepository: Send + Sync {
    async fn list_products(&self) -> AppResult<Vec<Product>>;
    async fn find_product(&self, product_id: Uuid) -> AppResult<Option<Product>>;
    async fn create_product(&self, payload: NewProduct) -> AppResult<Product>;
    async fn update_product(
        &self,
        product_id: Uuid,
        payload: UpdateProduct,
    ) -> AppResult<Option<Product>>;
    async fn delete_product(&self, product_id: Uuid) -> AppResult<bool>;
}

#[cfg_attr(test, mockall::automock)]
#[async_trait]
pub trait CartRepository: Send + Sync {
    async fn get_cart(&self, user_id: Uuid) -> AppResult<Cart>;
    async fn add_item(
        &self,
        user_id: Uuid,
        product_id: Uuid,
        quantity: i32,
        unit_price_cents: i64,
    ) -> AppResult<Cart>;
    async fn update_item(&self, user_id: Uuid, item_id: Uuid, quantity: i32) -> AppResult<Cart>;
    async fn remove_item(&self, user_id: Uuid, item_id: Uuid) -> AppResult<Cart>;
    async fn clear_cart(&self, user_id: Uuid) -> AppResult<()>;
}

#[cfg_attr(test, mockall::automock)]
#[async_trait]
pub trait OrderRepository: Send + Sync {
    async fn create_order(
        &self,
        user_id: Uuid,
        status: OrderStatus,
        items: &[OrderItem],
        total_cents: i64,
    ) -> AppResult<Order>;
    async fn find_order(&self, order_id: Uuid) -> AppResult<Option<Order>>;
    async fn list_orders_by_user(&self, user_id: Uuid) -> AppResult<Vec<Order>>;
    async fn list_orders(&self) -> AppResult<Vec<Order>>;
    async fn update_order_status(&self, order_id: Uuid, status: OrderStatus) -> AppResult<()>;
    async fn list_stale_pending_orders(&self, before: DateTime<Utc>) -> AppResult<Vec<Order>>;
}

#[cfg_attr(test, mockall::automock)]
#[async_trait]
pub trait PaymentRepository: Send + Sync {
    async fn create_payment(
        &self,
        order_id: Uuid,
        amount_cents: i64,
        status: PaymentStatus,
        provider_reference: Option<&str>,
    ) -> AppResult<Payment>;
    async fn find_by_order_id(&self, order_id: Uuid) -> AppResult<Option<Payment>>;
    async fn update_payment_status(
        &self,
        order_id: Uuid,
        status: PaymentStatus,
        provider_reference: Option<&str>,
    ) -> AppResult<()>;
}

#[cfg_attr(test, mockall::automock)]
#[async_trait]
pub trait InventoryRepository: Send + Sync {
    async fn find_inventory(&self, product_id: Uuid) -> AppResult<Option<Inventory>>;
    async fn set_inventory(&self, product_id: Uuid, available: i32) -> AppResult<Inventory>;
    async fn reserve_stock(&self, product_id: Uuid, quantity: i32) -> AppResult<bool>;
    async fn release_stock(&self, product_id: Uuid, quantity: i32) -> AppResult<()>;
    async fn consume_reserved_stock(&self, product_id: Uuid, quantity: i32) -> AppResult<()>;
}
