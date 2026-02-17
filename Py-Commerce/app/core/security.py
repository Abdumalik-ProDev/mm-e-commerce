from __future__ import annotations

from datetime import UTC, datetime, timedelta
from uuid import uuid4

from jose import JWTError, jwt
from passlib.context import CryptContext

from app.core.config import Settings
from app.core.exceptions import AuthError

pwd_context = CryptContext(schemes=["argon2"], deprecated="auto")


class TokenPayload(dict):
    pass


def hash_password(plain_password: str) -> str:
    return pwd_context.hash(plain_password)


def verify_password(plain_password: str, password_hash: str) -> bool:
    return pwd_context.verify(plain_password, password_hash)


def _build_claims(subject: str, token_type: str, ttl: timedelta, settings: Settings, jti: str | None = None) -> dict[str, str | int]:
    now = datetime.now(tz=UTC)
    expires_at = now + ttl
    claims: dict[str, str | int] = {
        "sub": subject,
        "type": token_type,
        "iat": int(now.timestamp()),
        "exp": int(expires_at.timestamp()),
        "jti": jti or str(uuid4()),
    }
    return claims


def create_access_token(subject: str, settings: Settings) -> str:
    claims = _build_claims(
        subject=subject,
        token_type="access",
        ttl=timedelta(minutes=settings.jwt_access_token_ttl_minutes),
        settings=settings,
    )
    return jwt.encode(claims, settings.jwt_secret_key, algorithm=settings.jwt_algorithm)


def create_refresh_token(subject: str, settings: Settings, *, jti: str | None = None) -> tuple[str, str, datetime]:
    now = datetime.now(tz=UTC)
    expires_at = now + timedelta(days=settings.jwt_refresh_token_ttl_days)
    claims = _build_claims(
        subject=subject,
        token_type="refresh",
        ttl=timedelta(days=settings.jwt_refresh_token_ttl_days),
        settings=settings,
        jti=jti,
    )
    token = jwt.encode(claims, settings.jwt_secret_key, algorithm=settings.jwt_algorithm)
    return token, str(claims["jti"]), expires_at


def decode_token(token: str, settings: Settings) -> dict[str, str | int]:
    try:
        payload = jwt.decode(token, settings.jwt_secret_key, algorithms=[settings.jwt_algorithm])
    except JWTError as exc:
        raise AuthError("Invalid token") from exc
    return payload


def get_refresh_jti(refresh_token: str, settings: Settings) -> tuple[str, str]:
    payload = decode_token(refresh_token, settings)
    if payload.get("type") != "refresh":
        raise AuthError("Invalid refresh token")
    sub = payload.get("sub")
    jti = payload.get("jti")
    if not isinstance(sub, str) or not isinstance(jti, str):
        raise AuthError("Invalid refresh token payload")
    return sub, jti
