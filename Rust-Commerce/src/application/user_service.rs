use std::sync::Arc;

use uuid::Uuid;

use crate::{
    application::auth_service::PublicUser,
    domain::repositories::UserRepository,
    errors::{AppError, AppResult},
};

#[derive(Clone)]
pub struct UserService {
    repo: Arc<dyn UserRepository>,
}

impl UserService {
    pub fn new(repo: Arc<dyn UserRepository>) -> Self {
        Self { repo }
    }

    pub async fn me(&self, user_id: Uuid) -> AppResult<PublicUser> {
        let user = self
            .repo
            .find_by_id(user_id)
            .await?
            .ok_or_else(|| AppError::NotFound("user".into()))?;

        Ok(PublicUser {
            id: user.id,
            email: user.email,
            role: user.role,
        })
    }

    pub async fn list_users(&self) -> AppResult<Vec<PublicUser>> {
        let users = self.repo.list_users().await?;
        Ok(users
            .into_iter()
            .map(|user| PublicUser {
                id: user.id,
                email: user.email,
                role: user.role,
            })
            .collect())
    }
}
