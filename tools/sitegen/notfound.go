// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import "path/filepath"

// notFoundPage is the file GitHub Pages serves for a missing path under the
// project site.
const notFoundPage = "404.html"

// notFoundTemplate is a static page, so it carries no template actions. Every
// URL is root-absolute (/9routerx/...): GitHub Pages serves this file for a
// missing path at any depth, and a relative style.css would resolve against
// that missing directory and 404 too. It is noindex and left out of the
// sitemap.
const notFoundTemplate = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>Page not found — 9RouterX</title>
    <meta name="robots" content="noindex" />
    <meta name="description" content="This 9RouterX page does not exist. Start from the docs hub, the installation guide or the FAQ." />
    <link rel="stylesheet" href="/9routerx/style.css" />
    <link rel="icon" href="/9routerx/favicon.ico" sizes="32x32" />
  </head>
  <body>
    <a class="skip-link" href="#main">Skip to content</a>
    <header class="masthead">
      <div class="masthead-inner">
        <a class="wordmark" href="/9routerx/">
          <span class="wordmark-mark" aria-hidden="true"
            ><img src="/9routerx/logo-9routerx-128.png" alt="" width="128" height="128" loading="lazy" decoding="async"
          /></span>
          <span>9RouterX</span>
        </a>
      </div>
    </header>
    <main id="main" class="notfound">
      <p class="notfound-code">404</p>
      <h1>This page is not here.</h1>
      <p>
        The link may be old, or the page moved when the docs were reorganised. These are the
        places most readers were looking for:
      </p>
      <ul class="notfound-links">
        <li><a href="/9routerx/">Home</a></li>
        <li><a href="/9routerx/docs.html">Documentation hub</a></li>
        <li><a href="/9routerx/installation.html">Installation</a></li>
        <li><a href="/9routerx/faq.html">FAQ</a></li>
      </ul>
      <p>
        Still stuck? <a href="https://github.com/yanstd888/9routerx/issues">Open an issue</a> with the
        URL you followed.
      </p>
    </main>
  </body>
</html>
`

// write404 writes the not-found page into outDir.
func write404(outDir string) error {
	return writeFile(filepath.Join(outDir, notFoundPage), []byte(notFoundTemplate))
}
