using ECommerce.Application.Abstractions;
using ECommerce.Domain.Carts;
using ECommerce.Domain.Common;
using ECommerce.Modules.Cart.DTO;
using ECommerce.Modules.Cart.Repository;
using ECommerce.Modules.Product.Service;

namespace ECommerce.Modules.Cart.Service;

public sealed class CartService : ICartService
{
    private readonly ICurrentUserService _currentUserService;
    private readonly ICartRepository _cartRepository;
    private readonly IProductService _productService;
    private readonly IUnitOfWork _unitOfWork;

    public CartService(
        ICurrentUserService currentUserService,
        ICartRepository cartRepository,
        IProductService productService,
        IUnitOfWork unitOfWork)
    {
        _currentUserService = currentUserService;
        _cartRepository = cartRepository;
        _productService = productService;
        _unitOfWork = unitOfWork;
    }

    public async Task<CartResponse> GetCurrentCartAsync(CancellationToken cancellationToken = default)
    {
        var cart = await GetOrCreateCartAsync(cancellationToken);
        return Map(cart);
    }

    public async Task<CartResponse> AddItemAsync(AddCartItemRequest request, CancellationToken cancellationToken = default)
    {
        var product = await _productService.GetByIdInternalAsync(request.ProductId, cancellationToken);
        if (!product.IsActive)
        {
            throw new DomainException("Product is inactive.");
        }

        var cart = await GetOrCreateCartAsync(cancellationToken);
        cart.AddOrUpdateItem(request.ProductId, request.Quantity, product.Price);

        await _unitOfWork.SaveChangesAsync(cancellationToken);
        return Map(cart);
    }

    public async Task<CartResponse> UpdateItemAsync(Guid itemId, UpdateCartItemRequest request, CancellationToken cancellationToken = default)
    {
        var cart = await GetOrCreateCartAsync(cancellationToken);
        var item = cart.Items.FirstOrDefault(x => x.Id == itemId)
            ?? throw new DomainException("Cart item not found.");

        item.UpdateQuantity(request.Quantity);
        await _unitOfWork.SaveChangesAsync(cancellationToken);

        return Map(cart);
    }

    public async Task<CartResponse> RemoveItemAsync(Guid itemId, CancellationToken cancellationToken = default)
    {
        var cart = await GetOrCreateCartAsync(cancellationToken);
        cart.RemoveItem(itemId);
        await _unitOfWork.SaveChangesAsync(cancellationToken);

        return Map(cart);
    }

    public async Task<Cart> GetCurrentCartEntityAsync(CancellationToken cancellationToken = default)
    {
        return await GetOrCreateCartAsync(cancellationToken);
    }

    public async Task ClearCurrentCartAsync(CancellationToken cancellationToken = default)
    {
        var cart = await GetOrCreateCartAsync(cancellationToken);
        cart.Clear();
        await _unitOfWork.SaveChangesAsync(cancellationToken);
    }

    private async Task<Cart> GetOrCreateCartAsync(CancellationToken cancellationToken)
    {
        if (!_currentUserService.IsAuthenticated)
        {
            throw new DomainException("User is not authenticated.");
        }

        var cart = await _cartRepository.GetByUserIdAsync(_currentUserService.UserId, cancellationToken);
        if (cart is not null)
        {
            return cart;
        }

        var createdCart = Cart.Create(_currentUserService.UserId);
        await _cartRepository.AddAsync(createdCart, cancellationToken);
        await _unitOfWork.SaveChangesAsync(cancellationToken);

        return createdCart;
    }

    private static CartResponse Map(Cart cart)
    {
        var itemResponses = cart.Items
            .Select(item => new CartItemResponse
            {
                ItemId = item.Id,
                ProductId = item.ProductId,
                Quantity = item.Quantity,
                UnitPrice = item.UnitPrice,
                TotalPrice = item.UnitPrice * item.Quantity
            })
            .ToList();

        return new CartResponse
        {
            CartId = cart.Id,
            UserId = cart.UserId,
            Items = itemResponses,
            TotalAmount = itemResponses.Sum(x => x.TotalPrice)
        };
    }
}
