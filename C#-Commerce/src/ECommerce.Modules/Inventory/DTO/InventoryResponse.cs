namespace ECommerce.Modules.Inventory.DTO;

public sealed class InventoryResponse
{
    public required Guid ProductId { get; init; }
    public required int AvailableQuantity { get; init; }
    public required int ReservedQuantity { get; init; }
}
