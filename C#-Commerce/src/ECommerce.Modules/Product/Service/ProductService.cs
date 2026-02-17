using ECommerce.Application.Abstractions;
using ECommerce.Domain.Common;
using ECommerce.Domain.Products;
using ECommerce.Modules.Common;
using ECommerce.Modules.Product.DTO;
using ECommerce.Modules.Product.Repository;

namespace ECommerce.Modules.Product.Service;

public sealed class ProductService : IProductService
{
    private static readonly TimeSpan ItemTtl = TimeSpan.FromSeconds(300);
    private static readonly TimeSpan ListTtl = TimeSpan.FromSeconds(60);

    private readonly IProductRepository _productRepository;
    private readonly IUnitOfWork _unitOfWork;
    private readonly ICacheService _cacheService;

    public ProductService(IProductRepository productRepository, IUnitOfWork unitOfWork, ICacheService cacheService)
    {
        _productRepository = productRepository;
        _unitOfWork = unitOfWork;
        _cacheService = cacheService;
    }

    public async Task<PagedResult<ProductResponse>> GetPagedAsync(PaginationQuery query, CancellationToken cancellationToken = default)
    {
        var cacheKey = $"products:list:{query.ValidPageNumber}:{query.ValidPageSize}:{query.SortBy}:{query.SortDirection}";
        var cached = await _cacheService.GetAsync<PagedResult<ProductResponse>>(cacheKey, cancellationToken);
        if (cached is not null)
        {
            return cached;
        }

        var (items, totalCount) = await _productRepository.GetPagedAsync(query, cancellationToken);
        var response = new PagedResult<ProductResponse>
        {
            Items = items.Select(Map).ToList(),
            TotalCount = totalCount,
            PageNumber = query.ValidPageNumber,
            PageSize = query.ValidPageSize
        };

        await _cacheService.SetAsync(cacheKey, response, ListTtl, cancellationToken);
        return response;
    }

    public async Task<ProductResponse> GetByIdAsync(Guid id, CancellationToken cancellationToken = default)
    {
        var cacheKey = $"products:item:{id}";
        var cached = await _cacheService.GetAsync<ProductResponse>(cacheKey, cancellationToken);
        if (cached is not null)
        {
            return cached;
        }

        var product = await _productRepository.GetByIdAsync(id, cancellationToken)
            ?? throw new DomainException("Product not found.");

        var response = Map(product);
        await _cacheService.SetAsync(cacheKey, response, ItemTtl, cancellationToken);
        return response;
    }

    public async Task<ProductLookupResponse> GetByIdInternalAsync(Guid id, CancellationToken cancellationToken = default)
    {
        var product = await _productRepository.GetByIdAsync(id, cancellationToken)
            ?? throw new DomainException("Product not found.");

        return new ProductLookupResponse
        {
            Id = product.Id,
            Name = product.Name,
            Price = product.Price,
            IsActive = product.IsActive
        };
    }

    public async Task<ProductResponse> CreateAsync(CreateProductRequest request, CancellationToken cancellationToken = default)
    {
        var existing = await _productRepository.GetBySkuAsync(request.Sku, cancellationToken);
        if (existing is not null)
        {
            throw new DomainException("SKU already exists.");
        }

        var product = Product.Create(request.Sku, request.Name, request.Description, request.Price);
        await _productRepository.AddAsync(product, cancellationToken);
        await _unitOfWork.SaveChangesAsync(cancellationToken);
        await InvalidateCachesAsync(product.Id, cancellationToken);

        return Map(product);
    }

    public async Task<ProductResponse> UpdateAsync(Guid id, UpdateProductRequest request, CancellationToken cancellationToken = default)
    {
        var product = await _productRepository.GetByIdAsync(id, cancellationToken)
            ?? throw new DomainException("Product not found.");

        product.Update(request.Name, request.Description, request.Price, request.IsActive);
        await _unitOfWork.SaveChangesAsync(cancellationToken);
        await InvalidateCachesAsync(id, cancellationToken);

        return Map(product);
    }

    public async Task DeleteAsync(Guid id, CancellationToken cancellationToken = default)
    {
        var product = await _productRepository.GetByIdAsync(id, cancellationToken)
            ?? throw new DomainException("Product not found.");

        await _productRepository.DeleteAsync(product, cancellationToken);
        await _unitOfWork.SaveChangesAsync(cancellationToken);
        await InvalidateCachesAsync(id, cancellationToken);
    }

    private async Task InvalidateCachesAsync(Guid productId, CancellationToken cancellationToken)
    {
        await _cacheService.RemoveAsync($"products:item:{productId}", cancellationToken);
        await _cacheService.RemoveByPrefixAsync("products:list:", cancellationToken);
    }

    private static ProductResponse Map(Product product)
    {
        return new ProductResponse
        {
            Id = product.Id,
            Sku = product.Sku,
            Name = product.Name,
            Description = product.Description,
            Price = product.Price,
            IsActive = product.IsActive
        };
    }
}
