from __future__ import annotations

from enum import StrEnum


class Permission(StrEnum):
    USERS_READ = "users:read"
    USERS_WRITE = "users:write"
    PRODUCTS_READ = "products:read"
    PRODUCTS_WRITE = "products:write"
    CARTS_WRITE = "carts:write"
    ORDERS_READ = "orders:read"
    ORDERS_WRITE = "orders:write"
    PAYMENTS_WRITE = "payments:write"
    INVENTORY_READ = "inventory:read"
    INVENTORY_WRITE = "inventory:write"


DEFAULT_ROLE_PERMISSIONS: dict[str, set[Permission]] = {
    "customer": {
        Permission.PRODUCTS_READ,
        Permission.CARTS_WRITE,
        Permission.ORDERS_READ,
        Permission.ORDERS_WRITE,
        Permission.PAYMENTS_WRITE,
    },
    "admin": set(Permission),
    "ops": {
        Permission.PRODUCTS_READ,
        Permission.PRODUCTS_WRITE,
        Permission.INVENTORY_READ,
        Permission.INVENTORY_WRITE,
        Permission.ORDERS_READ,
    },
}
