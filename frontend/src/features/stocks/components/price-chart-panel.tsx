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
import { DeltaBadge } from '@/shared/components/data';
import { Panel, Segmented, Skeleton, Term, ToggleButton } from '@/shared/components/ui';
import { cn } from '@/shared/utils/cn';
import { useStockSeries } from '../hooks/use-stocks';

type Timeframe = '1D' | '1W';
type ChartType = 'candle' | 'line';

// Bars shown per range. Indicators are computed on the whole series first, then cut, so the
// moving averages are already warmed up at the left edge.
const BARS: Record<Timeframe, Record<RangeKey, number>> = {
  '1D': RANGES,
  '1W': { '1M': 4, '3M': 13, '6M': 26, '1Y': 52 },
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
 * Price chart of one symbol: candles or line, day or week bars, and optional indicators. `initial` picks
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
  const bars = BARS[tf][range];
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
      action={<RangeTabs value={range} onChange={setRange} label={t('rangeLabel')} />}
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
          ]}
        />
        {change !== undefined && (
          <span className="flex items-center gap-2 text-xs text-text-muted">
            <DeltaBadge percent={change} /> {t('inRange', { range })}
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
        {series.isLoading ? (
          <Skeleton className="h-80 w-full" />
        ) : candles.length > 1 ? (
          type === 'candle' ? (
            <CandleChart
              key={`${symbol}-${tf}-${range}`}
              candles={all}
              indicators={ind}
              initialBars={bars}
              locale={locale}
              ariaLabel={t('chart.candleAria', { symbol, count: candles.length })}
            />
          ) : (
            <AreaChart
              data={candles.map((c) => ({ time: c.time, value: c.close }))}
              locale={locale}
              ariaLabel={t('chartAria', { symbol, count: candles.length })}
            />
          )
        ) : (
          <div className="grid h-72 place-items-center rounded-lg bg-surface-2 px-4 text-center text-sm text-text-muted">
            {t('noData')}
          </div>
        )}
      </div>

      {type === 'candle' && candles.length > 1 && (
        <>
          <p className="mt-3 text-xs text-text-muted">{t('chart.legend')}</p>
          <p className="mt-2 flex flex-wrap gap-x-3 gap-y-1 text-xs text-text-muted">
            <span>{t('chart.terms')}</span>
            <Term id="sma">MA</Term>
            <Term id="bollinger">Bollinger</Term>
            <Term id="rsi">RSI</Term>
            <Term id="macd">MACD</Term>
          </p>
        </>
      )}
    </Panel>
  );
}
