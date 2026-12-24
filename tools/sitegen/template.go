// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// ogImageURL is the absolute URL of the social preview card, shared by every
// template's og:image meta. The string is baked into the page markup (the wiki
// template cannot be handed extra data — generateWiki in wiki.go executes it
// with wikiData only), so it lives as one constant here and the templates
// splice it in with a Go constant expression; TestPageTemplateChrome and
// TestWikiTemplateChrome fail if either template ever drifts from it.
//
// Absolute, not relative: og:image is read by crawlers that fetch the image
// out of context — a relative URL would resolve against the crawler's own
// origin, not the /9routerx/ subpath this site is published under.
//
// It points at the 1280x640 landscape preview (docs/social/preview-1280x640.png,
// copied into the site by main.go), not the square logo: card renderers crop a
// square to a strip, and the old 1.97 MB logo made every crawler fetch a heavy
// image for a thumbnail. The logo stays the favicon.
const ogImageURL = "https://9routerx.yanstd.dev/preview-1280x640.png"

// heroStats carries everything the landing is allowed to claim. Every field is
// gathered from the repository at build time; a field the build could not
// compute is a zero (or empty), and the template omits it outright — the page
// never renders a number or an example the build could not back with a file.
type heroStats struct {
	// Version is the VERSION file at the repository root — the same value the
	// release build embeds into the binary.
	Version string
	// Providers is counts.json "total": the built-in provider catalog entries,
	// the same figure every GEN:PROVIDERCOUNT total marker prints. It is a
	// catalog count, not a count of AI vendors or of guaranteed auth flows.
	Providers int
	// WikiPages counts the pages generateWiki publishes (every wiki/*.md;
	// index.md publishes as docs.html).
	WikiPages int
	// Free-catalog facts from counts.json (freemodels.go via providercount).
	FreeModels    int
	FreeProviders int
	Keyless       int
	// ComboStrategies is counts.json "comboStrategies": the dashboard's combo
	// strategy options, "inherit" included.
	ComboStrategies int
	// BuildTargets is counts.json "buildTargets": CROSS_TARGETS in the
	// Makefile, one release binary each.
	BuildTargets int
	// Cards is the provider-catalog breakdown (catalog.go).
	Cards []catalogCard
	// FAQ is the landing subset of wiki/faq.md; the FAQPage JSON-LD is built
	// from the same slice (landing_faq.go).
	FAQ []faqEntry
}

// freeCatalogRowRE matches one freemodels.go catalog row: {"provider", "model",
// regimeXxx}. Mirrors the pattern in tools/sitegen/freecounts_test.go so the
// generator and the guard test read the source the same way.
var freeCatalogRowRE = regexp.MustCompile(`\{"([^"]+)",\s*"[^"]+",\s*(regime[A-Za-z]+)`)

// freeCatalogCounts derives (freeModels, freeProviders, keyless) from the
// freemodels.go source using the same row shape tools/sitegen/freecounts_test.go
// treats as the official parser: rows look like
// {"provider", "model", regimeXxx}. A missing file degrades to zeros, never an
// error, so a temp-dir fixture render still produces the page (just without the
// free-tier numbers rather than inventing them).
func freeCatalogCounts() (models, providersCount, keyless int) {
	data, ok := readFirst(
		filepath.Join("internal", "providers", "freemodels.go"),
		filepath.Join("..", "..", "internal", "providers", "freemodels.go"),
	)
	if !ok {
		return 0, 0, 0
	}
	return parseFreeCatalogCounts(data)
}

// parseFreeCatalogCounts is the pure form freeCatalogCounts runs, split out so
// the scan is unit-tested against a fixture instead of the live catalog.
func parseFreeCatalogCounts(data []byte) (models, providersCount, keyless int) {
	rows := freeCatalogRowRE.FindAllSubmatch(data, -1)
	seen := map[string]bool{}
	for _, row := range rows {
		provider, regime := string(row[1]), string(row[2])
		if regime == "regimeDiscontinued" {
			// Retired ids stay in the source for provenance and grant no
			// access (freeBudgetGrantsAccess); they are not catalogued models.
			continue
		}
		seen[provider] = true
		models++
		if regime == "regimeKeyless" {
			keyless++
		}
	}
	return models, len(seen), keyless
}

// collectHeroStats gathers all the numbers, cards and FAQ entries. Paths are
// relative to the repository root because both the Pages workflow and a local
// render run the generator from there. A missing source degrades to a zero;
// a source that exists but contradicts the page (an unparseable counts.json, a
// catalog example in the wrong category, a missing FAQ entry) is an error that
// fails the build.
func collectHeroStats(wikiDir string) (heroStats, error) {
	counts, err := loadCatalogCounts()
	if err != nil {
		return heroStats{}, err
	}
	stats := heroStats{
		Version:         readVersion(),
		Providers:       counts.Total,
		WikiPages:       countWikiPages(wikiDir),
		FreeModels:      counts.FreeModels,
		FreeProviders:   counts.FreeProviders,
		Keyless:         counts.Keyless,
		ComboStrategies: counts.ComboStrategies,
		BuildTargets:    counts.BuildTargets,
	}
	if stats.FreeModels == 0 {
		stats.FreeModels, stats.FreeProviders, stats.Keyless = freeCatalogCounts()
	}
	if counts.Total > 0 {
		if stats.Cards, err = loadLandingCatalogCards(counts); err != nil {
			return heroStats{}, err
		}
	}
	if stats.FAQ, err = loadLandingFAQ(wikiDir); err != nil {
		return heroStats{}, err
	}
	return stats, nil
}

// readVersion reads the repository's VERSION file — the value `make build`
// embeds and the releases tag.
func readVersion() string {
	data, err := os.ReadFile("VERSION")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// countWikiPages mirrors generateWiki's published set: every wiki/*.md
// (index.md publishes as docs.html).
func countWikiPages(wikiDir string) int {
	entries, err := filepath.Glob(filepath.Join(wikiDir, "*.md"))
	if err != nil {
		return 0
	}
	return len(entries)
}

// pageTemplate is the whole homepage: a masthead, the landing sections, and
// the shared footer. It is pure design — the README no longer embeds here — so
// every section carries its own content and the full README renders at
// readme.html instead.
//
// The landing copy is this repository's own: feature names, commands and claims
// come from README.md and the wiki, never invented here. Numbers come from
// counts.json through heroStats, the provider examples from the registry
// (catalog.go), and the FAQ from wiki/faq.md (landing_faq.go).
//
// Paths are relative because the site is served from the /9routerx/ project
// subpath, where a root-absolute /style.css would 404. The favicon paths are
// no exception: the icon files are copied into the site root by copyIcons, so
// a bare favicon.ico resolves on every page the same way style.css does.
const pageTemplate = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>9RouterX — Self-hosted LLM gateway and token saver</title>
    <meta
      name="description"
      content="{{ .Canonical }}"
    />
    <link rel="canonical" href="` + siteBaseURL + `" />
    <meta name="robots" content="index, follow, max-image-preview:large, max-snippet:-1" />
    <meta property="og:site_name" content="9RouterX" />
    <meta property="og:title" content="9RouterX — Self-hosted LLM gateway and token saver" />
    <meta
      property="og:description"
      content="{{ .Canonical }}"
    />
    <meta property="og:url" content="` + siteBaseURL + `" />
    <meta property="og:type" content="website" />
    <meta property="og:image" content="` + ogImageURL + `" />
    <meta property="og:image:width" content="1280" />
    <meta property="og:image:height" content="640" />
    <meta name="twitter:card" content="summary_large_image" />
    <meta name="twitter:title" content="9RouterX — Self-hosted LLM gateway and token saver" />
    <meta
      name="twitter:description"
      content="{{ .Canonical }}"
    />
    <meta name="twitter:image" content="` + ogImageURL + `" />
    <link rel="alternate" type="text/plain" title="LLM documentation map" href="llms.txt" />
    <link rel="alternate" type="text/plain" title="Full LLM documentation" href="llms-full.txt" />
    <!-- The dashboard's glyph pairing (web/src/index.css): Manrope for display
         and body, Geist Mono for code and technical labels. Both are self-hosted
         (latin subset) in site/fonts/; no third-party origin is contacted. -->
    <link rel="preload" href="fonts/manrope-latin.woff2" as="font" type="font/woff2" crossorigin />
    <link rel="stylesheet" href="style.css" />
    <!-- The real icon files copied from web/public (see copyIcons), in the order
         Google's favicon guidelines ask for. -->
    <link rel="icon" href="favicon.ico" sizes="32x32" />
    <link rel="icon" type="image/png" href="favicon-32x32.png" />
    <link rel="apple-touch-icon" href="apple-touch-icon.png" />
    <style>
      /* The one orchestrated moment on the page: the failover trace prints its
         lines in order, once. Everything else is static. */
      @media (prefers-reduced-motion: no-preference) {
        .trace-line {
          animation: trace-in 0.4s var(--ease) both;
        }
        .trace-line:nth-child(2) { animation-delay: 0.5s; }
        .trace-line:nth-child(3) { animation-delay: 1s; }
        .trace-line:nth-child(4) { animation-delay: 1.5s; }
      }
      @keyframes trace-in {
        from { opacity: 0; transform: translateX(-0.5rem); }
        to { opacity: 1; transform: none; }
      }
    </style>
    <script type="application/ld+json">{{ .Graph }}</script>
  </head>
  <body>
    <a class="skip-link" href="#main">Skip to content</a>

    <header class="masthead">
      <div class="masthead-inner">
        <a class="wordmark" href="index.html">
          <!-- The real logo (site/logo-9routerx-128.png) inside a solid dark
               tile; the tile stays dark in BOTH themes, the way the dashboard
               presents the mark. -->
          <span class="wordmark-mark" aria-hidden="true"
            ><img src="logo-9routerx-128.png" alt="9RouterX — Local AI Gateway and Token Saver Logo" width="128" height="128" loading="lazy" decoding="async"
          /></span>
          <span>9RouterX</span>
        </a>
        <button
          class="menu-toggle"
          id="menu-toggle"
          type="button"
          aria-expanded="false"
          aria-controls="site-menu"
          aria-label="Open menu"
        >
          <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true" focusable="false">
            <path class="menu-line menu-line-1" d="M3 6h18" />
            <path class="menu-line menu-line-2" d="M3 12h18" />
            <path class="menu-line menu-line-3" d="M3 18h18" />
          </svg>
        </button>
        <nav class="site-nav" id="site-menu" aria-label="Project">
          <!-- Every # target below is an id this page renders;
               TestLandingAnchorsResolve checks the built page. -->
          <a href="#flow">How it works</a>
          <a href="#catalog">Providers</a>
          <a href="#token-saver">Token saver</a>
          <a href="#quickstart-title">Quickstart</a>
          <a href="#faq-title">FAQ</a>
          <a href="docs.html">Docs</a>
          <a href="readme.html">README</a>
          <span class="site-nav-actions">
            <a class="btn btn-ghost nav-github" href="https://github.com/{{ .Repo }}">
              <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true" focusable="false"><path fill="currentColor" d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27s1.36.09 2 .27c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8Z"/></svg>
              GitHub
            </a>
            <a class="btn btn-primary nav-install" href="#quickstart-title">Install</a>
          </span>
        </nav>
      </div>
    </header>

    <main id="main">
      <section class="hero" aria-labelledby="hero-title">
        <div class="hero-inner">
          <div class="hero-copy">
            <h1 id="hero-title">9RouterX: self-hosted LLM gateway and token saver</h1>
            <p class="hero-sub">{{ .Canonical }}</p>

            <p class="hero-actions">
              <a class="btn btn-primary btn-lg" href="#quickstart-title">Run in 60 seconds</a>
              <a class="btn btn-ghost btn-lg" href="docs.html">Read the docs</a>
            </p>

            <!-- The install command is in the markup, so no-JS readers and
                 crawlers see it; the button only copies it. -->
            <div class="hero-install">
              <div class="install-head">
                <span class="install-label">npm, any OS</span>
                <button class="install-copy" id="copy-install" type="button">Copy</button>
              </div>
              <pre><code id="install-cmd" data-cmd="npm install -g 9routerx">npm install -g 9routerx</code></pre>
            </div>

            <!-- Proof chips: each one is checkable in the repository. -->
            <ul class="hero-chips" aria-label="Project facts">
              <li>MIT licensed</li>
              <li>One Go binary, dashboard embedded</li>
              {{ if .Stats.BuildTargets }}<li>{{ .Stats.BuildTargets }} release targets: Linux, macOS, Windows</li>{{ end }}
              <li>Listens on 127.0.0.1:20128</li>
              {{ if .Stats.Version }}<li><a href="https://github.com/{{ .Repo }}/releases/latest">v{{ .Stats.Version }}</a></li>{{ end }}
            </ul>
          </div>

          <!-- Catalog numbers, only when the build read them from counts.json. -->
          <div class="hero-panel">
            <dl class="hero-stats">
              {{ if .Stats.Providers }}
              <div class="hero-stat">
                <dd>{{ .Stats.Providers }}</dd>
                <dt>provider entries in the catalog</dt>
              </div>
              {{ end }} {{ if .Stats.FreeModels }}
              <div class="hero-stat">
                <dd>{{ .Stats.FreeModels }}</dd>
                <dt>free models across {{ .Stats.FreeProviders }} providers</dt>
              </div>
              {{ end }} {{ if .Stats.Keyless }}
              <div class="hero-stat">
                <dd>{{ .Stats.Keyless }}</dd>
                <dt>keyless models (no upstream API key)</dt>
              </div>
              {{ end }} {{ if .Stats.ComboStrategies }}
              <div class="hero-stat">
                <dd>{{ .Stats.ComboStrategies }}</dd>
                <dt>combo strategy options</dt>
              </div>
              {{ end }}
            </dl>
            <p class="hero-source">
              Counted from the provider catalog at build time. Catalog inclusion is not a promise
              of upstream availability; see <a href="providers.html">Providers</a>.
            </p>
          </div>
        </div>

        <figure class="hero-shot">
          <img
            src="docs/screenshots/providers.png"
            alt="Providers page of the 9RouterX dashboard in dark theme, showing the provider catalog and connection list"
            width="1280"
            height="800"
            loading="lazy"
            decoding="async"
          />
          <figcaption>The Providers page of the dashboard that ships inside the binary.</figcaption>
        </figure>
      </section>

      <div class="landing">
        <section id="what" aria-labelledby="what-title">
          <h2 id="what-title">What 9RouterX is</h2>
          <p class="landing-lede">
            A gateway you run on your own machine. Your coding tools talk to one local endpoint;
            9RouterX picks the provider, translates the protocol, and moves on when a provider
            fails.
          </p>
          <div class="fact-grid">
            <article class="fact">
              <h3>One endpoint</h3>
              <p>
                <code>http://127.0.0.1:20128/v1</code> accepts OpenAI Chat Completions, Anthropic
                Messages and Responses requests, so Claude Code, Cursor, Codex and Cline keep their
                native protocol. See the <a href="api.html">API reference</a>.
              </p>
            </article>
            <article class="fact">
              <h3>Local by default</h3>
              <p>
                It binds to loopback, requires a local API key, and can seal stored credentials with
                <code>ROUTER_MASTER_KEY</code>. Keys and logs stay on your machine; prompts go only to the
                providers you connect. See <a href="security.html">Security</a>.
              </p>
            </article>
            <article class="fact">
              <h3>One binary</h3>
              <p>
                A native Go build with the dashboard embedded, no Node.js at runtime. It continues
                <a href="https://github.com/decolua/9router">9Router</a> and opens a 9Router
                database as-is. See <a href="migration.html">Migrating from 9Router</a>.
              </p>
            </article>
          </div>
        </section>

        <section id="flow" aria-labelledby="flow-title">
          <h2 id="flow-title">Failover across three tiers</h2>
          <p class="landing-lede">
            Put your accounts in a combo, ordered by cost. When one answers <code>429</code>, runs out
            of quota or fails, the request moves to the next candidate instead of stopping your agent.
          </p>
          <div class="flow-layout">
            <ol class="tiers">
              <li class="tier">
                <h3>Subscription</h3>
                <p>Plans you already pay for, such as Claude Code, Codex or GitHub Copilot.</p>
              </li>
              <li class="tier">
                <h3>Cheap</h3>
                <p>Low-cost paid models, such as GLM or MiniMax, when the plan quota is spent.</p>
              </li>
              <li class="tier">
                <h3>Free</h3>
                <p>Free lanes such as Kiro or OpenCode Free when the budget limit is reached.</p>
              </li>
            </ol>
            <figure class="trace">
              <div class="trace-body" role="img" aria-label="Illustration: a request hits a rate limit on the subscription tier and is answered by the cheap tier">
                <p class="trace-line"><span class="trace-verb">POST</span> /v1/chat/completions <span class="trace-dim">model=my-combo</span></p>
                <p class="trace-line"><span class="trace-tier">subscription</span> <span class="trace-err">429</span> <span class="trace-dim">connection parked until its rate-limit window resets</span></p>
                <p class="trace-line"><span class="trace-tier">cheap</span> <span class="trace-ok">200</span> <span class="trace-dim">response streamed to the client</span></p>
                <p class="trace-line"><span class="trace-tier">free</span> <span class="trace-dim">not needed this time</span></p>
              </div>
              <figcaption>Illustration of one request through a combo, not a log of a real run.</figcaption>
            </figure>
          </div>
          <p class="landing-note">
            A provider that keeps failing is short-circuited by a four-state circuit breaker
            (<code>CLOSED</code>, <code>DEGRADED</code>, <code>OPEN</code>, <code>HALF_OPEN</code>) with
            exponential backoff.{{ if .Stats.ComboStrategies }} Combos offer {{ .Stats.ComboStrategies }} strategy options, from
            plain fallback and round-robin to sticky, capacity and reset-aware routing.{{ end }}
            Read <a href="failover-rate-limits.html">Failover &amp; Rate Limits</a> and
            <a href="combos.html">Combos</a>.
          </p>
        </section>

        <section id="token-saver" aria-labelledby="token-saver-title">
          <h2 id="token-saver-title">Token saver</h2>
          <p class="landing-lede">
            Agent sessions spend most of their tokens re-reading tool output. 9RouterX trims it before
            the model sees it, and keeps the original recoverable.
          </p>
          <div class="fact-grid">
            <article class="fact">
              <h3>RTK compression</h3>
              <p>
                Compresses <code>tool_result</code> content such as diffs, grep output and file
                listings. A failed command's output is never compressed, and JSON is left intact.
              </p>
            </article>
            <article class="fact">
              <h3>Reversible compaction</h3>
              <p>
                Oversized output is parked behind a short marker; the model calls
                <code>get_original_context(id)</code> to read it back within a TTL (6 hours by
                default).
              </p>
            </article>
            <article class="fact">
              <h3>Output styles</h3>
              <p>
                Caveman, Ponytail and ADHD change how the model writes, for shorter or more
                scannable answers. Each saver can be tested before it is enabled.
              </p>
            </article>
          </div>
          <p class="landing-note">
            The <a href="token-saver.html">Token Saver guide</a> cites 20&ndash;40% fewer input tokens
            from RTK. Savings depend on the workload, so measure on your own traffic in
            <a href="usage-analytics.html">Usage &amp; Analytics</a>.
          </p>
        </section>

        <section id="catalog" aria-labelledby="catalog-title">
          <h2 id="catalog-title">Providers</h2>
          <p class="landing-lede">
            {{ if .Stats.Providers }}The catalog holds {{ .Stats.Providers }} built-in provider entries, grouped by how you
            connect them.{{ else }}The catalog groups providers by how you connect them.{{ end }} The groups describe the
            catalog, not a guaranteed sign-in flow for every entry.
          </p>
          {{ if .Stats.Cards }}
          <ul class="catalog-grid">
            {{ range .Stats.Cards }}
            <li class="catalog-card">
              <a href="{{ .Href }}">
                <span class="catalog-num">{{ .Count }}</span>
                <span class="catalog-label">{{ .Label }}</span>
              </a>
              <p class="catalog-examples">{{ range $i, $name := .Examples }}{{ if $i }}, {{ end }}{{ $name }}{{ end }}</p>
              <p class="catalog-note">{{ .Note }}</p>
            </li>
            {{ end }}
          </ul>
          {{ end }}
          <div class="codeblock catalog-endpoint">
            <div class="install-head">
              <span class="install-label">The endpoint every client points at</span>
            </div>
            <pre><code>http://127.0.0.1:20128/v1</code></pre>
          </div>
        </section>

        <section aria-labelledby="quickstart-title">
          <h2 id="quickstart-title">Run it in four steps</h2>
          <p class="landing-lede">
            Defaults are enough: port <code>20128</code>, loopback only, data in
            <code>~/.9router</code>.
          </p>
          <ol class="steps">
            <li class="step">
              <h3>Install</h3>
              <p>npm fetches the binary for your platform. The script installer (Linux and macOS),
                the container image and the release binaries are alternatives.</p>
              <div class="codeblock">
                <div class="install-head"><span class="install-label">npm</span></div>
                <pre><code>npm install -g 9routerx</code></pre>
              </div>
              <details class="alt-install">
                <summary>Other ways to install</summary>
                <div class="codeblock">
                  <div class="install-head"><span class="install-label">script installer</span></div>
                  <pre><code>curl -fsSL https://raw.githubusercontent.com/yanstd888/9routerx/main/install.sh | bash</code></pre>
                </div>
                <div class="codeblock">
                  <div class="install-head"><span class="install-label">container (HOST=0.0.0.0 is required for a published port)</span></div>
                  <pre><code>docker run -d --name 9routerx --restart unless-stopped \
  -p 20128:20128 -v "$HOME/.9router:/data" \
  -e PORT=20128 -e DATA_DIR=/data -e HOST=0.0.0.0 \
  -e INITIAL_PASSWORD=your-secure-password \
  ghcr.io/yanstd888/9routerx:latest</code></pre>
                </div>
                <p>
                  Release binaries and <code>SHA256SUMS.txt</code> are on
                  <a href="https://github.com/{{ .Repo }}/releases/latest">GitHub Releases</a>. Full options:
                  <a href="installation.html">Installation</a>.
                </p>
              </details>
            </li>
            <li class="step">
              <h3>Run it</h3>
              <p>
                Open the dashboard at <code>http://localhost:20128</code>. On localhost the initial
                password is <code>123456</code> unless you set <code>INITIAL_PASSWORD</code> (remote access
                requires one); change it in Settings &rarr; Profile.
              </p>
              <div class="codeblock">
                <div class="install-head"><span class="install-label">shell</span></div>
                <pre><code>9routerx</code></pre>
              </div>
            </li>
            <li class="step">
              <h3>Create a key</h3>
              <p>
                Settings &rarr; API Keys &rarr; Create Key. Without a key, requests return
                <code>401 Authentication required</code>.
              </p>
            </li>
            <li class="step">
              <h3>Send a request</h3>
              <p>
                <code>oc/big-pickle</code> is an OpenCode model that needs no upstream login. Per-tool
                settings are in <a href="client-setup.html">Client Setup</a>.
              </p>
              <div class="codeblock">
                <div class="install-head"><span class="install-label">curl</span></div>
                <pre><code>curl http://127.0.0.1:20128/v1/chat/completions \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer &lt;your-gateway-key&gt;' \
  -d '{"model":"oc/big-pickle","messages":[{"role":"user","content":"Say OK"}]}'</code></pre>
              </div>
            </li>
          </ol>
        </section>

        <section id="compare" aria-labelledby="compare-title">
          <h2 id="compare-title">Benchmarks and comparisons</h2>
          <p class="landing-lede">
            Measured numbers live on one page with their run date and method. The comparisons say
            when another tool is the better pick.
          </p>
          <ul class="link-grid">
            <li>
              <a href="benchmark.html">Gateway benchmark</a>
              <p>Local mock upstream, 500 requests per concurrency level from c1 to c100, streaming and non-streaming.</p>
            </li>
            <li>
              <a href="vs-litellm.html">9RouterX vs LiteLLM</a>
              <p>A single Go binary against a Python SDK plus proxy server.</p>
            </li>
            <li>
              <a href="vs-openrouter.html">9RouterX vs OpenRouter</a>
              <p>Software you run yourself against a hosted cloud service.</p>
            </li>
            <li>
              <a href="vs-omniroute.html">9RouterX vs OmniRoute</a>
              <p>A small binary against a larger provider catalog.</p>
            </li>
            <li>
              <a href="vs-9router.html">9RouterX vs 9Router</a>
              <p>The Go port against the original Node.js project.</p>
            </li>
            <li>
              <a href="comparison.html">All comparisons</a>
              <p>Runtime, install footprint and features side by side, with check dates.</p>
            </li>
          </ul>
        </section>

        <section id="docs" aria-labelledby="docs-title">
          <h2 id="docs-title">Documentation</h2>
          <p class="landing-lede">
            {{ if .Stats.WikiPages }}{{ .Stats.WikiPages }} pages, grouped by task.{{ else }}Grouped by task.{{ end }}
            Pick the path that matches what you are doing.
          </p>
          <ul class="link-grid">
            <li>
              <a href="installation.html">Get it running</a>
              <p>Installation, client setup, and migrating from 9Router.</p>
            </li>
            <li>
              <a href="combos.html">Route requests</a>
              <p>Providers, free models, combos and failover.</p>
            </li>
            <li>
              <a href="token-saver.html">Spend fewer tokens</a>
              <p>RTK, reversible compaction and usage analytics.</p>
            </li>
            <li>
              <a href="security.html">Run it safely</a>
              <p>Security, governance, Docker and VPS deployment, operations.</p>
            </li>
          </ul>
          <p class="landing-note"><a href="docs.html">Open the documentation hub</a></p>
        </section>

        {{ if .Stats.FAQ }}
        <section id="faq" aria-labelledby="faq-title">
          <h2 id="faq-title">Questions</h2>
          <div class="faq-list">
            {{ range .Stats.FAQ }}
            <details>
              <summary>{{ .Question }}</summary>
              {{ .AnswerHTML }}
            </details>
            {{ end }}
          </div>
          <p class="landing-note"><a href="faq.html">All questions</a></p>
        </section>
        {{ else }}
        <section id="faq" aria-labelledby="faq-title">
          <h2 id="faq-title">Questions</h2>
          <p class="landing-note"><a href="faq.html">Read the FAQ</a></p>
        </section>
        {{ end }}

        <section id="community" aria-labelledby="community-title">
          <h2 id="community-title">Community</h2>
          <ul class="link-grid">
            <li>
              <a href="https://github.com/{{ .Repo }}">GitHub</a>
              <p>Source, issues and releases.</p>
            </li>
            <li>
              <a href="https://t.me/aiclub_id">Telegram @aiclub_id</a>
              <p>Release notes, setup tips and support in Bahasa Indonesia.</p>
            </li>
            <li>
              <a href="contributing.html">Contributing</a>
              <p>How to build, test and send a change.</p>
            </li>
          </ul>
        </section>
      </div>

      <section class="cta" aria-labelledby="cta-title">
        <h2 id="cta-title">Install it and point your CLI at it.</h2>
        <div class="hero-install cta-install">
          <div class="install-head">
            <span class="install-label">npm, any OS</span>
            <button class="install-copy" id="copy-cta" type="button">Copy</button>
          </div>
          <pre><code id="cta-cmd" data-cmd="npm install -g 9routerx">npm install -g 9routerx</code></pre>
        </div>
        <p class="cta-note">MIT licensed. <a href="readme.html">Read the full README</a>.</p>
      </section>
    </main>

` + colophon + `

    <script>
      // Menu and copy buttons. Small, inline, dependency-free.
      (function () {
        var root = document.documentElement;
        root.classList.add("js");

        // Mobile menu. Without JS the panel renders open (the html.js gate in
        // the stylesheet). Escape closes, a link click closes, and resizing past
        // the breakpoint closes.
        var toggle = document.getElementById("menu-toggle");
        var menu = document.getElementById("site-menu");
        var setMenu = function (open) {
          if (!toggle || !menu) return;
          root.classList.toggle("menu-open", open);
          menu.classList.toggle("open", open);
          toggle.setAttribute("aria-expanded", open ? "true" : "false");
          toggle.setAttribute("aria-label", open ? "Close menu" : "Open menu");
        };
        if (toggle && menu) {
          toggle.addEventListener("click", function () {
            setMenu(!menu.classList.contains("open"));
          });
          menu.addEventListener("click", function (e) {
            if (e.target instanceof Element && e.target.closest("a")) setMenu(false);
          });
          document.addEventListener("keydown", function (e) {
            if (e.key === "Escape") setMenu(false);
          });
          window.addEventListener("resize", function () {
            if (window.innerWidth > 768) setMenu(false);
          });
        }

        // Copy buttons: each copies the [data-cmd] of its own install block.
        var done = function (btn, ok) {
          btn.textContent = ok ? "Copied" : "Copy failed";
          setTimeout(function () {
            btn.textContent = "Copy";
          }, 1600);
        };
        var copyText = function (btn, text) {
          if (navigator.clipboard && navigator.clipboard.writeText) {
            navigator.clipboard.writeText(text).then(
              function () { done(btn, true); },
              function () { done(btn, false); }
            );
            return;
          }
          var ta = document.createElement("textarea");
          ta.value = text;
          document.body.appendChild(ta);
          ta.select();
          var ok = false;
          try {
            ok = document.execCommand("copy");
          } catch (e) {
            ok = false;
          }
          document.body.removeChild(ta);
          done(btn, ok);
        };
        var blocks = document.querySelectorAll(".install-copy");
        for (var b = 0; b < blocks.length; b++) {
          (function (btn) {
            var block = btn.closest(".hero-install");
            var source = block ? block.querySelector("code[data-cmd]") : null;
            if (!source) return;
            btn.addEventListener("click", function () {
              copyText(btn, source.getAttribute("data-cmd") || source.textContent);
            });
          })(blocks[b]);
        }
      })();
    </script>
  </body>
</html>
`

// colophon is the footer both published pages share — the homepage and
// readme.html — kept in exactly one place so the two cannot drift. It is
// spliced into both templates as a Go constant expression, and both execute it
// with .Repo, .Year and the blob helper in scope. It carries no counts: a
// number here would be one more copy to keep in step with counts.json.
const colophon = `    <footer class="colophon">
      <div class="colophon-inner">
        <div class="colophon-brand">
          <a class="wordmark" href="index.html">
            <span class="wordmark-mark" aria-hidden="true"
              ><img src="logo-9routerx-128.png" alt="9RouterX — Local AI Gateway and Token Saver Logo" width="128" height="128" loading="lazy" decoding="async"
            /></span>
            <span>9RouterX</span>
          </a>
          <p>Self-hosted LLM gateway and token saver in one Go binary.</p>
        </div>
        <nav class="colophon-columns" aria-label="Footer">
          <div class="colophon-col">
            <h3>Product</h3>
            <ul>
              <li><a href="docs.html">Docs</a></li>
              <li><a href="installation.html">Installation</a></li>
              <li><a href="providers.html">Providers</a></li>
              <li><a href="token-saver.html">Token Saver</a></li>
              <li><a href="dashboard.html">Dashboard</a></li>
              <li><a href="cli.html">CLI</a></li>
            </ul>
          </div>
          <div class="colophon-col">
            <h3>Resources</h3>
            <ul>
              <li><a href="security.html">Security</a></li>
              <li><a href="faq.html">FAQ</a></li>
              <li><a href="https://github.com/{{ .Repo }}/releases">Releases</a></li>
              <li><a href="https://www.npmjs.com/package/9routerx">npm package</a></li>
              <li><a href="readme.html">Full README</a></li>
            </ul>
          </div>
          <div class="colophon-col">
            <h3>Community</h3>
            <ul>
              <li><a href="https://t.me/aiclub_id"><svg class="ico" viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path d="M21.8 3.2 18.1 20.3c-.3 1.1-1 1.4-2 .9l-5.4-4-2.6 2.5c-.3.3-.6.5-1.2.5l.4-5.7 9.8-8.9c.4-.4-.1-.6-.6-.3L6.6 12.6 1.5 11c-1.1-.3-1.1-1.1.2-1.6l18.6-7.2c.9-.3 1.6.2 1.5 1Z"/></svg> Telegram group</a></li>
              <li><a href="https://github.com/{{ .Repo }}">GitHub repo</a></li>
              <li><a href="https://github.com/{{ .Repo }}/issues">GitHub Issues</a></li>
            </ul>
          </div>
        </nav>
        <p class="colophon-legal">
          &copy; {{ .Year }} 9RouterX. MIT licensed. A Go + Svelte source port continuing
          <a href="https://github.com/decolua/9router">9Router</a> and
          <a href="https://github.com/luqman-v1/9router-go">9router-go</a>; the ownership
          inventory lives in <a href="{{ blob "ATTRIBUTION.md" }}">ATTRIBUTION.md</a>.
        </p>
      </div>
    </footer>`

// readmeTemplate is the chrome for readme.html — the full README on its own
// page now that the homepage is pure design. Same masthead, footer and
// stylesheet as the homepage so the two read as one site; the article gets the
// same .prose treatment the wiki pages have, without the sidebar: the README is
// one document, not a section of docs. The README's own H1 stays an H1 here —
// the page belongs to it — and the theme boot script matches the wiki's so a
// choice made anywhere holds everywhere. Its FAQPage JSON-LD comes from the
// README's own FAQ section, which this page renders.
var readmeTemplate = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>README — 9RouterX</title>
    <meta name="description" content="The full 9RouterX README: features, quickstart, provider catalog and FAQ for the single-binary local AI gateway." />
    <link rel="canonical" href="https://9routerx.yanstd.dev/readme.html" />
    <meta name="robots" content="index, follow, max-image-preview:large, max-snippet:-1" />
    <meta property="og:site_name" content="9RouterX" />
    <meta property="og:title" content="README — 9RouterX" />
    <meta property="og:description" content="The full 9RouterX README: features, quickstart, provider catalog and FAQ for the single-binary local AI gateway." />
    <meta property="og:url" content="https://9routerx.yanstd.dev/readme.html" />
    <meta property="og:type" content="article" />
    <meta name="twitter:card" content="summary_large_image" />
    <meta name="twitter:title" content="README — 9RouterX" />
    <meta name="twitter:description" content="The full 9RouterX README: features, quickstart, provider catalog and FAQ for the single-binary local AI gateway." />
    <meta name="twitter:image" content="` + ogImageURL + `" />
    <link rel="alternate" type="text/plain" title="LLM documentation map" href="llms.txt" />
    <link rel="alternate" type="text/plain" title="Full LLM documentation" href="llms-full.txt" />
    <link rel="preload" href="fonts/manrope-latin.woff2" as="font" type="font/woff2" crossorigin />
    <link rel="stylesheet" href="style.css" />` + `
    <link rel="icon" href="favicon.ico" sizes="32x32" />
    <link rel="icon" type="image/png" href="favicon-32x32.png" />
    <link rel="apple-touch-icon" href="apple-touch-icon.png" />
    <meta property="og:image" content="` + ogImageURL + `" />
    {{ if .FAQ }}<script type="application/ld+json">{{ .FAQ }}</script>{{ end }}
    <style>
      /* Article width for the standalone README. The .prose typography and the
         table scroll wrappers come from style.css; this only frames them. */
      .readme-article {
        max-width: 860px;
        margin: 0 auto;
        padding: 2.5rem 1.25rem 4rem;
      }
      @media (min-width: 768px) {
        .readme-article {
          padding: 3.5rem 2rem 5rem;
        }
      }
      /* The nav above the README: this page's plain <nav> gets no rule from
         style.css (the homepage's links moved to .site-nav), so without this
         it renders as cramped, underlined, blue links — one sentence, not a
         bar. Same look as the homepage navbar: muted, spaced, accent hover. */
      .masthead nav {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 1.25rem;
        font-size: 0.9375rem;
      }
      .masthead nav a {
        display: inline-block;
        padding: 0.6rem 0;
        color: var(--text-muted);
        text-decoration: none;
        transition: color var(--ease) 0.2s;
      }
      .masthead nav a:hover {
        color: var(--link);
        text-decoration: underline;
        text-decoration-thickness: 2px;
        text-underline-offset: 3px;
      }
      /* Icon sizing for the svg.ico markers injected by icons.go. This page
         embeds the README body, so it needs the same block the homepage
         carried before the landing split — without it the icons render at
         the browser's 300x150 SVG default with a solid black fill (the
         "giant black circle" bug). */
      .prose svg.ico {
        fill: none;
        stroke: currentColor;
        stroke-width: 2;
        stroke-linecap: round;
        stroke-linejoin: round;
        width: 1em;
        height: 1em;
        vertical-align: -0.15em;
      }
      .prose h2 svg.ico,
      .prose h3 svg.ico {
        width: 1.15em;
        height: 1.15em;
        vertical-align: -0.18em;
        margin-right: 0.45em;
      }
      .prose a svg.ico {
        vertical-align: -0.12em;
        margin-right: 0.3em;
      }
      .prose li svg.ico {
        margin-right: 0.4em;
      }
      .prose ul.md-pros,
      .prose ul.md-cons {
        list-style: none;
        padding-left: 1.5rem;
      }
      .prose ul.md-pros svg.ico {
        color: var(--ok);
      }
      .prose ul.md-cons svg.ico {
        color: var(--err);
      }
    </style>
    <script>
      // Apply the stored theme before the first paint — the same snippet the
      // wiki pages run, reading the same key the dashboard writes.
      (function () {
        try {
          var stored = localStorage.getItem("9router-theme");
          if (stored !== "light" && stored !== "dark") return;
          var root = document.documentElement;
          root.classList.toggle("dark", stored === "dark");
          root.classList.toggle("light", stored === "light");
        } catch (e) {
          // Storage unavailable: the media query stands as the theme.
        }
      })();
    </script>
  </head>
  <body>
    <a class="skip-link" href="#main">Skip to content</a>

    <header class="masthead">
      <div class="masthead-inner">
        <a class="wordmark" href="index.html">
          <span class="wordmark-mark" aria-hidden="true"
            ><img src="logo-9routerx-128.png" alt="9RouterX — Local AI Gateway and Token Saver Logo" width="128" height="128" loading="lazy" decoding="async"
          /></span>
          <span>9RouterX</span>
        </a>
        <nav aria-label="Project">
          <a href="index.html">Home</a>
          <a href="docs.html">Docs</a>
          <a href="https://github.com/{{ .Repo }}">Repository</a>
          <a href="https://github.com/{{ .Repo }}/releases">Releases</a>
          <a href="https://t.me/aiclub_id"><svg class="ico" viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path d="M21.8 3.2 18.1 20.3c-.3 1.1-1 1.4-2 .9l-5.4-4-2.6 2.5c-.3.3-.6.5-1.2.5l.4-5.7 9.8-8.9c.4-.4-.1-.6-.6-.3L6.6 12.6 1.5 11c-1.1-.3-1.1-1.1.2-1.6l18.6-7.2c.9-.3 1.6.2 1.5 1Z"/></svg> Telegram group</a>
        </nav>
      </div>
    </header>

    <main id="main">
      <!-- The full README, rendered from README.md by tools/sitegen on every
           push to main. The HTML passes through unescaped because it is this
           repository's own README: the same file GitHub renders for everyone
           reading the repo. -->
      <article class="prose readme-article">{{ .Body }}</article>
    </main>

` + colophon + `
  </body>
</html>
`
