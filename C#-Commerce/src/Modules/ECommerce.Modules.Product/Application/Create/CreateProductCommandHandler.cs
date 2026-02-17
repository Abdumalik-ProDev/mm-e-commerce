using System;
using System.Threading;
using System.Threading.Tasks;
using MediatR;
using ECommerce.Core.Shared;
using ECommerce.Modules.Product.Data;
using ECommerce.Modules.Product.Domain;

namespace ECommerce.Modules.Product.Application.Create;

public class CreateProductCommandHandler : IRequestHandler<CreateProductCommand, Result<Guid>>
{
    private readonly IProductRepository _productRepository;

    public CreateProductCommandHandler(IProductRepository productRepository)
    {
        _productRepository = productRepository;
    }

    public async Task<Result<Guid>> Handle(CreateProductCommand request, CancellationToken cancellationToken)
    {
        // Validation is handled by ValidationBehavior

        var product = Domain.Product.Create(
            request.Name,
            request.Description,
            request.Price,
            request.Sku,
            request.StockQuantity);

        await _productRepository.AddAsync(product, cancellationToken);
        await _productRepository.UnitOfWork.SaveChangesAsync(cancellationToken);

        return product.Id;
    }
}
