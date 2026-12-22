'use client';

import { useLocale, useTranslations } from 'next-intl';
import { Term, type GlossaryId } from '@/shared/components/ui';
import { cn } from '@/shared/utils/cn';
import { formatDate } from '@/shared/utils/format';
import { formatNumber, formatPct, formatPrice, formatSigned, formatSignedPct, signTone } from '../lib/format';
import type { Technical } from '../types';

/** Where a value sits on a 0 to 100 scale. `extremes` tints both ends (for example RSI below 30, above 70). */
type Meter = { pct: number | null; extremes?: [number, number] };
type Row = { key: string; value: string; tone?: string; note?: string; meter?: Meter };

/** Position of the close between a low and a high, in percent; null when the range is flat or unknown. */
function position(close: number, low: number | null, high: number | null): number | null {
  return low !== null && high !== null && high > low ? ((close - low) / (high - low)) * 100 : null;
}

/** A thin track with a marker, along the bottom of its (relative) row. Decoration only: the numbers stay in the text beside it. */
function MeterBar({ pct, extremes }: Meter) {
  if (pct === null) return null;
  const at = (p: number) => `${Math.min(100, Math.max(0, p))}%`;
  const extreme = extremes && (pct < extremes[0] || pct > extremes[1]);
  return (
    <div aria-hidden className="absolute inset-x-0 bottom-0 h-1.5 rounded-full bg-fill">
      {extremes && (
        <>
          <span
            className="absolute inset-y-0 left-0 rounded-l-full border-r border-warning bg-warning/35"
            style={{ width: at(extremes[0]) }}
          />
          <span
            className="absolute inset-y-0 right-0 rounded-r-full border-l border-warning bg-warning/35"
            style={{ width: at(100 - extremes[1]) }}
          />
        </>
      )}
      <span
        className={cn(
          'absolute top-1/2 size-2.5 -translate-x-1/2 -translate-y-1/2 rounded-full',
          extreme ? 'bg-warning' : 'bg-text',
        )}
        style={{ left: at(pct) }}
      />
    </div>
  );
}

/** Which glossary entry explains each row; the closing price needs none. */
const TERMS: Record<string, GlossaryId> = {
  sma20: 'sma',
  sma50: 'sma',
  sma200: 'sma',
  rsi14: 'rsi',
  macd: 'macd',
  macdSignal: 'macdSignal',
  macdHistogram: 'macdHistogram',
  adx14: 'adx',
  plusDi: 'adx',
  minusDi: 'adx',
  bbUpper: 'bollinger',
  bbLower: 'bollinger',
  bbWidth: 'bollinger',
  obv20: 'obv',
  atr14: 'atr',
  volumeRatio: 'volumeRatio',
  avgVolume: 'avgVolume',
  high20: 'highLow',
  low20: 'highLow',
  high60: 'highLow',
  low60: 'highLow',
  change20: 'priceChange',
  change60: 'priceChange',
  change120: 'priceChange',
  change250: 'priceChange',
  avgValue: 'avgValue',
  support: 'trendline',
  resistance: 'trendline',
  vsIndex20: 'vsIndex',
  vsIndex60: 'vsIndex',
  vsIndex120: 'vsIndex',
  vsIndex250: 'vsIndex',
  drawdownMax: 'drawdown',
  drawdownNow: 'drawdown',
};

/**
 * The indicators the AI reading is built from, computed by the backend. Showing them lets the user check
 * every number the text cites. Price changes take the price colours; an indicator stays neutral, except RSI
 * at an extreme.
 */
export function TechnicalTable({ t: x }: { t: Technical }) {
  const t = useTranslations('insight.technical');
  const locale = useLocale();
  const price = (v: number | null) => formatPrice(locale, v);
  const vs = (v: number | null) => formatSignedPct(locale, v);
  const points = (v: number | null) => (v === null ? '—' : t('points', { value: formatSigned(locale, v) }));
  const line = (v: number | null) => (v === null ? undefined : vs(v));

  const groups: { title: string; rows: Row[] }[] = [
    {
      title: t('trend'),
      rows: [
        {
          key: 'close',
          value: price(x.lastClose),
          note: formatDate(locale, x.lastDate, { dateStyle: 'medium' }),
        },
        { key: 'sma20', value: price(x.sma20), note: vs(x.vsSma20) },
        { key: 'sma50', value: price(x.sma50), note: vs(x.vsSma50) },
        { key: 'sma200', value: price(x.sma200), note: vs(x.vsSma200) },
        { key: 'adx14', value: formatNumber(locale, x.adx14, 1) },
        { key: 'plusDi', value: formatNumber(locale, x.plusDi, 1) },
        { key: 'minusDi', value: formatNumber(locale, x.minusDi, 1) },
      ],
    },
    {
      title: t('momentum'),
      rows: [
        {
          key: 'rsi14',
          value: formatNumber(locale, x.rsi14, 1),
          meter: { pct: x.rsi14, extremes: [30, 70] },
        },
        { key: 'macd', value: formatNumber(locale, x.macd, 3) },
        { key: 'macdSignal', value: formatNumber(locale, x.macdSignal, 3) },
        { key: 'macdHistogram', value: formatNumber(locale, x.macdHistogram, 3) },
      ],
    },
    {
      title: t('volatility'),
      rows: [
        { key: 'atr14', value: formatPct(locale, x.atr14Pct) },
        { key: 'bbUpper', value: price(x.bbUpper) },
        { key: 'bbLower', value: price(x.bbLower) },
        { key: 'bbWidth', value: formatPct(locale, x.bbWidthPct) },
        { key: 'obv20', value: vs(x.obv20Pct) },
        {
          key: 'volumeRatio',
          value: x.volumeRatio20 === null ? '—' : `${formatNumber(locale, x.volumeRatio20)}×`,
          // A partial session is compared with the same time of earlier sessions: say so, and up to when.
          note:
            x.volumeBasis === 'same_time'
              ? x.volumeAsOf
                ? t('volumeSameTime', { time: x.volumeAsOf })
                : t('volumeNoRatio')
              : undefined,
        },
        { key: 'avgVolume', value: formatNumber(locale, x.avgVolume20, 0) },
        {
          key: 'avgValue',
          value: x.avgValue20 === null ? '—' : t('billion', { value: formatNumber(locale, x.avgValue20, 1) }),
        },
      ],
    },
    {
      title: t('range'),
      rows: [
        { key: 'high20', value: price(x.high20), note: vs(x.vsHigh20) },
        { key: 'low20', value: price(x.low20), note: vs(x.vsLow20) },
        { key: 'high60', value: price(x.high60), note: vs(x.vsHigh60) },
        { key: 'low60', value: price(x.low60), note: vs(x.vsLow60) },
        // No line is a finding, not missing data.
        {
          key: 'support',
          value: x.support === null ? t('noLine') : price(x.support),
          note: line(x.vsSupport),
        },
        {
          key: 'resistance',
          value: x.resistance === null ? t('noLine') : price(x.resistance),
          note: line(x.vsResistance),
        },
        {
          key: 'pos20',
          value: formatPct(locale, position(x.lastClose, x.low20, x.high20)),
          meter: { pct: position(x.lastClose, x.low20, x.high20) },
        },
        {
          key: 'pos60',
          value: formatPct(locale, position(x.lastClose, x.low60, x.high60)),
          meter: { pct: position(x.lastClose, x.low60, x.high60) },
        },
      ],
    },
    {
      title: t('change'),
      rows: [
        { key: 'change20', value: vs(x.change20), tone: signTone(x.change20) },
        { key: 'change60', value: vs(x.change60), tone: signTone(x.change60) },
        { key: 'change120', value: vs(x.change120), tone: signTone(x.change120) },
        { key: 'change250', value: vs(x.change250), tone: signTone(x.change250) },
        { key: 'drawdownMax', value: vs(x.drawdownMaxPct), tone: signTone(x.drawdownMaxPct) },
        { key: 'drawdownNow', value: vs(x.drawdownNowPct), tone: signTone(x.drawdownNowPct) },
      ],
    },
    {
      title: t('vsIndex'),
      rows: [
        { key: 'vsIndex20', value: points(x.vsIndex20), tone: signTone(x.vsIndex20) },
        { key: 'vsIndex60', value: points(x.vsIndex60), tone: signTone(x.vsIndex60) },
        { key: 'vsIndex120', value: points(x.vsIndex120), tone: signTone(x.vsIndex120) },
        { key: 'vsIndex250', value: points(x.vsIndex250), tone: signTone(x.vsIndex250) },
      ],
    },
  ];

  return (
    <div className="@container">
      <div className="grid gap-4 @min-[32rem]:grid-cols-2 @min-[44rem]:grid-cols-3">
        {groups.map((g) => (
          <div key={g.title} className="rounded-lg border border-hairline p-4">
            <h4 className="text-sm font-medium">{g.title}</h4>
            <dl className="num mt-3 space-y-2.5 text-sm">
              {g.rows.map((r) => (
                <div
                  key={r.key}
                  className={cn(
                    'relative flex items-baseline justify-between gap-3',
                    typeof r.meter?.pct === 'number' && 'pb-3',
                  )}
                >
                  <dt className="text-text-muted">
                    {TERMS[r.key] ? <Term id={TERMS[r.key]}>{t(`rows.${r.key}`)}</Term> : t(`rows.${r.key}`)}
                  </dt>
                  {/* The meter is inside the dd: a dl group may hold only dt and dd. */}
                  <dd className="text-right">
                    <span className={cn('whitespace-nowrap text-base font-semibold', r.tone)}>{r.value}</span>
                    {r.note && <span className="ml-2 text-xs text-text-muted">{r.note}</span>}
                    {r.meter && <MeterBar {...r.meter} />}
                  </dd>
                </div>
              ))}
            </dl>
          </div>
        ))}
      </div>
      <p className="mt-3 text-xs text-text-muted">{t('note', { bars: x.bars })}</p>
    </div>
  );
}
