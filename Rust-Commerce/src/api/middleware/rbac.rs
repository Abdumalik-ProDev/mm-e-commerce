use crate::{
    api::middleware::jwt_auth::AuthContext,
    domain::user::Role,
    errors::{AppError, AppResult},
};

pub fn require_admin(auth: &AuthContext) -> AppResult<()> {
    if auth.role != Role::Admin {
        return Err(AppError::Forbidden);
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use actix_web::{http::StatusCode, test, web, App, HttpResponse};

    use crate::{
        api::middleware::{
            jwt_auth::{AuthContext, JwtAuth},
            rbac::require_admin,
        },
        domain::{auth::MockTokenService, user::Role},
        errors::AppResult,
    };

    async fn admin_only(auth: AuthContext) -> AppResult<HttpResponse> {
        require_admin(&auth)?;
        Ok(HttpResponse::Ok().finish())
    }

    #[actix_rt::test]
    async fn customer_role_is_forbidden_on_admin_route() {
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
            App::new().service(
                web::scope("/api/v1").service(
                    web::scope("")
                        .wrap(JwtAuth::new(Arc::new(token_service)))
                        .route("/admin/check", web::get().to(admin_only)),
                ),
            ),
        )
        .await;

        let req = test::TestRequest::get()
            .uri("/api/v1/admin/check")
            .insert_header(("Authorization", "Bearer token"))
            .to_request();
        let resp = test::call_service(&app, req).await;
        assert_eq!(resp.status(), StatusCode::FORBIDDEN);
    }
}
