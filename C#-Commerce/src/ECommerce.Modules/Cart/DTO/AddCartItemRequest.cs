namespace ECommerce.Modules.Cart.DTO;

public sealed class AddCartItemRequest
{
    public Guid ProductId { get; set; }
    public int Quantity { get; set; }
}
