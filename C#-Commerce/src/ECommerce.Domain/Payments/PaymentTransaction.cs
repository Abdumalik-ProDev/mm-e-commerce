using ECommerce.Domain.Common;

namespace ECommerce.Domain.Payments;

public sealed class PaymentTransaction : AuditableEntity
{
    public Guid OrderId { get; private set; }
    public decimal Amount { get; private set; }
    public string Currency { get; private set; } = "USD";
    public string ProviderReference { get; private set; } = string.Empty;
    public PaymentStatus Status { get; private set; } = PaymentStatus.Pending;

    private PaymentTransaction()
    {
    }

    public static PaymentTransaction CreatePending(Guid orderId, decimal amount, string currency)
    {
        if (amount <= 0)
        {
            throw new DomainException("Payment amount must be greater than zero.");
        }

        return new PaymentTransaction
        {
            OrderId = orderId,
            Amount = amount,
            Currency = currency,
            Status = PaymentStatus.Pending
        };
    }

    public void Authorize(string providerReference)
    {
        Status = PaymentStatus.Authorized;
        ProviderReference = providerReference;
    }

    public void Capture(string providerReference)
    {
        Status = PaymentStatus.Captured;
        ProviderReference = providerReference;
    }

    public void Refund(string providerReference)
    {
        Status = PaymentStatus.Refunded;
        ProviderReference = providerReference;
    }

    public void Fail(string providerReference)
    {
        Status = PaymentStatus.Failed;
        ProviderReference = providerReference;
    }
}
