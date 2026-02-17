namespace ECommerce.Application.Abstractions;

public interface IDateTimeProvider
{
    DateTime UtcNow { get; }
}
