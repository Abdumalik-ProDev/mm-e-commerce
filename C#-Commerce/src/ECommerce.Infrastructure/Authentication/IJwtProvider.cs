using System.Threading.Tasks;
using ECommerce.Core.Domain;
// Assuming User entity will be in Core or Modules.User. 
// For now, let's just use a dictionary or string for generic token generation until User entity is defined.
// Actually better to define it as generic or specific to User Module.
// But infrastructure should be generic.
// Let's postpone strict signature until User entity is ready, or use a simple abstraction.

namespace ECommerce.Infrastructure.Authentication;

public interface IJwtProvider
{
    string Generate(Guid userId, string email, string role);
}
