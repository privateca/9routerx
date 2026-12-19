# P2 GitHub surface — owner checklist and issue drafts

Checked 2026-12-16 with read-only `gh`/`git` commands.

## Topics (owner only)

Current topics: `ai-gateway`, `golang`, `llm-gateway`, `llm-router`, `openai-proxy`, `openrouter-alternative`, `claude-code`, `cursor`, `litellm-alternative`, `mcp-server`, `prompt-compression`, `semantic-cache`, `token-saver`, `9router`, `ai-agents`, `anthropic`, `cline`, `codex`, `free-ai`, `gemini`.

`9router` is the closest same-name topic (the repo is `9routerx`). The task suggests `omniroute-alternative` or `go-llm-proxy` instead. Owner decides in Settings; keep `9router` if competitor-name search is intentional.

## Releases

37 tags and 37 GitHub Releases; the tag sets match, newest `v1.9.0`. No action needed.

## Discussions

Already enabled. Suggested categories: Q&A and Show and tell.

## Issue drafts

Create only after owner approval. Suggested labels for every draft: `good first issue`, `help wanted`.

### 1. Add Japanese quickstart

**Title:** i18n(ja): add quickstart.md
**Body:** `docs/i18n/ja/` only has `README.md`. Add `quickstart.md` mirroring `docs/i18n/id/quickstart.md`: install, start, create a key, first request, Docker. Keep commands and URLs unchanged. Acceptance: file exists, links resolve, commands match the English quickstart.

### 2. Add Simplified Chinese quickstart

**Title:** i18n(zh-CN): add quickstart.md
**Body:** Same scope as the Japanese quickstart, in `docs/i18n/zh-CN/`. Acceptance: structure matches `id/quickstart.md`, commands unchanged, no stale version numbers.

### 3. Add Brazilian Portuguese translation

**Title:** i18n(pt-BR): add README and quickstart
**Body:** Add `docs/i18n/pt-BR/README.md` and `quickstart.md` from the English source. Keep code blocks, commands and provider numbers verbatim; translate prose only. Acceptance: both files exist, links resolve, no hand-written provider counts.

### 4. Add Spanish translation

**Title:** i18n(es): add README and quickstart
**Body:** Same scope as `pt-BR`, in `docs/i18n/es/`. Acceptance: both files exist, links resolve, no hand-written provider counts.

### 5. Add Unraid Community Apps template

**Title:** packaging: add Unraid Community Apps XML
**Body:** Add an Unraid CA template for the published container: repository `ghcr.io/yanstd888/9routerx:latest`, port `20128`, volume for `/data`, and a short description from the canonical README sentence. Acceptance: XML validates, port/volume match the Dockerfile and deployment docs.

### 6. Add Homebrew tap formula

**Title:** packaging: add a Homebrew tap formula
**Body:** Create a formula that installs the released binary for macOS and Linux, with a checksum per artifact from the release assets. Acceptance: `brew install --build-from-source` or the tap install path is documented and the formula points at a real released version.

### 7. Add Railway deploy template

**Title:** deploy: add a Railway template
**Body:** Add `railway.json` (or a deploy button) that runs the container, maps `20128`, and mounts a persistent volume for `/data`. Document required env vars (`ROUTER_MASTER_KEY` optional). Acceptance: template matches the Render deployment notes and does not commit secrets.

### 8. Mirror the image to Docker Hub

**Title:** release: mirror GHCR image to Docker Hub
**Body:** Add a release workflow step that pushes the same multi-arch image to Docker Hub when `DOCKERHUB_USERNAME`/`DOCKERHUB_TOKEN` secrets exist. Acceptance: workflow is a no-op without secrets, GHCR stays the source of truth, and the README lists both pull commands.
