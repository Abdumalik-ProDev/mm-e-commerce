using System.Threading;
using System.Threading.Tasks;
using ECommerce.Core.Data;
using ECommerce.Modules.Product.Domain;

namespace ECommerce.Modules.Product.Data;

public interface IProductRepository : IRepository<Domain.Product>
{
}
