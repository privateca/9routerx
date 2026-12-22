## Added

- Demo GIF (`docs/demo/9routerx.gif`, 960x540, 10 fps, 36.3 s, 2.9 MB) and MP4 (`docs/demo/9routerx.mp4`, 1280x720) embedded in the README after the "What is 9RouterX?" paragraph.

## Verification

- `go test ./tools/sitegen/...` passes; `go run ./tools/sitegen -out _site` copies `_site/docs/demo/9routerx.gif` and keeps the README image path.
- Frames come from real `9routerx version` / `9routerx status` output and the screenshots in `docs/screenshots/`; no API keys appear.
