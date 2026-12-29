// 9RouterX — fork addition: path-prefix support for the dashboard SPA
//
// The dashboard is normally served at the origin root, where an origin-relative
// `fetch('/api/...')` reaches the engine directly. A host that mounts the SPA
// under a sub-path (omniroute's embed proxy at
// /dashboard/providers/services/9router/embed/) injects `<base href="...">`,
// which only resolves relative URLs and document attributes — the SPA's
// path-absolute fetches, history entries and root links would escape the
// prefix and hit the parent origin's own `/api`. This module derives the
// prefix from `<base>`, rewrites those requests and routes onto it, and
// mirrors the dashboard session token in a header for proxies that strip
// Cookie and Set-Cookie.

/** Header carrying the dashboard session token in both directions. */
export const SESSION_HEADER = 'x-9r-session'
/** Header marking a request as issued from an embedded sub-path mount. */
export const EMBED_HEADER = 'x-9r-embed'
const SESSION_STORAGE_KEY = '9routerx_session'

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

/** Strips the prefix from a browser pathname, yielding the app-relative route. */
export function stripBasePath(pathname: string, basePath: string = currentBasePath()): string {
  if (!basePath) return pathname
  if (pathname === basePath) return '/'
  if (pathname.startsWith(`${basePath}/`)) return pathname.slice(basePath.length)
  return pathname
}

/** Prefixes an app route for history entries, links and location assignments. */
export function withBasePath(path: string, basePath: string = currentBasePath()): string {
  if (!basePath || !path.startsWith('/') || path.startsWith('//')) return path
  if (path === basePath || path.startsWith(`${basePath}/`)) return path
  return `${basePath}${path}`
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

/** The session token mirrored outside a cookie (embed proxy only). */
export function readSessionToken(): string {
  try {
    return typeof localStorage === 'undefined' ? '' : localStorage.getItem(SESSION_STORAGE_KEY) || ''
  } catch {
    return ''
  }
}

export function storeSessionToken(token: string): void {
  try {
    if (typeof localStorage !== 'undefined' && token) localStorage.setItem(SESSION_STORAGE_KEY, token)
  } catch {}
}

export function clearSessionToken(): void {
  try {
    if (typeof localStorage !== 'undefined') localStorage.removeItem(SESSION_STORAGE_KEY)
  } catch {}
}

function sameOriginUrl(input: RequestInfo | URL): URL | null {
  if (typeof window === 'undefined') return null
  try {
    const raw = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url
    const url = new URL(raw, window.location.href)
    return url.origin === window.location.origin ? url : null
  } catch {
    return null
  }
}

/**
 * Wraps window.fetch under a sub-path mount:
 * - origin-relative URLs move under the prefix;
 * - same-origin requests carry the embed marker and the stored session token
 *   (cross-origin requests are untouched so the token cannot leak);
 * - relative strings keep resolving through `<base href>`.
 * No-op at the origin root.
 */
export function installBasePathFetch(basePath: string = currentBasePath()): void {
  if (!basePath || typeof window === 'undefined') return
  const nativeFetch = window.fetch.bind(window)

  window.fetch = (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    const url = sameOriginUrl(input)
    if (!url) return nativeFetch(input, init)

    const baseHeaders =
      init?.headers !== undefined
        ? init.headers
        : typeof Request !== 'undefined' && input instanceof Request
          ? input.headers
          : undefined
    const headers = new Headers(baseHeaders)
    headers.set(EMBED_HEADER, '1')
    const token = readSessionToken()
    if (token) headers.set(SESSION_HEADER, token)

    if (typeof input === 'string') {
      let target: string | URL = input
      if (input.startsWith('/') && !input.startsWith('//')) {
        target = rewriteRequestUrl(input, basePath)
      } else if (/^[a-zA-Z][a-zA-Z0-9+.-]*:/.test(input)) {
        const path = rewriteRequestUrl(url.pathname, basePath)
        target = new URL(path + url.search + url.hash, url.origin)
      }
      return nativeFetch(target, { ...init, headers })
    }
    if (input instanceof URL) {
      const path = rewriteRequestUrl(url.pathname, basePath)
      return nativeFetch(new URL(path + url.search + url.hash, url.origin), { ...init, headers })
    }
    if (typeof Request !== 'undefined' && input instanceof Request) {
      const path = rewriteRequestUrl(url.pathname, basePath)
      const next = new URL(path + url.search + url.hash, url.origin)
      return nativeFetch(new Request(next, input), { ...init, headers })
    }
    return nativeFetch(input, { ...init, headers })
  }
}
