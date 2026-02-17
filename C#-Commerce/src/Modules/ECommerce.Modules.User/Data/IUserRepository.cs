using System.Threading;
using System.Threading.Tasks;
using ECommerce.Core.Data;
using ECommerce.Modules.User.Domain;

namespace ECommerce.Modules.User.Data;

public interface IUserRepository : IRepository<Domain.User>
{
    Task<Domain.User?> GetByEmailAsync(string email, CancellationToken cancellationToken = default);
    Task<bool> IsEmailUniqueAsync(string email, CancellationToken cancellationToken = default);
}
