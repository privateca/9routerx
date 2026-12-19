# Run Claude Code on free models with a single Go binary

Claude Code is a good client, but it does not have to talk to only one upstream. A local gateway can give it an Anthropic-compatible endpoint and route each request to whichever provider you have configured.

This tutorial uses 9RouterX, an open-source gateway written in Go. It ships as one binary with an embedded dashboard and SQLite, so there is no Node or Python runtime to install alongside it.

## What you need

- Claude Code installed.
- Go 1.27+ only if you build from source; the npm package and Docker image need no Go toolchain.
- At least one provider: a free/keyless lane, an API key, or an OAuth account.

## 1. Install and start

```bash
npm install -g 9routerx
9routerx
```

Open http://127.0.0.1:20128. The first-login password is `123456`; change it in Settings → Profile.

Docker works too:

```bash
docker run -p 20128:20128 ghcr.io/yanstd888/9routerx:latest
```

## 2. Connect a provider

In the dashboard, open Providers and connect one. Free and keyless providers are available; for paid providers, paste your own key. Keep the provider's terms of service in mind.

## 3. Create a local key

Settings → API Keys → Create Key. Copy the `sk-...` value. This key authenticates Claude Code to the gateway, not to the upstream provider.

## 4. Point Claude Code at the gateway

```bash
export ANTHROPIC_BASE_URL="http://127.0.0.1:20128"
export ANTHROPIC_API_KEY="sk-YOUR-KEY"
claude
```

If the client cannot connect, use `127.0.0.1` explicitly. Some Node/Go clients resolve `localhost` to IPv6 `::1` first.

## 5. Verify the route

Send one request through the OpenAI-compatible endpoint:

```bash
curl http://127.0.0.1:20128/v1/chat/completions \
  -H "Authorization: Bearer $ANTHROPIC_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"oc/big-pickle","messages":[{"role":"user","content":"hello"}]}'
```

Then check the dashboard's request log to see which provider handled it.

## What this does and does not do

It does not add Claude quota or bypass Anthropic billing. It translates the client protocol and routes to providers you already have access to. Free tiers change, provider lanes break, and you are responsible for complying with each provider's terms.

The benchmark against OmniRoute and 9Router is being re-run at the full request budget. TODO(P1-A): add the final median and the exact command before publishing.

Repo: https://github.com/yanstd888/9routerx
