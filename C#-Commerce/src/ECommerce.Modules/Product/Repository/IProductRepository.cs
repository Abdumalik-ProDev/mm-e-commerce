using ECommerce.Domain.Products;
using ECommerce.Modules.Common;

namespace ECommerce.Modules.Product.Repository;

public interface IProductRepository
{
    Task<(IReadOnlyCollection<Product> Items, int TotalCount)> GetPagedAsync(PaginationQuery query, CancellationToken cancellationToken = default);
    Task<Product?> GetByIdAsync(Guid id, CancellationToken cancellationToken = default);
    Task<Product?> GetBySkuAsync(string sku, CancellationToken cancellationToken = default);
    Task AddAsync(Product product, CancellationToken cancellationToken = default);
    Task DeleteAsync(Product product, CancellationToken cancellationToken = default);
}
