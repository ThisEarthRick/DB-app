export function uid(): string {
  const c = globalThis.crypto as Crypto | undefined;
  if (c && typeof c.randomUUID === 'function') return c.randomUUID();
  return Math.random().toString(36).slice(2, 10) + Date.now().toString(36);
}

export function cleanIdentifier(raw: string, fallback = 'element'): string {
  const s = raw
    .trim()
    .replace(/\s+/g, '_')
    .replace(/[^\p{L}\p{N}_]/gu, '_')
    .replace(/_+/g, '_')
    .replace(/^_+|_+$/g, '');
  return s.length > 0 ? s : fallback;
}

export function snakeName(raw: string): string {
  return cleanIdentifier(raw, 'x').toLowerCase();
}

export function uniqueName(base: string, taken: Set<string>, fallback = 'element'): string {
  let candidate = cleanIdentifier(base, fallback);
  if (!taken.has(candidate.toLowerCase())) {
    taken.add(candidate.toLowerCase());
    return candidate;
  }
  let i = 2;
  while (taken.has(`${candidate}_${i}`.toLowerCase())) i++;
  const next = `${candidate}_${i}`;
  taken.add(next.toLowerCase());
  return next;
}

export function truncate(text: string, max = 58): string {
  return text.length > max ? `${text.slice(0, max - 1)}…` : text;
}

export function downloadFile(filename: string, content: string, mime = 'application/json'): void {
  const blob = new Blob([content], { type: mime });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  window.setTimeout(() => URL.revokeObjectURL(url), 1500);
}
