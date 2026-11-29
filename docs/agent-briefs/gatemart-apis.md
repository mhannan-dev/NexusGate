# Brief: GateMart vendor, public and customer APIs

**Agent:** OpenCode.
**Change:** `openspec/changes/add-gatemart-demo`, tasks 3.1–3.2.
**Directory:** `examples/gatemart/` only (and the task checkboxes in the change's `tasks.md`).
**Order:** Continue on your existing branch `feat/gatemart-1.1-to-1.3-data-model` in `../NexusGate-opencode`, after task 2.1 (commit `98c3b15`). Claude Code reviews tasks 1.1–3.2 together, so stack the new commits on that branch; do not start a new one.

## Setup

```bash
cd E:/DockerProjects/NexusGate-opencode
git status            # clean, on feat/gatemart-1.1-to-1.3-data-model
docker start gatemart-opencode-db   # your own pgvector container on 127.0.0.1:55443
```

If you need `php artisan serve` for a manual check, use `--host=127.0.0.1 --port=8093`. Ports 8080 (gateway), 8081, 8091 and 8101 belong to other agents.

## Prompt

```
Implement tasks 3.1 and 3.2 of openspec/changes/add-gatemart-demo in examples/gatemart, on the
current branch, after task 2.1.

Read first:
- AGENTS.md
- NexusGate.md, section 9 "Demo applications" (the table mapping GateMart to gateway features)
- openspec/changes/add-gatemart-demo/design.md, tasks.md and specs/gatemart-demo/spec.md
  (requirements "Vendor API with per-vendor tokens" and "Customer API and simulated checkout")

GateMart will run behind the NexusGate gateway, which routes by path prefix and later applies a
different policy to each prefix (per-vendor rate limits, response cache, strict checkout limits).
Keep each group under its own prefix so one gateway route can cover it:
- /api/vendor/...    vendor API, Sanctum token with abilities (task 3.1)
- /api/products...   public listing and search, no authentication (task 3.2)
- /api/orders...     authenticated customer orders (task 3.2)
- /api/checkout      simulated checkout, POST only (task 3.2)

Requirements:
- Vendor API: per-vendor Sanctum personal access tokens with abilities such as products:read and
  products:write. A vendor only ever sees and changes its own products. Creating a valid product
  returns 201; a token without products:write gets 403; another vendor's product returns 404.
  Add an artisan command or seeder output that issues a demo token per seeded vendor, printed
  once and never written to files or logs.
- Public API: only published products, paginated, with a simple text search for now (semantic
  search is task 4.2). Responses are JSON resources, not raw models.
- Customer API and checkout: authenticated customers list only their own orders; checkout checks
  stock, creates the order and its items in one transaction with status paid, decrements stock,
  and never calls a payment provider. Insufficient stock returns 422 and changes nothing.
- Validation errors use Laravel's standard 422 JSON format.
- URLs in responses (pagination links) must come from APP_URL: the gateway does not forward
  X-Forwarded-* headers. Note this in .env.example.
- Synthetic data only. Do not commit .env or tokens.

Tests (Pest feature tests) for every scenario above, including: 201 create, 403 missing ability,
404 for another vendor's product, unpublished products hidden, order created as paid with no
outgoing HTTP (Http::preventStrayRequests()), 422 on insufficient stock with stock unchanged, and
a customer never seeing another customer's order.

Verify, and paste each output (in examples/gatemart):
- php artisan migrate:fresh --seed
- php artisan route:list --path=api
- php artisan test
- ./vendor/bin/pint --test
- openspec validate --all --strict   (repository root)
Mark tasks 3.1 and 3.2 [x] only when their verification passes. One commit per task, each with a
body listing the change and its verification. Do not push and do not merge.
```

## Done when

- Tasks 3.1–3.2 are `[x]` and all GateMart tests pass.
- `php artisan route:list --path=api` shows only the four prefixes above.
- No file outside `examples/gatemart/` and the change's `tasks.md` is changed.
