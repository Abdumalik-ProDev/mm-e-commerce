from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any


@dataclass
class AppError(Exception):
    message: str
    code: str = "app_error"
    status_code: int = 400
    details: dict[str, Any] = field(default_factory=dict)


class AuthError(AppError):
    def __init__(self, message: str = "Authentication failed", details: dict[str, Any] | None = None) -> None:
        super().__init__(message=message, code="auth_error", status_code=401, details=details or {})


class PermissionDeniedError(AppError):
    def __init__(self, message: str = "Permission denied", details: dict[str, Any] | None = None) -> None:
        super().__init__(message=message, code="permission_denied", status_code=403, details=details or {})


class NotFoundError(AppError):
    def __init__(self, message: str = "Resource not found", details: dict[str, Any] | None = None) -> None:
        super().__init__(message=message, code="not_found", status_code=404, details=details or {})


class ConflictError(AppError):
    def __init__(self, message: str = "Resource conflict", details: dict[str, Any] | None = None) -> None:
        super().__init__(message=message, code="conflict", status_code=409, details=details or {})


class ValidationError(AppError):
    def __init__(self, message: str = "Validation failed", details: dict[str, Any] | None = None) -> None:
        super().__init__(message=message, code="validation_error", status_code=422, details=details or {})


class ExternalServiceError(AppError):
    def __init__(self, message: str = "External service error", details: dict[str, Any] | None = None) -> None:
        super().__init__(message=message, code="external_service_error", status_code=502, details=details or {})


class InventoryError(AppError):
    def __init__(self, message: str = "Inventory error", details: dict[str, Any] | None = None) -> None:
        super().__init__(message=message, code="inventory_error", status_code=409, details=details or {})


class PaymentError(AppError):
    def __init__(self, message: str = "Payment error", details: dict[str, Any] | None = None) -> None:
        super().__init__(message=message, code="payment_error", status_code=402, details=details or {})
