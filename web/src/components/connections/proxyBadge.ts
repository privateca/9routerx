// 9RouterX — derived from the work of https://github.com/yanstd888/ — port and modifications by the maintainers — https://t.me/aiclub_id
import type { ProviderConnection, ProxyPool } from '../../api/client'

export interface ProxyBadgeInfo {
  /** True when the connection is bound to a pool or a legacy per-connection proxy. */
  hasAnyProxy: boolean
  /** 'success' when bound to an active pool, 'error' for inactive/missing pools and legacy proxies. */
  variant: 'success' | 'error'
  /** "Pool: <name>" / "Pool: <id> (inactive/missing)" / "Legacy: <url>". */
  displayText: string
  /** Endpoint with credentials and path stripped, e.g. "http://proxy.example.com:8080". */
  maskedProxyUrl: string
  noProxyText: string
}

/**
 * Port of upstream ConnectionRow's proxy badge:
 *   const boundProxyPoolId = connection.providerSpecificData?.proxyPoolId
 *   boundProxyPool = pools.find(p => p.id === boundProxyPoolId)
 *   proxyBadgeVariant = success when the pool is active, error when bound to a
 *   missing/inactive pool or a legacy proxy, default otherwise.
 * The endpoint is masked via `new URL()` (protocol + hostname + port only) so
 * proxy credentials never reach the dashboard.
 */
export function proxyBadgeInfo(
  conn: Pick<ProviderConnection, 'providerSpecificData'>,
  pools: ProxyPool[] = []
): ProxyBadgeInfo {
  const psd = (conn.providerSpecificData as Record<string, unknown> | undefined) || {}
  const poolId = typeof psd.proxyPoolId === 'string' && psd.proxyPoolId ? psd.proxyPoolId : null
  const pool = poolId ? pools.find((p) => p.id === poolId) || null : null
  // The ordered multi-pool binding wins over the single id, matching the
  // backend dispatcher: show the whole set, not just its first member.
  const rawPoolIds = psd.proxyPoolIds
  const poolIds = Array.isArray(rawPoolIds)
    ? rawPoolIds.filter((id): id is string => typeof id === 'string' && id !== '')
    : []
  const boundPools = poolIds.map((id) => pools.find((p) => p.id === id) || null)

  const legacyUrl = typeof psd.connectionProxyUrl === 'string' ? psd.connectionProxyUrl : ''
  const hasLegacyProxy = psd.connectionProxyEnabled === true && !!legacyUrl
  const hasAnyProxy = poolIds.length > 0 || !!poolId || hasLegacyProxy

  const rawProxyUrl = poolIds.length > 0 ? boundPools[0]?.proxyUrl || '' : pool?.proxyUrl || legacyUrl
  let maskedProxyUrl = ''
  if (rawProxyUrl) {
    try {
      const parsed = new URL(rawProxyUrl)
      maskedProxyUrl = `${parsed.protocol}//${parsed.hostname}${parsed.port ? `:${parsed.port}` : ''}`
    } catch {
      maskedProxyUrl = rawProxyUrl
    }
  }

  const multiText = `${poolIds.length} pool${poolIds.length === 1 ? '' : 's'}`
  return {
    hasAnyProxy,
    variant:
      poolIds.length > 0
        ? boundPools.every((p) => p?.isActive === true)
          ? 'success'
          : 'error'
        : pool?.isActive === true
          ? 'success'
          : 'error',
    displayText:
      poolIds.length > 0
        ? `Pools: ${multiText}`
        : pool
          ? `Pool: ${pool.name}`
          : poolId
            ? `Pool: ${poolId} (inactive/missing)`
            : `Legacy: ${legacyUrl}`,
    maskedProxyUrl,
    noProxyText:
      (poolIds.length > 0 ? boundPools.find((p) => p?.noProxy)?.noProxy : pool?.noProxy) ||
      (typeof psd.connectionNoProxy === 'string' ? psd.connectionNoProxy : '')
  }
}
