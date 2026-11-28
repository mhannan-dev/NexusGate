# Brief: GateMart application setup

**Agent:** OpenCode.
**Directory:** `examples/gatemart/` only (and the task checkboxes in the change's `tasks.md`).

## Prompt

```
Implement tasks 1.1 to 1.3 of openspec/changes/add-gatemart-demo: create the GateMart Laravel
application with its data model and seeders.

Before writing code, read:
- AGENTS.md
- NexusGate.md, section 9 "Demo applications"
- openspec/changes/add-gatemart-demo/proposal.md, design.md, tasks.md and
  specs/gatemart-demo/spec.md

Requirements:
- Create a Laravel 13 application in examples/gatemart/ (replace the .gitkeep placeholder).
- Install Filament, Sanctum, laravel/ai and Pest. Configure PostgreSQL with the pgvector extension.
- Models and migrations: vendors, categories, products (with an embedding column), customers,
  orders, order_items. Vendors own products. Orders reference customers; order items reference
  products and their vendor.
- Seeders: at least three synthetic vendors (for example Dhaka Shoes, Rangpur Crafts, Sylhet Tea
  House) with products, a few customers and sample orders. No real personal or business data.
- Do not build panels, APIs or AI features yet; those are later tasks.
- Do not commit .env, vendor/ or node_modules/.

Branch: feat/gatemart-1-setup
Verify, and paste the output into the pull request:
- php artisan about
- php artisan migrate:fresh --seed
- php artisan test (including relationship tests for the new models)
- ./vendor/bin/pint --test
Then mark tasks 1.1–1.3 [x].
```

## Done when

- Tasks 1.1–1.3 are `[x]`, and the verification commands pass on a fresh clone.
- No files outside `examples/gatemart/` and the change's `tasks.md` are changed.
