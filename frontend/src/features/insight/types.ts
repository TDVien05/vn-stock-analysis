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
  /** full_day: the last bar against 20 whole sessions; same_time: today so far against the same time of earlier sessions. */
  volumeBasis: z.enum(['full_day', 'same_time']).default('full_day'),
  /** Time of day (HH:mm, Vietnam time) a same_time comparison runs to. */
  volumeAsOf: z.string().nullable().default(null),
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

/** A criterion graded by fixed rules in the backend; the checks hold the numbers behind the status. */
export const CRITERION_STATUSES = ['met', 'partial', 'not_met', 'no_data'] as const;
export const criterionSchema = z.object({
  code: z.enum(['trend_long', 'change_long', 'volatility', 'liquidity', 'trend_short', 'momentum']),
  status: z.enum(CRITERION_STATUSES),
  checks: z.array(
    z.object({
      code: z.string(),
      pass: z.boolean(),
      values: z.array(z.object({ name: z.string(), value: z.number() })),
    }),
  ),
});
export type Criterion = z.infer<typeof criterionSchema>;

export const snapshotSchema = z.object({
  symbol: z.string(),
  technical: technicalSchema,
  data: dataStatusSchema,
  /** The grades of every style, so switching style needs no call. */
  criteria: z.record(z.enum(STYLES), z.array(criterionSchema)),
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
  /** The grades of its style, from the numbers the text was written from. */
  criteria: z.array(criterionSchema),
  /** The headings the reading was written under, in order. */
  sections: z.array(z.string()).default([]),
  /** Admin readings only: the conclusion, backed by cited facts. */
  verdict: z.enum(['buy', 'not_yet', 'insufficient']).optional(),
  /** Lines and sentences removed because their numbers did not match the data. */
  droppedParts: z.number(),
  /** The kept copy of this reading (null when it could not be saved) and whether it has its chart picture. */
  savedId: z.string().nullable().default(null),
  hasChart: z.boolean().default(false),
});
export type Analysis = z.infer<typeof analysisSchema>;

/** One row of the saved list: no text. */
export const savedItemSchema = z.object({
  id: z.string(),
  symbol: z.string(),
  style: z.enum(STYLES),
  margin: z.boolean(),
  locale: z.string(),
  verdict: z.enum(['buy', 'not_yet', 'insufficient']).optional(),
  generatedAt: z.string(),
  savedAt: z.string(),
  hasChart: z.boolean(),
  chartCapturedAt: z.string().nullable(),
});
export type SavedItem = z.infer<typeof savedItemSchema>;
export const savedListSchema = z.array(savedItemSchema);

/** A saved reading in full: the analysis shape plus when it was kept and when its picture was taken. */
export const savedReadingSchema = analysisSchema.extend({
  id: z.string(),
  savedAt: z.string(),
  chartCapturedAt: z.string().nullable(),
});
export type SavedReading = z.infer<typeof savedReadingSchema>;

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
