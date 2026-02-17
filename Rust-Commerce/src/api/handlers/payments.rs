use actix_web::{web, HttpResponse};
use uuid::Uuid;

use crate::{api::middleware::jwt_auth::AuthContext, api::state::AppState, errors::AppResult};

pub async fn initiate(
    state: web::Data<AppState>,
    _auth: AuthContext,
    path: web::Path<Uuid>,
) -> AppResult<HttpResponse> {
    let payment = state.payment_service.initiate(path.into_inner()).await?;
    Ok(HttpResponse::Ok().json(payment))
}

pub async fn confirm(
    state: web::Data<AppState>,
    _auth: AuthContext,
    path: web::Path<Uuid>,
) -> AppResult<HttpResponse> {
    let payment = state.payment_service.confirm(path.into_inner()).await?;
    Ok(HttpResponse::Ok().json(payment))
}

pub async fn get_payment(
    state: web::Data<AppState>,
    _auth: AuthContext,
    path: web::Path<Uuid>,
) -> AppResult<HttpResponse> {
    let payment = state.payment_service.get_payment(path.into_inner()).await?;
    Ok(HttpResponse::Ok().json(payment))
}
