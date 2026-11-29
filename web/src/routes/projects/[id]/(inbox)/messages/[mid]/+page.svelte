<script lang="ts">
  import { getContext } from 'svelte';
  import { page } from '$app/state';
  import { api, errorMessage, messageUrl } from '$lib/api';
  import { bytes, fullDate } from '$lib/format';
  import Avatar from '$lib/components/Avatar.svelte';
  import CopyButton from '$lib/components/CopyButton.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import MessageComments from '$lib/components/MessageComments.svelte';
  import MessageDeliveries from '$lib/components/MessageDeliveries.svelte';
  import { messagePermalink } from '$lib/comments';
  import { parseSender, senderLabel } from '$lib/sender';
  import type { Inbox } from '$lib/inbox.svelte';
  import type { MessageDetail } from '$lib/types';

  let { data } = $props();
  const inbox = getContext<Inbox>('inbox');

  type Tab = 'html' | 'text' | 'source';
  type InspectorTab = 'delivery' | 'links' | 'attachments' | 'headers' | 'comments';
  type Device = 'desktop' | 'tablet' | 'mobile';

  let message = $derived<MessageDetail>(data.message);
  let tab = $state<Tab>('text');
  let device = $state<Device>('desktop');
  let showRecipients = $state(false);
  // The inspector starts open only where it leaves the reader enough room.
  let inspector = $state(typeof window !== 'undefined' && window.innerWidth >= 1400);
  let itab = $state<InspectorTab>('delivery');
  let source = $state<{ id: number; text: string } | null>(null);
  let sourceError = $state('');
  let preview = $state<{ id: number; url: string } | null>(null);
  let previewError = $state('');

  // New message: pick the best default tab, mark it read.
  $effect(() => {
    const m = data.message;
    tab = m.has_html ? 'html' : 'text';
    source = null;
    sourceError = '';
    preview = null;
    previewError = '';
    showRecipients = false;
    if (!m.read_at) {
      api
        .markRead(data.projectId, m.id)
        .then(() => inbox?.markRead(m.id))
        .catch(() => {});
    }
  });

  // The preview iframe has no cookie, so it loads a short lived signed URL.
  $effect(() => {
    if (tab !== 'html' || !message.has_html || preview?.id === message.id) return;
    const id = message.id;
    previewError = '';
    api
      .previewUrl(data.projectId, id)
      .then((p) => (preview = { id, url: p.url }))
      .catch((e) => (previewError = errorMessage(e)));
  });

  $effect(() => {
    if (tab !== 'source' || source?.id === message.id) return;
    const id = message.id;
    api
      .rawMessage(data.projectId, id)
      .then((text) => (source = { id, text }))
      .catch((e) => (sourceError = errorMessage(e)));
  });

  const views = $derived<{ id: Tab; label: string }[]>([
    ...(message.has_html ? [{ id: 'html' as const, label: 'HTML' }] : []),
    { id: 'text', label: 'Text' },
    { id: 'source', label: 'Source' }
  ]);

  const inspectorTabs = $derived<{ id: InspectorTab; label: string; count?: number }[]>([
    { id: 'delivery', label: 'Delivery' },
    { id: 'links', label: 'Links', count: message.links.length },
    { id: 'attachments', label: 'Attachments', count: message.attachments.length },
    { id: 'headers', label: 'Headers', count: Object.keys(message.headers).length },
    { id: 'comments', label: 'Comments' }
  ]);

  const devices: { id: Device; label: string; width: string; icon: 'monitor' | 'tablet' | 'phone' }[] = [
    { id: 'desktop', label: 'Desktop', width: '100%', icon: 'monitor' },
    { id: 'tablet', label: 'Tablet', width: '768px', icon: 'tablet' },
    { id: 'mobile', label: 'Mobile', width: '375px', icon: 'phone' }
  ];
  let deviceWidth = $derived(devices.find((d) => d.id === device)?.width ?? '100%');

  function onKeydown(e: KeyboardEvent) {
    if (e.key !== 'i' || e.metaKey || e.ctrlKey || e.altKey) return;
    const t = e.target;
    if (t instanceof HTMLElement && (t.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName))) return;
    inspector = !inspector;
  }

  const kinds = ['to', 'cc', 'bcc', 'envelope'] as const;
  const byKind = (kind: string) => message.recipients.filter((r) => r.kind === kind);
  let sender = $derived(parseSender(message.from));
  let firstTo = $derived(byKind('to')[0]?.address ?? byKind('envelope')[0]?.address ?? '');
  let moreTo = $derived(Math.max(0, byKind('to').length - 1));
  let subline = $derived(
    [firstTo ? `to ${firstTo}${moreTo > 0 ? ` and ${moreTo} more` : ''}` : '', fullDate(message.received_at)]
      .filter(Boolean)
      .join(' · ')
  );
  const url = (suffix: string) => `${messageUrl(data.projectId, message.id)}${suffix}`;
</script>

<svelte:window onkeydown={onKeydown} />

<div class="page" class:inspector>
  <article class="reader">
    <header class="head">
      <div class="top">
        <a class="ibtn back" href="/projects/{data.projectId}" aria-label="Back to the list"><Icon name="back" /></a>
        <h1>{message.subject || '(no subject)'}</h1>
      </div>
      <div class="sender">
        <Avatar from={message.from} />
        <div class="who">
          <span class="name">{senderLabel(message.from)}{#if sender.name && sender.address}{' '}<span class="muted mono">&lt;{sender.address}&gt;</span>{/if}</span>
          <button type="button" class="detailbtn" aria-expanded={showRecipients} onclick={() => (showRecipients = !showRecipients)}>
            {subline}
          </button>
        </div>
        <div class="acts">
          {#each message.tags as tag (tag)}<span class="tag">{tag}</span>{/each}
          <!-- The permalink is the page address: it needs a sign in and access to the project. -->
          <CopyButton text={messagePermalink(page.url.origin, data.projectId, message.id)} label="Copy link" />
          <a class="btn" href={url('/raw?download=1')}><Icon name="down" size={14} />Download .eml</a>
          <button
            type="button" class="ibtn" aria-pressed={inspector} aria-label="Toggle inspector" title="Inspector (i)"
            onclick={() => (inspector = !inspector)}
          ><Icon name="panel" /></button>
        </div>
      </div>
      {#if showRecipients}
        <dl class="rcp">
          <dt>From</dt><dd>{message.from || '(unknown)'}</dd>
          {#each kinds as kind (kind)}
            {#if byKind(kind).length > 0}
              <dt>{kind === 'envelope' ? 'Envelope' : kind.toUpperCase()}</dt>
              <dd>{byKind(kind).map((r) => r.address).join(', ')}</dd>
            {/if}
          {/each}
          <dt>Date</dt><dd>{fullDate(message.received_at)} · {bytes(message.size_bytes)}</dd>
        </dl>
      {/if}
    </header>

    <div class="tools">
      <div class="seg" role="group" aria-label="Message views">
        {#each views as v (v.id)}
          <button type="button" aria-pressed={tab === v.id} onclick={() => (tab = v.id)}>{v.label}</button>
        {/each}
      </div>
      {#if tab === 'html'}
        <div class="seg" role="group" aria-label="Preview width">
          {#each devices as d (d.id)}
            <button type="button" aria-pressed={device === d.id} title={d.label} aria-label={d.label} onclick={() => (device = d.id)}>
              <Icon name={d.icon} size={15} />
            </button>
          {/each}
        </div>
        <span class="note"><Icon name="lock" size={13} />Scripts and remote content are blocked.</span>
      {/if}
    </div>

    {#if tab === 'html'}
      <div class="canvas">
        <div class="device" style="--w: {deviceWidth}">
          {#if previewError}
            <p class="error" role="alert">{previewError}</p>
          {:else if preview?.id === message.id}
            {#key message.id}
              <iframe
                title="HTML preview"
                src={preview.url}
                sandbox="allow-popups allow-popups-to-escape-sandbox"
                referrerpolicy="no-referrer"
              ></iframe>
            {/key}
          {:else}
            <p class="muted pad">Loading…</p>
          {/if}
        </div>
      </div>
    {:else if tab === 'text'}
      <div class="pane">
        {#if message.text}
          <pre class="block">{message.text}</pre>
        {:else}
          <p class="muted">This message has no text content.</p>
        {/if}
      </div>
    {:else}
      <div class="pane">
        {#if sourceError}
          <p class="error" role="alert">{sourceError}</p>
        {:else if source?.id === message.id}
          <pre class="block mono">{source.text}</pre>
        {:else}
          <p class="muted">Loading…</p>
        {/if}
      </div>
    {/if}
  </article>

  {#if inspector}
    <aside class="insp" aria-label="Message inspector">
      <div class="itabs">
        <div class="scr" role="tablist" aria-label="Message details">
          {#each inspectorTabs as t (t.id)}
            <button type="button" role="tab" class="t" aria-selected={itab === t.id} onclick={() => (itab = t.id)}>
              {t.label}{#if t.count !== undefined}<span class="n"> {t.count}</span>{/if}
            </button>
          {/each}
        </div>
        <button type="button" class="ibtn flat" aria-label="Close inspector" onclick={() => (inspector = false)}><Icon name="x" /></button>
      </div>
      <div class="ibody" role="tabpanel">
        {#if itab === 'delivery'}
          {#key message.id}
            <MessageDeliveries projectId={data.projectId} messageId={message.id} canRelease={data.canWrite} />
          {/key}
        {:else if itab === 'comments'}
          {#key message.id}
            <MessageComments
              projectId={data.projectId}
              messageId={message.id}
              canComment={data.canWrite}
              liveVersion={inbox?.liveVersion ?? 0}
            />
          {/key}
        {:else if itab === 'links'}
          {#if message.links.length === 0}
            <p class="muted">No links found.</p>
          {:else}
            <ul class="items">
              {#each message.links as link (link)}
                <li><a href={link} target="_blank" rel="noopener noreferrer" class="mono wrap">{link}</a></li>
              {/each}
            </ul>
          {/if}
        {:else if itab === 'attachments'}
          {#if message.attachments.length === 0}
            <p class="muted">No attachments.</p>
          {:else}
            <ul class="items">
              {#each message.attachments as a (a.ordinal)}
                <li class="att">
                  <Icon name="clip" size={16} />
                  <span class="grow">
                    <span class="wrap">{a.filename || '(unnamed)'}</span>{#if a.inline} <span class="tag">inline</span>{/if}
                    <span class="muted mono sub">{a.content_type} · {bytes(a.size_bytes)}</span>
                  </span>
                  <a class="ibtn" href={url(`/attachments/${a.ordinal}`)} aria-label="Download {a.filename || 'attachment'}"><Icon name="down" size={15} /></a>
                </li>
              {/each}
            </ul>
          {/if}
        {:else}
          <dl class="hdr">
            {#each Object.entries(message.headers) as [name, values] (name)}
              {#each values as value, i (i)}
                <dt>{name}</dt><dd>{value}</dd>
              {/each}
            {/each}
          </dl>
        {/if}
      </div>
    </aside>
  {/if}
</div>

<style>
  .page { position: relative; display: grid; grid-template-columns: minmax(0, 1fr); height: 100%; min-height: 0; }
  .page.inspector { grid-template-columns: minmax(0, 1fr) 380px; }
  .reader { display: flex; flex-direction: column; min-width: 0; min-height: 0; overflow: auto; }
  .head { padding: 18px 24px 12px; display: flex; flex-direction: column; gap: 12px; }
  .top { display: flex; align-items: flex-start; gap: 10px; }
  h1 { font-size: 21px; flex: 1; min-width: 0; text-wrap: balance; overflow-wrap: anywhere; }
  .ibtn.back { display: none; }
  .sender { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
  .who { display: flex; flex-direction: column; min-width: 0; align-items: flex-start; }
  .name { font-weight: 500; overflow-wrap: anywhere; }
  .detailbtn { border: 0; background: transparent; padding: 0; color: var(--muted); font: inherit; font-size: 13px; text-align: left; cursor: pointer; }
  .detailbtn:hover { color: var(--text); text-decoration: underline; }
  .acts { margin-left: auto; display: flex; gap: 6px; align-items: center; flex-wrap: wrap; }
  .ibtn {
    width: 32px; height: 32px; border-radius: 9px; border: 1px solid var(--border); background: var(--surface); color: var(--ink2);
    display: inline-flex; align-items: center; justify-content: center; cursor: pointer; text-decoration: none; flex: none;
  }
  .ibtn:hover { background: var(--surface-2); color: var(--text); }
  .ibtn[aria-pressed='true'] { background: var(--accent-soft); color: var(--accent); border-color: color-mix(in srgb, var(--accent) 40%, var(--border)); }
  .ibtn.flat { border: 0; background: transparent; }
  .rcp {
    display: grid; grid-template-columns: max-content 1fr; gap: 2px 12px; margin: 0; font-size: 13px; color: var(--ink2);
    background: var(--surface-2); border: 1px solid var(--border); border-radius: 10px; padding: 8px 12px;
  }
  .rcp dt { color: var(--muted); }
  .rcp dd { margin: 0; overflow-wrap: anywhere; }

  .tools { display: flex; align-items: center; gap: 10px; padding: 0 24px 12px; flex-wrap: wrap; }
  .seg { display: inline-flex; padding: 3px; gap: 2px; background: var(--surface-2); border: 1px solid var(--border); border-radius: 11px; }
  .seg button {
    border: 0; background: transparent; height: 28px; padding: 0 11px; border-radius: 8px; color: var(--ink2);
    display: inline-flex; align-items: center; gap: 6px; font: inherit; font-size: 13px; cursor: pointer;
  }
  .seg button:hover { color: var(--text); }
  .seg button[aria-pressed='true'] { background: var(--surface); color: var(--text); font-weight: 500; box-shadow: 0 0 0 1px var(--border), 0 1px 2px rgba(0, 0, 0, 0.06); }
  .note { margin-left: auto; font-size: 12.5px; color: var(--muted); display: inline-flex; align-items: center; gap: 6px; }

  .canvas {
    flex: 1; min-height: 480px; margin: 0 24px 24px; border-radius: 16px; border: 1px solid var(--border); overflow: auto; padding: 20px;
    display: flex; justify-content: center; background-color: var(--surface-2);
    background-image: radial-gradient(var(--border) 1px, transparent 1px); background-size: 16px 16px;
  }
  .device {
    width: var(--w, 100%); max-width: 100%; min-height: 440px; border-radius: 10px; overflow: hidden;
    box-shadow: var(--shadow); background: #fff; transition: width 0.25s ease;
  }
  .device iframe { width: 100%; height: 100%; min-height: 440px; border: 0; display: block; background: #fff; }
  .device .pad, .device .error { padding: 16px; color: #555; }
  .pane { flex: 1; min-height: 0; margin: 0 24px 24px; }
  .pane pre { min-height: 100%; }

  .insp { display: flex; flex-direction: column; min-width: 0; min-height: 0; background: var(--surface); border-left: 1px solid var(--border); }
  .itabs { display: flex; gap: 2px; padding: 8px 8px 0 10px; border-bottom: 1px solid var(--border); align-items: center; }
  .scr { display: flex; gap: 2px; overflow-x: auto; flex: 1; min-width: 0; scrollbar-width: none; }
  .scr::-webkit-scrollbar { display: none; }
  .n { font-size: 11px; color: var(--muted); font-variant-numeric: tabular-nums; }
  .t {
    border: 0; background: transparent; padding: 8px 9px 10px; color: var(--muted); border-bottom: 2px solid transparent;
    white-space: nowrap; font: inherit; font-size: 13px; cursor: pointer;
  }
  .t:hover { color: var(--text); }
  .t[aria-selected='true'] { color: var(--text); border-bottom-color: var(--accent); font-weight: 500; }
  .ibody { flex: 1; min-height: 0; overflow-y: auto; padding: 16px; }
  .items { list-style: none; margin: 0; padding: 0; }
  .items li { padding: 9px 0; border-bottom: 1px solid var(--border); font-size: 13px; }
  .items li:last-child { border-bottom: 0; }
  .att { display: flex; align-items: center; gap: 10px; }
  .grow { flex: 1; min-width: 0; }
  .sub { display: block; font-size: 12px; }
  .wrap { overflow-wrap: anywhere; }
  .hdr { display: grid; grid-template-columns: 110px minmax(0, 1fr); gap: 4px 10px; font-size: 12.5px; margin: 0; }
  .hdr dt { color: var(--muted); font-family: var(--mono); overflow-wrap: anywhere; }
  .hdr dd { margin: 0; font-family: var(--mono); overflow-wrap: anywhere; }

  @media (max-width: 1180px) {
    .page.inspector { grid-template-columns: minmax(0, 1fr); }
    .insp { position: absolute; top: 0; right: 0; bottom: 0; width: min(380px, 100%); z-index: 20; box-shadow: var(--shadow); }
  }
  @media (max-width: 800px) {
    .ibtn.back { display: inline-flex; }
    .head { padding: 14px 16px 10px; }
    .tools { padding: 0 16px 10px; }
    .canvas, .pane { margin: 0 16px 16px; }
    .canvas { padding: 12px; }
    .note { display: none; }
    .insp { width: 100%; }
  }
</style>
