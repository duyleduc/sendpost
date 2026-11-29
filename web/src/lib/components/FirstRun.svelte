<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '$lib/api';
  import EnvSnippet from '$lib/components/EnvSnippet.svelte';
  import type { ServerInfo } from '$lib/types';

  let { projectName, canManage, settingsHref }: { projectName: string; canManage: boolean; settingsHref: string } = $props();

  let info = $state<ServerInfo | null>(null);

  onMount(() => {
    api.info().then((i) => (info = i)).catch(() => {});
  });

  let port = $derived(info?.smtp_port ?? 1025);
</script>

<div class="onb">
  <div class="inner">
    <span class="listen"><i></i>Listening on port {port}</span>
    <h1>Send your first email to {projectName}</h1>
    <p class="muted">
      Point your app at this SMTP endpoint. Messages appear here the moment they arrive, with an HTML preview, links and headers.
    </p>
    <div class="cred">
      <div><small>Host</small><span class="mono">{window.location.hostname}</span></div>
      <div><small>Port</small><span class="mono">{port}</span></div>
    </div>
    <EnvSnippet {info} username="<credential username>" />
    <p class="muted">
      {#if canManage}
        The password is shown once, when you create a credential. <a href={settingsHref}>Create SMTP credentials</a>.
      {:else}
        Ask a project owner for SMTP credentials.
      {/if}
    </p>
  </div>
</div>

<style>
  .onb { padding: 36px 32px; }
  .inner { max-width: 640px; margin: 0 auto; display: flex; flex-direction: column; gap: 16px; }
  h1 { font-size: 1.65rem; text-wrap: balance; }
  p { margin: 0; }
  .listen {
    display: inline-flex; align-items: center; gap: 8px; align-self: flex-start; padding: 4px 11px; border-radius: 999px;
    background: var(--ok-soft); color: var(--ok); font-size: 12.5px; font-weight: 500;
  }
  .listen i { width: 7px; height: 7px; border-radius: 50%; background: currentColor; animation: pulse 2.4s infinite; }
  @keyframes pulse {
    0% { box-shadow: 0 0 0 0 color-mix(in srgb, var(--ok) 50%, transparent); }
    70%, 100% { box-shadow: 0 0 0 7px transparent; }
  }
  .cred { display: grid; grid-template-columns: repeat(auto-fit, minmax(140px, 1fr)); gap: 10px; }
  .cred div { background: var(--surface); border: 1px solid var(--border); border-radius: 12px; padding: 10px 12px; min-width: 0; }
  .cred small { display: block; color: var(--muted); font-size: 12px; margin-bottom: 2px; }
  .cred span { overflow-wrap: anywhere; }
  @media (max-width: 800px) { .onb { padding: 24px 16px; } }
</style>
