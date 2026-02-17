using FluentValidation;
using ECommerce.Modules.Inventory.DTO;

namespace ECommerce.Modules.Inventory.Validators;

public sealed class UpdateInventoryRequestValidator : AbstractValidator<UpdateInventoryRequest>
{
    public UpdateInventoryRequestValidator()
    {
        RuleFor(x => x.AvailableQuantity).GreaterThanOrEqualTo(0);
    }
}
