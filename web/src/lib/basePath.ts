// 9RouterX — fork addition: path-prefix support for the dashboard SPA
//
// The dashboard is normally served at the origin root, where an origin-relative
// `fetch('/api/...')` reaches the engine directly. A host that mounts the SPA
// under a sub-path (omniroute's embed proxy at
// /dashboard/providers/services/9router/embed/) injects `<base href="...">`,
// which only resolves relative URLs and document attributes — the SPA's
// path-absolute fetches would escape the prefix and hit the parent origin's own
// `/api`. This module derives the prefix from `<base>` and rewrites those
// requests onto it.

/** The path prefix the document is served under, without a trailing slash. */
export function basePathFrom(baseURI: string): string {
  let pathname: string
  try {
    pathname = new URL(baseURI).pathname
  } catch {
    return ''
  }
  return pathname.replace(/\/+$/, '')
}

/** Rewrites an origin-relative URL onto the prefix; other URLs pass through. */
export function rewriteRequestUrl(url: string, basePath: string): string {
  if (!basePath || !url.startsWith('/') || url.startsWith('//')) return url
  if (url === basePath || url.startsWith(`${basePath}/`)) return url
  return `${basePath}${url}`
}

export function currentBasePath(): string {
  return typeof document === 'undefined' ? '' : basePathFrom(document.baseURI)
}

/**
 * Wraps window.fetch so string, URL and Request inputs that point at the
 * origin root are moved under the prefix. No-op at the root.
 */
export function installBasePathFetch(basePath: string = currentBasePath()): void {
  if (!basePath || typeof window === 'undefined') return
  const nativeFetch = window.fetch.bind(window)

  window.fetch = (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    if (typeof input === 'string') return nativeFetch(rewriteRequestUrl(input, basePath), init)
    if (input instanceof URL) {
      if (input.origin !== window.location.origin) return nativeFetch(input, init)
      const path = rewriteRequestUrl(input.pathname, basePath)
      if (path === input.pathname) return nativeFetch(input, init)
      return nativeFetch(new URL(path + input.search + input.hash, input.origin), init)
    }
    if (typeof Request !== 'undefined' && input instanceof Request) {
      const url = new URL(input.url)
      if (url.origin !== window.location.origin) return nativeFetch(input, init)
      const path = rewriteRequestUrl(url.pathname, basePath)
      if (path === url.pathname) return nativeFetch(input, init)
      const next = new URL(path + url.search + url.hash, url.origin)
      return nativeFetch(new Request(next, input), init)
    }
    return nativeFetch(input, init)
  }
}
