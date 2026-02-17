using ECommerce.Application.Abstractions;
using ECommerce.Domain.Common;
using ECommerce.Domain.Inventory;
using ECommerce.Modules.Inventory.DTO;
using ECommerce.Modules.Inventory.Repository;

namespace ECommerce.Modules.Inventory.Service;

public sealed class InventoryService : IInventoryService
{
    private readonly IInventoryRepository _inventoryRepository;
    private readonly IUnitOfWork _unitOfWork;

    public InventoryService(IInventoryRepository inventoryRepository, IUnitOfWork unitOfWork)
    {
        _inventoryRepository = inventoryRepository;
        _unitOfWork = unitOfWork;
    }

    public async Task<InventoryResponse> GetByProductIdAsync(Guid productId, CancellationToken cancellationToken = default)
    {
        var inventory = await _inventoryRepository.GetByProductIdAsync(productId, cancellationToken)
            ?? throw new DomainException("Inventory not found for product.");

        return Map(inventory);
    }

    public async Task<InventoryResponse> UpdateAsync(Guid productId, UpdateInventoryRequest request, CancellationToken cancellationToken = default)
    {
        var inventory = await _inventoryRepository.GetByProductIdAsync(productId, cancellationToken);
        if (inventory is null)
        {
            inventory = InventoryItem.Create(productId, request.AvailableQuantity);
            await _inventoryRepository.AddAsync(inventory, cancellationToken);
        }
        else
        {
            inventory.SetAvailableQuantity(request.AvailableQuantity);
        }

        await _unitOfWork.SaveChangesAsync(cancellationToken);
        return Map(inventory);
    }

    public async Task ReserveAsync(Guid productId, int quantity, CancellationToken cancellationToken = default)
    {
        var inventory = await _inventoryRepository.GetByProductIdAsync(productId, cancellationToken)
            ?? throw new DomainException("Inventory not found for product.");

        inventory.Reserve(quantity);
    }

    public async Task ReleaseAsync(Guid productId, int quantity, CancellationToken cancellationToken = default)
    {
        var inventory = await _inventoryRepository.GetByProductIdAsync(productId, cancellationToken)
            ?? throw new DomainException("Inventory not found for product.");

        inventory.Release(quantity);
    }

    public async Task CommitReservedAsync(Guid productId, int quantity, CancellationToken cancellationToken = default)
    {
        var inventory = await _inventoryRepository.GetByProductIdAsync(productId, cancellationToken)
            ?? throw new DomainException("Inventory not found for product.");

        inventory.CommitReservation(quantity);
    }

    private static InventoryResponse Map(InventoryItem inventory)
    {
        return new InventoryResponse
        {
            ProductId = inventory.ProductId,
            AvailableQuantity = inventory.AvailableQuantity,
            ReservedQuantity = inventory.ReservedQuantity
        };
    }
}
