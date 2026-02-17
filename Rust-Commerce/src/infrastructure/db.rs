use sqlx::{postgres::PgPoolOptions, PgPool};

use crate::{config::DatabaseSettings, errors::AppResult};

pub async fn create_pg_pool(settings: &DatabaseSettings) -> AppResult<PgPool> {
    let pool = PgPoolOptions::new()
        .max_connections(settings.max_connections)
        .connect(&settings.url)
        .await?;

    Ok(pool)
}
