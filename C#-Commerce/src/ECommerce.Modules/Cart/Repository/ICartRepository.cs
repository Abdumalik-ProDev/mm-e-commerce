using ECommerce.Domain.Carts;

namespace ECommerce.Modules.Cart.Repository;

public interface ICartRepository
{
    Task<Cart?> GetByUserIdAsync(Guid userId, CancellationToken cancellationToken = default);
    Task AddAsync(Cart cart, CancellationToken cancellationToken = default);
}
