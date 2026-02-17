use actix_web::{web, HttpResponse};
use serde::Deserialize;
use uuid::Uuid;

use crate::{
    api::{
        middleware::{jwt_auth::AuthContext, rbac::require_admin},
        state::AppState,
    },
    domain::product::{NewProduct, UpdateProduct},
    errors::AppResult,
};

#[derive(Debug, Deserialize)]
pub struct CreateProductRequest {
    pub name: String,
    pub description: String,
    pub price_cents: i64,
    pub active: bool,
}

#[derive(Debug, Deserialize)]
pub struct UpdateProductRequest {
    pub name: Option<String>,
    pub description: Option<String>,
    pub price_cents: Option<i64>,
    pub active: Option<bool>,
}

pub async fn list_products(state: web::Data<AppState>) -> AppResult<HttpResponse> {
    let products = state.product_service.list_products().await?;
    Ok(HttpResponse::Ok().json(products))
}

pub async fn get_product(
    state: web::Data<AppState>,
    path: web::Path<Uuid>,
) -> AppResult<HttpResponse> {
    let product = state.product_service.get_product(path.into_inner()).await?;
    Ok(HttpResponse::Ok().json(product))
}

pub async fn create_product(
    state: web::Data<AppState>,
    auth: AuthContext,
    payload: web::Json<CreateProductRequest>,
) -> AppResult<HttpResponse> {
    require_admin(&auth)?;
    let product = state
        .product_service
        .create_product(NewProduct {
            name: payload.name.clone(),
            description: payload.description.clone(),
            price_cents: payload.price_cents,
            active: payload.active,
        })
        .await?;

    Ok(HttpResponse::Created().json(product))
}

pub async fn update_product(
    state: web::Data<AppState>,
    auth: AuthContext,
    path: web::Path<Uuid>,
    payload: web::Json<UpdateProductRequest>,
) -> AppResult<HttpResponse> {
    require_admin(&auth)?;
    let product = state
        .product_service
        .update_product(
            path.into_inner(),
            UpdateProduct {
                name: payload.name.clone(),
                description: payload.description.clone(),
                price_cents: payload.price_cents,
                active: payload.active,
            },
        )
        .await?;
    Ok(HttpResponse::Ok().json(product))
}

pub async fn delete_product(
    state: web::Data<AppState>,
    auth: AuthContext,
    path: web::Path<Uuid>,
) -> AppResult<HttpResponse> {
    require_admin(&auth)?;
    state
        .product_service
        .delete_product(path.into_inner())
        .await?;
    Ok(HttpResponse::NoContent().finish())
}
