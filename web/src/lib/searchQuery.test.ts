import { describe, expect, it } from 'vitest';
import { hasTerm, tagTerm, toggleTerm } from './searchQuery';

describe('searchQuery', () => {
  it('writes a tag as one term, or null if it has spaces', () => {
    expect(tagTerm('run-42')).toBe('tag:run-42');
    expect(tagTerm('two words')).toBeNull();
  });

  it('adds a missing term after the existing text', () => {
    expect(toggleTerm('from:ana', 'tag:run-42')).toBe('from:ana tag:run-42');
    expect(toggleTerm('', 'tag:run-42')).toBe('tag:run-42');
  });

  it('removes a present term and keeps the others', () => {
    expect(toggleTerm('from:ana tag:run-42 welcome', 'tag:run-42')).toBe('from:ana welcome');
  });

  it('detects a term only as a whole word', () => {
    expect(hasTerm('tag:run-42', 'tag:run-4')).toBe(false);
    expect(hasTerm('a tag:run-4 b', 'tag:run-4')).toBe(true);
  });
});
