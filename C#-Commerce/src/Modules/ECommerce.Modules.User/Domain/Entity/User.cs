using System;
using ECommerce.Core.Domain;

namespace ECommerce.Modules.User.Domain;

public sealed class User : BaseEntity, IAggregateRoot
{
    public string FirstName { get; private set; } = string.Empty;
    public string LastName { get; private set; } = string.Empty;
    public string Email { get; private set; } = string.Empty;
    public string PasswordHash { get; private set; } = string.Empty;
    public Role Role { get; private set; } = Role.Customer;

    private User() { } // For EF Core

    public static User Create(string firstName, string lastName, string email, string passwordHash, Role role)
    {
        return new User
        {
            Id = Guid.NewGuid(),
            FirstName = firstName,
            LastName = lastName,
            Email = email,
            PasswordHash = passwordHash,
            Role = role,
        };
    }
}
