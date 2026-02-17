use actix_web::{web, HttpResponse};
use serde::Deserialize;
use uuid::Uuid;

use crate::{api::middleware::jwt_auth::AuthContext, api::state::AppState, errors::AppResult};

#[derive(Debug, Deserialize)]
pub struct AddCartItemRequest {
    pub product_id: Uuid,
    pub quantity: i32,
}

#[derive(Debug, Deserialize)]
pub struct UpdateCartItemRequest {
    pub quantity: i32,
}

pub async fn get_cart(state: web::Data<AppState>, auth: AuthContext) -> AppResult<HttpResponse> {
    let cart = state.cart_service.get_cart(auth.user_id).await?;
    Ok(HttpResponse::Ok().json(cart))
}

pub async fn add_item(
    state: web::Data<AppState>,
    auth: AuthContext,
    payload: web::Json<AddCartItemRequest>,
) -> AppResult<HttpResponse> {
    let cart = state
        .cart_service
        .add_item(auth.user_id, payload.product_id, payload.quantity)
        .await?;
    Ok(HttpResponse::Ok().json(cart))
}

pub async fn update_item(
    state: web::Data<AppState>,
    auth: AuthContext,
    path: web::Path<Uuid>,
    payload: web::Json<UpdateCartItemRequest>,
) -> AppResult<HttpResponse> {
    let cart = state
        .cart_service
        .update_item(auth.user_id, path.into_inner(), payload.quantity)
        .await?;
    Ok(HttpResponse::Ok().json(cart))
}

pub async fn remove_item(
    state: web::Data<AppState>,
    auth: AuthContext,
    path: web::Path<Uuid>,
) -> AppResult<HttpResponse> {
    let cart = state
        .cart_service
        .remove_item(auth.user_id, path.into_inner())
        .await?;
    Ok(HttpResponse::Ok().json(cart))
}
