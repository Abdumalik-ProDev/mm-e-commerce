use std::sync::Arc;

use chrono::Utc;
use tokio::time::{sleep, Duration};
use tracing::{error, info};

use crate::{
    application::order_service::OrderService, config::BackgroundSettings,
    domain::repositories::RefreshTokenRepository,
};

pub fn spawn_background_workers(
    settings: BackgroundSettings,
    order_service: Arc<OrderService>,
    refresh_repo: Arc<dyn RefreshTokenRepository>,
) {
    tokio::spawn(async move {
        loop {
            if let Err(err) = order_service
                .cancel_stale_orders(settings.stale_order_seconds)
                .await
            {
                error!(error = %err, "failed to cancel stale orders");
            }

            match refresh_repo.delete_expired(Utc::now()).await {
                Ok(deleted) => info!(deleted, "refresh token cleanup finished"),
                Err(err) => error!(error = %err, "refresh token cleanup failed"),
            }

            sleep(Duration::from_secs(settings.cleanup_interval_seconds)).await;
        }
    });
}
