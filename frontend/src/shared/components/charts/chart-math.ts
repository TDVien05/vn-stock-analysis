/** Pure helpers for the SVG charts. */

/** Rounds a raw step up to 1, 2, 2.5, 5 or 10 times a power of ten. */
function niceStep(raw: number): number {
  const pow = 10 ** Math.floor(Math.log10(raw));
  const f = raw / pow;
  const nice = f <= 1 ? 1 : f <= 2 ? 2 : f <= 2.5 ? 2.5 : f <= 5 ? 5 : 10;
  return nice * pow;
}

/** About `count` round tick values inside [min, max]. */
export function niceTicks(min: number, max: number, count = 4): number[] {
  if (!(max > min)) return [min];
  const step = niceStep((max - min) / count);
  const out: number[] = [];
  for (let v = Math.ceil(min / step) * step; v <= max + step * 1e-9; v += step)
    out.push(Number(v.toFixed(10)));
  return out;
}

/** Evenly spaced indexes (first and last included) for axis labels. */
export function labelIndexes(length: number, count: number): number[] {
  if (length <= 0) return [];
  if (length <= count) return Array.from({ length }, (_, i) => i);
  return Array.from({ length: count }, (_, i) => Math.round((i * (length - 1)) / (count - 1)));
}

/** Index of the point nearest to x on an evenly spaced axis. */
export function nearestIndex(x: number, left: number, plotWidth: number, length: number): number {
  if (length <= 1 || plotWidth <= 0) return 0;
  const i = Math.round(((x - left) / plotWidth) * (length - 1));
  return Math.min(length - 1, Math.max(0, i));
}

/** The part of a series on screen: `count` points starting at `start`. */
export interface ChartWindow {
  start: number;
  count: number;
}

const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v));

/** Keeps a window inside the series. */
export function panWindow(w: ChartWindow, shift: number, total: number): ChartWindow {
  return { count: w.count, start: clamp(w.start + shift, 0, Math.max(0, total - w.count)) };
}

/**
 * Zooms by `factor` (below 1 shows fewer points) keeping the point at `anchor` (0 = left edge,
 * 1 = right edge) in place. Never fewer than `min` points (or the current count if already fewer).
 */
export function zoomWindow(
  w: ChartWindow,
  factor: number,
  anchor: number,
  total: number,
  min = 10,
): ChartWindow {
  const floor = Math.min(min, w.count, total);
  let count = Math.round(w.count * factor);
  // A small step must still change something.
  if (count === w.count && factor !== 1) count += factor > 1 ? 1 : -1;
  count = clamp(count, floor, total);
  const start = Math.round(w.start + anchor * w.count - anchor * count);
  return panWindow({ start, count }, 0, total);
}
