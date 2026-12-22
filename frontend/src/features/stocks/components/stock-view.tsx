'use client';

import { ChevronLeft } from 'lucide-react';
import type { ReactNode } from 'react';
import { useLocale, useTranslations } from 'next-intl';
import { Link } from '@/i18n/navigation';
import { DeltaBadge, LoadError, RangeBar, StreamStatusText, useLoadError } from '@/shared/components/data';
import { EmptyValue, Panel, Skeleton, Term } from '@/shared/components/ui';
import { ApiError } from '@/shared/lib/http-client';
import { cn } from '@/shared/utils/cn';
import { formatDate, formatNumber, formatSigned } from '@/shared/utils/format';
import { useStock } from '../hooks/use-stocks';
import { useStockStream } from '../hooks/use-stock-stream';
import { MARKET_NAMES, STATE_CLASS, STATE_GLYPH, basisOf, changeOf, priceState } from '../lib/price-state';
import type { Limits } from '../types';
import { ForeignPanel } from './foreign-panel';
import { OrderBook } from './order-book';
import { PriceChartPanel } from './price-chart-panel';
import { RecentTrades } from './recent-trades';

function Empty({ text }: { text: string }) {
  return (
    <div className="mt-4 grid flex-1 place-items-center rounded-lg bg-surface-2 p-4 text-center text-sm text-text-muted">
      {text}
    </div>
  );
}

/**
 * Everything about one tracked symbol, live from the backend cache and the realtime stream. `children` are the
 * page's other panels about it; they are left out for a symbol that is not listed.
 */
export function StockView({
  symbol,
  actions,
  children,
}: {
  symbol: string;
  actions?: ReactNode;
  children?: ReactNode;
}) {
  const t = useTranslations('stocks');
  const tc = useTranslations('common');
  const locale = useLocale();
  const live = useStockStream(symbol);
  const q = useStock(symbol);
  const s = q.data;
  const loadError = useLoadError(q);
  const code = loadError instanceof ApiError ? loadError.code : undefined;

  const back = (
    <Link
      href="/stocks"
      className="inline-flex items-center gap-1 text-sm text-text-muted hover:text-text focus-visible:outline-2 focus-visible:outline-focus"
    >
      <ChevronLeft aria-hidden className="size-4" />
      {t('back')}
    </Link>
  );

  if (code === 'not_tracked') {
    return (
      <div className="space-y-4">
        {back}
        <Panel title={symbol}>
          <p className="mt-3 text-sm text-text-muted">{t('notTracked')}</p>
          <p className="mt-2 text-sm">
            <Link href="/stocks" className="underline underline-offset-4">
              {t('findInList')}
            </Link>
          </p>
        </Panel>
      </div>
    );
  }

  const limits = s?.limits ?? null;
  const price = s?.price ?? null;
  // What the last price (and the book and matches of that session) is measured against.
  const basis = basisOf(s);
  const state = price ? priceState(price.last, basis) : null;
  const change = price ? changeOf(price.last, basis) : null;
  const tone = state ? STATE_CLASS[state] : '';
  const failed = Boolean(loadError) && code !== 'no_data';
  // Why a panel is empty; nothing is known yet while the first load runs.
  const empty = failed ? t('loadError') : loadError ? t('noData') : s ? t('empty') : tc('loading');
  const name = s?.instrument?.shortName || s?.instrument?.name;

  return (
    <div className="space-y-4">
      {back}
      <header className="flex flex-wrap items-end justify-between gap-x-6 gap-y-2 border-b border-hairline pb-4">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">{symbol}</h1>
          <p className="mt-1 text-sm text-text-muted">
            {[name, s?.instrument && (MARKET_NAMES[s.instrument.marketId] ?? s.instrument.marketId)]
              .filter(Boolean)
              .join(' · ')}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-x-4 gap-y-1">
          {actions}
          <StreamStatusText status={live} />
          {price && (
            <p className="text-xs text-text-muted">
              {formatDate(locale, price.time, { dateStyle: 'short', timeStyle: 'medium' })}
            </p>
          )}
        </div>
      </header>

      {failed && <LoadError onRetry={() => void q.refetch()} retrying={q.isFetching} />}

      <div className="grid items-stretch gap-4 lg:grid-cols-12">
        <Panel
          title={t('priceTitle')}
          action={change && <DeltaBadge percent={change.pct} />}
          className="flex h-full flex-col justify-between lg:col-span-7"
        >
          {!s && !loadError ? (
            <div className="mt-4 space-y-3">
              <Skeleton className="h-10 w-48" />
              <Skeleton className="h-4 w-64" />
            </div>
          ) : price ? (
            <div className="mt-3">
              <p className={cn('num text-4xl font-semibold tracking-tight', tone)}>
                {state && <span className="mr-2 text-2xl align-middle">{STATE_GLYPH[state]}</span>}
                {formatNumber(locale, price.last, 2)}
              </p>
              {change && (
                <p className={cn('num mt-2 text-sm font-medium', tone)}>
                  {formatSigned(locale, change.abs, 2)}
                  <span className="ml-1.5 font-normal text-text-muted">{t('vsReference')}</span>
                </p>
              )}
              {basis && <PriceLimits limits={basis} className="mt-5 border-t border-hairline pt-4 text-sm" />}
              {limits && basis !== limits && (
                <section aria-labelledby="next-limits" className="mt-4 border-t border-hairline pt-4">
                  <h3 id="next-limits" className="text-xs font-medium text-text-muted">
                    {t('nextSession')}
                  </h3>
                  <PriceLimits limits={limits} className="mt-2 text-xs" />
                </section>
              )}
              {limits?.status === 'HALT' && (
                <p className="mt-3 text-xs font-medium text-warning">{t('halted')}</p>
              )}
            </div>
          ) : s?.pending ? (
            <EmptyValue message={t('pending')} />
          ) : (
            <EmptyValue message={empty} />
          )}
        </Panel>

        <Panel title={t('statsTitle')} className="flex h-full flex-col justify-between lg:col-span-5">
          {price ? (
            <div className="mt-3">
              <dl className="num grid grid-cols-2 gap-x-4 gap-y-3 text-sm">
                {(
                  [
                    ['open', price.open],
                    ['high', price.high],
                    ['low', price.low],
                  ] as const
                ).map(([k, v]) => (
                  <div key={k}>
                    <dt className="text-xs text-text-muted">{t(k)}</dt>
                    <dd className="mt-0.5 font-medium">{formatNumber(locale, v, 2)}</dd>
                  </div>
                ))}
                <div>
                  <dt className="text-xs text-text-muted">{t('volume')}</dt>
                  <dd className="mt-0.5 font-medium">{formatNumber(locale, price.volume)}</dd>
                </div>
              </dl>
              {price.high > price.low && (
                <div className="mt-4">
                  <p className="mb-2 text-xs text-text-muted">{t('dayRange')}</p>
                  <RangeBar low={price.low} high={price.high} value={price.last} />
                </div>
              )}
            </div>
          ) : (
            <EmptyValue message={empty} />
          )}
        </Panel>
      </div>

      <div className="grid items-stretch gap-4 lg:grid-cols-12">
        <PriceChartPanel symbol={symbol} className="lg:col-span-8" />

        <div className="flex flex-col gap-4 lg:col-span-4">
          <Panel title={<Term id="orderBook">{t('bookTitle')}</Term>} className="flex flex-1 flex-col">
            {s?.quote && (s.quote.bids.length > 0 || s.quote.offers.length > 0) ? (
              <div className="mt-4">
                <OrderBook quote={s.quote} limits={basis} />
              </div>
            ) : (
              <Empty text={empty} />
            )}
          </Panel>
          <Panel title={<Term id="foreign">{t('foreignTitle')}</Term>} className="flex flex-1 flex-col">
            {s?.foreign ? <ForeignPanel foreign={s.foreign} /> : <Empty text={empty} />}
          </Panel>
        </div>
      </div>

      <div className="grid items-stretch gap-4 lg:grid-cols-12">
        <Panel title={t('tradesTitle')} className="flex h-full flex-col lg:col-span-7">
          {s && s.trades.length > 0 ? (
            <RecentTrades trades={s.trades} limits={basis} />
          ) : (
            <Empty text={empty} />
          )}
        </Panel>

        <Panel title={t('aboutTitle')} className="flex h-full flex-col lg:col-span-5">
          {s?.instrument ? (
            <dl className="mt-3 space-y-2 text-sm">
              <div>
                <dt className="text-xs text-text-muted">{t('about.name')}</dt>
                <dd className="mt-0.5">{s.instrument.name || s.instrument.shortName}</dd>
              </div>
              <div className="flex justify-between gap-4 border-t border-hairline pt-2">
                <dt className="text-text-muted">{t('about.market')}</dt>
                <dd>{MARKET_NAMES[s.instrument.marketId] ?? s.instrument.marketId}</dd>
              </div>
              {s.instrument.indices.length > 0 && (
                <div className="flex justify-between gap-4 border-t border-hairline pt-2">
                  <dt className="text-text-muted">{t('about.indices')}</dt>
                  <dd>{s.instrument.indices.join(', ')}</dd>
                </div>
              )}
              {s.instrument.listedDate && (
                <div className="flex justify-between gap-4 border-t border-hairline pt-2">
                  <dt className="text-text-muted">{t('about.listed')}</dt>
                  <dd className="num">
                    {/^\d{4}-\d{2}-\d{2}$/.test(s.instrument.listedDate)
                      ? formatDate(locale, s.instrument.listedDate)
                      : s.instrument.listedDate}
                  </dd>
                </div>
              )}
            </dl>
          ) : (
            <Empty text={empty} />
          )}
        </Panel>
      </div>

      {children}
    </div>
  );
}

/** Ceiling, reference and floor of one session. A 0 is a level that is not known (see basisOf). */
function PriceLimits({ limits, className }: { limits: Limits; className?: string }) {
  const t = useTranslations('stocks');
  const locale = useLocale();
  return (
    <dl className={cn('num grid grid-cols-3 gap-4', className)}>
      {(
        [
          ['ceiling', 'text-price-ceil'],
          ['reference', 'text-price-ref'],
          ['floor', 'text-price-floor'],
        ] as const
      ).map(([k, tone]) => (
        <div key={k}>
          <dt className="text-xs text-text-muted">
            <Term id={k}>{t(k)}</Term>
          </dt>
          <dd className={cn('mt-0.5 font-medium', limits[k] > 0 ? tone : 'text-text-muted')}>
            {limits[k] > 0 ? formatNumber(locale, limits[k], 2) : '—'}
          </dd>
        </div>
      ))}
    </dl>
  );
}
