import { RANGES } from '@/shared/components/charts';

export const INDEX_RANGES = ['1W', '1M', '3M', '6M', '1Y'] as const;
export type IndexRange = (typeof INDEX_RANGES)[number];

/** Resolution of the bars behind the short ranges, the same as DNSE's own chart. */
export const INTRADAY_RESOLUTION = '15';

export const isIntraday = (r: IndexRange): r is '1W' | '1M' => r === '1W' || r === '1M';

const ICT_OFFSET_SECONDS = 7 * 3600;
const DAY = 86400;

/** Calendar day in Vietnam, counted from the epoch. */
const vnDay = (time: number) => Math.floor((time + ICT_OFFSET_SECONDS) / DAY);

/** The day one week or one month before `day`; 31 March goes back to the last day of February. */
function startDay(day: number, range: '1W' | '1M'): number {
  if (range === '1W') return day - 7;
  const d = new Date(day * DAY * 1000);
  const y = d.getUTCFullYear();
  const m = d.getUTCMonth() - 1;
  const lastOfMonth = new Date(Date.UTC(y, m + 1, 0)).getUTCDate();
  return Date.UTC(y, m, Math.min(d.getUTCDate(), lastOfMonth)) / 1000 / DAY;
}

/**
 * The bars a range shows. 1W and 1M are calendar windows ending on the last bar's day (both ends
 * included); longer ranges are a number of daily sessions. Bars are oldest first.
 */
export function cutRange<T extends { time: number }>(bars: T[], range: IndexRange): T[] {
  if (!isIntraday(range)) return bars.slice(-RANGES[range]);
  if (bars.length === 0) return bars;
  const from = startDay(vnDay(bars[bars.length - 1].time), range);
  return bars.filter((b) => vnDay(b.time) >= from);
}
