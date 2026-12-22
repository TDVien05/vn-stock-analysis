'use client';

import { Activity } from 'lucide-react';
import { useLocale, useTranslations } from 'next-intl';
import { useIndexSeries, useIndexSnapshot, useMarketStatus } from '@/features/dashboard';
import { Sparkline } from '@/shared/components/charts';
import { DeltaBadge } from '@/shared/components/data';
import { cn } from '@/shared/utils/cn';
import { formatDateTime, formatNumber, formatSigned } from '@/shared/utils/format';

const INDEX = 'VNINDEX';

/**
 * Real VN-Index snapshot for the landing window, read from the backend cache like the dashboard (never from DNSE directly).
 * Without data every value shows "—"; nothing is made up.
 */
export function MarketPanel() {
  const t = useTranslations('landing.market');
  const td = useTranslations('dashboard');
  const locale = useLocale();
  const snap = useIndexSnapshot(INDEX).data;
  const status = useMarketStatus().data;
  const closes = (useIndexSeries(INDEX).data?.candles ?? []).slice(-60).map((c) => c.close);
  const dash = <span className="text-text-muted">—</span>;

  const tone = !snap
    ? 'text-text-muted'
    : snap.change > 0
      ? 'text-price-up'
      : snap.change < 0
        ? 'text-price-down'
        : 'text-price-ref';

  // DNSE gives the index value in billions of VND.
  const stats = [
    { k: t('high'), v: snap ? formatNumber(locale, snap.high, 2) : null },
    { k: t('low'), v: snap ? formatNumber(locale, snap.low, 2) : null },
    { k: t('value'), v: snap ? formatNumber(locale, snap.totalValue) : null },
  ];

  return (
    <div className="grid divide-y divide-hairline bg-surface text-left lg:grid-cols-[280px_1fr_220px] lg:divide-x lg:divide-y-0">
      {/* Zone 1: index, status, value, change. */}
      <div className="flex flex-col justify-between p-6 sm:p-7">
        <div className="flex items-center justify-between gap-3">
          <p className="flex items-center gap-2 text-sm font-semibold tracking-[-0.01em] text-text">
            <Activity aria-hidden className="size-4 text-text-muted" />
            VN-Index
          </p>
          <p className="font-mono text-[11px] text-text-muted">
            {status ? (
              <>
                <span aria-hidden className={cn('mr-1.5', status.open && 'text-tone-good')}>
                  {status.open ? '●' : '○'}
                </span>
                {td(`market.${status.phase}`)}
              </>
            ) : (
              t('statusUnknown')
            )}
          </p>
        </div>

        <div className="mt-6">
          <p className="num text-[38px] leading-none font-semibold tracking-[-0.03em] text-text">
            {snap ? formatNumber(locale, snap.value, 2) : dash}
          </p>
          <p className={cn('num mt-2.5 flex items-center gap-2.5 text-sm font-medium', tone)}>
            {snap ? (
              <>
                <span>{formatSigned(locale, snap.change, 2)}</span>
                <DeltaBadge percent={snap.changePercent} className="text-sm" />
              </>
            ) : (
              t('noData')
            )}
          </p>
        </div>
      </div>

      {/* Zone 2: sparkline over a high / low / value strip. */}
      <div className="flex min-w-0 flex-col justify-between gap-5 p-6 sm:p-7">
        <Sparkline values={closes} className="h-16 w-full text-chart-line" />
        <dl className="num grid grid-cols-3 gap-px overflow-hidden rounded-lg border border-hairline bg-hairline text-xs">
          {stats.map((cell) => (
            <div key={cell.k} className="bg-surface-2 px-3 py-2.5">
              <dt className="font-mono text-[10.5px] tracking-[0.04em] text-text-muted uppercase">
                {cell.k}
              </dt>
              <dd className="mt-1 text-[13px] font-semibold text-text">{cell.v ?? dash}</dd>
            </div>
          ))}
        </dl>
      </div>

      {/* Zone 3: breadth and freshness. */}
      <div className="num flex flex-col justify-between gap-5 p-6 text-xs sm:p-7">
        <div>
          <p className="font-mono text-[10.5px] tracking-[0.04em] text-text-muted uppercase">
            {t('breadth')}
          </p>
          {snap ? (
            <p className="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1.5 text-sm font-medium lg:flex-col lg:items-start">
              <span className="text-price-up">▲ {formatNumber(locale, snap.advancers)}</span>
              <span className="text-price-ref">■ {formatNumber(locale, snap.unchanged)}</span>
              <span className="text-price-down">▼ {formatNumber(locale, snap.decliners)}</span>
            </p>
          ) : (
            <p className="mt-3 text-sm">{dash}</p>
          )}
        </div>
        <p className="font-mono text-[11px] leading-4 text-text-muted">
          {snap ? t('updated', { time: formatDateTime(locale, snap.fetchedAt) }) : t('source')}
        </p>
      </div>
    </div>
  );
}
