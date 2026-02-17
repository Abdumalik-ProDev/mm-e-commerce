using System;
using ECommerce.Core.Domain;

namespace ECommerce.Modules.Product.Domain;

public sealed class Product : BaseEntity, IAggregateRoot
{
    public string Name { get; private set; } = string.Empty;
    public string Description { get; private set; } = string.Empty;
    public decimal Price { get; private set; }
    public string Sku { get; private set; } = string.Empty;
    public int StockQuantity { get; private set; }

    private Product() { }

    public static Product Create(string name, string description, decimal price, string sku, int stockQuantity)
    {
        return new Product
        {
            Id = Guid.NewGuid(),
            Name = name,
            Description = description,
            Price = price,
            Sku = sku,
            StockQuantity = stockQuantity
        };
    }

    public void UpdateStock(int quantity)
    {
        StockQuantity = quantity;
        UpdateTimestamp();
    }
}
