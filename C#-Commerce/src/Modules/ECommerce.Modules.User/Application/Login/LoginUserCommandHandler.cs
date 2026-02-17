using System.Threading;
using System.Threading.Tasks;
using MediatR;
using BCrypt.Net;
using ECommerce.Core.Shared;
using ECommerce.Infrastructure.Authentication;
using ECommerce.Modules.User.Data;

namespace ECommerce.Modules.User.Application.Login;

public class LoginUserCommandHandler : IRequestHandler<LoginUserCommand, Result<string>>
{
    private readonly IUserRepository _userRepository;
    private readonly IJwtProvider _jwtProvider;

    public LoginUserCommandHandler(
        IUserRepository userRepository,
        IJwtProvider jwtProvider)
    {
        _userRepository = userRepository;
        _jwtProvider = jwtProvider;
    }

    public async Task<Result<string>> Handle(LoginUserCommand request, CancellationToken cancellationToken)
    {
        var user = await _userRepository.GetByEmailAsync(request.Email, cancellationToken);

        if (user is null)
        {
            return Result.Failure<string>(new Error("User.InvalidCredentials", "Invalid email or password."));
        }

        bool isPasswordValid = BCrypt.Net.BCrypt.Verify(request.Password, user.PasswordHash);

        if (!isPasswordValid)
        {
           return Result.Failure<string>(new Error("User.InvalidCredentials", "Invalid email or password."));
        }

        string token = _jwtProvider.Generate(user.Id, user.Email, user.Role.ToString());

        return token;
    }
}
