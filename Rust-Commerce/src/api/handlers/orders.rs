use actix_web::{web, HttpResponse};
use uuid::Uuid;

use crate::{
    api::{
        middleware::{jwt_auth::AuthContext, rbac::require_admin},
        state::AppState,
    },
    domain::user::Role,
    errors::AppResult,
};

pub async fn checkout(state: web::Data<AppState>, auth: AuthContext) -> AppResult<HttpResponse> {
    let order = state.order_service.checkout(auth.user_id).await?;
    Ok(HttpResponse::Created().json(order))
}

pub async fn get_order(
    state: web::Data<AppState>,
    auth: AuthContext,
    path: web::Path<Uuid>,
) -> AppResult<HttpResponse> {
    let is_admin = auth.role == Role::Admin;
    let order = state
        .order_service
        .get_order(auth.user_id, path.into_inner(), is_admin)
        .await?;
    Ok(HttpResponse::Ok().json(order))
}

pub async fn list_orders(state: web::Data<AppState>, auth: AuthContext) -> AppResult<HttpResponse> {
    let orders = state.order_service.list_user_orders(auth.user_id).await?;
    Ok(HttpResponse::Ok().json(orders))
}

pub async fn list_all_orders(
    state: web::Data<AppState>,
    auth: AuthContext,
) -> AppResult<HttpResponse> {
    require_admin(&auth)?;
    let orders = state.order_service.list_all_orders().await?;
    Ok(HttpResponse::Ok().json(orders))
}
