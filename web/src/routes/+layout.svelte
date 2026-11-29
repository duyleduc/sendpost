<script lang="ts">
  import '../app.css';
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { onMount } from 'svelte';
  import Icon from '$lib/components/Icon.svelte';
  import ProjectSwitcher from '$lib/components/ProjectSwitcher.svelte';
  import { guardRedirect } from '$lib/guard';
  import { projects } from '$lib/projects.svelte';
  import { session } from '$lib/session.svelte';
  import { theme } from '$lib/theme.svelte';

  let { children } = $props();
  let projectId = $derived(page.params.id);
  let path = $derived(page.url.pathname);
  let onSettings = $derived(path.endsWith('/settings'));
  let onActivity = $derived(path.endsWith('/activity'));
  let onAudit = $derived(path.endsWith('/audit'));
  let onAdmin = $derived(path.startsWith('/admin'));
  let onAccount = $derived(path.startsWith('/account'));
  let onInbox = $derived(!!projectId && !onSettings && !onActivity && !onAudit);
  // Whether the user may use the app (signed in, no password change pending).
  let ready = $derived(session.user !== null && !session.user.must_change_password);
  // The owner only links come from the project layout data when one is open.
  let isOwner = $derived(page.data.access?.owner === true);
  // The inbox carries its own project switcher in the list header, other pages get a slim bar.
  let showBar = $derived(ready && !!projectId && !onInbox);
  let who = $derived(session.user ? session.user.name || session.user.email : '');

  onMount(() => theme.start());

  $effect(() => {
    if (ready) projects.load();
    else projects.reset();
  });

  // The session can end at any moment (expiry, sign out elsewhere, a forced
  // password change): follow it with the same rule the root load uses.
  $effect(() => {
    if (session.status === 'unknown') return;
    const target = guardRedirect(session.user, page.url.pathname, page.url.search);
    if (target) goto(target, { replaceState: true });
  });

  async function logout() {
    await session.logout();
    await goto('/login', { replaceState: true, invalidateAll: true });
  }
</script>

<svelte:head><title>Sandpost</title></svelte:head>

<div class="app" class:with-rail={ready}>
  {#if ready && session.user}
    <div class="rail">
      <a class="logo" href="/" aria-label="Sandpost home" title="Sandpost"><Icon name="mail" size={20} /></a>
      {#if projectId}
        <nav aria-label="Project">
          <a class="rbtn" href="/projects/{projectId}" title="Inbox" aria-label="Inbox" aria-current={onInbox ? 'page' : undefined}>
            <Icon name="inbox" size={20} />
          </a>
          <a class="rbtn" href="/projects/{projectId}/activity" title="Activity" aria-label="Activity" aria-current={onActivity ? 'page' : undefined}>
            <Icon name="activity" size={20} />
          </a>
          {#if isOwner}
            <a class="rbtn" href="/projects/{projectId}/settings" title="Settings" aria-label="Settings" aria-current={onSettings ? 'page' : undefined}>
              <Icon name="settings" size={20} />
            </a>
            <a class="rbtn" href="/projects/{projectId}/audit" title="Audit" aria-label="Audit" aria-current={onAudit ? 'page' : undefined}>
              <Icon name="shield" size={20} />
            </a>
          {/if}
        </nav>
      {/if}
      {#if session.user.is_admin}
        <nav aria-label="Administration">
          <a class="rbtn" href="/admin" title="Admin" aria-label="Admin" aria-current={onAdmin ? 'page' : undefined}>
            <Icon name="users" size={20} />
          </a>
        </nav>
      {/if}
      <span class="sp"></span>
      <button type="button" class="rbtn" onclick={() => theme.toggle()} title="Toggle theme" aria-label="Toggle theme">
        <Icon name={theme.dark ? 'sun' : 'moon'} size={20} />
      </button>
      <a class="rbtn" href="/account" title="{who}: account and API tokens" aria-label="Account" aria-current={onAccount ? 'page' : undefined}>
        <Icon name="user" size={20} />
      </a>
      <button type="button" class="rbtn" onclick={logout} title="Sign out" aria-label="Sign out">
        <Icon name="logout" size={20} />
      </button>
    </div>
  {/if}
  <div class="content">
    {#if showBar}
      <div class="pagebar"><ProjectSwitcher /></div>
    {/if}
    <main>
      {@render children()}
    </main>
  </div>
</div>

<style>
  .app { display: flex; height: 100%; }
  .content { flex: 1; min-width: 0; display: flex; flex-direction: column; }
  main { flex: 1; min-height: 0; overflow: auto; }
  .pagebar { padding: 10px 16px; background: var(--surface); border-bottom: 1px solid var(--border); }

  .rail {
    flex: none; width: 60px; display: flex; flex-direction: column; align-items: center; gap: 6px; padding: 12px 0;
    background: var(--surface); border-right: 1px solid var(--border);
  }
  .rail nav { display: flex; flex-direction: column; align-items: center; gap: 6px; }
  .rail .sp { flex: 1; }
  .logo {
    width: 36px; height: 36px; margin-bottom: 8px; border-radius: 11px; background: var(--text); color: var(--bg);
    display: grid; place-items: center; text-decoration: none;
  }
  .rbtn {
    width: 40px; height: 40px; border-radius: 11px; border: 0; background: transparent; color: var(--muted);
    display: grid; place-items: center; cursor: pointer; text-decoration: none; font: inherit;
  }
  .rbtn:hover { background: var(--surface-2); color: var(--text); }
  .rbtn[aria-current='page'] { background: var(--accent-soft); color: var(--accent); }

  @media (max-width: 800px) {
    .app { flex-direction: column-reverse; }
    .rail {
      width: auto; flex-direction: row; justify-content: space-around; padding: 6px 8px;
      border-right: 0; border-top: 1px solid var(--border);
      padding-bottom: calc(6px + env(safe-area-inset-bottom, 0px));
    }
    .rail nav { flex-direction: row; }
    .rail .sp, .logo { display: none; }
  }
</style>
