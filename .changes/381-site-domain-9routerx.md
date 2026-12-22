## Changed

- The project site now lives at `https://9routerx.yanstd.dev`. Canonical URLs, `og:url`, the sitemap, `llms.txt`, the JSON-LD author link, the 404 page (root-absolute paths now start at `/`), the Pages workflow assertions, the README and the translated docs all use the new address. The old `yanstd888.github.io/9routerx` address is redirected by GitHub Pages.

## Verification

- `go test ./tools/sitegen/...` and the generated-site assertions in the `Deploy site` workflow pass on the PR (canonical, `og:url` and sitemap root name the new host).
