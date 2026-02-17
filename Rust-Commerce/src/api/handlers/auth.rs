use actix_web::{web, HttpResponse};
use serde::Deserialize;
use validator::Validate;

use crate::{
    api::{middleware::jwt_auth::AuthContext, state::AppState},
    errors::{AppError, AppResult},
};

#[derive(Debug, Deserialize, Validate)]
pub struct RegisterRequest {
    #[validate(email)]
    pub email: String,
    #[validate(length(min = 8))]
    pub password: String,
}

#[derive(Debug, Deserialize, Validate)]
pub struct LoginRequest {
    #[validate(email)]
    pub email: String,
    #[validate(length(min = 8))]
    pub password: String,
}

#[derive(Debug, Deserialize, Validate)]
pub struct RefreshRequest {
    #[validate(length(min = 10))]
    pub refresh_token: String,
}

pub async fn register(
    state: web::Data<AppState>,
    payload: web::Json<RegisterRequest>,
) -> AppResult<HttpResponse> {
    payload
        .validate()
        .map_err(|e| AppError::Validation(e.to_string()))?;
    let result = state
        .auth_service
        .register(&payload.email, &payload.password)
        .await?;
    Ok(HttpResponse::Created().json(result))
}

pub async fn login(
    state: web::Data<AppState>,
    payload: web::Json<LoginRequest>,
) -> AppResult<HttpResponse> {
    payload
        .validate()
        .map_err(|e| AppError::Validation(e.to_string()))?;
    let result = state
        .auth_service
        .login(&payload.email, &payload.password)
        .await?;
    Ok(HttpResponse::Ok().json(result))
}

pub async fn refresh(
    state: web::Data<AppState>,
    payload: web::Json<RefreshRequest>,
) -> AppResult<HttpResponse> {
    payload
        .validate()
        .map_err(|e| AppError::Validation(e.to_string()))?;
    let result = state.auth_service.refresh(&payload.refresh_token).await?;
    Ok(HttpResponse::Ok().json(result))
}

pub async fn logout(state: web::Data<AppState>, auth: AuthContext) -> AppResult<HttpResponse> {
    state.auth_service.logout(auth.user_id).await?;
    Ok(HttpResponse::NoContent().finish())
}
