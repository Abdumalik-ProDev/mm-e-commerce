using MediatR;
using ECommerce.Core.Shared;

namespace ECommerce.Modules.Product.Application.Create;

public record CreateProductCommand(
    string Name,
    string Description,
    decimal Price,
    string Sku,
    int StockQuantity) : IRequest<Result<Guid>>;
