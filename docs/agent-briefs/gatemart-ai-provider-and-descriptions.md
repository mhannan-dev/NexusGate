# Brief: GateMart AI provider configuration and product descriptions

**Agent:** OpenCode.
**Change:** `openspec/changes/add-gatemart-demo`, tasks 4.4 and 4.1, in that order.
**Directory:** `examples/gatemart/` only (and the task checkboxes in the change's `tasks.md`).
**Order:** Continue on `feat/gatemart-1.1-to-1.3-data-model` in `../NexusGate-opencode`, after task 3.2 (commit `c378645`). Claude Code is reviewing tasks 1.1–3.2; stack new commits, one per task.

## Setup

```bash
cd E:/DockerProjects/NexusGate-opencode
git status            # clean
docker start gatemart-opencode-db
```

No Ollama or paid key is needed: tests use the Laravel AI SDK fakes. For a manual check with a local model, Ollama listens on `127.0.0.1:11434`. Never commit keys.

## Prompt

```
Implement tasks 4.4 and then 4.1 of openspec/changes/add-gatemart-demo in examples/gatemart, on
the current branch, one commit per task.

Read first:
- AGENTS.md
- NexusGate.md, section 9 "Demo applications" (the AI gateway row: GateMart's AI calls will be
  routed through NexusGate by pointing the SDK's OpenAI-compatible URL at the gateway)
- openspec/changes/add-gatemart-demo/design.md and specs/gatemart-demo/spec.md (requirements
  "AI product descriptions" and "Configurable AI provider endpoint")

Task 4.4 - configurable provider:
- Read the provider, model and base URL from config and .env (for example GATEMART_AI_PROVIDER,
  GATEMART_AI_MODEL, GATEMART_AI_BASE_URL), with Ollama at http://127.0.0.1:11434 as the
  documented default. Use the Laravel AI SDK's OpenAI-compatible provider so that changing only
  the base URL moves every AI request to another endpoint (later the NexusGate AI gateway).
- No API key is required for Ollama; when a key is configured, it comes from .env only and is
  never logged. Update .env.example with placeholders, not values.
- Test with a faked HTTP client that changing the base URL in configuration changes the host
  every AI request goes to, and that no request is sent when the feature is unused.

Task 4.1 - product descriptions:
- In the vendor panel, a vendor can generate a description for their own product from its name,
  category and attributes, using an agent with structured output (description text plus a short
  list of highlights).
- The generated text is shown as a suggestion in the form; the product changes only when the
  vendor saves. A vendor can never generate for another vendor's product.
- Failures (provider down, invalid structured output) show a clear Filament notification and
  leave the product unchanged.
- Tests with Agent::fake(): suggestion shown and product unchanged until save; save persists it;
  another vendor's product is forbidden; provider failure leaves the product unchanged.

Verify, and paste each output (in examples/gatemart):
- php artisan migrate:fresh --seed
- php artisan test
- ./vendor/bin/pint --test
- openspec validate --all --strict   (repository root)
Mark each task [x] only when its verification passes. Commit bodies list the change and its
verification. Do not push and do not merge.
```

## Done when

- Tasks 4.4 and 4.1 are `[x]`; the test suite passes without network access or paid keys.
