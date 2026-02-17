use std::{io, sync::Arc};

use actix_cors::Cors;
use actix_web::{middleware::Logger, web, App, HttpResponse, HttpServer};
use rust_commerce::{
    api::{middleware::jwt_auth::JwtAuth, routes, state::AppState},
    application::{
        auth_service::AuthService, cart_service::CartService, inventory_service::InventoryService,
        order_service::OrderService, payment_service::PaymentService,
        product_service::ProductService, user_service::UserService,
    },
    config::Settings,
    domain::{
        auth::{PasswordHasher, TokenService},
        payment::PaymentProvider,
        repositories::{
            CartRepository, InventoryRepository, OrderRepository, PaymentRepository,
            ProductRepository, RefreshTokenRepository, UserRepository,
        },
    },
    errors::AppResult,
    infrastructure::{
        cache::redis_product_cache::RedisProductCache,
        db::create_pg_pool,
        payments::FakePaymentProvider,
        repositories::{
            cart_repo::PostgresCartRepository, inventory_repo::PostgresInventoryRepository,
            order_repo::PostgresOrderRepository, payment_repo::PostgresPaymentRepository,
            product_repo::PostgresProductRepository, token_repo::PostgresRefreshTokenRepository,
            user_repo::PostgresUserRepository,
        },
        security::{jwt::JwtTokenService, password::ArgonPasswordHasher},
        tasks::spawn_background_workers,
    },
};
use tracing::info;
use tracing_subscriber::EnvFilter;

#[actix_web::main]
async fn main() -> io::Result<()> {
    if let Err(err) = run().await {
        eprintln!("application startup failed: {err}");
        return Err(io::Error::new(io::ErrorKind::Other, err.to_string()));
    }

    Ok(())
}

async fn run() -> AppResult<()> {
    let settings = Settings::from_env()?;

    tracing_subscriber::fmt()
        .with_env_filter(EnvFilter::new(settings.logging.level.clone()))
        .json()
        .init();

    let pool = create_pg_pool(&settings.database).await?;
    sqlx::migrate!("./migrations").run(&pool).await?;

    let product_cache = Arc::new(RedisProductCache::new(&settings.redis).await?);

    let user_repo: Arc<dyn UserRepository> = Arc::new(PostgresUserRepository::new(pool.clone()));
    let refresh_repo: Arc<dyn RefreshTokenRepository> =
        Arc::new(PostgresRefreshTokenRepository::new(pool.clone()));
    let product_repo: Arc<dyn ProductRepository> =
        Arc::new(PostgresProductRepository::new(pool.clone()));
    let cart_repo: Arc<dyn CartRepository> = Arc::new(PostgresCartRepository::new(pool.clone()));
    let order_repo: Arc<dyn OrderRepository> = Arc::new(PostgresOrderRepository::new(pool.clone()));
    let payment_repo: Arc<dyn PaymentRepository> =
        Arc::new(PostgresPaymentRepository::new(pool.clone()));
    let inventory_repo: Arc<dyn InventoryRepository> =
        Arc::new(PostgresInventoryRepository::new(pool));

    let password_hasher: Arc<dyn PasswordHasher> = Arc::new(ArgonPasswordHasher);
    let token_service: Arc<dyn TokenService> = Arc::new(JwtTokenService::new(&settings.auth));
    let payment_provider: Arc<dyn PaymentProvider> = Arc::new(FakePaymentProvider);

    let auth_service = Arc::new(AuthService::new(
        user_repo.clone(),
        refresh_repo.clone(),
        password_hasher,
        token_service.clone(),
    ));
    let user_service = Arc::new(UserService::new(user_repo));
    let product_service = Arc::new(ProductService::new(product_repo.clone(), product_cache));
    let cart_service = Arc::new(CartService::new(cart_repo.clone(), product_repo));
    let order_service = Arc::new(OrderService::new(
        order_repo.clone(),
        cart_repo,
        inventory_repo.clone(),
    ));
    let payment_service = Arc::new(PaymentService::new(
        payment_repo,
        order_repo,
        inventory_repo.clone(),
        payment_provider,
    ));
    let inventory_service = Arc::new(InventoryService::new(inventory_repo));

    spawn_background_workers(
        settings.background.clone(),
        order_service.clone(),
        refresh_repo.clone(),
    );

    let state = AppState {
        auth_service,
        user_service,
        product_service,
        cart_service,
        order_service,
        payment_service,
        inventory_service,
        token_service,
    };

    let bind = (settings.app.host, settings.app.port);
    info!(host = %bind.0, port = bind.1, "starting HTTP server");

    HttpServer::new(move || {
        let state = web::Data::new(state.clone());
        App::new()
            .app_data(state.clone())
            .wrap(Logger::default())
            .wrap(Cors::permissive())
            .route(
                "/health",
                web::get().to(|| async { HttpResponse::Ok().json("ok") }),
            )
            .service(
                web::scope("/api/v1")
                    .configure(routes::public_routes)
                    .service(
                        web::scope("")
                            .wrap(JwtAuth::new(state.token_service.clone()))
                            .configure(routes::protected_routes),
                    ),
            )
    })
    .bind(bind)?
    .run()
    .await?;

    Ok(())
}
