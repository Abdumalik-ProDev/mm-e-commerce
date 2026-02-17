using System;
using System.Threading;
using System.Threading.Tasks;
using MediatR;
using BCrypt.Net;
using ECommerce.Core.Shared;
using ECommerce.Modules.User.Data;
using ECommerce.Modules.User.Domain;

namespace ECommerce.Modules.User.Application.Register;

public class RegisterUserCommandHandler : IRequestHandler<RegisterUserCommand, Result<Guid>>
{
    private readonly IUserRepository _userRepository;

    public RegisterUserCommandHandler(IUserRepository userRepository)
    {
        _userRepository = userRepository;
    }

    public async Task<Result<Guid>> Handle(RegisterUserCommand request, CancellationToken cancellationToken)
    {
        if (!await _userRepository.IsEmailUniqueAsync(request.Email, cancellationToken))
        {
            return Result.Failure<Guid>(new Error("User.EmailNotUnique", "The provided email is already in use."));
        }

        string passwordHash = BCrypt.Net.BCrypt.HashPassword(request.Password);

        var user = Domain.User.Create(
            request.FirstName,
            request.LastName,
            request.Email,
            passwordHash,
            Role.Customer);

        await _userRepository.AddAsync(user, cancellationToken);
        await _userRepository.UnitOfWork.SaveChangesAsync(cancellationToken);

        return user.Id;
    }
}
