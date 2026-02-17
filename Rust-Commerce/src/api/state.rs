use std::sync::Arc;

use crate::{
    application::{
        auth_service::AuthService, cart_service::CartService, inventory_service::InventoryService,
        order_service::OrderService, payment_service::PaymentService,
        product_service::ProductService, user_service::UserService,
    },
    domain::auth::TokenService,
};

#[derive(Clone)]
pub struct AppState {
    pub auth_service: Arc<AuthService>,
    pub user_service: Arc<UserService>,
    pub product_service: Arc<ProductService>,
    pub cart_service: Arc<CartService>,
    pub order_service: Arc<OrderService>,
    pub payment_service: Arc<PaymentService>,
    pub inventory_service: Arc<InventoryService>,
    pub token_service: Arc<dyn TokenService>,
}
