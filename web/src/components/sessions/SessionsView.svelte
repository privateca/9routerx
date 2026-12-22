<!-- 9RouterX — derived from the work of https://github.com/yanstd888/ — port and modifications by the maintainers — https://t.me/aiclub_id -->
<script lang="ts">
  import Badge from '../../lib/ui/Badge.svelte'
  import Button from '../../lib/ui/Button.svelte'
  import Card from '../../lib/ui/Card.svelte'
  import { RefreshCw, Sparkles } from 'lucide-svelte'
  import { api, type AgentMemory, type StoredSession } from '../../api/client'
  import { t } from '../../lib/i18n.svelte'
  import { notifications } from '../../lib/notifications'

  // Agent memory over the web-session vault. The page is read-only for the
  // session material: the server lists provider/account metadata, never the
  // session data, and a memory is only ever topic words. The one action is the
  // explicit distill, which the operator has to ask for.

  let sessions = $state<StoredSession[]>([])
  let memories = $state<AgentMemory[]>([])
  let loaded = $state(false)
  let failed = $state(false)
  let distilling = $state(false)

  async function load() {
    try {
      const [stored, distilled] = await Promise.all([api.getSessions(), api.getSessionMemories()])
      sessions = stored.sessions ?? []
      memories = distilled.memories ?? []
      loaded = true
      failed = false
    } catch {
      // Keep the last good lists on screen, like the other live views.
      failed = true
    }
  }

  async function distill() {
    distilling = true
    try {
      const res = await api.distillSessions()
      notifications.success(
        t('Distilled') +
          ' ' +
          res.added +
          ' ' +
          t('memories from') +
          ' ' +
          res.read +
          ' ' +
          t('sessions') +
          ' (' +
          res.skipped +
          ' ' +
          t('skipped') +
          ').'
      )
      await load()
    } catch {
      notifications.error(t('The distill run failed. Nothing already stored was lost; retry.'))
    } finally {
      distilling = false
    }
  }

  $effect(() => {
    void load()
  })

  function formatWhen(rfc3339?: string): string {
    if (!rfc3339) return '—'
    const parsed = new Date(rfc3339)
    return Number.isNaN(parsed.getTime()) ? rfc3339 : parsed.toLocaleString()
  }
</script>

<div class="max-w-4xl mx-auto space-y-6">
  <Card>
    <div class="flex items-center justify-between gap-3">
      <div>
        <p class="text-xs font-medium text-text-muted uppercase tracking-wide">
          {t('Sessions')}
        </p>
        <p class="text-sm text-text-muted mt-1 leading-relaxed max-w-xl">
          {t(
            'The stored web sessions the executors replay, and the memories distilled from them. The session material never leaves the server: this page shows provider, account and timestamps, and memories hold topic words only.'
          )}
        </p>
      </div>
      <Button variant="ghost" size="sm" onclick={() => void load()} title={t('Refresh')}>
        <RefreshCw class="h-4 w-4" aria-hidden="true" />
      </Button>
    </div>
  </Card>

  {#if failed && !loaded}
    <p class="text-[11px] text-text-muted border border-border-subtle rounded-lg px-3 py-2">
      {t('Could not load the sessions view — the last refresh failed.')}
    </p>
  {/if}

  <Card padding="md" class="space-y-3">
    <div class="flex items-center justify-between gap-3">
      <div>
        <p class="text-xs font-medium text-text-muted uppercase tracking-wide">
          {t('Stored sessions')}
        </p>
        <p class="text-[11px] text-text-subtle mt-1">
          {t('One row per provider account, sealed at rest by the credential vault.')}
        </p>
      </div>
      <Badge tone="info" size="sm">{sessions.length}</Badge>
    </div>
    {#if sessions.length === 0}
      <p class="text-[11px] text-text-muted">
        {t('No session stored. A web executor writes here when an account logs in.')}
      </p>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full text-[11px] text-text-muted">
          <thead class="text-text-subtle uppercase tracking-wide">
            <tr>
              <th class="text-left font-medium py-1 pr-3">{t('Provider')}</th>
              <th class="text-left font-medium py-1 pr-3">{t('Account')}</th>
              <th class="text-left font-medium py-1 pr-3">{t('Stored')}</th>
              <th class="text-left font-medium py-1">{t('Last validated')}</th>
            </tr>
          </thead>
          <tbody>
            {#each sessions as session (session.provider + '/' + session.accountId)}
              <tr class="border-t border-border-subtle">
                <td class="py-1.5 pr-3 text-text-main font-mono">{session.provider}</td>
                <td class="py-1.5 pr-3 font-mono">{session.accountId || '—'}</td>
                <td class="py-1.5 pr-3">{formatWhen(session.createdAt)}</td>
                <td class="py-1.5">{formatWhen(session.lastValidated)}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </Card>

  <Card padding="md" class="space-y-3">
    <div class="flex items-center justify-between gap-3">
      <div>
        <p class="text-xs font-medium text-text-muted uppercase tracking-wide">
          {t('Memories')}
        </p>
        <p class="text-[11px] text-text-subtle mt-1">
          {t(
            'What changed sessions talked about, one memory per subject. Distilling reads every session, keeps nothing that looks like a credential, and never runs on its own.'
          )}
        </p>
      </div>
      <Button variant="secondary" size="sm" disabled={distilling} onclick={() => void distill()}>
        <Sparkles class="h-4 w-4" aria-hidden="true" />
        {distilling ? t('Distilling…') : t('Distill now')}
      </Button>
    </div>
    {#if memories.length === 0}
      <p class="text-[11px] text-text-muted">
        {t('No memory yet. Run a distill to read the stored sessions.')}
      </p>
    {:else}
      <ul class="space-y-2">
        {#each memories as memory, index (memory.scope + '/' + (memory.account ?? '') + '/' + index)}
          <li class="border-t border-border-subtle pt-2 first:border-t-0 first:pt-0">
            <div class="flex flex-wrap items-center gap-2">
              <span class="text-[11px] font-mono text-text-main">{memory.scope}</span>
              <Badge tone="neutral" size="sm">{memory.account || '—'}</Badge>
              <span class="text-[10px] text-text-subtle">{formatWhen(memory.at)}</span>
            </div>
            <p class="text-[12px] text-text-main mt-1">{memory.text}</p>
          </li>
        {/each}
      </ul>
    {/if}
  </Card>
</div>
