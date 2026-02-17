using ECommerce.Modules.Common;
using ECommerce.Modules.Product.DTO;

namespace ECommerce.Modules.Product.Service;

public interface IProductService
{
    Task<PagedResult<ProductResponse>> GetPagedAsync(PaginationQuery query, CancellationToken cancellationToken = default);
    Task<ProductResponse> GetByIdAsync(Guid id, CancellationToken cancellationToken = default);
    Task<ProductLookupResponse> GetByIdInternalAsync(Guid id, CancellationToken cancellationToken = default);
    Task<ProductResponse> CreateAsync(CreateProductRequest request, CancellationToken cancellationToken = default);
    Task<ProductResponse> UpdateAsync(Guid id, UpdateProductRequest request, CancellationToken cancellationToken = default);
    Task DeleteAsync(Guid id, CancellationToken cancellationToken = default);
}
