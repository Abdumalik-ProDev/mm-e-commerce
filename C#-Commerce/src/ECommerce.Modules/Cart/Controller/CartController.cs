using Microsoft.AspNetCore.Authorization;
using Microsoft.AspNetCore.Mvc;
using ECommerce.Modules.Cart.DTO;
using ECommerce.Modules.Cart.Service;
using ECommerce.Modules.Common;

namespace ECommerce.Modules.Cart.Controller;

[ApiController]
[Authorize(Policy = PolicyNames.RequireAuthenticatedUser)]
[Route("api/v1/cart")]
public sealed class CartController : ControllerBase
{
    private readonly ICartService _cartService;

    public CartController(ICartService cartService)
    {
        _cartService = cartService;
    }

    [HttpGet]
    public async Task<ActionResult<CartResponse>> Get(CancellationToken cancellationToken)
    {
        var response = await _cartService.GetCurrentCartAsync(cancellationToken);
        return Ok(response);
    }

    [HttpPost("items")]
    public async Task<ActionResult<CartResponse>> AddItem([FromBody] AddCartItemRequest request, CancellationToken cancellationToken)
    {
        var response = await _cartService.AddItemAsync(request, cancellationToken);
        return Ok(response);
    }

    [HttpPut("items/{itemId:guid}")]
    public async Task<ActionResult<CartResponse>> UpdateItem(Guid itemId, [FromBody] UpdateCartItemRequest request, CancellationToken cancellationToken)
    {
        var response = await _cartService.UpdateItemAsync(itemId, request, cancellationToken);
        return Ok(response);
    }

    [HttpDelete("items/{itemId:guid}")]
    public async Task<ActionResult<CartResponse>> DeleteItem(Guid itemId, CancellationToken cancellationToken)
    {
        var response = await _cartService.RemoveItemAsync(itemId, cancellationToken);
        return Ok(response);
    }
}
