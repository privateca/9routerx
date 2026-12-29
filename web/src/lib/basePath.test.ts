// 9RouterX — fork addition: base-path fetch rewriting (embed sub-path support)
import { describe, it } from 'node:test'
import assert from 'node:assert/strict'
import { basePathFrom, rewriteRequestUrl, stripBasePath, withBasePath } from './basePath'

const EMBED = '/dashboard/providers/services/9router/embed'

describe('basePathFrom', () => {
  it('is empty when the document is served at the origin root', () => {
    assert.strictEqual(basePathFrom('https://hub.home/'), '')
    assert.strictEqual(basePathFrom('http://127.0.0.1:20130/'), '')
  })

  it('extracts the embed prefix and drops the trailing slash', () => {
    assert.strictEqual(basePathFrom(`https://gw.home${EMBED}/`), EMBED)
    assert.strictEqual(basePathFrom(`https://gw.home${EMBED}/settings`), `${EMBED}/settings`)
  })
})

describe('stripBasePath / withBasePath', () => {
  it('leaves app paths untouched at the origin root', () => {
    assert.strictEqual(stripBasePath('/dashboard/providers', ''), '/dashboard/providers')
    assert.strictEqual(withBasePath('/dashboard/providers', ''), '/dashboard/providers')
  })

  it('round-trips app routes through the embed prefix', () => {
    assert.strictEqual(stripBasePath(`${EMBED}/dashboard/providers`, EMBED), '/dashboard/providers')
    assert.strictEqual(withBasePath('/dashboard/providers', EMBED), `${EMBED}/dashboard/providers`)
  })

  it('maps the bare embed mount to the app root and back', () => {
    assert.strictEqual(stripBasePath(EMBED, EMBED), '/')
    assert.strictEqual(stripBasePath(`${EMBED}/`, EMBED), '/')
    assert.strictEqual(withBasePath('/', EMBED), `${EMBED}/`)
  })

  it('does not prefix twice and ignores external or relative paths', () => {
    assert.strictEqual(withBasePath(`${EMBED}/login`, EMBED), `${EMBED}/login`)
    assert.strictEqual(withBasePath('//cdn.example.com/x', EMBED), '//cdn.example.com/x')
    assert.strictEqual(withBasePath('https://example.com/x', EMBED), 'https://example.com/x')
  })
})

describe('rewriteRequestUrl', () => {
  it('leaves URLs untouched at the root', () => {
    assert.strictEqual(rewriteRequestUrl('/api/settings', ''), '/api/settings')
  })

  it('moves origin-relative API paths under the embed prefix', () => {
    assert.strictEqual(rewriteRequestUrl('/api/settings', EMBED), `${EMBED}/api/settings`)
    assert.strictEqual(rewriteRequestUrl('/api/keys?limit=5', EMBED), `${EMBED}/api/keys?limit=5`)
  })

  it('does not double-prefix an already prefixed path', () => {
    assert.strictEqual(rewriteRequestUrl(`${EMBED}/api/settings`, EMBED), `${EMBED}/api/settings`)
    assert.strictEqual(rewriteRequestUrl(EMBED, EMBED), EMBED)
  })

  it('passes absolute, protocol-relative and relative URLs through', () => {
    assert.strictEqual(rewriteRequestUrl('https://example.com/api/settings', EMBED), 'https://example.com/api/settings')
    assert.strictEqual(rewriteRequestUrl('//cdn.example.com/x.js', EMBED), '//cdn.example.com/x.js')
    assert.strictEqual(rewriteRequestUrl('api/settings', EMBED), 'api/settings')
  })
})
