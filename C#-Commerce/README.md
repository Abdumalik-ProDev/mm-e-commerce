# Modular Monolith E-Commerce Backend

This is a production-ready Modular Monolith E-Commerce backend built with .NET 8, EF Core, PostgreSQL, and Redis.

## Architecture

The solution follows a Modular Monolith architecture where each module is a vertical slice with its own Domain, Application, Infrastructure, and Presentation layers.

- **API**: The entry point (Host).
- **Core**: Shared kernel with DDD building blocks.
- **Infrastructure**: Shared infrastructure implementation.
- **Modules**:
  - **User**: Authentication (JWT) and User management.
  - **Product**: Product catalog with Redis caching.
  - **Cart**: Shopping cart management (Scaffold).
  - **Order**: Order processing (Scaffold).
  - **Payment**: Payment processing (Scaffold).
    **Inventory**: Stock management (Scaffold).

## Stack

- **.NET 8**
- **ASP.NET Core Web API**
- **Entity Framework Core** (PostgreSQL)
- **Redis** (StackExchange.Redis)
- **MediatR** (CQRS)
- **FluentValidation**
- **Serilog**
- **Docker** & **Docker Compose**
- **xUnit** & **Moq**

## Getting Started

### Prerequisites

- Docker Desktop
- .NET 8 SDK (for local development)

### Running with Docker

1. Ensure Docker is running.
2. Run the following command:

```bash
docker-compose up --build
```

The API will be available at:

- Swagger UI: http://localhost:5000/swagger
- API: http://localhost:5000/api

### Local Development

1. Update `appsettings.json` connection strings if needed.
2. Run dependencies:
   ```bash
   docker-compose up postgres redis -d
   ```
3. Run the API:
   ```bash
   dotnet run --project src/ECommerce.API/ECommerce.API.csproj
   ```

## Key Features

- **JWT Authentication**: Secure API endpoints.
- **Role-Based Authorization**: Admin/Customer roles.
- **CQRS Pattern**: Using MediatR for clean separation of concerns.
- **Validation Pipeline**: Automatic command validation using FluentValidation behavior.
- **Global Exception Handling**: Centralized error handling using `IExceptionHandler`.
- **Result Pattern**: Functional error handling avoiding exceptions for flow control.
- **Redis Caching**: Decorator pattern implementation for Product repository.
- **Structured Logging**: Serilog configuration.

## Project Structure

```
src/
├── ECommerce.API             # API Host
├── ECommerce.Core            # Shared Domain Kernel
├── ECommerce.Infrastructure  # Shared Infrastructure
└── Modules/
    ├── ECommerce.Modules.User
    ├── ECommerce.Modules.Product
    └── ...
```
