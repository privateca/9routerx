# r/LocalLLaMA post

## Title

I built a local Go gateway to route between free and paid LLM providers

## Body

I kept juggling separate endpoints, keys and rate limits for different providers, so I wrote a local gateway that gives every client one OpenAI/Anthropic-compatible URL and decides where the request goes.

9RouterX is a single Go binary with embedded SQLite and a dashboard:

- Subscription → cheap → free cascade, with failover when a provider is rate-limited.
- Per-key budgets and scopes, so a key given to a coding agent cannot spend everything.
- Token saving on tool output before the request leaves the machine.
- OpenAI, Anthropic, Responses, embeddings, Ollama-compatible, MCP and A2A routes.

It runs on `127.0.0.1:20128` by default. Free and keyless providers are included; paid providers use your own keys.

What I am not claiming: it is not a hosted service, it is not affiliated with 9Router/OpenRouter/LiteLLM/OmniRoute, and provider lanes do break when upstreams change. Web-cookie lanes are opt-in and you own the terms-of-service risk.

```bash
npm install -g 9routerx
9routerx
```

Repo: https://github.com/yanstd888/9routerx

I would like feedback from people running local models: which routing policy do you actually want (cost, latency, context length, or a hard preference order)?
