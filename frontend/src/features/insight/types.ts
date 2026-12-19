import { z } from 'zod';

export const STYLES = ['long_term', 'cyclical', 'swing'] as const;
export type Style = (typeof STYLES)[number];

const n = z.number().nullable();

const signalSchema = z.object({
  group: z.enum(['trend', 'momentum', 'volume', 'range', 'volatility']),
  /** Empty when there is no data or the group has no direction. */
  bias: z.enum(['positive', 'neutral', 'negative', '']),
  /** The rule that decided the reading. */
  code: z.enum([
    'no_data',
    'trend_up',
    'trend_down',
    'trend_mixed',
    'trend_weak',
    'momentum_up',
    'momentum_down',
    'momentum_mixed',
    'overbought',
    'oversold',
    'volume_up',
    'volume_down',
    'volume_balanced',
    'near_high',
    'near_low',
    'mid_range',
    'squeeze',
    'expanded',
    'normal_volatility',
  ]),
});

/** Indicators computed by the backend from cached daily bars. Prices are in thousand VND, *Pct and change* in percent. */
export const technicalSchema = z.object({
  bars: z.number(),
  lastDate: z.string(),
  lastClose: z.number(),
  sma20: n,
  sma50: n,
  sma200: n,
  vsSma20: n,
  vsSma50: n,
  vsSma200: n,
  rsi14: n,
  macd: n,
  macdSignal: n,
  macdHistogram: n,
  atr14Pct: n,
  volumeRatio20: n,
  avgVolume20: n,
  high20: n,
  low20: n,
  vsHigh20: n,
  vsLow20: n,
  high60: n,
  low60: n,
  vsHigh60: n,
  vsLow60: n,
  change20: n,
  change60: n,
  change120: n,
  change250: n,
  adx14: n,
  plusDi: n,
  minusDi: n,
  bbUpper: n,
  bbLower: n,
  bbWidthPct: n,
  bbWidthRank120: n,
  obv20Pct: n,
  rangePos60: n,
  drawdownMaxPct: n,
  drawdownNowPct: n,
  /** Billion VND. */
  avgValue20: n,
  support: n,
  resistance: n,
  vsSupport: n,
  vsResistance: n,
  /** Percentage points against VN-Index over the same dates. */
  vsIndex20: n,
  vsIndex60: n,
  vsIndex120: n,
  vsIndex250: n,
  signals: z.array(signalSchema),
});
export type Technical = z.infer<typeof technicalSchema>;

/** Whether the last daily bar is final; sessionDate is the latest session it is judged against. */
export const dataStatusSchema = z.object({
  state: z.enum(['in_progress', 'closed', 'stale', 'no_new_trades', 'unknown']),
  sessionDate: z.string(),
});
export type DataStatus = z.infer<typeof dataStatusSchema>;

export const snapshotSchema = z.object({
  symbol: z.string(),
  technical: technicalSchema,
  data: dataStatusSchema,
});
export type Snapshot = z.infer<typeof snapshotSchema>;

export const analysisSchema = z.object({
  symbol: z.string(),
  style: z.enum(STYLES),
  margin: z.boolean(),
  locale: z.string(),
  text: z.string(),
  model: z.string(),
  generatedAt: z.string(),
  technical: technicalSchema.nullable(),
  data: dataStatusSchema,
  /** The headings the reading was written under, in order. */
  sections: z.array(z.string()).default([]),
  /** Admin readings only: the conclusion, backed by cited facts. */
  verdict: z.enum(['buy', 'not_yet', 'insufficient']).optional(),
  /** Lines and sentences removed because their numbers did not match the data. */
  droppedParts: z.number(),
});
export type Analysis = z.infer<typeof analysisSchema>;

export const answerSchema = z.object({
  symbol: z.string(),
  question: z.string(),
  answer: z.string(),
  model: z.string(),
  generatedAt: z.string(),
  data: dataStatusSchema,
  droppedParts: z.number(),
});
export type Answer = z.infer<typeof answerSchema>;
