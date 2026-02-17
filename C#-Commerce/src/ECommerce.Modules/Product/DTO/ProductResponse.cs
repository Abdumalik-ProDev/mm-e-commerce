namespace ECommerce.Modules.Product.DTO;

public sealed class ProductResponse
{
    public required Guid Id { get; init; }
    public required string Sku { get; init; }
    public required string Name { get; init; }
    public required string Description { get; init; }
    public required decimal Price { get; init; }
    public required bool IsActive { get; init; }
}
