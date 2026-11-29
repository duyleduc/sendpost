<script lang="ts">
  import { getContext } from 'svelte';
  import FirstRun from '$lib/components/FirstRun.svelte';
  import type { Inbox } from '$lib/inbox.svelte';

  let { data } = $props();
  const inbox = getContext<Inbox>('inbox');

  // Nothing was ever captured: show how to send the first mail instead of an empty pane.
  let firstRun = $derived(inbox.loaded && inbox.items.length === 0 && !inbox.loading && !inbox.error && inbox.query === '');
</script>

{#if firstRun}
  <FirstRun
    projectName={data.project.name}
    canManage={data.access.owner}
    settingsHref="/projects/{data.projectId}/settings"
  />
{:else}
  <div class="placeholder muted">
    <p>Select a message to read it.</p>
    <p class="hint">Use <kbd>j</kbd> and <kbd>k</kbd> to move through the list.</p>
  </div>
{/if}

<style>
  .placeholder { display: grid; place-content: center; justify-items: center; gap: 6px; height: 100%; padding: 24px; }
  p { margin: 0; }
  .hint { font-size: 13px; }
  kbd { font-family: var(--mono); font-size: 11px; border: 1px solid var(--border); border-radius: 5px; padding: 1px 6px; background: var(--surface); }
</style>
