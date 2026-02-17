using MediatR;
using ECommerce.Core.Shared;

namespace ECommerce.Modules.User.Application.Register;

public record RegisterUserCommand(
    string Email,
    string FirstName,
    string LastName,
    string Password) : IRequest<Result<Guid>>;
