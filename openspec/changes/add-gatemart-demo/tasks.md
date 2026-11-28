# Tasks

## 1. Application Setup

- [ ] 1.1 Create a Laravel 13 application in `examples/gatemart/` with Filament, Sanctum, the Laravel AI SDK and Pest, configured for PostgreSQL with pgvector. Verify that `php artisan about` runs and `php artisan test` passes on the fresh app.
- [ ] 1.2 Add migrations and models for vendors, products, categories, customers, orders and order items, with product embeddings. Verify that `php artisan migrate:fresh` succeeds and model relationship tests pass.
- [ ] 1.3 Add seeders for at least three synthetic vendors with products, sample customers and orders. Verify that `php artisan migrate:fresh --seed` produces the data described in the spec.

## 2. Panels

- [ ] 2.1 Add the Filament admin panel (vendors, products, orders) and the vendor panel scoped to the signed-in vendor. Verify with Pest tests that a vendor cannot list or open another vendor's products or orders.

## 3. APIs

- [ ] 3.1 Add the vendor API with per-vendor Sanctum tokens and abilities. Verify with feature tests for product creation (`201`) and a missing ability (`403`).
- [ ] 3.2 Add the public product listing and search API and the authenticated customer order API with simulated checkout. Verify with feature tests that only published products are listed and that orders are created as `paid` without external calls.

## 4. AI Features

- [ ] 4.1 Add product description generation with structured output in the vendor panel. Verify with an `Agent::fake()` test that the product is unchanged until the vendor saves.
- [ ] 4.2 Add embeddings and semantic search. Verify with an `Embeddings::fake()` test that search ranks products by vector similarity.
- [ ] 4.3 Add the shopping assistant with product-search and order-status tools scoped to the signed-in customer. Verify with tests that another customer's order is never returned.
- [ ] 4.4 Read the AI provider and base URL from configuration, with Ollama as the documented default. Verify that changing the URL in `.env` changes where requests go, using a faked HTTP client.

## 5. Repository Integration

- [ ] 5.1 Add a GateMart CI job that runs only when `examples/gatemart/**` changes (Composer install, Pint, Pest). Verify that it passes on GitHub Actions and is skipped for unrelated changes.
- [ ] 5.2 Write `examples/gatemart/README.md` with setup, demo accounts created by the seeder, and the mapping from GateMart endpoints to NexusGate features. Verify that each documented command works on a fresh clone.
