from __future__ import annotations

from functools import lru_cache
from typing import Literal

from pydantic import AnyHttpUrl, Field
from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    model_config = SettingsConfigDict(env_file=".env", env_file_encoding="utf-8", case_sensitive=False)

    app_name: str = "Py-Commerce"
    app_env: Literal["dev", "test", "prod"] = "dev"
    debug: bool = False
    api_prefix: str = "/api/v1"

    database_url: str = Field(default="postgresql+asyncpg://postgres:postgres@localhost:5432/pycommerce")
    redis_url: str = Field(default="redis://localhost:6379/0")

    jwt_secret_key: str = "Abdumalik-ProDev-is-the-best-swe-ever-and-its-a-secret-password-for-py-commerce"
    jwt_algorithm: str = "HS256"
    jwt_access_token_ttl_minutes: int = 15
    jwt_refresh_token_ttl_days: int = 7

    cors_origins: list[AnyHttpUrl] = []

    product_cache_ttl_seconds: int = 120
    refresh_blacklist_ttl_seconds: int = 604800
    reservation_ttl_seconds: int = 900

    arq_queue_name: str = "arq:queue"
    arq_job_timeout_seconds: int = 60

    low_stock_threshold: int = 5


@lru_cache(maxsize=1)
def get_settings() -> Settings:
    return Settings()