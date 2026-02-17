use std::{env, net::IpAddr};

use dotenvy::dotenv;

use crate::errors::{AppError, AppResult};

#[derive(Debug, Clone)]
pub struct Settings {
    pub app: AppSettings,
    pub database: DatabaseSettings,
    pub redis: RedisSettings,
    pub auth: AuthSettings,
    pub background: BackgroundSettings,
    pub logging: LoggingSettings,
}

#[derive(Debug, Clone)]
pub struct AppSettings {
    pub host: IpAddr,
    pub port: u16,
}

#[derive(Debug, Clone)]
pub struct DatabaseSettings {
    pub url: String,
    pub max_connections: u32,
}

#[derive(Debug, Clone)]
pub struct RedisSettings {
    pub url: String,
    pub ttl_seconds: u64,
}

#[derive(Debug, Clone)]
pub struct AuthSettings {
    pub access_secret: String,
    pub refresh_secret: String,
    pub access_ttl_seconds: i64,
    pub refresh_ttl_seconds: i64,
}

#[derive(Debug, Clone)]
pub struct BackgroundSettings {
    pub stale_order_seconds: i64,
    pub cleanup_interval_seconds: u64,
}

#[derive(Debug, Clone)]
pub struct LoggingSettings {
    pub level: String,
}

impl Settings {
    pub fn from_env() -> AppResult<Self> {
        dotenv().ok();

        Ok(Self {
            app: AppSettings {
                host: env_var("APP_HOST")?
                    .parse()
                    .map_err(|_| AppError::Validation("APP_HOST is invalid".into()))?,
                port: parse_env("APP_PORT")?,
            },
            database: DatabaseSettings {
                url: env_var("DATABASE_URL")?,
                max_connections: parse_env("DATABASE_MAX_CONNECTIONS")?,
            },
            redis: RedisSettings {
                url: env_var("REDIS_URL")?,
                ttl_seconds: parse_env("REDIS_TTL_SECONDS")?,
            },
            auth: AuthSettings {
                access_secret: env_var("JWT_ACCESS_SECRET")?,
                refresh_secret: env_var("JWT_REFRESH_SECRET")?,
                access_ttl_seconds: parse_env("JWT_ACCESS_TTL_SECONDS")?,
                refresh_ttl_seconds: parse_env("JWT_REFRESH_TTL_SECONDS")?,
            },
            background: BackgroundSettings {
                stale_order_seconds: parse_env("STALE_ORDER_SECONDS")?,
                cleanup_interval_seconds: parse_env("BACKGROUND_CLEANUP_INTERVAL_SECONDS")?,
            },
            logging: LoggingSettings {
                level: env_var("RUST_LOG")?,
            },
        })
    }
}

fn env_var(key: &str) -> AppResult<String> {
    env::var(key).map_err(|_| AppError::Validation(format!("missing env var: {key}")))
}

fn parse_env<T>(key: &str) -> AppResult<T>
where
    T: std::str::FromStr,
{
    let raw = env_var(key)?;
    raw.parse()
        .map_err(|_| AppError::Validation(format!("invalid env var: {key}")))
}
