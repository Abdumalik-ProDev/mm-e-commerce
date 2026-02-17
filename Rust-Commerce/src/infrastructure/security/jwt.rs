use async_trait::async_trait;
use chrono::{DateTime, Duration, Utc};
use jsonwebtoken::{decode, encode, Algorithm, DecodingKey, EncodingKey, Header, Validation};
use sha2::{Digest, Sha256};
use uuid::Uuid;

use crate::{
    config::AuthSettings,
    domain::{
        auth::{AuthClaims, TokenPair, TokenService},
        user::Role,
    },
    errors::AppResult,
};

#[derive(Clone)]
pub struct JwtTokenService {
    access_encoding: EncodingKey,
    access_decoding: DecodingKey,
    refresh_encoding: EncodingKey,
    access_ttl_seconds: i64,
    refresh_ttl_seconds: i64,
}

impl JwtTokenService {
    pub fn new(settings: &AuthSettings) -> Self {
        Self {
            access_encoding: EncodingKey::from_secret(settings.access_secret.as_bytes()),
            access_decoding: DecodingKey::from_secret(settings.access_secret.as_bytes()),
            refresh_encoding: EncodingKey::from_secret(settings.refresh_secret.as_bytes()),
            access_ttl_seconds: settings.access_ttl_seconds,
            refresh_ttl_seconds: settings.refresh_ttl_seconds,
        }
    }

    fn build_claims(
        &self,
        user_id: Uuid,
        role: Role,
        expires_at: DateTime<Utc>,
        jti: Uuid,
    ) -> AuthClaims {
        AuthClaims {
            sub: user_id,
            role,
            exp: expires_at.timestamp() as usize,
            jti,
        }
    }
}

#[async_trait]
impl TokenService for JwtTokenService {
    async fn issue_tokens(&self, user_id: Uuid, role: Role) -> AppResult<TokenPair> {
        let access_expires_at = Utc::now() + Duration::seconds(self.access_ttl_seconds);
        let refresh_expires_at = Utc::now() + Duration::seconds(self.refresh_ttl_seconds);
        let access_jti = Uuid::new_v4();
        let refresh_jti = Uuid::new_v4();

        let access_claims = self.build_claims(user_id, role.clone(), access_expires_at, access_jti);
        let refresh_claims = self.build_claims(user_id, role, refresh_expires_at, refresh_jti);

        let access_token = encode(&Header::default(), &access_claims, &self.access_encoding)?;
        let refresh_token = encode(
            &Header::new(Algorithm::HS256),
            &refresh_claims,
            &self.refresh_encoding,
        )?;

        Ok(TokenPair {
            access_token,
            refresh_token,
            access_expires_at,
            refresh_expires_at,
            refresh_jti,
        })
    }

    async fn decode_access_token(&self, token: &str) -> AppResult<AuthClaims> {
        let mut validation = Validation::new(Algorithm::HS256);
        validation.validate_exp = true;
        let decoded = decode::<AuthClaims>(token, &self.access_decoding, &validation)?;
        Ok(decoded.claims)
    }

    async fn hash_refresh_token(&self, token: &str) -> AppResult<String> {
        let digest = Sha256::digest(token.as_bytes());
        Ok(format!("{digest:x}"))
    }
}
