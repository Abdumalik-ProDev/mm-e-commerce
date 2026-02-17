using System;
using System.Threading;
using System.Threading.Tasks;
using Microsoft.EntityFrameworkCore;
using ECommerce.Core.Data;
using ECommerce.Modules.Product.Domain;

namespace ECommerce.Modules.Product.Data;

public class ProductRepository : IProductRepository
{
    private readonly ProductDbContext _dbContext;

    public ProductRepository(ProductDbContext dbContext)
    {
        _dbContext = dbContext;
    }

    public IUnitOfWork UnitOfWork => _dbContext;

    public async Task<Domain.Product?> GetByIdAsync(Guid id, CancellationToken cancellationToken = default)
    {
        return await _dbContext.Products.FirstOrDefaultAsync(p => p.Id == id, cancellationToken);
    }

    public async Task AddAsync(Domain.Product entity, CancellationToken cancellationToken = default)
    {
        await _dbContext.Products.AddAsync(entity, cancellationToken);
    }

    public Task UpdateAsync(Domain.Product entity, CancellationToken cancellationToken = default)
    {
        _dbContext.Products.Update(entity);
        return Task.CompletedTask;
    }

    public Task DeleteAsync(Domain.Product entity, CancellationToken cancellationToken = default)
    {
        _dbContext.Products.Remove(entity);
        return Task.CompletedTask;
    }
}
