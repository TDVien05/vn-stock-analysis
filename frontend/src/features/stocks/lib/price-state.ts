import type { Limits, Stock } from '../types';

export type PriceState = 'ceil' | 'floor' | 'up' | 'down' | 'ref';

/** Where a price sits against the day's limits (DESIGN.md: ceiling, floor, up, down, reference). */
export function priceState(price: number, limits: Limits | null | undefined): PriceState | null {
  if (!limits || limits.reference <= 0) return null;
  const eps = 1e-9;
  if (limits.ceiling > 0 && price >= limits.ceiling - eps) return 'ceil';
  if (limits.floor > 0 && price <= limits.floor + eps) return 'floor';
  if (price > limits.reference + eps) return 'up';
  if (price < limits.reference - eps) return 'down';
  return 'ref';
}

const VN_OFFSET_MS = 7 * 3600 * 1000;
const DAY_MS = 24 * 3600 * 1000;

/** Exchange date as a day number. */
const vnDay = (ms: number) => Math.floor((ms + VN_OFFSET_MS) / DAY_MS);

/**
 * The limits the last price belongs to. After the close (and before the next open) DNSE already sends the
 * next session's reference, which equals the last close; measuring against it would show 0%. Then the
 * previous close is the reference, and that session's ceiling and floor are not known any more.
 * null: it cannot be told, so show no change rather than a wrong one.
 */
export function basisOf(
  stock: Pick<Stock, 'limits' | 'price' | 'previousClose'> | null | undefined,
): Limits | null {
  const limits = stock?.limits;
  if (!limits) return null;
  if (!stock.price) return limits;
  const published = Date.parse(limits.time);
  const traded = Date.parse(stock.price.time);
  if (Number.isNaN(published) || Number.isNaN(traded)) return limits;
  // Published after 15:00 (Vietnam), the limits are for a later day.
  const appliesTo = vnDay(published + 9 * 3600 * 1000);
  if (appliesTo <= vnDay(traded)) return limits;
  return stock.previousClose
    ? { ...limits, reference: stock.previousClose, ceiling: 0, floor: 0 }
    : null;
}

export const STATE_CLASS: Record<PriceState, string> = {
  ceil: 'text-price-ceil',
  floor: 'text-price-floor',
  up: 'text-price-up',
  down: 'text-price-down',
  ref: 'text-price-ref',
};

/** Colour is never the only signal: every state also has a glyph. */
export const STATE_GLYPH: Record<PriceState, string> = {
  ceil: '▲',
  up: '▲',
  floor: '▼',
  down: '▼',
  ref: '■',
};

export function changeOf(
  price: number,
  limits: Limits | null | undefined,
): { abs: number; pct: number } | null {
  if (!limits || limits.reference <= 0) return null;
  const abs = price - limits.reference;
  return { abs, pct: (abs / limits.reference) * 100 };
}

export const MARKET_NAMES: Record<string, string> = { STO: 'HOSE', STX: 'HNX', UPX: 'UPCOM' };
