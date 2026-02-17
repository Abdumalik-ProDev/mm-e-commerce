using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Configuration;
using Microsoft.EntityFrameworkCore;
using ECommerce.Modules.Product.Data;
using FluentValidation;

namespace ECommerce.Modules.Product;

public static class ProductModuleExtensions
{
    public static IServiceCollection AddProductModule(
        this IServiceCollection services,
        IConfiguration configuration)
    {
        string? connectionString = configuration.GetConnectionString("Database");

        services.AddDbContext<ProductDbContext>(options =>
            options.UseNpgsql(connectionString));

        services.AddScoped<ProductRepository>();
        services.AddScoped<IProductRepository>(provider =>
        {
            var repository = provider.GetRequiredService<ProductRepository>();
            var cache = provider.GetRequiredService<Microsoft.Extensions.Caching.Distributed.IDistributedCache>();
            return new CachedProductRepository(repository, cache);
        });
        
        // Alternatively using Scrutor or manual decoration.
        // Above registers IProductRepository as CachedProductRepository which wraps ProductRepository.
        // But ProductRepository is registered as itself too, for the inner instance.

        services.AddValidatorsFromAssembly(typeof(ProductModuleExtensions).Assembly);

        return services;
    }
}
