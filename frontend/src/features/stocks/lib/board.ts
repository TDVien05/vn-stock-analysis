import type { BoardRow, Sort, Stock } from '../types';
import { basisOf, changeOf } from './price-state';

const VN_DAY = new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Ho_Chi_Minh' });
const known = (v: number | undefined) => (v ? v : null);

/** A tracked stock as a board row, measured against the limits of the session it last traded in. */
export function toRow(s: Stock): BoardRow {
  const basis = basisOf(s);
  return {
    symbol: s.symbol,
    name: s.instrument?.shortName || s.instrument?.name || '',
    marketId: s.instrument?.marketId ?? '',
    groupId: s.instrument?.securityGroupId ?? '',
    indices: s.instrument?.indices ?? [],
    day: s.price ? VN_DAY.format(new Date(s.price.time)) : '',
    price: s.price?.last ?? null,
    reference: known(basis?.reference),
    ceiling: known(basis?.ceiling),
    floor: known(basis?.floor),
    changePct: s.price ? (changeOf(s.price.last, basis)?.pct ?? null) : null,
    volume: s.price?.volume ?? null,
    avgValue20: null,
    sector: null,
    marketCap: null,
    live: true,
  };
}

/** Sorts rows; unknown values come last in both directions, ties by symbol. */
export function sortRows<T extends BoardRow>(rows: T[], { key, desc }: Sort): T[] {
  const bySymbol = (a: T, b: T) => (a.symbol < b.symbol ? -1 : a.symbol > b.symbol ? 1 : 0);
  if (key === 'symbol') return [...rows].sort((a, b) => (desc ? bySymbol(b, a) : bySymbol(a, b)));
  const field = (
    { price: 'price', change: 'changePct', volume: 'volume', value: 'avgValue20', cap: 'marketCap' } as const
  )[key];
  return [...rows].sort((a, b) => {
    const x = a[field];
    const y = b[field];
    if (x === null || y === null) return x === y ? bySymbol(a, b) : x === null ? 1 : -1;
    return (desc ? y - x : x - y) || bySymbol(a, b);
  });
}

/** Clicking a column: numbers start with the largest, a second click turns the order around. */
export function nextSort(current: Sort | null, key: Sort['key']): Sort {
  if (current?.key === key) return { key, desc: !current.desc };
  return { key, desc: key !== 'symbol' };
}
