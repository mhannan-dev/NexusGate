# Proposal

## Why

NexusGate's features (per-consumer keys, rate limits, caching, resilience, and later the AI gateway) need believable traffic to demonstrate. Mock services show the mechanics but not the business value. A small multivendor marketplace gives each feature a scenario that reviewers understand immediately, such as one vendor flooding the API without slowing other vendors.

## What Changes

- Add GateMart, a deliberately small Laravel multivendor marketplace, under `examples/gatemart/`.
- Provide Filament admin and vendor panels, a vendor API and a customer API secured with Sanctum tokens, and a simulated checkout.
- Add three AI features through the Laravel AI SDK: product description generation, semantic product search, and a shopping assistant with tools.
- Make every AI provider URL configurable, so GateMart's AI calls can later be routed through the NexusGate AI gateway.
- Seed synthetic vendors, products, customers and orders.
- Exclude `examples/` from GitHub language statistics and give GateMart its own CI job.

## Capabilities

### New Capabilities

- `gatemart-demo`: A multivendor marketplace used as a demonstration upstream behind NexusGate.

### Modified Capabilities

None.

## Impact

- Adds a Laravel application (PHP, Composer, npm) under `examples/gatemart/`. NexusGate core code does not depend on it.
- Adds a GateMart CI job and, later, Compose services for running it with PostgreSQL and pgvector.
- Out of scope: real payments, payouts, commissions, shipping, coupons, reviews, and a full storefront.
