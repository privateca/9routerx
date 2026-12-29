// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
// The Material Symbols font is declared in `src/index.css` and shipped from
// `src/assets`, not imported here. The npm package's stylesheet points at its
// own 3.9 MB variable font with every axis live; the vendored copy is the
// same font instanced down to the axes the UI pins (349 KB) and still carries
// every glyph, so no icon name can render as tofu.
import { mount } from 'svelte'
import App from './App.svelte'
import './index.css'
import { registerServiceWorker } from './lib/pwa'
import { installChunkPreloadRecovery } from './lib/chunkLoad'
import { currentBasePath, installBasePathFetch } from './lib/basePath'

// Served under a sub-path (an embed proxy that injects `<base href>`): move
// path-absolute fetches onto the prefix before App mounts and fires its first
// settings request, and skip the service worker — its script and scope belong
// to the root origin the embed is not served from.
const basePath = currentBasePath()
installBasePathFetch(basePath)

// Before anything can request a lazy chunk: a tab left open across a deploy
// holds chunk names the new binary no longer embeds, and Vite reports that as
// `vite:preloadError`. Reloading once per tab turns that into a working page
// instead of a half-rendered or spinner-only dashboard.
installChunkPreloadRecovery()
if (!basePath) registerServiceWorker()
const app = mount(App, {
  target: document.getElementById('app')!,
})
export default app
