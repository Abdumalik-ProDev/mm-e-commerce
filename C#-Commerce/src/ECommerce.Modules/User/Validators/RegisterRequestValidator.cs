using FluentValidation;
using ECommerce.Modules.User.DTO;

namespace ECommerce.Modules.User.Validators;

public sealed class RegisterRequestValidator : AbstractValidator<RegisterRequest>
{
    public RegisterRequestValidator()
    {
        RuleFor(x => x.Email).NotEmpty().EmailAddress();
        RuleFor(x => x.Password).NotEmpty().MinimumLength(8);
        RuleFor(x => x.Role).NotEmpty().Must(role => role is "Admin" or "Customer");
    }
}
