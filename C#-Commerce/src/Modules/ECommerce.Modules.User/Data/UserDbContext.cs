using Microsoft.EntityFrameworkCore;
using ECommerce.Modules.User.Domain;

using ECommerce.Core.Data;

namespace ECommerce.Modules.User.Data;

public class UserDbContext : DbContext, IUnitOfWork
{
    public UserDbContext(DbContextOptions<UserDbContext> options) : base(options)
    {
    }

    public DbSet<Domain.User> Users { get; set; } = null!;

    protected override void OnModelCreating(ModelBuilder modelBuilder)
    {
        modelBuilder.HasDefaultSchema("users");

        modelBuilder.Entity<Domain.User>(builder =>
        {
            builder.ToTable("Users");
            
            builder.HasKey(x => x.Id);

            builder.Property(x => x.Email)
                .IsRequired()
                .HasMaxLength(200);

            builder.HasIndex(x => x.Email)
                .IsUnique();

            builder.Property(x => x.FirstName)
                .HasMaxLength(100);

            builder.Property(x => x.LastName)
                 .HasMaxLength(100);

            builder.Property(x => x.Role)
                .HasConversion<string>();
        });
    }
}
