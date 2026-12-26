'use client';

import { ArrowUpRight, Eye } from 'lucide-react';
import { useLocale, useTranslations } from 'next-intl';
import { useMemo, useState } from 'react';
import { useSession } from '@/features/auth';
import { useStreamingSymbols } from '@/features/stocks';
import { useWatchlists } from '@/features/watchlist';
import { Link } from '@/i18n/navigation';
import { AreaChart, RangeTabs, Sparkline } from '@/shared/components/charts';
import { DeltaBadge, LoadError, RangeBar, StreamStatusText, useLoadError } from '@/shared/components/data';
import { Segmented, Skeleton, Term } from '@/shared/components/ui';
import type { GlossaryId } from '@/shared/components/ui';
import { ApiError } from '@/shared/lib/http-client';
import { cn } from '@/shared/utils/cn';
import { formatCompact, formatDate, formatDateTime, formatNumber, formatSigned } from '@/shared/utils/format';
import { useIndexSeries, useIndexSnapshot, useMarketStatus } from '../hooks/use-market';
import { useMarketStream } from '../hooks/use-market-stream';
import { INDEX_RANGES, INTRADAY_RESOLUTION, cutRange, isIntraday, type IndexRange } from '../lib/index-range';
import { BreadthBar } from './breadth-bar';
import { NAV_GROUPS } from './sidebar';
import { EmptyValue, Panel } from './stat-card';

/** The three market indices of BUSINESS.md §2, by DNSE name. */
const INDICES = [
  { value: 'VNINDEX', label: 'VN-Index', term: 'vnindex' },
  { value: 'HNX', label: 'HNX-Index', term: 'hnxindex' },
  { value: 'UPCOM', label: 'UPCOM-Index', term: 'upcomindex' },
] as const;
type IndexName = (typeof INDICES)[number]['value'];

/** Session phases whose names are jargon. */
const PHASE_TERMS: Partial<Record<string, GlossaryId>> = {
  opening_auction: 'ato',
  continuous: 'continuous',
  closing_auction: 'atc',
};

/** Every page of the sidebar but this one. */
const QUICK_LINKS = NAV_GROUPS.flatMap((g) => g.items).filter((i) => i.key !== 'dashboard');

type T = ReturnType<typeof useTranslations<'dashboard'>>;

const isNoData = (error: unknown) => error instanceof ApiError && error.code === 'no_data';

function statusText(t: T, error: unknown) {
  return isNoData(error) ? t('noData') : t('loadError');
}

function toneOf(n: number) {
  return n > 0 ? 'text-price-up' : n < 0 ? 'text-price-down' : 'text-price-ref';
}

/** Top edge of the index card, in the colour of the day's move. */
function edgeOf(n: number) {
  return n > 0 ? 'border-t-price-up' : n < 0 ? 'border-t-price-down' : 'border-t-price-ref';
}

function CardSkeleton() {
  return (
    <div className="mt-3 space-y-3">
      <Skeleton className="h-8 w-36" />
      <Skeleton className="h-2 w-full" />
      <Skeleton className="h-3 w-24" />
    </div>
  );
}

/** Market overview from the backend cache (DNSE LightSpeed via the worker). Missing data shows "—". */
export function DashboardView() {
  const t = useTranslations('dashboard');
  const tNav = useTranslations('nav');
  const locale = useLocale();
  const live = useMarketStream();
  const [index, setIndex] = useState<IndexName>('VNINDEX');
  const { label: name, term: indexTerm } = INDICES.find((i) => i.value === index)!;
  const snap = useIndexSnapshot(index);
  const status = useMarketStatus().data;
  const series = useIndexSeries(index);
  const intradaySeries = useIndexSeries(index, INTRADAY_RESOLUTION);
  const session = useSession();
  const mine = session.isAuthenticated;
  const tracked = useStreamingSymbols();
  const lists = useWatchlists();
  const [range, setRange] = useState<IndexRange>('3M');
  const intraday = isIntraday(range);
  const chart = intraday ? intradaySeries : series;
  const s = snap.data;
  const snapError = useLoadError(snap);
  const chartError = useLoadError(chart);
  const phaseTerm = status && PHASE_TERMS[status.phase];

  const all = useMemo(
    () => series.data?.candles.map((c) => ({ time: c.time, value: c.close })) ?? [],
    [series.data],
  );
  const points = useMemo(
    () =>
      cutRange(chart.data?.candles ?? [], range).map((c) => ({
        time: c.time,
        value: c.close,
        volume: c.volume,
      })),
    [chart.data, range],
  );
  const spark = useMemo(() => all.slice(-30).map((p) => p.value), [all]);
  const rangeChange =
    points.length > 1 && points[0].value
      ? ((points[points.length - 1].value - points[0].value) / points[0].value) * 100
      : undefined;

  // The user's own lists; a guest has none and sees what the system streams.
  const symbolsQuery = mine ? lists : tracked;
  const symbolsError = useLoadError(symbolsQuery) ?? symbolsQuery.isError;
  const symbols = mine
    ? [...new Set((lists.data ?? []).flatMap((l) => l.symbols.map((x) => x.symbol)))]
    : (tracked.data ?? []);

  return (
    <div className="space-y-4">
      <header className="flex flex-wrap items-end justify-between gap-x-6 gap-y-2 border-b border-hairline pb-4">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">{t('title')}</h1>
          <p className="mt-1 text-sm text-text-muted">{t('subtitle')}</p>
        </div>
        <div className="flex flex-wrap items-center gap-x-4 gap-y-1">
          {status && (
            <p className="text-xs text-text-muted">
              <span className={cn('mr-1.5', status.open && 'text-tone-good')} aria-hidden>
                {status.open ? '●' : '○'}
              </span>
              <span className={status.open ? 'font-medium text-text' : ''}>
                {phaseTerm ? (
                  <Term id={phaseTerm}>{t(`market.${status.phase}`)}</Term>
                ) : (
                  t(`market.${status.phase}`)
                )}
              </span>
              {!status.open && status.nextWorkingDate && (
                <>
                  {' · '}
                  {t('market.next', {
                    date: formatDate(locale, new Date(`${status.nextWorkingDate}T00:00:00+07:00`), {
                      dateStyle: 'medium',
                    }),
                  })}
                </>
              )}
            </p>
          )}
          <StreamStatusText status={live} />
          {s && (
            <p className="text-xs text-text-muted">
              {t('updatedAt', { time: formatDateTime(locale, s.fetchedAt) })} · {t('source')}
            </p>
          )}
        </div>
      </header>

      {[snapError, chartError].some((e) => e && !isNoData(e)) && (
        <LoadError
          onRetry={() => [snap, series, intradaySeries].forEach((q) => void q.refetch())}
          retrying={snap.isFetching || chart.isFetching}
        />
      )}

      <Segmented label={t('indexPicker')} value={index} onChange={setIndex} options={[...INDICES]} />

      <div className="grid items-stretch gap-4 md:grid-cols-2 xl:grid-cols-4">
        <Panel
          title={<Term id={indexTerm}>{name}</Term>}
          action={s && <DeltaBadge percent={s.changePercent} />}
          className={cn('flex h-full flex-col justify-between md:col-span-2', s && 'border-t-2', s && edgeOf(s.change))}
        >
          {snap.isLoading && !snapError ? (
            <CardSkeleton />
          ) : s ? (
            <div className="mt-3 flex items-end justify-between gap-4">
              <div className="min-w-0">
                <p className="num text-3xl font-semibold tracking-tight">
                  {formatNumber(locale, s.value, 2)}
                </p>
                <p className={cn('num mt-1.5 text-sm font-medium', toneOf(s.change))}>
                  {s.change > 0 ? '▲' : s.change < 0 ? '▼' : '■'} {formatSigned(locale, s.change, 2)}
                  <span className="ml-1.5 font-normal text-text-muted">{t('vsReference')}</span>
                </p>
                <p className="num mt-1 text-xs text-text-muted">
                  <Term id="indexReference">{t('reference')}</Term> {formatNumber(locale, s.priorValue, 2)}
                </p>
              </div>
              <Sparkline values={spark} className={cn('h-12 w-28 shrink-0', toneOf(s.change))} />
            </div>
          ) : (
            <EmptyValue message={statusText(t, snapError)} />
          )}
        </Panel>

        <Panel
          title={<Term id="breadth">{t('breadthLabel')}</Term>}
          className="flex h-full flex-col justify-between"
        >
          {snap.isLoading && !snapError ? (
            <CardSkeleton />
          ) : s ? (
            <div className="mt-3">
              <div className="num flex items-baseline justify-between text-2xl font-semibold tracking-tight">
                <span className="text-price-up">▲ {formatNumber(locale, s.advancers)}</span>
                <span className="text-price-ref">■ {formatNumber(locale, s.unchanged)}</span>
                <span className="text-price-down">▼ {formatNumber(locale, s.decliners)}</span>
              </div>
              <div className="mt-3">
                <BreadthBar up={s.advancers} unchanged={s.unchanged} down={s.decliners} />
              </div>
              <p className="num mt-3 flex gap-4 text-xs text-text-muted">
                <span>
                  <span className="text-price-ceil">▲</span> <Term id="ceilingCount">{t('ceiling')}</Term>{' '}
                  {formatNumber(locale, s.ceilingCount)}
                </span>
                <span>
                  <span className="text-price-floor">▼</span> <Term id="floorCount">{t('floor')}</Term>{' '}
                  {formatNumber(locale, s.floorCount)}
                </span>
              </p>
            </div>
          ) : (
            <EmptyValue message={statusText(t, snapError)} />
          )}
        </Panel>

        <Panel
          title={<Term id="liquidity">{t('liquidityLabel')}</Term>}
          className="flex h-full flex-col justify-between"
        >
          {snap.isLoading && !snapError ? (
            <CardSkeleton />
          ) : s ? (
            <div className="mt-3">
              <p
                className="num text-3xl font-semibold tracking-tight"
                title={formatNumber(locale, s.totalVolume)}
              >
                {formatCompact(locale, s.totalVolume)}
              </p>
              <p className="mt-1 text-xs text-text-muted">{t('volumeUnit')}</p>
              <div className="mt-4">
                <RangeBar low={s.low} high={s.high} value={s.value} />
              </div>
              <p className="num mt-2 flex justify-between text-xs text-text-muted">
                <span>
                  {t('low')} {formatNumber(locale, s.low, 2)}
                </span>
                <span>
                  {t('high')} {formatNumber(locale, s.high, 2)}
                </span>
              </p>
            </div>
          ) : (
            <EmptyValue message={statusText(t, snapError)} />
          )}
        </Panel>
      </div>

      <div className="grid items-stretch gap-4 xl:grid-cols-12">
        <Panel
          title={t('chartTitle', { index: name })}
          action={
            <RangeTabs value={range} onChange={setRange} label={t('rangeLabel')} options={INDEX_RANGES} />
          }
          className="flex h-full flex-col xl:col-span-8"
        >
          <div className="mt-2 flex flex-wrap items-baseline gap-x-3 gap-y-1">
            <p className="num text-2xl font-semibold tracking-tight">
              {s ? formatNumber(locale, s.value, 2) : <span className="text-text-muted">—</span>}
            </p>
            {rangeChange !== undefined && (
              <span className="flex items-center gap-2 text-xs text-text-muted">
                <DeltaBadge percent={rangeChange} /> {t('inRange', { range })}
              </span>
            )}
          </div>
          <div className="mt-4 flex-1">
            {chart.isLoading && !chartError ? (
              <Skeleton className="h-72 w-full" />
            ) : points.length > 1 ? (
              <AreaChart
                data={points}
                locale={locale}
                intraday={intraday}
                volumeLabel={intraday ? t('volumeMatched') : undefined}
                ariaLabel={t(intraday ? 'chartAriaIntraday' : 'chartAria', { index: name, count: points.length })}
              />
            ) : (
              <div className="grid h-72 place-items-center rounded-lg border border-dashed border-hairline px-4 text-center text-sm text-text-muted">
                {statusText(t, chartError)}
              </div>
            )}
          </div>
        </Panel>

        <div className="flex flex-col gap-4 xl:col-span-4">
          <Panel
            title={t(mine ? 'watchlistTitle' : 'liveSymbolsTitle')}
            action={
              <Link
                href={mine ? '/watchlist' : '/stocks'}
                className="inline-flex items-center gap-1 text-xs font-medium text-text-muted transition-colors hover:text-text"
              >
                {t('viewAll')}
                <ArrowUpRight aria-hidden className="size-3.5" />
              </Link>
            }
            className="flex-1"
          >
            {session.status === 'unknown' || (symbolsQuery.isLoading && !symbolsError) ? (
              <div className="mt-3 grid grid-cols-3 gap-2">
                {Array.from({ length: 6 }, (_, i) => (
                  <Skeleton key={i} className="h-9 w-full" />
                ))}
              </div>
            ) : symbols.length > 0 ? (
              <div className="mt-3 grid grid-cols-3 gap-2 sm:grid-cols-4 xl:grid-cols-3">
                {symbols.slice(0, 12).map((sym) => (
                  <Link
                    key={sym}
                    href={`/stocks/${sym}`}
                    className="num flex items-center justify-between rounded-lg border border-hairline bg-surface-2 px-2.5 py-2 text-xs font-semibold text-text transition-colors hover:border-text-muted/50 hover:bg-fill"
                  >
                    <span>{sym}</span>
                    <ArrowUpRight aria-hidden className="size-3 text-text-muted" />
                  </Link>
                ))}
              </div>
            ) : symbolsError ? (
              <LoadError
                className="mt-3"
                onRetry={() => void symbolsQuery.refetch()}
                retrying={symbolsQuery.isFetching}
              />
            ) : (
              <div className="mt-3 flex items-center gap-3 rounded-lg bg-surface-2 p-3.5 text-xs text-text-muted">
                <Eye aria-hidden className="size-4 shrink-0" />
                <span>{t(mine ? 'watchlistEmptyMine' : 'watchlistEmpty')}</span>
              </div>
            )}
          </Panel>

          <Panel title={tNav('platform')}>
            <div className="mt-3 flex flex-wrap gap-2">
              {QUICK_LINKS.map(({ href, key, icon: Icon }) => (
                <Link
                  key={href}
                  href={href}
                  className="flex flex-auto items-center gap-2.5 whitespace-nowrap rounded-lg border border-hairline bg-surface-2 px-3 py-2.5 text-xs font-medium text-text transition-colors hover:border-text-muted/50 hover:bg-fill"
                >
                  <Icon aria-hidden className="size-4 shrink-0 text-text-muted" />
                  {tNav(key)}
                </Link>
              ))}
            </div>
          </Panel>
        </div>
      </div>
    </div>
  );
}
