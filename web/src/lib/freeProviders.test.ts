// 9RouterX — source port and modifications by https://github.com/yanstd888/ -- https://t.me/aiclub_id
import { describe, expect, test } from 'bun:test'
import {
  FREE_PROVIDERS_TTL_MS,
  buildFreeProviderLink,
  loadFreeProviders,
  type FreeProvider,
  type FreeProviderCatalog,
} from './freeProviders'

function catalog(id = 'acme'): FreeProviderCatalog {
  return {
    version: 1,
    updated: '2026-12-16',
    providers: [
      {
        id,
        name: 'Acme',
        url: 'https://acme.example',
        signup_url: 'https://acme.example/signup',
        base_url: 'https://api.acme.example/v1',
        status: 'active',
        ninerouterx_id: null,
      },
    ],
  }
}

function memoryStorage() {
  const values = new Map<string, string>()
  return {
    getItem: (key: string) => values.get(key) ?? null,
    setItem: (key: string, value: string) => {
      values.set(key, value)
    },
  }
}

function response(body: unknown, ok = true, status = 200): Response {
  return { ok, status, json: async () => body } as Response
}

describe('loadFreeProviders', () => {
  test('fetches once, then serves the 24h cache', async () => {
    let calls = 0
    const fetchImpl = async () => {
      calls++
      return response(catalog())
    }
    const storage = memoryStorage()
    const now = 1_000_000

    const first = await loadFreeProviders({ fetchImpl, storage, now })
    expect(first.source).toBe('remote')
    expect(first.catalog.providers[0].id).toBe('acme')

    const cached = await loadFreeProviders({ fetchImpl, storage, now: now + FREE_PROVIDERS_TTL_MS - 1 })
    expect(cached.source).toBe('cache')
    expect(calls).toBe(1)

    const expired = await loadFreeProviders({ fetchImpl, storage, now: now + FREE_PROVIDERS_TTL_MS })
    expect(expired.source).toBe('remote')
    expect(calls).toBe(2)
  })

  test('falls back to the bundled catalog when the fetch fails', async () => {
    const got = await loadFreeProviders({
      fetchImpl: async () => {
        throw new Error('offline')
      },
      storage: memoryStorage(),
      now: 1,
    })
    expect(got.source).toBe('fallback')
    expect(got.stale).toBe(true)
    expect(got.catalog.providers.length).toBeGreaterThan(0)
  })

  test('serves a stale cache when the refresh fails', async () => {
    const storage = memoryStorage()
    const now = 5_000
    await loadFreeProviders({ fetchImpl: async () => response(catalog('first')), storage, now })
    const got = await loadFreeProviders({
      fetchImpl: async () => {
        throw new Error('offline')
      },
      storage,
      now: now + FREE_PROVIDERS_TTL_MS + 1,
    })
    expect(got.source).toBe('cache')
    expect(got.stale).toBe(true)
    expect(got.catalog.providers[0].id).toBe('first')
  })

  test('rejects a malformed payload instead of caching it', async () => {
    const storage = memoryStorage()
    const got = await loadFreeProviders({
      fetchImpl: async () => response({ version: 1, providers: 'nope' }),
      storage,
      now: 1,
    })
    expect(got.source).toBe('fallback')
    expect(storage.getItem('9routerx.free-providers.v1')).toBeNull()
  })

  test('a non-200 answer is a failure, not an empty catalog', async () => {
    const got = await loadFreeProviders({
      fetchImpl: async () => response({}, false, 503),
      storage: memoryStorage(),
      now: 1,
    })
    expect(got.source).toBe('fallback')
  })
})

describe('buildFreeProviderLink', () => {
  const known = new Set(['acme'])

  test('a built-in provider opens its key form', () => {
    const provider: FreeProvider = {
      id: 'acme-free',
      name: 'Acme',
      url: 'https://acme.example',
      ninerouterx_id: 'acme',
    }
    expect(buildFreeProviderLink(provider, known)).toEqual({ kind: 'builtin', providerId: 'acme' })
  })

  test('an id the gateway does not know still goes through the link flow', () => {
    const provider: FreeProvider = {
      id: 'acme-free',
      name: 'Acme',
      url: 'https://acme.example',
      ninerouterx_id: 'removed-provider',
    }
    expect(buildFreeProviderLink(provider, known).kind).toBe('link')
  })

  test('a non-built-in provider becomes a compatible-node share link', () => {
    const provider: FreeProvider = {
      id: 'Free Provider!',
      name: 'Acme',
      url: 'https://acme.example',
      base_url: 'https://api.acme.example/v1',
      limits: '10 RPM',
    }
    const got = buildFreeProviderLink(provider, known)
    expect(got.kind).toBe('link')
    if (got.kind !== 'link') return
    expect(got.link.prov).toBe('openai-compatible-chat-free-provider')
    expect(got.link.url).toBe('https://api.acme.example/v1')
    expect(got.link.name).toBe('Acme')
    expect(got.link.type).toBe('openai-compatible')
    expect(got.link.apiType).toBe('chat')
    expect(got.link.note).toBe('10 RPM')
  })
})
