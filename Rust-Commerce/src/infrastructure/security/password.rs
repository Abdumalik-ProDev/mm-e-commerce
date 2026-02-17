use argon2::{Argon2, PasswordHash, PasswordHasher as _, PasswordVerifier};
use async_trait::async_trait;
use password_hash::SaltString;
use rand_core::OsRng;

use crate::{domain::auth::PasswordHasher, errors::AppResult};

#[derive(Debug, Default)]
pub struct ArgonPasswordHasher;

#[async_trait]
impl PasswordHasher for ArgonPasswordHasher {
    async fn hash_password(&self, plain: &str) -> AppResult<String> {
        let salt = SaltString::generate(&mut OsRng);
        let hash = Argon2::default().hash_password(plain.as_bytes(), &salt)?;
        Ok(hash.to_string())
    }

    async fn verify_password(&self, plain: &str, hash: &str) -> AppResult<bool> {
        let parsed = PasswordHash::new(hash)?;
        Ok(Argon2::default()
            .verify_password(plain.as_bytes(), &parsed)
            .is_ok())
    }
}
