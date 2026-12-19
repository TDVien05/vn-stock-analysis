import type { AlertKind } from '../types';

/** Reads "47,6" or "47.6" (one decimal mark, no grouping); null when it is not a usable threshold. */
export function parseThreshold(kind: AlertKind, text: string): number | null {
  if (kind === 'news') return 0;
  const s = text.trim().replace(',', '.');
  if (!/^\d+(\.\d+)?$/.test(s)) return null;
  const v = Number(s);
  const [min, max] = kind === 'volume_spike' ? [1.5, 20] : [0.01, 100_000];
  return v >= min && v <= max ? v : null;
}
