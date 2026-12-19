# r/ClaudeAI post

## Title

Using Claude Code with other models through a local gateway

## Body

Claude Code speaks the Anthropic Messages API. If you already have access to other providers, a local gateway can translate that traffic and let you keep the same CLI workflow.

I use 9RouterX for this. It listens on `127.0.0.1:20128` and exposes both Anthropic and OpenAI-compatible routes, so Claude Code points at the local URL while the gateway decides which upstream handles each request.

```bash
export ANTHROPIC_BASE_URL="http://127.0.0.1:20128"
export ANTHROPIC_API_KEY="sk-YOUR-LOCAL-KEY"
claude
```

Use `127.0.0.1`, not `localhost`, if your Node/Go client resolves `localhost` to IPv6 first.

Important: this does not add Claude quota or bypass Anthropic billing. It points Claude Code at models you already have access to, and you are responsible for each provider's terms. The gateway is open source and self-hosted; the dashboard is embedded in the binary.

```bash
npm install -g 9routerx
9routerx
```

Repo: https://github.com/yanstd888/9routerx

Happy to answer questions about the translation layer or the routing setup.
