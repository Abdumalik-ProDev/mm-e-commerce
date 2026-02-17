use actix_web::{web, HttpResponse};

use crate::{
    api::{
        middleware::{jwt_auth::AuthContext, rbac::require_admin},
        state::AppState,
    },
    errors::AppResult,
};

pub async fn me(state: web::Data<AppState>, auth: AuthContext) -> AppResult<HttpResponse> {
    let user = state.user_service.me(auth.user_id).await?;
    Ok(HttpResponse::Ok().json(user))
}

pub async fn list_users(state: web::Data<AppState>, auth: AuthContext) -> AppResult<HttpResponse> {
    require_admin(&auth)?;
    let users = state.user_service.list_users().await?;
    Ok(HttpResponse::Ok().json(users))
}
