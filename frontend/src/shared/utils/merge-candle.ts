export interface Candle {
  time: number;
  open: number;
  high: number;
  low: number;
  close: number;
  volume: number;
}

const ICT_OFFSET_SECONDS = 7 * 3600;

/** Daily bars may be stamped at different times of the same Vietnam trading day, so compare by day. */
function sameBar(a: number, b: number, resolution: string): boolean {
  if (resolution === '1D') {
    return Math.floor((a + ICT_OFFSET_SECONDS) / 86400) === Math.floor((b + ICT_OFFSET_SECONDS) / 86400);
  }
  return a === b;
}

/** Replaces the bar with the same start or appends a newer one; older bars are ignored. Pure. */
export function mergeCandle(candles: Candle[], next: Candle, resolution: string): Candle[] {
  for (let i = candles.length - 1; i >= 0; i--) {
    if (sameBar(candles[i].time, next.time, resolution)) {
      const out = candles.slice();
      out[i] = { ...next, time: candles[i].time }; // keep the stored stamp so the chart axis stays stable
      return out;
    }
    if (candles[i].time < next.time) break;
  }
  const last = candles[candles.length - 1];
  if (last && next.time < last.time) return candles;
  return [...candles, next];
}
