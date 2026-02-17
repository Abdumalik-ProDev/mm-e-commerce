using FluentValidation;
using ECommerce.Modules.Cart.DTO;

namespace ECommerce.Modules.Cart.Validators;

public sealed class UpdateCartItemRequestValidator : AbstractValidator<UpdateCartItemRequest>
{
    public UpdateCartItemRequestValidator()
    {
        RuleFor(x => x.Quantity).GreaterThan(0);
    }
}
