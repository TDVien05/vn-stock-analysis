/** Technical indicators. Pure functions; `null` marks bars before the indicator has enough history. */
export type Series = (number | null)[];

export function sma(values: number[], period: number): Series {
  const out: Series = new Array(values.length).fill(null);
  let sum = 0;
  for (let i = 0; i < values.length; i++) {
    sum += values[i];
    if (i >= period) sum -= values[i - period];
    if (i >= period - 1) out[i] = sum / period;
  }
  return out;
}

/** Exponential moving average seeded with the simple average of the first `period` values. */
export function ema(values: number[], period: number): Series {
  const out: Series = new Array(values.length).fill(null);
  if (values.length < period) return out;
  const k = 2 / (period + 1);
  let prev = values.slice(0, period).reduce((a, b) => a + b, 0) / period;
  out[period - 1] = prev;
  for (let i = period; i < values.length; i++) {
    prev = values[i] * k + prev * (1 - k);
    out[i] = prev;
  }
  return out;
}

/** Bollinger bands: SMA(period) +/- mult x population standard deviation. */
export function bollinger(values: number[], period = 20, mult = 2) {
  const mid = sma(values, period);
  const upper: Series = new Array(values.length).fill(null);
  const lower: Series = new Array(values.length).fill(null);
  for (let i = period - 1; i < values.length; i++) {
    const m = mid[i] as number;
    let variance = 0;
    for (let j = i - period + 1; j <= i; j++) variance += (values[j] - m) ** 2;
    const sd = Math.sqrt(variance / period);
    upper[i] = m + mult * sd;
    lower[i] = m - mult * sd;
  }
  return { mid, upper, lower };
}

/** Relative strength index with Wilder smoothing. */
export function rsi(values: number[], period = 14): Series {
  const out: Series = new Array(values.length).fill(null);
  if (values.length <= period) return out;
  let gain = 0;
  let loss = 0;
  for (let i = 1; i <= period; i++) {
    const d = values[i] - values[i - 1];
    if (d >= 0) gain += d;
    else loss -= d;
  }
  gain /= period;
  loss /= period;
  const toRsi = () => (gain === 0 && loss === 0 ? 50 : loss === 0 ? 100 : 100 - 100 / (1 + gain / loss));
  out[period] = toRsi();
  for (let i = period + 1; i < values.length; i++) {
    const d = values[i] - values[i - 1];
    gain = (gain * (period - 1) + Math.max(d, 0)) / period;
    loss = (loss * (period - 1) + Math.max(-d, 0)) / period;
    out[i] = toRsi();
  }
  return out;
}

/** MACD line (fast EMA - slow EMA), its signal EMA and the histogram. */
export function macd(values: number[], fast = 12, slow = 26, signalPeriod = 9) {
  const f = ema(values, fast);
  const s = ema(values, slow);
  const line: Series = values.map((_, i) =>
    f[i] !== null && s[i] !== null ? (f[i] as number) - (s[i] as number) : null,
  );
  const first = line.findIndex((v) => v !== null);
  const signal: Series = new Array(values.length).fill(null);
  if (first >= 0) {
    const sig = ema(line.slice(first) as number[], signalPeriod);
    sig.forEach((v, i) => (signal[first + i] = v));
  }
  const hist: Series = line.map((v, i) =>
    v !== null && signal[i] !== null ? v - (signal[i] as number) : null,
  );
  return { macd: line, signal, hist };
}

export interface IndicatorData {
  ma20?: Series;
  ma50?: Series;
  bb?: { upper: Series; mid: Series; lower: Series };
  rsi?: Series;
  macd?: { macd: Series; signal: Series; hist: Series };
  /** Trend lines anchored at bar indices of the full series. */
  lines?: TrendLine[];
}

export interface TrendLine {
  kind: 'support' | 'resistance';
  i1: number;
  p1: number;
  i2: number;
  p2: number;
}

/**
 * Support and resistance trend lines (any slope). Support runs under price through two or more swing lows,
 * resistance over price through two or more swing highs; a swing is a bar whose low/high is the extreme of the
 * `wing` bars on each side. A line is valid only if no bar from its first anchor to the newest one crosses it
 * (beyond `tol`), so it never cuts through candles. Among the valid lines through pairs of the last `maxSwings`
 * swings, the one with the most touches wins, then the most recent. None valid means no line is drawn.
 * Only a heuristic from past prices, not a forecast.
 * Keep in step with backend/internal/insight/domain/trendline.go (same lines, same parameters).
 */
export function trendlines(
  bars: { high: number; low: number }[],
  { wing = 3, lookback = 120, maxSwings = 8, tol = 0.003 } = {},
): TrendLine[] {
  const from = Math.max(wing, bars.length - lookback);
  const find = (kind: TrendLine['kind']): TrendLine[] => {
    const sup = kind === 'support';
    const val = (i: number) => (sup ? bars[i].low : bars[i].high);
    const swings: number[] = [];
    for (let i = from; i < bars.length - wing; i++) {
      const win = bars.slice(i - wing, i + wing + 1).map((_, k) => val(i - wing + k));
      if (sup ? val(i) <= Math.min(...win) : val(i) >= Math.max(...win)) swings.push(i);
    }
    const pts = swings.slice(-maxSwings);
    let best: (TrendLine & { touches: number }) | null = null;
    for (let x = 0; x < pts.length; x++) {
      for (let y = x + 1; y < pts.length; y++) {
        const [i1, i2] = [pts[x], pts[y]];
        if (i2 - i1 < wing * 2) continue;
        const line = { kind, i1, p1: val(i1), i2, p2: val(i2) };
        let ok = true;
        for (let k = i1; k < bars.length && ok; k++) {
          const p = trendAt(line, k);
          ok = sup ? bars[k].low >= p * (1 - tol) : bars[k].high <= p * (1 + tol);
        }
        if (!ok) continue;
        const touches = pts.filter((i) => i >= i1 && Math.abs(val(i) - trendAt(line, i)) <= trendAt(line, i) * tol).length;
        if (!best || touches > best.touches || (touches === best.touches && i2 >= best.i2)) best = { ...line, touches };
      }
    }
    return best ? [best] : [];
  };
  return [...find('support'), ...find('resistance')];
}

/** Price of the line at bar index `i` (extends past both anchor points). */
export const trendAt = (l: TrendLine, i: number) => l.p1 + ((l.p2 - l.p1) * (i - l.i1)) / (l.i2 - l.i1);

export const PARAMS = { ma: [20, 50], bb: [20, 2], rsi: 14, macd: [12, 26, 9] } as const;
