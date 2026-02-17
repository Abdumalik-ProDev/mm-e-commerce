using ECommerce.Domain.Common;

namespace ECommerce.Domain.Users;

public sealed class User : AuditableEntity
{
    public string Email { get; private set; } = string.Empty;
    public string PasswordHash { get; private set; } = string.Empty;
    public UserRole Role { get; private set; } = UserRole.Customer;
    public bool IsActive { get; private set; } = true;

    private User()
    {
    }

    public static User Create(string email, string passwordHash, UserRole role)
    {
        return new User
        {
            Email = email.Trim().ToLowerInvariant(),
            PasswordHash = passwordHash,
            Role = role,
            IsActive = true
        };
    }

    public void Deactivate() => IsActive = false;
}
