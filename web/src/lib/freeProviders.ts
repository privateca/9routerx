// 9RouterX — source port and modifications by https://github.com/yanstd888/ -- https://t.me/aiclub_id
/**
 * Free AI providers from the awesome-free-ai catalog
 * (https://github.com/yanstd888/awesome-free-ai).
 *
 * The live catalog is a static JSON file fetched from the catalog repository
 * and cached for 24 hours. Every failure path falls back to the copy bundled
 * with this build, so the browser never shows an empty list because a network
 * request failed. The payload is untrusted input: parseFreeProviderCatalog
 * validates the shape and drops nothing silently -- a malformed entry rejects
 * the whole payload rather than rendering half a provider row.
 */
import { FALLBACK_CATALOG } from './freeProvidersCatalog'
import type { ProviderShareLink } from './providerShare'

export const FREE_PROVIDERS_URL =
  'https://raw.githubusercontent.com/yanstd888/awesome-free-ai/main/dist/providers.json'
export const FREE_PROVIDERS_TTL_MS = 24 * 60 * 60 * 1000
export const FREE_PROVIDERS_CACHE_KEY = '9routerx.free-providers.v1'

/** Bound on the payload: the real catalog is ~41 rows, not thousands. */
const MAX_PROVIDERS = 500

export type FreeProviderStatus = 'active' | 'unverified' | 'dead'

export interface FreeProviderRequires {
  account?: boolean | null
  credit_card?: boolean | null
  phone?: boolean | null
}

export interface FreeProvider {
  id: string
  name: string
  url: string
  page_url?: string | null
  signup_url?: string | null
  base_url?: string | null
  openai_compatible?: boolean
  keyless?: boolean
  /** The gateway provider id when 9RouterX has this provider built in. */
  ninerouterx_id?: string | null
  free_type?: string | null
  limits?: string | null
  requires?: FreeProviderRequires
  tos?: string | null
  data_use?: string | null
  status: FreeProviderStatus
  last_verified?: string | null
}

export interface FreeProviderCatalog {
  version: number
  updated: string
  note?: string
  providers: FreeProvider[]
}

export interface FreeProvidersStorage {
  getItem(key: string): string | null
  setItem(key: string, value: string): void
}

export type FetchLike = (input: string, init?: RequestInit) => Promise<Response>

export interface LoadFreeProvidersOptions {
  fetchImpl?: FetchLike
  storage?: FreeProvidersStorage | null
  now?: number
}

export interface FreeProvidersResult {
  catalog: FreeProviderCatalog
  source: 'remote' | 'cache' | 'fallback'
  fetchedAt: number
  /** True when the data is a stale cache or the bundled copy. */
  stale: boolean
}

function text(value: unknown): string | null {
  return typeof value === 'string' && value.trim() ? value.trim() : null
}

function flag(value: unknown): boolean | null {
  return typeof value === 'boolean' ? value : null
}

function parseRequires(raw: unknown): FreeProviderRequires | undefined {
  if (!raw || typeof raw !== 'object') return undefined
  const r = raw as Record<string, unknown>
  return { account: flag(r.account), credit_card: flag(r.credit_card), phone: flag(r.phone) }
}

function parseProvider(raw: unknown, index: number): FreeProvider {
  if (!raw || typeof raw !== 'object') throw new Error(`providers[${index}] is not an object`)
  const r = raw as Record<string, unknown>
  const id = text(r.id)
  const name = text(r.name)
  const url = text(r.url)
  if (!id || !name || !url) throw new Error(`providers[${index}] needs id, name and url`)
  const status = text(r.status)
  return {
    id,
    name,
    url,
    page_url: text(r.page_url),
    signup_url: text(r.signup_url),
    base_url: text(r.base_url),
    openai_compatible: flag(r.openai_compatible) === true,
    keyless: flag(r.keyless) === true,
    ninerouterx_id: text(r.ninerouterx_id),
    free_type: text(r.free_type),
    limits: text(r.limits),
    requires: parseRequires(r.requires),
    tos: text(r.tos),
    data_use: text(r.data_use),
    status: status === 'active' || status === 'dead' ? status : 'unverified',
    last_verified: text(r.last_verified),
  }
}

/** Validates one catalog payload; throws on anything it cannot render. */
export function parseFreeProviderCatalog(raw: unknown): FreeProviderCatalog {
  if (!raw || typeof raw !== 'object') throw new Error('free providers: payload is not an object')
  const r = raw as Record<string, unknown>
  if (typeof r.version !== 'number') throw new Error('free providers: missing version')
  if (!Array.isArray(r.providers)) throw new Error('free providers: missing providers array')
  if (r.providers.length === 0 || r.providers.length > MAX_PROVIDERS) {
    throw new Error(`free providers: ${r.providers.length} providers is outside 1..${MAX_PROVIDERS}`)
  }
  return {
    version: r.version,
    updated: text(r.updated) ?? '',
    note: text(r.note) ?? undefined,
    providers: r.providers.map(parseProvider),
  }
}

export const FALLBACK_FREE_PROVIDERS: FreeProviderCatalog = parseFreeProviderCatalog(FALLBACK_CATALOG)

function localStorageOrNull(): FreeProvidersStorage | null {
  try {
    return typeof localStorage === 'undefined' ? null : localStorage
  } catch {
    // Storage access can throw in a privacy-restricted context.
    return null
  }
}

interface CacheEntry {
  fetchedAt: number
  catalog: FreeProviderCatalog
}

function readCache(storage: FreeProvidersStorage | null): CacheEntry | null {
  if (!storage) return null
  try {
    const raw = storage.getItem(FREE_PROVIDERS_CACHE_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as Record<string, unknown>
    if (typeof parsed.fetchedAt !== 'number') return null
    return { fetchedAt: parsed.fetchedAt, catalog: parseFreeProviderCatalog(parsed.catalog) }
  } catch {
    return null
  }
}

function writeCache(storage: FreeProvidersStorage | null, entry: CacheEntry): void {
  if (!storage) return
  try {
    storage.setItem(FREE_PROVIDERS_CACHE_KEY, JSON.stringify(entry))
  } catch {
    // A full or unavailable storage only costs the cache, not the catalog.
  }
}

/** Live catalog with a 24h cache and the bundled copy as the last resort. */
export async function loadFreeProviders(options: LoadFreeProvidersOptions = {}): Promise<FreeProvidersResult> {
  const now = options.now ?? Date.now()
  const storage = options.storage === undefined ? localStorageOrNull() : options.storage
  const cached = readCache(storage)
  if (cached && now - cached.fetchedAt < FREE_PROVIDERS_TTL_MS) {
    return { catalog: cached.catalog, source: 'cache', fetchedAt: cached.fetchedAt, stale: false }
  }
  try {
    const response = await (options.fetchImpl ?? fetch)(FREE_PROVIDERS_URL, {
      headers: { Accept: 'application/json' },
      // A hung request must not leave the browser on "Loading" forever.
      signal: AbortSignal.timeout(15_000),
    })
    if (!response.ok) throw new Error(`HTTP ${response.status}`)
    const catalog = parseFreeProviderCatalog(await response.json())
    writeCache(storage, { fetchedAt: now, catalog })
    return { catalog, source: 'remote', fetchedAt: now, stale: false }
  } catch {
    if (cached) return { catalog: cached.catalog, source: 'cache', fetchedAt: cached.fetchedAt, stale: true }
    return { catalog: FALLBACK_FREE_PROVIDERS, source: 'fallback', fetchedAt: 0, stale: true }
  }
}

export type FreeProviderAction =
  | { kind: 'builtin'; providerId: string }
  | { kind: 'link'; link: ProviderShareLink }

/**
 * What pressing a row's action does: open the built-in provider's key form, or
 * hand a compatible-node link to the existing review modal. `knownProviderIds`
 * is the gateway catalog, so a catalog row naming a provider this build no
 * longer ships degrades to the link flow instead of a dead button.
 */
export function buildFreeProviderLink(
  provider: FreeProvider,
  knownProviderIds: ReadonlySet<string>,
): FreeProviderAction {
  const builtin = provider.ninerouterx_id?.trim()
  if (builtin && knownProviderIds.has(builtin)) return { kind: 'builtin', providerId: builtin }
  const suffix =
    provider.id
      .toLowerCase()
      .replace(/[^a-z0-9._-]+/g, '-')
      .replace(/^[^a-z0-9]+/, '')
      .replace(/-+$/, '')
      .slice(0, 48) || 'free-provider'
  return {
    kind: 'link',
    link: {
      prov: `openai-compatible-chat-${suffix}`,
      url: provider.base_url ?? '',
      api: [],
      keys: [],
      models: 'auto',
      prefix: '',
      name: provider.name,
      note: (provider.limits ?? '').slice(0, 200),
      type: 'openai-compatible',
      apiType: 'chat',
    },
  }
}
