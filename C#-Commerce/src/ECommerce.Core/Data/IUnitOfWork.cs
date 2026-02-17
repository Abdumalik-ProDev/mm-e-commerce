using System.Threading;
using System.Threading.Tasks;

namespace ECommerce.Core.Data;

public interface IUnitOfWork
{
    Task<int> SaveChangesAsync(CancellationToken cancellationToken = default);
}
