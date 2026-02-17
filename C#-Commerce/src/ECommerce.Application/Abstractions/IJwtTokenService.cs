using ECommerce.Domain.Users;

namespace ECommerce.Application.Abstractions;

public interface IJwtTokenService
{
    Task<string> GenerateTokenAsync(User user, CancellationToken cancellationToken = default);
}
