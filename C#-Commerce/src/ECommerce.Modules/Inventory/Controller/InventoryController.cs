using Microsoft.AspNetCore.Authorization;
using Microsoft.AspNetCore.Mvc;
using ECommerce.Modules.Common;
using ECommerce.Modules.Inventory.DTO;
using ECommerce.Modules.Inventory.Service;

namespace ECommerce.Modules.Inventory.Controller;

[ApiController]
[Route("api/v1/inventory")]
public sealed class InventoryController : ControllerBase
{
    private readonly IInventoryService _inventoryService;

    public InventoryController(IInventoryService inventoryService)
    {
        _inventoryService = inventoryService;
    }

    [HttpGet("{productId:guid}")]
    [Authorize(Policy = PolicyNames.RequireAuthenticatedUser)]
    public async Task<ActionResult<InventoryResponse>> GetByProductId(Guid productId, CancellationToken cancellationToken)
    {
        var response = await _inventoryService.GetByProductIdAsync(productId, cancellationToken);
        return Ok(response);
    }

    [HttpPut("{productId:guid}")]
    [Authorize(Policy = PolicyNames.RequireAdmin)]
    public async Task<ActionResult<InventoryResponse>> Update(Guid productId, [FromBody] UpdateInventoryRequest request, CancellationToken cancellationToken)
    {
        var response = await _inventoryService.UpdateAsync(productId, request, cancellationToken);
        return Ok(response);
    }
}
