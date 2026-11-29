import { describe, expect, it } from 'vitest';
import { hue, initial, parseSender, senderLabel } from './sender';

describe('parseSender', () => {
  it('splits a display name and an address', () => {
    expect(parseSender('Ana Costa <ana@example.test>')).toEqual({ name: 'Ana Costa', address: 'ana@example.test' });
  });
  it('unquotes the display name', () => {
    expect(parseSender('"Costa, Ana" <ana@example.test>').name).toBe('Costa, Ana');
  });
  it('accepts a bare address and angle-only form', () => {
    expect(parseSender('ana@example.test')).toEqual({ name: '', address: 'ana@example.test' });
    expect(parseSender('<ana@example.test>')).toEqual({ name: '', address: 'ana@example.test' });
  });
});

describe('senderLabel and initial', () => {
  it('prefers the name, then the address', () => {
    expect(senderLabel('Ana <a@x.test>')).toBe('Ana');
    expect(senderLabel('a@x.test')).toBe('a@x.test');
  });
  it('guards the empty sender', () => {
    expect(senderLabel('')).toBe('(no sender)');
    expect(initial('')).toBe('?');
  });
  it('uppercases the first letter or digit', () => {
    expect(initial('ana <a@x.test>')).toBe('A');
    expect(initial('"  " <9lives@x.test>')).toBe('9');
    expect(initial('éric <e@x.test>')).toBe('É');
  });
});

describe('hue', () => {
  it('is stable and in range, and ignores the display name', () => {
    expect(hue('A <a@x.test>')).toBe(hue('B <a@x.test>'));
    expect(hue('a@x.test')).toBeGreaterThanOrEqual(0);
    expect(hue('a@x.test')).toBeLessThan(360);
  });
});
