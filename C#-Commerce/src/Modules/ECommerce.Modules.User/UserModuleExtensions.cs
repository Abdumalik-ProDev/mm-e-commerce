using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Configuration;
using Microsoft.EntityFrameworkCore;
using ECommerce.Modules.User.Data;
using FluentValidation;

namespace ECommerce.Modules.User;

public static class UserModuleExtensions
{
    public static IServiceCollection AddUserModule(
        this IServiceCollection services,
        IConfiguration configuration)
    {
        string? connectionString = configuration.GetConnectionString("Database");

        services.AddDbContext<UserDbContext>(options =>
            options.UseNpgsql(connectionString));

        services.AddScoped<IUserRepository, UserRepository>();

        // Register MediatR handlers from the current assembly
        // Since we are adding MediatR in the Host, we just need to ensure the assembly is scanned.
        // But usually we use AddMediatR(cfg => cfg.RegisterServicesFromAssembly(...)) in the Host.
        // So we expose the assembly.
        
        services.AddValidatorsFromAssembly(typeof(UserModuleExtensions).Assembly);

        return services;
    }
}
