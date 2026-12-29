// 9RouterX — fork addition: base-path fetch rewriting (embed sub-path support)
import { describe, it } from 'node:test'
import assert from 'node:assert/strict'
import { basePathFrom, rewriteRequestUrl } from './basePath'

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
