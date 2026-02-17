namespace ECommerce.Modules.Cart.DTO;

public sealed class CartItemResponse
{
    public required Guid ItemId { get; init; }
    public required Guid ProductId { get; init; }
    public required int Quantity { get; init; }
    public required decimal UnitPrice { get; init; }
    public required decimal TotalPrice { get; init; }
}
