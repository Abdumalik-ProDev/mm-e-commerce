namespace ECommerce.Modules.User.DTO;

public sealed class AuthResponse
{
    public required Guid UserId { get; init; }
    public required string Email { get; init; }
    public required string Role { get; init; }
    public required string AccessToken { get; init; }
}
