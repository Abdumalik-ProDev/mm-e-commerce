using Microsoft.EntityFrameworkCore;
using ECommerce.Modules.Product.Domain;
using ECommerce.Core.Data;

namespace ECommerce.Modules.Product.Data;

public class ProductDbContext : DbContext, IUnitOfWork
{
    public ProductDbContext(DbContextOptions<ProductDbContext> options) : base(options)
    {
    }

    public DbSet<Domain.Product> Products { get; set; } = null!;

    protected override void OnModelCreating(ModelBuilder modelBuilder)
    {
        modelBuilder.HasDefaultSchema("products");

        modelBuilder.Entity<Domain.Product>(builder =>
        {
            builder.ToTable("Products");
            
            builder.HasKey(x => x.Id);

            builder.Property(x => x.Name)
                .IsRequired()
                .HasMaxLength(200);

            builder.Property(x => x.Sku)
                .IsRequired()
                .HasMaxLength(50);
            
            builder.HasIndex(x => x.Sku)
                .IsUnique();

            builder.Property(x => x.Price)
                .HasPrecision(18, 2);
        });
    }
}
