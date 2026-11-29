/** Helpers to present a sender in the list and the reader. */

/** Splits a From value ("Ana <ana@x.test>", "<ana@x.test>" or "ana@x.test") into name and address. */
export function parseSender(from: string): { name: string; address: string } {
  const value = (from ?? '').trim();
  const match = value.match(/^(.*?)\s*<([^<>]*)>$/);
  if (match) {
    const name = match[1].replace(/^"(.*)"$/, '$1').trim();
    return { name, address: match[2].trim() };
  }
  return { name: '', address: value };
}

/** The label shown for a sender: the display name, else the address, else a placeholder. */
export function senderLabel(from: string): string {
  const { name, address } = parseSender(from);
  return name || address || '(no sender)';
}

/** One uppercase letter for an avatar, "?" when there is nothing usable. */
export function initial(from: string): string {
  const { name, address } = parseSender(from);
  const label = name || address;
  const first = [...label].find((c) => /\p{L}|\p{N}/u.test(c));
  return first ? first.toUpperCase() : '?';
}

/** A stable hue (0-359) for a sender, so the same sender always gets the same color. */
export function hue(from: string): number {
  const key = parseSender(from).address.toLowerCase() || from;
  let h = 7;
  for (const c of key) h = (h * 31 + c.charCodeAt(0)) % 360;
  return h;
}
