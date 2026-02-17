use std::sync::Arc;

use uuid::Uuid;

use crate::{
    domain::{
        cart::Cart,
        repositories::{CartRepository, ProductRepository},
    },
    errors::{AppError, AppResult},
};

#[derive(Clone)]
pub struct CartService {
    cart_repo: Arc<dyn CartRepository>,
    product_repo: Arc<dyn ProductRepository>,
}

impl CartService {
    pub fn new(
        cart_repo: Arc<dyn CartRepository>,
        product_repo: Arc<dyn ProductRepository>,
    ) -> Self {
        Self {
            cart_repo,
            product_repo,
        }
    }

    pub async fn get_cart(&self, user_id: Uuid) -> AppResult<Cart> {
        self.cart_repo.get_cart(user_id).await
    }

    pub async fn add_item(
        &self,
        user_id: Uuid,
        product_id: Uuid,
        quantity: i32,
    ) -> AppResult<Cart> {
        if quantity <= 0 {
            return Err(AppError::Validation("quantity must be > 0".into()));
        }

        let product = self
            .product_repo
            .find_product(product_id)
            .await?
            .ok_or_else(|| AppError::NotFound("product".into()))?;

        if !product.active {
            return Err(AppError::Conflict("product is not active".into()));
        }

        self.cart_repo
            .add_item(user_id, product_id, quantity, product.price_cents)
            .await
    }

    pub async fn update_item(
        &self,
        user_id: Uuid,
        item_id: Uuid,
        quantity: i32,
    ) -> AppResult<Cart> {
        if quantity <= 0 {
            return Err(AppError::Validation("quantity must be > 0".into()));
        }

        self.cart_repo.update_item(user_id, item_id, quantity).await
    }

    pub async fn remove_item(&self, user_id: Uuid, item_id: Uuid) -> AppResult<Cart> {
        self.cart_repo.remove_item(user_id, item_id).await
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use crate::{
        application::cart_service::CartService,
        domain::repositories::{MockCartRepository, MockProductRepository},
        errors::AppError,
    };
    use uuid::Uuid;

    #[actix_rt::test]
    async fn add_item_rejects_non_positive_quantity() {
        let cart_repo = MockCartRepository::new();
        let product_repo = MockProductRepository::new();
        let service = CartService::new(Arc::new(cart_repo), Arc::new(product_repo));

        let result = service.add_item(Uuid::new_v4(), Uuid::new_v4(), 0).await;

        assert!(matches!(result, Err(AppError::Validation(_))));
    }
}
