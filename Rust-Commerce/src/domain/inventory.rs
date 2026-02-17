use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use uuid::Uuid;

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Inventory {
    pub product_id: Uuid,
    pub available: i32,
    pub reserved: i32,
    pub updated_at: DateTime<Utc>,
}
