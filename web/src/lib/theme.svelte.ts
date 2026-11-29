const KEY = 'sandpost.theme';

export type Theme = 'light' | 'dark';

function stored(): Theme | null {
  try {
    const v = localStorage.getItem(KEY);
    return v === 'light' || v === 'dark' ? v : null;
  } catch {
    return null;
  }
}

/** The color theme: follows the system until the user picks one, then remembers it. */
class ThemeStore {
  /** Null while following the system preference. */
  choice = $state<Theme | null>(null);
  private systemDark = $state(false);
  private started = false;

  /** Read the saved choice and start following the system preference. Call once, in the browser. */
  start(): void {
    if (this.started) return;
    this.started = true;
    this.choice = stored();
    const query = matchMedia('(prefers-color-scheme: dark)');
    this.systemDark = query.matches;
    query.addEventListener('change', (e) => (this.systemDark = e.matches));
    this.apply();
  }

  get dark(): boolean {
    return this.choice ? this.choice === 'dark' : this.systemDark;
  }

  toggle(): void {
    this.choice = this.dark ? 'light' : 'dark';
    try {
      localStorage.setItem(KEY, this.choice);
    } catch {
      // Storage can be blocked: the choice then lasts for this page only.
    }
    this.apply();
  }

  private apply(): void {
    if (this.choice) document.documentElement.dataset.theme = this.choice;
    else delete document.documentElement.dataset.theme;
  }
}

export const theme = new ThemeStore();
