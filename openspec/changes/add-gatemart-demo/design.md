# Design

## Context

See proposal.md for motivation and specs/gatemart-demo/spec.md for behavior. NexusGate.md (section 9, "Demo applications") sets the rules: demos live in `examples/`, may use any stack, use synthetic data, are excluded from language statistics, and have their own CI job.

## Goals / Non-Goals

**Goals:**
- A believable marketplace that can be built in about three part-time weeks.
- Clear mapping from GateMart endpoints to NexusGate features (per-vendor keys and limits, caching, strict checkout limits, AI gateway).

**Non-Goals:**
- Production readiness, real payments, payouts, shipping, coupons, reviews, a polished storefront.

## Decisions

- **Laravel 13 with Filament for the panels.** Filament provides separate admin and vendor panels with their own authentication quickly. Alternative: Django. Rejected because it adds a new framework while Python is already covered by the planned FastAPI AI service, and Laravel is the author's strongest stack.
- **Sanctum personal access tokens with abilities for the APIs.** Each vendor's token carries abilities such as `products:write`, which mirrors the scopes NexusGate will enforce. Alternative: Passport (OAuth2). Rejected as heavier than the demo needs.
- **Laravel AI SDK (`laravel/ai`).** Agents with structured output generate descriptions, embeddings power semantic search, and an agent with tools powers the assistant. Provider and base URL come from configuration, using the SDK's OpenAI-compatible provider URL to route calls through NexusGate later.
- **Ollama as the default demo provider; `Agent::fake()` and `Embeddings::fake()` in tests.** This keeps the demo and CI free of paid keys. Alternative: a hosted provider by default. Rejected because reviewers may not have keys.
- **PostgreSQL with pgvector.** One database holds relational data and embeddings. Alternative: SQLite plus a separate vector store. Rejected because pgvector matches the NexusGate stack and is a single service in Compose.
- **The assistant's order tool is scoped to the signed-in customer.** The tool receives the authenticated customer ID from the application, never from the model, so model output cannot widen access.
- **Location `examples/gatemart/` in the NexusGate repository.** One clone and one Compose command run the whole demo. Alternative: a separate repository. Rejected for now because GateMart exists to demonstrate NexusGate; it can be split out later.

## Risks / Trade-offs

- [Scope creep in a marketplace] → The non-goals list is fixed; new marketplace features need a new change.
- [PHP dominating repository statistics] → `examples/** linguist-vendored` in `.gitattributes`.
- [Local models are slow or less accurate] → Features must tolerate slow responses (queued description generation, streaming chat); quality is not the point of the demo.
- [Large uploads vs gateway body limit] → Product images go through separate routes with their own gateway limit once multi-route configuration exists (v0.2.0).

## Migration Plan

New application; no existing data. Remove `examples/gatemart/` to roll back.
