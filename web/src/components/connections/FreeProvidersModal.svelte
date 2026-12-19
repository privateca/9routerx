<!-- 9RouterX — source port and modifications by https://github.com/yanstd888/ -- https://t.me/aiclub_id -->
<script lang="ts">
  import { t } from '../../lib/i18n.svelte'
  // Browse the awesome-free-ai catalog from Providers. The catalog is static
  // JSON with a 24h cache and a bundled fallback (lib/freeProviders.ts); this
  // component only decides what a row's action does.
  import Modal from '../../lib/ui/Modal.svelte'
  import Button from '../../lib/ui/Button.svelte'
  import Badge from '../../lib/ui/Badge.svelte'
  import { PROVIDER_CATALOG_MAP } from '../../lib/providers'
  import {
    buildFreeProviderLink,
    loadFreeProviders,
    type FreeProvider,
    type FreeProviderStatus,
  } from '../../lib/freeProviders'
  import type { ProviderShareLink } from '../../lib/providerShare'
  import { ExternalLink, Search } from 'lucide-svelte'

  interface Props {
    isOpen: boolean
    onClose: () => void
    /** Built-in provider: open its key form. */
    onSelectBuiltIn: (providerId: string) => void
    /** Everything else: hand the link to AddProviderFromLinkModal. */
    onAddProvider: (link: ProviderShareLink) => void
  }

  let { isOpen, onClose, onSelectBuiltIn, onAddProvider }: Props = $props()

  // The gateway catalog is loaded before the app renders, so this snapshot is
  // complete. A row naming a provider this build no longer ships falls back to
  // the link flow in buildFreeProviderLink.
  const knownProviderIds: ReadonlySet<string> = new Set(PROVIDER_CATALOG_MAP.keys())

  let providers = $state<FreeProvider[]>([])
  let updated = $state('')
  let source = $state<'remote' | 'cache' | 'fallback' | null>(null)
  let loading = $state(false)
  let query = $state('')

  $effect(() => {
    if (!isOpen) return
    query = ''
    void load()
  })

  async function load() {
    loading = true
    try {
      const result = await loadFreeProviders()
      providers = result.catalog.providers
      updated = result.catalog.updated
      source = result.source
    } finally {
      loading = false
    }
  }

  const activeCount = $derived(providers.filter((p) => p.status === 'active').length)

  const visible = $derived(
    providers
      .filter((p) => {
        const q = query.trim().toLowerCase()
        if (!q) return true
        return [p.name, p.id, p.free_type, p.limits].join(' ').toLowerCase().includes(q)
      })
      .sort((a, b) => {
        const rank = (s: FreeProviderStatus) => (s === 'active' ? 0 : s === 'unverified' ? 1 : 2)
        return rank(a.status) - rank(b.status) || a.name.localeCompare(b.name)
      }),
  )

  function statusTone(status: FreeProviderStatus): 'success' | 'warning' | 'danger' {
    return status === 'active' ? 'success' : status === 'dead' ? 'danger' : 'warning'
  }

  function statusLabel(status: FreeProviderStatus): string {
    return status === 'active' ? t('Verified') : status === 'dead' ? t('Retired') : t('Unverified')
  }

  function act(provider: FreeProvider) {
    const action = buildFreeProviderLink(provider, knownProviderIds)
    if (action.kind === 'builtin') onSelectBuiltIn(action.providerId)
    else onAddProvider(action.link)
  }
</script>

<Modal {isOpen} {onClose} title={t('Free providers')} size="lg">
  {#snippet children()}
    <div class="flex flex-col gap-4">
      <p class="text-sm text-text-muted">
        {t('Free AI providers from the awesome-free-ai catalog, with their verification status and signup links.')}
      </p>

      <div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <div class="relative flex-1">
          <Search class="w-4 h-4 text-text-muted absolute left-3 top-1/2 -translate-y-1/2" aria-hidden="true" />
          <input
            type="search"
            bind:value={query}
            aria-label={t('Search free providers')}
            placeholder={t('Search free providers...')}
            class="w-full pl-9 pr-4 py-1.5 text-xs rounded-xl bg-surface border border-border text-text-main placeholder:text-text-muted focus:outline-none focus:border-brand-500 transition-colors"
          />
        </div>
        {#if !loading}
          <span class="text-[11px] text-text-subtle whitespace-nowrap">
            {providers.length} {t('providers')} · {activeCount} {t('verified active')}
            {#if updated}· {t('updated')} {updated}{/if}
          </span>
        {/if}
      </div>

      {#if source === 'fallback'}
        <p class="text-[11px] text-text-muted border border-border-subtle rounded-lg px-3 py-2">
          {t('Showing the catalog bundled with this build: the live copy could not be fetched.')}
        </p>
      {:else if source === 'cache'}
        <p class="text-[11px] text-text-subtle">{t('Cached copy, refreshed at most once every 24 hours.')}</p>
      {/if}

      {#if loading && providers.length === 0}
        <p class="text-xs text-text-subtle">{t('Loading…')}</p>
      {:else if visible.length === 0}
        <p class="text-xs text-text-subtle">{t('No providers match.')}</p>
      {:else}
        <ul class="flex flex-col gap-2">
          {#each visible as provider (provider.id)}
            {@const builtin = provider.ninerouterx_id && knownProviderIds.has(provider.ninerouterx_id)}
            <li class="rounded-xl border border-border-subtle bg-surface-2/40 p-3">
              <div class="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
                <div class="min-w-0">
                  <div class="flex flex-wrap items-center gap-2">
                    <span class="text-sm font-semibold text-text-main">{provider.name}</span>
                    <Badge tone={statusTone(provider.status)} dot>{statusLabel(provider.status)}</Badge>
                    {#if provider.free_type}
                      <Badge tone="info">{provider.free_type}</Badge>
                    {/if}
                    {#if provider.keyless}
                      <Badge tone="neutral">{t('no key')}</Badge>
                    {/if}
                  </div>
                  {#if provider.limits}
                    <p class="mt-1 text-xs text-text-muted">{provider.limits}</p>
                  {/if}
                  <div class="mt-1 flex flex-wrap gap-x-3 gap-y-1 text-[11px] text-text-subtle">
                    {#if provider.requires?.credit_card === false}
                      <span>{t('No credit card')}</span>
                    {/if}
                    {#if provider.requires?.phone === true}
                      <span>{t('Phone required')}</span>
                    {/if}
                    {#if provider.last_verified}
                      <span>{t('Last verified')} {provider.last_verified}</span>
                    {/if}
                  </div>
                </div>
                <div class="flex shrink-0 flex-wrap items-center gap-2">
                  <a
                    href={provider.signup_url ?? provider.url}
                    target="_blank"
                    rel="noopener noreferrer"
                    class="inline-flex items-center gap-1 text-xs text-brand-500 hover:underline"
                  >
                    {provider.signup_url ? t('Sign up') : t('Website')}
                    <ExternalLink class="w-3 h-3" aria-hidden="true" />
                  </a>
                  {#if provider.status === 'dead'}
                    <span class="text-xs text-text-subtle">{t('Retired')}</span>
                  {:else if builtin || provider.base_url}
                    <Button
                      size="sm"
                      onclick={() => act(provider)}
                    >{builtin ? t('Add key') : t('Add provider')}<span class="sr-only">: {provider.name}</span></Button>
                  {/if}
                </div>
              </div>
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  {/snippet}
</Modal>
