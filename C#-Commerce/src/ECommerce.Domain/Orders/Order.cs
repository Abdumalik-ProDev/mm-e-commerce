using ECommerce.Domain.Common;

namespace ECommerce.Domain.Orders;

public sealed class Order : AuditableEntity
{
    public Guid UserId { get; private set; }
    public decimal TotalAmount { get; private set; }
    public OrderStatus Status { get; private set; } = OrderStatus.PendingPayment;
    public ICollection<OrderItem> Items { get; private set; } = new List<OrderItem>();

    private Order()
    {
    }

    public static Order Create(Guid userId, IEnumerable<OrderItem> items)
    {
        var orderItems = items.ToList();
        if (orderItems.Count == 0)
        {
            throw new DomainException("Order must contain at least one item.");
        }

        return new Order
        {
            UserId = userId,
            Items = orderItems,
            TotalAmount = orderItems.Sum(item => item.TotalPrice),
            Status = OrderStatus.PendingPayment
        };
    }

    public void MarkPaid() => Status = OrderStatus.Paid;
    public void MarkCancelled() => Status = OrderStatus.Cancelled;
    public void MarkRefunded() => Status = OrderStatus.Refunded;
}
