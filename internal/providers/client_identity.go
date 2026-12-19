// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package providers

// Upstream ships one version constant per client family and derives every
// identity header from it (open-sse/providers/registry/codex.js CODEX_CLI_VERSION,
// open-sse/config/grokCli.js GROK_CLI_VERSION). Codex is layered (env override,
// background npm refresh, static pin) and lives in codex_version.go; the rest
// stay one literal per family here instead of one per call site.
const (
	// GrokCLIVersion is the @xai-official/grok identity cli-chat-proxy.grok.com
	// validates; anything below GrokCLIMinimumVersion is refused with HTTP 426.
	GrokCLIVersion = "1.0.44"
	// GrokCLIMinimumVersion is that floor, kept beside the shipped version so a
	// bump that reintroduces an older identity fails loudly instead of at
	// runtime against the proxy.
	GrokCLIMinimumVersion = "1.0.13"
	// GrokCLIUserAgent is the inference-path identity (grok-shell).
	GrokCLIUserAgent = "grok-shell/" + GrokCLIVersion + " (linux; x86_64)"
	// GrokCLIPagerUserAgent is the billing/probe identity. Upstream keeps a
	// separate pager UA because those calls go through the pager client, not
	// the inference one (open-sse/config/grokCli.js GROK_CLI_PAGER_USER_AGENT).
	GrokCLIPagerUserAgent = "grok-pager/" + GrokCLIVersion + " grok-shell/" + GrokCLIVersion + " (linux; x86_64)"

	// GrokCLIClientIdentifier is the x-grok-client-identifier sent by the
	// inference path; the pager paths below use GrokCLIPagerIdentifier.
	GrokCLIClientIdentifier = "grok-shell"
	// GrokCLIPagerIdentifier is the identifier the probe and OAuth paths send.
	GrokCLIPagerIdentifier = "grok-pager"

	// Antigravity client identifiers. Google Cloud Code upstream requires the 'cli'
	// flavor for Gemini 4 Argon tiered models (the 'ide' flavor receives HTTP 404).
	AntigravityCLIVersion   = "1.4.0"
	AntigravityIDEVersion   = "2.23.0"
	AntigravityCLIUserAgent = "antigravity/cli/" + AntigravityCLIVersion + " (aidev_client; os_type=windows; arch=amd64; cl=1000494485; auth_method=consumer)"
	AntigravityIDEUserAgent = AntigravityCLIUserAgent

	// CodebuddyIntlVersion is the codebuddy.ai CLI build the intl lane
	// impersonates. One literal per family: chat, billing, and OAuth surfaces
	// all derive their version here; CN keeps its own build (codebuddyCLIVersion
	// in the executor package) because Tencent ships it separately. Source:
	// OpenCode-go "codebuddy" REGISTRY 2.63.2 is the OAuth IDE build; the chat
	// lane impersonates the CLI banner.
	CodebuddyIntlVersion = "2.175.0"
	// CodebuddyIntlUserAgent is the intl User-Agent string derived from
	// CodebuddyIntlVersion; every intl surface sends exactly this.
	CodebuddyIntlUserAgent = "CLI/" + CodebuddyIntlVersion + " CodeBuddy/" + CodebuddyIntlVersion
)
