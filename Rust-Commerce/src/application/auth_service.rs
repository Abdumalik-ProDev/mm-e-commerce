use std::sync::Arc;

use chrono::Utc;
use serde::Serialize;
use uuid::Uuid;

use crate::{
    domain::{
        auth::{PasswordHasher, TokenPair, TokenService},
        repositories::{RefreshTokenRepository, UserRepository},
        user::{RefreshToken, Role, User},
    },
    errors::{AppError, AppResult},
};

#[derive(Clone)]
pub struct AuthService {
    user_repo: Arc<dyn UserRepository>,
    refresh_repo: Arc<dyn RefreshTokenRepository>,
    hasher: Arc<dyn PasswordHasher>,
    tokens: Arc<dyn TokenService>,
}

#[derive(Debug, Serialize)]
pub struct PublicUser {
    pub id: Uuid,
    pub email: String,
    pub role: Role,
}

#[derive(Debug, Serialize)]
pub struct AuthResult {
    pub user: PublicUser,
    pub tokens: TokenPair,
}

impl AuthService {
    pub fn new(
        user_repo: Arc<dyn UserRepository>,
        refresh_repo: Arc<dyn RefreshTokenRepository>,
        hasher: Arc<dyn PasswordHasher>,
        tokens: Arc<dyn TokenService>,
    ) -> Self {
        Self {
            user_repo,
            refresh_repo,
            hasher,
            tokens,
        }
    }

    pub async fn register(&self, email: &str, password: &str) -> AppResult<AuthResult> {
        let email = email.trim().to_lowercase();
        if email.is_empty() {
            return Err(AppError::Validation("email is required".into()));
        }
        if password.len() < 8 {
            return Err(AppError::Validation(
                "password must be at least 8 characters".into(),
            ));
        }

        if self.user_repo.find_by_email(&email).await?.is_some() {
            return Err(AppError::Conflict("email already exists".into()));
        }

        let hash = self.hasher.hash_password(password).await?;
        let user = self
            .user_repo
            .create_user(&email, &hash, Role::Customer)
            .await?;
        let tokens = self.tokens.issue_tokens(user.id, user.role.clone()).await?;

        self.persist_refresh_token(user.id, &tokens).await?;

        Ok(AuthResult {
            user: user.into(),
            tokens,
        })
    }

    pub async fn login(&self, email: &str, password: &str) -> AppResult<AuthResult> {
        let email = email.trim().to_lowercase();
        let user = self
            .user_repo
            .find_by_email(&email)
            .await?
            .ok_or(AppError::Unauthorized)?;

        let password_ok = self
            .hasher
            .verify_password(password, &user.password_hash)
            .await?;
        if !password_ok {
            return Err(AppError::Unauthorized);
        }

        let tokens = self.tokens.issue_tokens(user.id, user.role.clone()).await?;
        self.persist_refresh_token(user.id, &tokens).await?;

        Ok(AuthResult {
            user: user.into(),
            tokens,
        })
    }

    pub async fn refresh(&self, refresh_token: &str) -> AppResult<AuthResult> {
        let token_hash = self.tokens.hash_refresh_token(refresh_token).await?;
        let stored = self
            .refresh_repo
            .find_valid_by_hash(&token_hash)
            .await?
            .ok_or(AppError::Unauthorized)?;

        if stored.expires_at <= Utc::now() || stored.revoked_at.is_some() {
            return Err(AppError::Unauthorized);
        }

        let user = self
            .user_repo
            .find_by_id(stored.user_id)
            .await?
            .ok_or(AppError::Unauthorized)?;

        let tokens = self.tokens.issue_tokens(user.id, user.role.clone()).await?;
        self.refresh_repo.revoke_by_jti(stored.jti).await?;
        self.persist_refresh_token(user.id, &tokens).await?;

        Ok(AuthResult {
            user: user.into(),
            tokens,
        })
    }

    pub async fn logout(&self, user_id: Uuid) -> AppResult<()> {
        self.refresh_repo.revoke_all_for_user(user_id).await
    }

    pub async fn me(&self, user_id: Uuid) -> AppResult<PublicUser> {
        let user = self
            .user_repo
            .find_by_id(user_id)
            .await?
            .ok_or_else(|| AppError::NotFound("user".into()))?;
        Ok(user.into())
    }

    async fn persist_refresh_token(&self, user_id: Uuid, pair: &TokenPair) -> AppResult<()> {
        let token_hash = self.tokens.hash_refresh_token(&pair.refresh_token).await?;
        let token = RefreshToken {
            id: Uuid::new_v4(),
            user_id,
            token_hash,
            jti: pair.refresh_jti,
            expires_at: pair.refresh_expires_at,
            revoked_at: None,
            created_at: Utc::now(),
        };

        self.refresh_repo.save(&token).await
    }
}

impl From<User> for PublicUser {
    fn from(value: User) -> Self {
        Self {
            id: value.id,
            email: value.email,
            role: value.role,
        }
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use chrono::{Duration, Utc};
    use uuid::Uuid;

    use crate::{
        application::auth_service::AuthService,
        domain::{
            auth::{MockPasswordHasher, MockTokenService, TokenPair},
            repositories::{MockRefreshTokenRepository, MockUserRepository},
            user::{Role, User},
        },
        errors::AppError,
    };

    #[actix_rt::test]
    async fn register_rejects_duplicate_email() {
        let email = "customer@example.com".to_string();
        let mut user_repo = MockUserRepository::new();
        let refresh_repo = MockRefreshTokenRepository::new();
        let hasher = MockPasswordHasher::new();
        let tokens = MockTokenService::new();

        user_repo.expect_find_by_email().times(1).returning({
            let email = email.clone();
            move |_| {
                Ok(Some(User {
                    id: Uuid::new_v4(),
                    email: email.clone(),
                    password_hash: "hash".into(),
                    role: Role::Customer,
                    created_at: Utc::now(),
                }))
            }
        });

        let service = AuthService::new(
            Arc::new(user_repo),
            Arc::new(refresh_repo),
            Arc::new(hasher),
            Arc::new(tokens),
        );

        let result = service.register(&email, "password123").await;
        assert!(matches!(result, Err(AppError::Conflict(_))));
    }

    #[actix_rt::test]
    async fn login_rejects_invalid_password() {
        let email = "customer@example.com".to_string();
        let mut user_repo = MockUserRepository::new();
        let refresh_repo = MockRefreshTokenRepository::new();
        let mut hasher = MockPasswordHasher::new();
        let tokens = MockTokenService::new();

        user_repo.expect_find_by_email().times(1).returning({
            let email = email.clone();
            move |_| {
                Ok(Some(User {
                    id: Uuid::new_v4(),
                    email: email.clone(),
                    password_hash: "hash".into(),
                    role: Role::Customer,
                    created_at: Utc::now(),
                }))
            }
        });
        hasher
            .expect_verify_password()
            .times(1)
            .returning(|_, _| Ok(false));

        let service = AuthService::new(
            Arc::new(user_repo),
            Arc::new(refresh_repo),
            Arc::new(hasher),
            Arc::new(tokens),
        );

        let result = service.login(&email, "wrong-password").await;
        assert!(matches!(result, Err(AppError::Unauthorized)));
    }

    #[actix_rt::test]
    async fn refresh_rotates_refresh_tokens() {
        let user_id = Uuid::new_v4();
        let old_jti = Uuid::new_v4();
        let new_jti = Uuid::new_v4();
        let old_refresh = "old-refresh-token";
        let new_refresh = "new-refresh-token";

        let mut user_repo = MockUserRepository::new();
        let mut refresh_repo = MockRefreshTokenRepository::new();
        let hasher = MockPasswordHasher::new();
        let mut tokens = MockTokenService::new();

        tokens
            .expect_hash_refresh_token()
            .times(2)
            .returning(|token| Ok(format!("hashed-{token}")));
        refresh_repo
            .expect_find_valid_by_hash()
            .times(1)
            .returning(move |_| {
                Ok(Some(crate::domain::user::RefreshToken {
                    id: Uuid::new_v4(),
                    user_id,
                    token_hash: "hashed-old-refresh-token".into(),
                    jti: old_jti,
                    expires_at: Utc::now() + Duration::hours(1),
                    revoked_at: None,
                    created_at: Utc::now(),
                }))
            });
        user_repo.expect_find_by_id().times(1).returning(move |_| {
            Ok(Some(User {
                id: user_id,
                email: "customer@example.com".into(),
                password_hash: "hash".into(),
                role: Role::Customer,
                created_at: Utc::now(),
            }))
        });
        tokens
            .expect_issue_tokens()
            .times(1)
            .returning(move |_, _| {
                Ok(TokenPair {
                    access_token: "new-access".into(),
                    refresh_token: new_refresh.into(),
                    access_expires_at: Utc::now() + Duration::minutes(15),
                    refresh_expires_at: Utc::now() + Duration::days(7),
                    refresh_jti: new_jti,
                })
            });
        refresh_repo
            .expect_revoke_by_jti()
            .times(1)
            .returning(|_| Ok(()));
        refresh_repo.expect_save().times(1).returning(|_| Ok(()));

        let service = AuthService::new(
            Arc::new(user_repo),
            Arc::new(refresh_repo),
            Arc::new(hasher),
            Arc::new(tokens),
        );

        let result = service.refresh(old_refresh).await.expect("refresh");
        assert_eq!(result.tokens.refresh_token, new_refresh);
    }
}
