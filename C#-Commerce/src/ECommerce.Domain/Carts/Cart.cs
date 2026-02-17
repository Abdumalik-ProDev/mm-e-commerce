using ECommerce.Domain.Common;

namespace ECommerce.Domain.Carts;

public sealed class Cart : AuditableEntity
{
    public Guid UserId { get; private set; }
    public ICollection<CartItem> Items { get; private set; } = new List<CartItem>();

    private Cart()
    {
    }

    public static Cart Create(Guid userId)
    {
        return new Cart { UserId = userId };
    }

    public void AddOrUpdateItem(Guid productId, int quantity, decimal unitPrice)
    {
        if (quantity <= 0)
        {
            throw new DomainException("Quantity must be greater than zero.");
        }

        var existingItem = Items.FirstOrDefault(item => item.ProductId == productId);
        if (existingItem is null)
        {
            Items.Add(CartItem.Create(Id, productId, quantity, unitPrice));
            return;
        }

        existingItem.UpdateQuantity(quantity);
        existingItem.UpdateUnitPrice(unitPrice);
    }

    public void RemoveItem(Guid itemId)
    {
        var item = Items.FirstOrDefault(x => x.Id == itemId);
        if (item is not null)
        {
            Items.Remove(item);
        }
    }

    public void Clear() => Items.Clear();
}
