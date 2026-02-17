package com.example.ecommerce.shared.error

class AppException(val error: AppError) : RuntimeException(error.code)
