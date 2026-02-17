use actix_web::{web, HttpResponse};
use serde::Deserialize;
use uuid::Uuid;

use crate::{
    api::{
        middleware::{jwt_auth::AuthContext, rbac::require_admin},
        state::AppState,
    },
    errors::AppResult,
};

#[derive(Debug, Deserialize)]
pub struct SetInventoryRequest {
    pub available: i32,
}

pub async fn get_inventory(
    state: web::Data<AppState>,
    auth: AuthContext,
    path: web::Path<Uuid>,
) -> AppResult<HttpResponse> {
    require_admin(&auth)?;
    let inventory = state
        .inventory_service
        .get_inventory(path.into_inner())
        .await?;
    Ok(HttpResponse::Ok().json(inventory))
}

pub async fn set_inventory(
    state: web::Data<AppState>,
    auth: AuthContext,
    path: web::Path<Uuid>,
    payload: web::Json<SetInventoryRequest>,
) -> AppResult<HttpResponse> {
    require_admin(&auth)?;
    let inventory = state
        .inventory_service
        .set_inventory(path.into_inner(), payload.available)
        .await?;
    Ok(HttpResponse::Ok().json(inventory))
}
