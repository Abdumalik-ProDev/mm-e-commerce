from __future__ import annotations

import pytest


@pytest.mark.integration
@pytest.mark.skip(reason="Run in CI/integration env with PostgreSQL and Redis containers")
async def test_repository_integration_placeholder() -> None:
    # Placeholder for integration contracts against real infra dependencies.
    assert True
