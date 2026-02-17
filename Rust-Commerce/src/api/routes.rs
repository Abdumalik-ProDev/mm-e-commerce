use actix_web::web;

use crate::api::handlers::{auth, cart, inventory, orders, payments, products, users};

pub fn public_routes(cfg: &mut web::ServiceConfig) {
    cfg.service(
        web::scope("/auth")
            .route("/register", web::post().to(auth::register))
            .route("/login", web::post().to(auth::login))
            .route("/refresh", web::post().to(auth::refresh)),
    )
    .service(
        web::scope("/products")
            .route("", web::get().to(products::list_products))
            .route("/{product_id}", web::get().to(products::get_product)),
    );
}

pub fn protected_routes(cfg: &mut web::ServiceConfig) {
    cfg.service(web::scope("/auth").route("/logout", web::post().to(auth::logout)))
        .service(web::scope("/users").route("/me", web::get().to(users::me)))
        .service(
            web::scope("/cart")
                .route("", web::get().to(cart::get_cart))
                .route("/items", web::post().to(cart::add_item))
                .route("/items/{item_id}", web::patch().to(cart::update_item))
                .route("/items/{item_id}", web::delete().to(cart::remove_item)),
        )
        .service(
            web::scope("/orders")
                .route("/checkout", web::post().to(orders::checkout))
                .route("", web::get().to(orders::list_orders))
                .route("/{order_id}", web::get().to(orders::get_order)),
        )
        .service(
            web::scope("/payments")
                .route("/{order_id}", web::get().to(payments::get_payment))
                .route("/{order_id}/initiate", web::post().to(payments::initiate))
                .route("/{order_id}/confirm", web::post().to(payments::confirm)),
        )
        .service(
            web::scope("/admin")
                .service(web::scope("/users").route("", web::get().to(users::list_users)))
                .service(
                    web::scope("/products")
                        .route("", web::post().to(products::create_product))
                        .route("/{product_id}", web::patch().to(products::update_product))
                        .route("/{product_id}", web::delete().to(products::delete_product)),
                )
                .service(web::scope("/orders").route("", web::get().to(orders::list_all_orders)))
                .service(
                    web::scope("/inventory")
                        .route("/{product_id}", web::get().to(inventory::get_inventory))
                        .route("/{product_id}", web::patch().to(inventory::set_inventory)),
                ),
        );
}
