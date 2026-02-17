use std::{
    future::{ready, Ready},
    rc::Rc,
    sync::Arc,
};

use actix_service::{Service, Transform};
use actix_web::{
    dev::{ServiceRequest, ServiceResponse},
    Error, FromRequest, HttpMessage, HttpRequest,
};
use futures_util::future::LocalBoxFuture;
use uuid::Uuid;

use crate::{
    domain::{auth::TokenService, user::Role},
    errors::{AppError, AppResult},
};

#[derive(Debug, Clone)]
pub struct AuthContext {
    pub user_id: Uuid,
    pub role: Role,
    pub jti: Uuid,
}

impl FromRequest for AuthContext {
    type Error = Error;
    type Future = Ready<Result<Self, Self::Error>>;

    fn from_request(req: &HttpRequest, _: &mut actix_web::dev::Payload) -> Self::Future {
        match req.extensions().get::<AuthContext>() {
            Some(ctx) => ready(Ok(ctx.clone())),
            None => ready(Err(AppError::Unauthorized.into())),
        }
    }
}

#[derive(Clone)]
pub struct JwtAuth {
    token_service: Arc<dyn TokenService>,
}

impl JwtAuth {
    pub fn new(token_service: Arc<dyn TokenService>) -> Self {
        Self { token_service }
    }
}

impl<S, B> Transform<S, ServiceRequest> for JwtAuth
where
    S: Service<ServiceRequest, Response = ServiceResponse<B>, Error = Error> + 'static,
    B: 'static,
{
    type Response = ServiceResponse<B>;
    type Error = Error;
    type InitError = ();
    type Transform = JwtAuthMiddleware<S>;
    type Future = Ready<Result<Self::Transform, Self::InitError>>;

    fn new_transform(&self, service: S) -> Self::Future {
        ready(Ok(JwtAuthMiddleware {
            service: Rc::new(service),
            token_service: self.token_service.clone(),
        }))
    }
}

pub struct JwtAuthMiddleware<S> {
    service: Rc<S>,
    token_service: Arc<dyn TokenService>,
}

impl<S, B> Service<ServiceRequest> for JwtAuthMiddleware<S>
where
    S: Service<ServiceRequest, Response = ServiceResponse<B>, Error = Error> + 'static,
    B: 'static,
{
    type Response = ServiceResponse<B>;
    type Error = Error;
    type Future = LocalBoxFuture<'static, Result<Self::Response, Self::Error>>;

    actix_service::forward_ready!(service);

    fn call(&self, req: ServiceRequest) -> Self::Future {
        let token_service = self.token_service.clone();
        let service = self.service.clone();

        Box::pin(async move {
            let token = extract_bearer_token(req.headers())?;
            let claims = token_service.decode_access_token(&token).await?;

            req.extensions_mut().insert(AuthContext {
                user_id: claims.sub,
                role: claims.role,
                jti: claims.jti,
            });

            service.call(req).await
        })
    }
}

fn extract_bearer_token(headers: &actix_web::http::header::HeaderMap) -> AppResult<String> {
    let value = headers
        .get(actix_web::http::header::AUTHORIZATION)
        .ok_or(AppError::Unauthorized)?
        .to_str()
        .map_err(|_| AppError::Unauthorized)?;

    if !value.starts_with("Bearer ") {
        return Err(AppError::Unauthorized);
    }

    Ok(value.trim_start_matches("Bearer ").to_string())
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use actix_web::{http::StatusCode, test, web, App, HttpResponse};

    use crate::{
        api::middleware::jwt_auth::JwtAuth,
        domain::{auth::MockTokenService, user::Role},
    };

    #[actix_rt::test]
    async fn rejects_missing_auth_header() {
        let token_service = Arc::new(MockTokenService::new());

        let app = test::init_service(App::new().wrap(JwtAuth::new(token_service)).route(
            "/protected",
            web::get().to(|| async { HttpResponse::Ok().finish() }),
        ))
        .await;

        let req = test::TestRequest::get().uri("/protected").to_request();
        let resp = test::call_service(&app, req).await;

        assert_eq!(resp.status(), StatusCode::UNAUTHORIZED);
    }

    #[actix_rt::test]
    async fn allows_valid_auth_header() {
        let mut token_service = MockTokenService::new();
        token_service
            .expect_decode_access_token()
            .times(1)
            .returning(|_| {
                Ok(crate::domain::auth::AuthClaims {
                    sub: uuid::Uuid::new_v4(),
                    role: Role::Customer,
                    exp: usize::MAX,
                    jti: uuid::Uuid::new_v4(),
                })
            });

        let app = test::init_service(
            App::new()
                .wrap(JwtAuth::new(Arc::new(token_service)))
                .route(
                    "/protected",
                    web::get().to(|| async { HttpResponse::Ok().finish() }),
                ),
        )
        .await;

        let req = test::TestRequest::get()
            .uri("/protected")
            .insert_header(("Authorization", "Bearer token"))
            .to_request();
        let resp = test::call_service(&app, req).await;

        assert_eq!(resp.status(), StatusCode::OK);
    }
}
