# Show HN draft

## Title

TODO(P1-A): insert one final benchmark number, then recheck the 80-character limit.

`Show HN: 9RouterX – a self-hosted LLM gateway in one Go binary`

## First comment (from the maker)

Hi HN, I'm Muhammad Dian. 9RouterX is a self-hosted LLM gateway and token saver written in Go. It gives Claude Code, Cursor, Codex and similar clients one local OpenAI/Anthropic-compatible endpoint, then routes across hundreds of providers with a subscription → cheap → free cascade.

I wrote it in Go because the gateway sits on every request: I wanted one static binary, embedded SQLite and a dashboard, with no Node or Python runtime to babysit. The dashboard is embedded, so `9routerx` is the whole install.

What it does:

- Multi-provider routing with failover, per-key budgets and CIDR/endpoint scopes.
- Token saving on tool output (compression, per-tool filters) before the request goes upstream.
- Semantic and prompt caching, plus provider health and quota tracking.
- OpenAI, Anthropic, Responses, embeddings, Ollama-compatible, MCP and A2A routes.

Honest limitations: this is a young, single-maintainer project. Provider integrations break when upstreams change. Web-cookie and browser lanes are opt-in and carry their own terms-of-service risk. The benchmark against OmniRoute and 9Router is still being re-run at the full request budget, so I am not quoting a final number yet.

Try it:

```bash
npm install -g 9routerx
9routerx
```

Dashboard: http://127.0.0.1:20128

I would especially like feedback on the routing defaults and on which provider/client combination fails first for you.
