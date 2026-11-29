/** Helpers to build the search box text from filter pills. Terms are whitespace separated. */

const terms = (query: string): string[] => query.split(/\s+/).filter(Boolean);

/** The search term that filters on one tag, or null when the tag cannot be written as one word. */
export function tagTerm(tag: string): string | null {
  return /^\S+$/.test(tag) ? `tag:${tag}` : null;
}

export function hasTerm(query: string, term: string): boolean {
  return terms(query).includes(term);
}

/** Adds the term when absent, removes it when present. Other terms keep their order. */
export function toggleTerm(query: string, term: string): string {
  const all = terms(query);
  return (all.includes(term) ? all.filter((t) => t !== term) : [...all, term]).join(' ');
}
