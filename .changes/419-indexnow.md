## Added

- IndexNow notification after each site deploy: the public key file `site/e4ea216d1f3f5f6f122225b53b303e49.txt` is copied into `_site` by the generator, and the Deploy site workflow POSTs the 40 sitemap URLs to IndexNow right after `deploy-pages`.

## Verification

- `go test ./tools/sitegen/...`
- `go run ./tools/sitegen -out _site` then `test -f _site/e4ea216d1f3f5f6f122225b53b303e49.txt`
