use async_trait::async_trait;
use uuid::Uuid;

use crate::{
    domain::payment::{PaymentProvider, ProviderResult},
    errors::AppResult,
};

#[derive(Debug, Default)]
pub struct FakePaymentProvider;

#[async_trait]
impl PaymentProvider for FakePaymentProvider {
    async fn initiate_payment(
        &self,
        order_id: Uuid,
        _amount_cents: i64,
    ) -> AppResult<ProviderResult> {
        Ok(ProviderResult {
            provider_reference: format!("fake-{order_id}"),
            authorized: true,
        })
    }

    async fn confirm_payment(&self, provider_reference: &str) -> AppResult<bool> {
        Ok(provider_reference.starts_with("fake-"))
    }
}
