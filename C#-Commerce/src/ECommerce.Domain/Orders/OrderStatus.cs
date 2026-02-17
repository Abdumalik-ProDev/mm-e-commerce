namespace ECommerce.Domain.Orders;

public enum OrderStatus
{
    PendingPayment = 1,
    Paid = 2,
    Cancelled = 3,
    Refunded = 4
}
