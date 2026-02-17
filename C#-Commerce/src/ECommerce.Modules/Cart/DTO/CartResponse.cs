namespace ECommerce.Modules.Cart.DTO;

public sealed class CartResponse
{
    public required Guid CartId { get; init; }
    public required Guid UserId { get; init; }
    public required IReadOnlyCollection<CartItemResponse> Items { get; init; }
    public required decimal TotalAmount { get; init; }
}
