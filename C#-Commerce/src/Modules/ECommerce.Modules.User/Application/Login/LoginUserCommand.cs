using MediatR;
using ECommerce.Core.Shared;

namespace ECommerce.Modules.User.Application.Login;

public record LoginUserCommand(string Email, string Password) : IRequest<Result<string>>;
