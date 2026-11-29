<script lang="ts">
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { projects } from '$lib/projects.svelte';
  import { session } from '$lib/session.svelte';

  const NEW = 'new';
  let current = $derived(page.params.id ?? '');
  let name = $derived(projects.items.find((p) => String(p.id) === current)?.name ?? '');

  // Project-level pages that stay put when the project changes.
  const KEEP_SECTIONS = ['settings', 'activity', 'audit'];

  function change(event: Event) {
    const value = (event.currentTarget as HTMLSelectElement).value;
    if (value === NEW) {
      goto('/projects/new');
      return;
    }
    const section = page.url.pathname.split('/')[3] ?? '';
    const suffix = KEEP_SECTIONS.includes(section) ? `/${section}` : '';
    goto(`/projects/${value}${suffix}`);
  }
</script>

<label class="switcher">
  <span class="sr-only">Project</span>
  <span class="sq" aria-hidden="true">{(name || '?')[0].toUpperCase()}</span>
  <select class="input" value={current} onchange={change} disabled={!projects.loaded}>
    {#if !current}
      <option value="" disabled>Select a project</option>
    {/if}
    {#each projects.items as p (p.id)}
      <option value={String(p.id)}>{p.name}</option>
    {/each}
    {#if session.user?.is_admin}
      <option value={NEW}>New project…</option>
    {/if}
  </select>
</label>

<style>
  .switcher { position: relative; display: inline-flex; align-items: center; min-width: 0; max-width: 100%; }
  .sq {
    position: absolute; left: 6px; width: 22px; height: 22px; border-radius: 7px; pointer-events: none;
    background: var(--accent); color: var(--accent-text); display: grid; place-items: center; font-size: 11px; font-weight: 600;
  }
  .switcher select.input {
    padding-left: 36px; font-weight: 600; font-size: 15px; letter-spacing: -0.01em;
    background: transparent; border-color: transparent; cursor: pointer; max-width: 100%; min-width: 11rem;
  }
  .switcher select.input:hover:not(:disabled) { background: var(--surface-2); border-color: var(--border); }
</style>
