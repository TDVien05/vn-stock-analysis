import type { Technical } from '../types';

/** Mirrors Moved in backend insight/domain/moved.go: keep the two in step. */
const CLOSE_MOVE_PCT = 2;
const RSI_LEVELS = [30, 70];

/**
 * True when the live numbers moved enough since a reading was written that it should be made again: the
 * RSI crossed 30 or 70, the close crossed SMA20, SMA50 or SMA200, the close differs by more than 2%, or one
 * of those indicators appeared or disappeared.
 */
export function moved(old: Technical, now: Technical): boolean {
  if (old.lastClose <= 0 || (Math.abs(now.lastClose / old.lastClose - 1) * 100 > CLOSE_MOVE_PCT)) return true;
  const [r0, r1] = [old.rsi14, now.rsi14];
  if ((r0 === null) !== (r1 === null)) return true;
  if (r0 !== null && r1 !== null && RSI_LEVELS.some((l) => r0 < l !== r1 < l)) return true;
  return (['sma20', 'sma50', 'sma200'] as const).some((k) => {
    const [a, b] = [old[k], now[k]];
    if ((a === null) !== (b === null)) return true;
    return a !== null && b !== null && old.lastClose > a !== now.lastClose > b;
  });
}

/** A reading is outdated when the last bar changed or the numbers moved (see moved). */
export function readingOutdated(reading: Technical, live: Technical): boolean {
  return reading.lastDate !== live.lastDate || moved(reading, live);
}
