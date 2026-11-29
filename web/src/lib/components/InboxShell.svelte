<script lang="ts">
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { onMount, setContext, tick, type Snippet } from 'svelte';
  import Avatar from '$lib/components/Avatar.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import ProjectSwitcher from '$lib/components/ProjectSwitcher.svelte';
  import { Inbox } from '$lib/inbox.svelte';
  import { hasTerm, tagTerm, toggleTerm } from '$lib/searchQuery';
  import { senderLabel } from '$lib/sender';
  import { subscribeToProject, type LiveStatus } from '$lib/live';
  import { relativeTime } from '$lib/format';
  import { session } from '$lib/session.svelte';

  let { projectId, children }: { projectId: number; children: Snippet } = $props();

  // The parent keys this component on projectId, so the id is stable here.
  // svelte-ignore state_referenced_locally
  const pid = projectId;
  const inbox = new Inbox(pid);
  setContext('inbox', inbox);

  let status = $state<LiveStatus>('connecting');
  let search = $state('');
  let sentinel = $state<HTMLElement | null>(null);
  let listEl = $state<HTMLElement | null>(null);
  let activeId = $derived(page.params.mid ? Number(page.params.mid) : null);
  let hasDetail = $derived(activeId !== null);
  let searchEl = $state<HTMLInputElement | null>(null);
  let debounce: ReturnType<typeof setTimeout>;
  // Tags seen so far become filter pills. They are kept while a filter narrows the list.
  let knownTags = $state<string[]>([]);
  let pills = $derived(knownTags.filter((t) => tagTerm(t) !== null).slice(0, 4));

  $effect(() => {
    const fresh = inbox.items.flatMap((m) => m.tags).filter((t) => !knownTags.includes(t));
    if (fresh.length > 0) knownTags = [...knownTags, ...new Set(fresh)];
  });

  onMount(() => {
    inbox.reload('');
    return subscribeToProject(pid, {
      onStatus: (s) => (status = s),
      onEvent: (type) => {
        inbox.refreshHead();
        if (type !== 'message.created') inbox.touch();
      },
      // Most likely the session ended: asking `me` redirects to the login page.
      onClosed: () => void session.refresh().catch(() => {})
    });
  });

  function onSearch() {
    clearTimeout(debounce);
    debounce = setTimeout(() => inbox.reload(search), 250);
  }

  // A pill edits the search text, so the server filters and infinite scroll stays correct.
  function toggleTag(tag: string) {
    const term = tagTerm(tag);
    if (!term) return;
    clearTimeout(debounce);
    search = toggleTerm(search, term);
    inbox.reload(search);
  }

  function typing(target: EventTarget | null): boolean {
    return target instanceof HTMLElement && (target.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(target.tagName));
  }

  function onKeydown(e: KeyboardEvent) {
    if (e.metaKey || e.ctrlKey || e.altKey) return;
    if (e.key === 'Escape' && e.target === searchEl) {
      searchEl?.blur();
      return;
    }
    if (typing(e.target)) return;
    if (e.key === '/') {
      e.preventDefault();
      searchEl?.focus();
    } else if (e.key === 'j' || e.key === 'k') {
      const items = inbox.items;
      if (items.length === 0) return;
      const at = items.findIndex((m) => m.id === activeId);
      const next = e.key === 'j' ? Math.min(items.length - 1, at + 1) : Math.max(0, at === -1 ? 0 : at - 1);
      if (items[next].id !== activeId) {
        goto(`/projects/${pid}/messages/${items[next].id}`, { keepFocus: true });
        tick().then(() => document.querySelector('.list a.active')?.scrollIntoView({ block: 'nearest' }));
      }
    }
  }

  // Infinite scroll: load while the sentinel is near the viewport of the list.
  function maybeLoadMore() {
    if (!sentinel || !listEl || inbox.loading || inbox.done) return;
    const gap = sentinel.getBoundingClientRect().top - listEl.getBoundingClientRect().bottom;
    if (gap < 200) inbox.loadMore();
  }

  $effect(() => {
    if (!sentinel || !listEl) return;
    const observer = new IntersectionObserver(maybeLoadMore, { root: listEl, rootMargin: '200px' });
    observer.observe(sentinel);
    return () => observer.disconnect();
  });

  // A short first page may leave the sentinel visible with nothing to trigger it.
  $effect(() => {
    void inbox.items.length;
    void inbox.loading;
    tick().then(maybeLoadMore);
  });

  const statusLabel: Record<LiveStatus, string> = {
    connecting: 'Connecting',
    live: 'Live',
    offline: 'Reconnecting'
  };
</script>

<svelte:window onkeydown={onKeydown} />

<div class="shell" class:has-detail={hasDetail}>
  <aside class="list" aria-label="Messages">
    <div class="head">
      <div class="title">
        <ProjectSwitcher />
        <span class="status" data-status={status} title="Live updates"><i></i>{statusLabel[status]}</span>
      </div>
      <div class="search">
        <Icon name="search" size={15} />
        <input
          class="input"
          type="search"
          placeholder="Search: from:alice subject:welcome tag:run-42 after:2026-01-01"
          aria-label="Search messages"
          bind:this={searchEl}
          bind:value={search}
          oninput={onSearch}
        />
        <kbd aria-hidden="true">/</kbd>
      </div>
      {#if pills.length > 0}
        <div class="pills" role="group" aria-label="Filter by tag">
          {#each pills as tag (tag)}
            <button type="button" class="pill" aria-pressed={hasTerm(search, `tag:${tag}`)} onclick={() => toggleTag(tag)}>
              <span class="mono">{tag}</span>
            </button>
          {/each}
        </div>
      {/if}
    </div>

    <div class="scroll" bind:this={listEl}>
      {#if inbox.error}<p class="error" role="alert">{inbox.error}</p>{/if}

      <ul>
        {#each inbox.items as m (m.id)}
          <li class:fresh={inbox.fresh.includes(m.id)}>
            <a
              href="/projects/{pid}/messages/{m.id}"
              class:active={m.id === activeId}
              class:unread={!m.read_at}
              aria-current={m.id === activeId ? 'page' : undefined}
            >
              <span class="avwrap"><Avatar from={m.from} />{#if !m.read_at}<span class="dot" title="Unread"></span>{/if}</span>
              <span class="body">
                <span class="line1">
                  <span class="from">{senderLabel(m.from)}</span>
                  <time datetime={m.received_at} title={new Date(m.received_at).toLocaleString()}>
                    {relativeTime(m.received_at)}
                  </time>
                </span>
                <span class="subject">{m.subject || '(no subject)'}</span>
                <span class="to">{m.to.join(', ')}</span>
                {#if m.attachment_count > 0 || m.tags.length > 0}
                  <span class="chips">
                    {#if m.attachment_count > 0}
                      <span class="att" title="Attachments"><Icon name="clip" size={12} />{m.attachment_count}<span class="sr-only"> file{m.attachment_count > 1 ? 's' : ''}</span></span>
                    {/if}
                    {#each m.tags.slice(0, 2) as tag (tag)}<span class="tag">{tag}</span>{/each}
                    {#if m.tags.length > 2}<span class="tag" title={m.tags.slice(2).join(', ')}>+{m.tags.length - 2}</span>{/if}
                  </span>
                {/if}
              </span>
            </a>
          </li>
        {/each}
      </ul>

      {#if inbox.items.length === 0 && !inbox.loading && !inbox.error}
        <p class="empty muted">
          {inbox.query ? 'No message matches this search.' : 'No messages yet. Send one through SMTP to see it here.'}
        </p>
      {/if}
      {#if inbox.loading}<p class="muted pad">Loading…</p>{/if}
      <div bind:this={sentinel} aria-hidden="true"></div>
    </div>
  </aside>

  <section class="detail">
    {@render children()}
  </section>
</div>

<style>
  .shell { display: grid; grid-template-columns: minmax(300px, 372px) minmax(0, 1fr); height: 100%; }
  .list { display: flex; flex-direction: column; min-height: 0; min-width: 0; border-right: 1px solid var(--border); background: var(--surface); }
  .head { padding: 12px 14px 10px; display: flex; flex-direction: column; gap: 10px; border-bottom: 1px solid var(--border); }
  .title { display: flex; align-items: center; gap: 8px; margin-left: -6px; min-width: 0; }
  .status {
    margin-left: auto; display: inline-flex; align-items: center; gap: 6px; font-size: 12px; color: var(--ink2);
    padding: 3px 9px; border-radius: 999px; background: var(--surface-2); border: 1px solid var(--border); white-space: nowrap;
  }
  .status i { width: 7px; height: 7px; border-radius: 50%; background: var(--muted); }
  .status[data-status='live'] i { background: var(--ok); animation: pulse 2.4s infinite; }
  .status[data-status='offline'] i { background: var(--danger); }
  @keyframes pulse {
    0% { box-shadow: 0 0 0 0 color-mix(in srgb, var(--ok) 50%, transparent); }
    70%, 100% { box-shadow: 0 0 0 7px transparent; }
  }
  .search { position: relative; color: var(--muted); }
  .search :global(.ic) { position: absolute; left: 11px; top: 10px; }
  .search .input { width: 100%; height: 36px; padding: 0 38px 0 34px; border-radius: 10px; }
  .search kbd {
    position: absolute; right: 9px; top: 8px; font-family: var(--mono); font-size: 11px; color: var(--muted);
    border: 1px solid var(--border); border-radius: 5px; padding: 1px 6px; background: var(--surface);
  }
  .pills { display: flex; gap: 6px; flex-wrap: wrap; }
  .pill {
    height: 26px; padding: 0 10px; border-radius: 999px; border: 1px solid var(--border); background: var(--surface);
    color: var(--ink2); font: inherit; font-size: 12.5px; cursor: pointer; display: inline-flex; align-items: center;
  }
  .pill:hover { background: var(--surface-2); }
  .pill[aria-pressed='true'] {
    background: var(--accent-soft); color: var(--accent); border-color: color-mix(in srgb, var(--accent) 45%, var(--border));
  }
  .scroll { flex: 1; overflow-y: auto; }
  ul { list-style: none; margin: 0; padding: 0; }
  li { border-bottom: 1px solid var(--border); }
  li.fresh { animation: flash 3.5s ease-out; }
  @keyframes flash { from { background: var(--fresh); } to { background: transparent; } }
  li a {
    display: grid; grid-template-columns: 34px minmax(0, 1fr); gap: 10px; padding: 12px 14px;
    color: inherit; text-decoration: none; box-shadow: inset 2px 0 0 transparent;
  }
  li a:hover { background: var(--surface-2); }
  li a.active { background: var(--accent-soft); box-shadow: inset 2px 0 0 var(--accent); }
  .avwrap { position: relative; width: 34px; height: 34px; }
  .dot {
    position: absolute; top: -1px; right: -1px; width: 10px; height: 10px; border-radius: 50%;
    background: var(--accent); border: 2px solid var(--surface);
  }
  a.active .dot { border-color: var(--accent-soft); }
  .body { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
  .line1 { display: flex; align-items: baseline; gap: 8px; }
  .from { font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .unread .from, .unread .subject { font-weight: 650; }
  time { margin-left: auto; color: var(--muted); font-size: 12px; white-space: nowrap; font-variant-numeric: tabular-nums; }
  .subject { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .to { color: var(--muted); font-size: 13px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .chips { display: flex; gap: 5px; margin-top: 4px; flex-wrap: wrap; align-items: center; }
  a.active .tag { background: var(--surface); }
  .att { display: inline-flex; align-items: center; gap: 3px; font-size: 12px; color: var(--muted); }
  .empty, .pad { padding: 16px; }
  .detail { min-width: 0; min-height: 0; overflow: auto; }

  @media (max-width: 800px) {
    .shell { grid-template-columns: minmax(0, 1fr); }
    .search kbd { display: none; }
    .search .input { padding-right: 10px; }
    .shell.has-detail .list { display: none; }
    .shell:not(.has-detail) .detail { display: none; }
  }
</style>
