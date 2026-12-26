/** User drawings on the candle chart: data and pure geometry. Anchored to time and price, so they fit any timeframe. */
import { z } from 'zod';


/** Tools in toolbar order, with the number of points each one needs. */
export const TOOL_POINTS = { trend: 2, level: 1, channel: 3, box: 2, fib: 2 } as const;
export type DrawingKind = keyof typeof TOOL_POINTS;

export interface DrawingPoint {
  /** Unix seconds. */
  time: number;
  price: number;
}

/** channel: the third point has the first one's time and gives the price of the parallel line there. */
export interface Drawing {
  id: string;
  kind: DrawingKind;
  points: DrawingPoint[];
}

/** Retracement ratios: 0 is the second point, 1 the first. */
export const FIB_RATIOS = [0, 0.236, 0.382, 0.5, 0.618, 0.786, 1] as const;

const DAY = 86_400;
/** Average bar step, used to extrapolate outside the history. */
const barStep = (times: number[]) =>
  times.length > 1 ? (times[times.length - 1] - times[0]) / (times.length - 1) : DAY;

/** Fractional bar index of a time in ascending bar times. */
export function indexOfTime(times: number[], t: number): number {
  const last = times.length - 1;
  if (last < 0 || t <= times[0]) return (t - (times[0] ?? 0)) / barStep(times);
  if (t >= times[last]) return last + (t - times[last]) / barStep(times);
  let lo = 0;
  let hi = last;
  while (hi - lo > 1) {
    const mid = (lo + hi) >> 1;
    if (times[mid] <= t) lo = mid;
    else hi = mid;
  }
  return lo + (t - times[lo]) / (times[hi] - times[lo]);
}

/** Inverse of `indexOfTime`. */
export function timeAtIndex(times: number[], i: number): number {
  const last = times.length - 1;
  if (last < 0 || i <= 0) return (times[0] ?? 0) + i * barStep(times);
  if (i >= last) return times[last] + (i - last) * barStep(times);
  const k = Math.floor(i);
  return times[k] + (i - k) * (times[k + 1] - times[k]);
}

/** The channel's third point for a pointer: the offset from line a-b, stored at a's time. */
export function channelPoint(
  times: number[],
  a: DrawingPoint,
  b: DrawingPoint,
  pointer: { index: number; price: number },
): DrawingPoint {
  const ia = indexOfTime(times, a.time);
  const ib = indexOfTime(times, b.time);
  const line = ia === ib ? a.price : a.price + ((b.price - a.price) * (pointer.index - ia)) / (ib - ia);
  return { time: a.time, price: a.price + (pointer.price - line) };
}

/** Shifts the whole drawing by whole bars and a price difference. */
export function moveDrawing(drawing: Drawing, times: number[], dBars: number, dPrice: number): Drawing {
  return {
    ...drawing,
    points: drawing.points.map((p) => ({
      time: timeAtIndex(times, indexOfTime(times, p.time) + dBars),
      price: p.price + dPrice,
    })),
  };
}

/** Moves one point; a channel keeps its third point on the first one's time and at the same offset. */
export function movePoint(drawing: Drawing, index: number, to: DrawingPoint): Drawing {
  const points = drawing.points.map((p, i) => (i === index ? to : p));
  if (drawing.kind === 'channel') {
    const [a, , c] = drawing.points;
    if (index === 0) points[2] = { time: to.time, price: to.price + c.price - a.price };
    if (index === 2) points[2] = { time: a.time, price: to.price };
  }
  return { ...drawing, points };
}

const drawingSchema = z
  .object({
    id: z.string(),
    kind: z.enum(Object.keys(TOOL_POINTS) as [DrawingKind, ...DrawingKind[]]),
    points: z.array(z.object({ time: z.number(), price: z.number() })),
  })
  .refine((d) => d.points.length === TOOL_POINTS[d.kind]);

/** Reads stored drawings, dropping anything invalid. */
export function parseDrawings(raw: string | null): Drawing[] {
  try {
    const data: unknown = JSON.parse(raw ?? '[]');
    if (!Array.isArray(data)) return [];
    return data.flatMap((item) => {
      const parsed = drawingSchema.safeParse(item);
      return parsed.success ? [parsed.data] : [];
    });
  } catch {
    return [];
  }
}
