using ECommerce.Domain.Common;

namespace ECommerce.Domain.Products;

public sealed class Product : AuditableEntity
{
    public string Sku { get; private set; } = string.Empty;
    public string Name { get; private set; } = string.Empty;
    public string Description { get; private set; } = string.Empty;
    public decimal Price { get; private set; }
    public bool IsActive { get; private set; } = true;

    private Product()
    {
    }

    public static Product Create(string sku, string name, string description, decimal price)
    {
        if (price <= 0)
        {
            throw new DomainException("Price must be greater than zero.");
        }

        return new Product
        {
            Sku = sku.Trim().ToUpperInvariant(),
            Name = name.Trim(),
            Description = description.Trim(),
            Price = price,
            IsActive = true
        };
    }

    public void Update(string name, string description, decimal price, bool isActive)
    {
        if (price <= 0)
        {
            throw new DomainException("Price must be greater than zero.");
        }

        Name = name.Trim();
        Description = description.Trim();
        Price = price;
        IsActive = isActive;
    }
}
