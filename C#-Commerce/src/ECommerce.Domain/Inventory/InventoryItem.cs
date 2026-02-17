using ECommerce.Domain.Common;

namespace ECommerce.Domain.Inventory;

public sealed class InventoryItem : AuditableEntity
{
    public Guid ProductId { get; private set; }
    public int AvailableQuantity { get; private set; }
    public int ReservedQuantity { get; private set; }
    public byte[] RowVersion { get; private set; } = Array.Empty<byte>();

    private InventoryItem()
    {
    }

    public static InventoryItem Create(Guid productId, int availableQuantity)
    {
        if (availableQuantity < 0)
        {
            throw new DomainException("Available quantity must be non-negative.");
        }

        return new InventoryItem
        {
            ProductId = productId,
            AvailableQuantity = availableQuantity,
            ReservedQuantity = 0
        };
    }

    public void Reserve(int quantity)
    {
        if (quantity <= 0)
        {
            throw new DomainException("Quantity must be greater than zero.");
        }

        if (AvailableQuantity < quantity)
        {
            throw new DomainException("Insufficient inventory.");
        }

        AvailableQuantity -= quantity;
        ReservedQuantity += quantity;
    }

    public void Release(int quantity)
    {
        if (quantity <= 0)
        {
            throw new DomainException("Quantity must be greater than zero.");
        }

        if (ReservedQuantity < quantity)
        {
            throw new DomainException("Cannot release more than reserved quantity.");
        }

        ReservedQuantity -= quantity;
        AvailableQuantity += quantity;
    }

    public void CommitReservation(int quantity)
    {
        if (quantity <= 0)
        {
            throw new DomainException("Quantity must be greater than zero.");
        }

        if (ReservedQuantity < quantity)
        {
            throw new DomainException("Cannot commit more than reserved quantity.");
        }

        ReservedQuantity -= quantity;
    }

    public void SetAvailableQuantity(int quantity)
    {
        if (quantity < 0)
        {
            throw new DomainException("Available quantity must be non-negative.");
        }

        AvailableQuantity = quantity;
    }
}
