FROM mcr.microsoft.com/dotnet/aspnet:8.0 AS base
WORKDIR /app
EXPOSE 80
EXPOSE 443

FROM mcr.microsoft.com/dotnet/sdk:8.0 AS build
WORKDIR /src
COPY ["src/ECommerce.API/ECommerce.API.csproj", "src/ECommerce.API/"]
COPY ["src/ECommerce.Core/ECommerce.Core.csproj", "src/ECommerce.Core/"]
COPY ["src/ECommerce.Infrastructure/ECommerce.Infrastructure.csproj", "src/ECommerce.Infrastructure/"]
COPY ["src/Modules/ECommerce.Modules.User/ECommerce.Modules.User.csproj", "src/Modules/ECommerce.Modules.User/"]
COPY ["src/Modules/ECommerce.Modules.Product/ECommerce.Modules.Product.csproj", "src/Modules/ECommerce.Modules.Product/"]
COPY ["src/Modules/ECommerce.Modules.Cart/ECommerce.Modules.Cart.csproj", "src/Modules/ECommerce.Modules.Cart/"]
COPY ["src/Modules/ECommerce.Modules.Order/ECommerce.Modules.Order.csproj", "src/Modules/ECommerce.Modules.Order/"]
COPY ["src/Modules/ECommerce.Modules.Payment/ECommerce.Modules.Payment.csproj", "src/Modules/ECommerce.Modules.Payment/"]
COPY ["src/Modules/ECommerce.Modules.Inventory/ECommerce.Modules.Inventory.csproj", "src/Modules/ECommerce.Modules.Inventory/"]
RUN dotnet restore "src/ECommerce.API/ECommerce.API.csproj"
COPY . .
WORKDIR "/src/src/ECommerce.API"
RUN dotnet build "ECommerce.API.csproj" -c Release -o /app/build

FROM build AS publish
RUN dotnet publish "ECommerce.API.csproj" -c Release -o /app/publish /p:UseAppHost=false

FROM base AS final
WORKDIR /app
COPY --from=publish /app/publish .
ENTRYPOINT ["dotnet", "ECommerce.API.dll"]
