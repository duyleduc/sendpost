<script lang="ts">
  import { hue, initial } from '$lib/sender';

  let { from, size = 34 }: { from: string; size?: number } = $props();
</script>

<span class="av" style="--h:{hue(from)}; --s:{size}px" aria-hidden="true">{initial(from)}</span>

<style>
  .av {
    flex: none; width: var(--s); height: var(--s); border-radius: 50%;
    display: grid; place-items: center; font-weight: 600; font-size: calc(var(--s) * 0.38);
    background: oklch(var(--av-l) var(--av-c) var(--h)); color: oklch(var(--av-ink) 0.09 var(--h));
  }
</style>
