'use client';

import { useLocale, useTranslations } from 'next-intl';
import { useMemo, useState } from 'react';
import {
  AreaChart,
  CandleChart,
  RANGES,
  RangeTabs,
  bollinger,
  macd,
  rsi,
  sma,
  trendlines,
  type IndicatorData,
  type RangeKey,
} from '@/shared/components/charts';
import { DeltaBadge, LoadError, useLoadError } from '@/shared/components/data';
import { Notice, Panel, Segmented, Skeleton, Term, ToggleButton } from '@/shared/components/ui';
import { ApiError } from '@/shared/lib/http-client';
import { cn } from '@/shared/utils/cn';
import { formatDate } from '@/shared/utils/format';
import { useDrawings } from '../hooks/use-drawings';
import { useStockSeries } from '../hooks/use-stocks';

type Timeframe = '1D' | '1W' | '1M' | '1Y';
type ChartType = 'candle' | 'line';

// Bars shown per range. Indicators are computed on the whole series first, then cut, so the
// moving averages are already warmed up at the left edge.
const BARS: Record<'1D' | '1W', Record<RangeKey, number>> = {
  '1D': RANGES,
  '1W': { '1M': 4, '3M': 13, '6M': 26, '1Y': 52 },
};

// Month and year bars always show the whole history (about ten years), so they have no range tabs.
const LONG: Partial<Record<Timeframe, Intl.DateTimeFormatOptions>> = {
  '1M': { month: 'numeric', year: 'numeric' },
  '1Y': { year: 'numeric' },
};

function cut<T>(arr: T[], n: number): T[] {
  return Number.isFinite(n) ? arr.slice(-n) : arr;
}

type Toggles = {
  ma: boolean;
  bb: boolean;
  support: boolean;
  resistance: boolean;
  rsi: boolean;
  macd: boolean;
};

/**
 * Price chart of one symbol: candles or line, day, week, month or year bars, and optional indicators. `initial` picks
 * which indicators start on (the analysis tab turns on RSI and MACD to match its indicator table).
 */
export function PriceChartPanel({
  symbol,
  initial,
  className,
}: {
  symbol: string;
  initial?: Partial<Toggles>;
  className?: string;
}) {
  const t = useTranslations('stocks');
  const tDraw = useTranslations('common.chartDraw');
  const { drawings, setDrawings, saved } = useDrawings(symbol);
  const locale = useLocale();
  const [type, setType] = useState<ChartType>('candle');
  const [tf, setTf] = useState<Timeframe>('1D');
  const [range, setRange] = useState<RangeKey>('6M');
  const [on, setOn] = useState<Toggles>({
    ma: true,
    bb: false,
    support: false,
    resistance: false,
    rsi: false,
    macd: false,
    ...initial,
  });
  const series = useStockSeries(symbol, tf);
  const loadError = useLoadError(series);
  const failed = loadError && !(loadError instanceof ApiError && loadError.code === 'no_data');

  // The candle chart gets the whole series so it can zoom out past the chosen range.
  const view = useMemo(() => {
    const all = series.data?.candles ?? [];
    const closes = all.map((c) => c.close);
    const ind: IndicatorData = {};
    if (on.ma) {
      ind.ma20 = sma(closes, 20);
      ind.ma50 = sma(closes, 50);
    }
    if (on.bb) {
      const b = bollinger(closes, 20, 2);
      ind.bb = { upper: b.upper, mid: b.mid, lower: b.lower };
    }
    if (on.support || on.resistance) {
      ind.lines = trendlines(all).filter((l) => (l.kind === 'support' ? on.support : on.resistance));
    }
    if (on.rsi) ind.rsi = rsi(closes, 14);
    if (on.macd) {
      const m = macd(closes, 12, 26, 9);
      ind.macd = { macd: m.macd, signal: m.signal, hist: m.hist };
    }
    return { all, ind };
  }, [series.data, on]);

  const { all, ind } = view;
  const dateOptions = LONG[tf];
  const bars = tf === '1D' || tf === '1W' ? BARS[tf][range] : Infinity;
  const candles = cut(all, bars);
  const change =
    candles.length > 1 && candles[0].close
      ? ((candles[candles.length - 1].close - candles[0].close) / candles[0].close) * 100
      : undefined;
  const toggle = (k: keyof typeof on) => setOn((s) => ({ ...s, [k]: !s[k] }));

  return (
    <Panel
      title={t('chartTitle')}
      className={cn('flex h-full flex-col', className)}
      action={!dateOptions && <RangeTabs value={range} onChange={setRange} label={t('rangeLabel')} />}
    >
      <div className="mt-3 flex flex-wrap items-center gap-x-3 gap-y-2">
        <Segmented<ChartType>
          label={t('chart.type')}
          value={type}
          onChange={setType}
          options={[
            { value: 'candle', label: t('chart.candle') },
            { value: 'line', label: t('chart.line') },
          ]}
        />
        <Segmented<Timeframe>
          label={t('chart.timeframe')}
          value={tf}
          onChange={setTf}
          options={[
            { value: '1D', label: t('chart.day') },
            { value: '1W', label: t('chart.week') },
            { value: '1M', label: t('chart.month') },
            { value: '1Y', label: t('chart.year') },
          ]}
        />
        {change !== undefined && (
          <span className="flex items-center gap-2 text-xs text-text-muted">
            <DeltaBadge percent={change} />{' '}
            {dateOptions
              ? t('chart.since', { date: formatDate(locale, candles[0].time, dateOptions) })
              : t('inRange', { range })}
          </span>
        )}
      </div>

      {type === 'candle' && (
        <div
          role="group"
          aria-label={t('chart.indicators')}
          className="mt-3 flex flex-wrap items-center gap-2"
        >
          <ToggleButton pressed={on.ma} onToggle={() => toggle('ma')}>
            MA 20 · 50
          </ToggleButton>
          <ToggleButton pressed={on.bb} onToggle={() => toggle('bb')}>
            Bollinger 20, 2
          </ToggleButton>
          <ToggleButton pressed={on.support} onToggle={() => toggle('support')}>
            {t('chart.support')}
          </ToggleButton>
          <ToggleButton pressed={on.resistance} onToggle={() => toggle('resistance')}>
            {t('chart.resistance')}
          </ToggleButton>
          <ToggleButton pressed={on.rsi} onToggle={() => toggle('rsi')}>
            RSI 14
          </ToggleButton>
          <ToggleButton pressed={on.macd} onToggle={() => toggle('macd')}>
            MACD 12, 26, 9
          </ToggleButton>
        </div>
      )}

      <div className="mt-4 flex-1">
        {!series.data && !loadError ? (
          <Skeleton className="h-80 w-full" />
        ) : candles.length > 1 ? (
          type === 'candle' ? (
            <CandleChart
              key={`${symbol}-${tf}-${range}`}
              candles={all}
              indicators={ind}
              initialBars={bars}
              dateOptions={dateOptions}
              locale={locale}
              ariaLabel={t('chart.candleAria', { symbol, count: candles.length })}
              drawings={drawings}
              onDrawingsChange={setDrawings}
            />
          ) : (
            <AreaChart
              data={candles.map((c) => ({ time: c.time, value: c.close }))}
              locale={locale}
              dateOptions={dateOptions}
              ariaLabel={t('chartAria', { symbol, count: candles.length })}
            />
          )
        ) : (
          <div className="grid h-72 place-items-center rounded-lg bg-surface-2 px-4 text-center text-sm text-text-muted">
            {failed ? (
              <LoadError onRetry={() => void series.refetch()} retrying={series.isFetching} />
            ) : dateOptions ? (
              t('chart.longPending')
            ) : (
              t('noData')
            )}
          </div>
        )}
      </div>

      {type === 'candle' && candles.length > 1 && (
        <>
          {!saved && (
            <Notice kind="warning" className="mt-3">
              {tDraw('notSaved')}
            </Notice>
          )}
          <p className="mt-3 text-xs text-text-muted">{t('chart.legend')}</p>
          <p className="mt-2 flex flex-wrap gap-x-3 gap-y-3 text-xs text-text-muted">
            <span>{t('chart.terms')}</span>
            <Term id="candle">{t('chart.candle')}</Term>
            <Term id="sma">MA</Term>
            <Term id="bollinger">Bollinger</Term>
            <Term id="trendline">{t('chart.support')}</Term>
            <Term id="channel">{tDraw('tools.channel')}</Term>
            <Term id="fibonacci">{tDraw('tools.fib')}</Term>
            <Term id="rsi">RSI</Term>
            <Term id="macd">MACD</Term>
          </p>
        </>
      )}
    </Panel>
  );
}
