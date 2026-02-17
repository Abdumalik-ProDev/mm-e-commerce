using ECommerce.Modules.Inventory.DTO;

namespace ECommerce.Modules.Inventory.Service;

public interface IInventoryService
{
    Task<InventoryResponse> GetByProductIdAsync(Guid productId, CancellationToken cancellationToken = default);
    Task<InventoryResponse> UpdateAsync(Guid productId, UpdateInventoryRequest request, CancellationToken cancellationToken = default);
    Task ReserveAsync(Guid productId, int quantity, CancellationToken cancellationToken = default);
    Task ReleaseAsync(Guid productId, int quantity, CancellationToken cancellationToken = default);
    Task CommitReservedAsync(Guid productId, int quantity, CancellationToken cancellationToken = default);
}
