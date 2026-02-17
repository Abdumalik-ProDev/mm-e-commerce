using ECommerce.Domain.Carts;
using ECommerce.Modules.Cart.DTO;

namespace ECommerce.Modules.Cart.Service;

public interface ICartService
{
    Task<CartResponse> GetCurrentCartAsync(CancellationToken cancellationToken = default);
    Task<CartResponse> AddItemAsync(AddCartItemRequest request, CancellationToken cancellationToken = default);
    Task<CartResponse> UpdateItemAsync(Guid itemId, UpdateCartItemRequest request, CancellationToken cancellationToken = default);
    Task<CartResponse> RemoveItemAsync(Guid itemId, CancellationToken cancellationToken = default);
    Task<Cart> GetCurrentCartEntityAsync(CancellationToken cancellationToken = default);
    Task ClearCurrentCartAsync(CancellationToken cancellationToken = default);
}
