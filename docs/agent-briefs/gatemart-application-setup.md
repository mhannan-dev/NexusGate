# Brief: GateMart application setup

**Agent:** OpenCode.
**Directory:** `examples/gatemart/` only (and the task checkboxes in the change's `tasks.md`).

## Setup (local agents only)

```bash
git -C E:/DockerProjects/NexusGate worktree add ../NexusGate-opencode -b feat/gatemart-1-setup main
cd E:/DockerProjects/NexusGate-opencode
```

GateMart needs its own PostgreSQL with pgvector. Use a separate Compose project and port so it never touches another agent's database, for example:

```bash
docker run -d --name gatemart-opencode-db -p 127.0.0.1:55443:5432 \
  -e POSTGRES_USER=gatemart -e POSTGRES_PASSWORD=gatemart -e POSTGRES_DB=gatemart \
  pgvector/pgvector:pg17
```

## Prompt

```
Implement tasks 1.1 to 1.3 of openspec/changes/add-gatemart-demo: create the GateMart Laravel
application with its data model and seeders.

Read first:
- AGENTS.md (especially "Working in parallel" and the hard rules)
- NexusGate.md, section 9 "Demo applications"
- openspec/changes/add-gatemart-demo/proposal.md, design.md, tasks.md and specs/gatemart-demo/spec.md

Requirements:
- Create a Laravel 13 application in examples/gatemart/ (replace the .gitkeep placeholder).
  Change nothing outside examples/gatemart/ except the task checkboxes in that change's tasks.md.
- Install Filament, Sanctum, laravel/ai and Pest. Configure PostgreSQL with the pgvector extension,
  using the database at 127.0.0.1:55443 (user, password and database: gatemart).
- Models and migrations: vendors, categories, products (with a vector embedding column),
  customers, orders and order_items. Vendors own products. Orders belong to customers; order items
  reference products and their vendor.
- Seeders: at least three synthetic vendors (for example Dhaka Shoes, Rangpur Crafts and Sylhet Tea
  House) with products, a few customers and sample orders. No real personal or business data.
- Do not build panels, APIs or AI features yet; those are later tasks.
- Do not commit .env, vendor/ or node_modules/. Provide .env.example instead.

Verify, and report each output:
- php artisan about
- php artisan migrate:fresh --seed
- php artisan test   (include relationship tests for the new models)
- ./vendor/bin/pint --test
Then mark tasks 1.1-1.3 [x].
```

## Done when

- Tasks 1.1–1.3 are `[x]`, and the verification commands pass on a fresh clone.
- No files outside `examples/gatemart/` and the change's `tasks.md` are changed.
- The database container is your own (`gatemart-opencode-db`), not another agent's.
