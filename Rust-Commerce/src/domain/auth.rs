use async_trait::async_trait;
use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use uuid::Uuid;

use crate::{domain::user::Role, errors::AppResult};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AuthClaims {
    pub sub: Uuid,
    pub role: Role,
    pub exp: usize,
    pub jti: Uuid,
}

#[derive(Debug, Clone, Serialize)]
pub struct TokenPair {
    pub access_token: String,
    pub refresh_token: String,
    pub access_expires_at: DateTime<Utc>,
    pub refresh_expires_at: DateTime<Utc>,
    pub refresh_jti: Uuid,
}

#[cfg_attr(test, mockall::automock)]
#[async_trait]
pub trait PasswordHasher: Send + Sync {
    async fn hash_password(&self, plain: &str) -> AppResult<String>;
    async fn verify_password(&self, plain: &str, hash: &str) -> AppResult<bool>;
}

#[cfg_attr(test, mockall::automock)]
#[async_trait]
pub trait TokenService: Send + Sync {
    async fn issue_tokens(&self, user_id: Uuid, role: Role) -> AppResult<TokenPair>;
    async fn decode_access_token(&self, token: &str) -> AppResult<AuthClaims>;
    async fn hash_refresh_token(&self, token: &str) -> AppResult<String>;
}
