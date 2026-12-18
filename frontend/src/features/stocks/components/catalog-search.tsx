'use client';

import { useLocale, useTranslations } from 'next-intl';
import { useEffect, useState } from 'react';
import { Link } from '@/i18n/navigation';
import { Button, Input, Panel, Segmented, Skeleton } from '@/shared/components/ui';
import { formatNumber } from '@/shared/utils/format';
import { CATALOG_PAGE_SIZE } from '../api/stocks-api';
import { useCatalog } from '../hooks/use-stocks';
import { MARKET_NAMES } from '../lib/price-state';

/** Search the whole listing (HOSE, HNX, UPCOM stocks and ETFs). Opening a symbol starts tracking it. */
export function CatalogSearch() {
  const t = useTranslations('stocks.catalog');
  const locale = useLocale();
  const [text, setText] = useState('');
  const [q, setQ] = useState('');
  const [marketId, setMarketId] = useState('');
  const [groupId, setGroupId] = useState('');
  const [index, setIndex] = useState('');
  const [page, setPage] = useState(1);

  // Debounce typing so each keystroke does not become a request.
  useEffect(() => {
    const id = setTimeout(() => {
      setQ(text.trim());
      setPage(1);
    }, 250);
    return () => clearTimeout(id);
  }, [text]);

  const { data, isLoading, isFetching, error } = useCatalog({ q, marketId, groupId, index, page });
  const pages = data ? Math.max(1, Math.ceil(data.total / CATALOG_PAGE_SIZE)) : 1;
  const pick = (set: (v: string) => void) => (v: string) => {
    set(v);
    setPage(1);
  };

  return (
    <Panel title={t('title')}>
      <div className="mt-3 space-y-3">
        <Input
          type="search"
          value={text}
          onChange={(e) => setText(e.target.value)}
          placeholder={t('placeholder')}
          aria-label={t('placeholder')}
          maxLength={60}
          autoComplete="off"
        />
        <div className="flex flex-wrap gap-x-3 gap-y-2">
          <Segmented
            label={t('exchange')}
            value={marketId}
            onChange={pick(setMarketId)}
            options={[
              { value: '', label: t('all') },
              { value: 'STO', label: 'HOSE' },
              { value: 'STX', label: 'HNX' },
              { value: 'UPX', label: 'UPCOM' },
            ]}
          />
          <Segmented
            label={t('kind')}
            value={groupId}
            onChange={pick(setGroupId)}
            options={[
              { value: '', label: t('all') },
              { value: 'ST', label: t('stock') },
              { value: 'EF', label: 'ETF' },
            ]}
          />
          <Segmented
            label={t('basket')}
            value={index}
            onChange={pick(setIndex)}
            options={[
              { value: '', label: t('all') },
              { value: 'VN30', label: 'VN30' },
              { value: 'VN100', label: 'VN100' },
              { value: 'HNX30', label: 'HNX30' },
            ]}
          />
        </div>
      </div>

      <div className="mt-4" aria-busy={isFetching}>
        {isLoading ? (
          <div className="space-y-2">
            {Array.from({ length: 6 }, (_, i) => (
              <Skeleton key={i} className="h-9 w-full" />
            ))}
          </div>
        ) : error ? (
          <p className="text-sm text-text-muted">{t('loadError')}</p>
        ) : data && data.items.length > 0 ? (
          <>
            <p className="mb-2 text-xs text-text-muted" role="status">
              {t('count', { count: formatNumber(locale, data.total) })}
            </p>
            <ul className="divide-y divide-hairline border-y border-hairline">
              {data.items.map((it) => (
                <li key={it.symbol}>
                  <Link
                    href={`/stocks/${it.symbol}`}
                    className="flex items-baseline gap-3 py-2 hover:bg-fill focus-visible:outline-2 focus-visible:outline-focus"
                  >
                    <span className="w-24 shrink-0 font-semibold">{it.symbol}</span>
                    <span className="min-w-0 flex-1 truncate text-sm text-text-muted">
                      {it.shortName && it.shortName !== it.symbol ? it.shortName : it.name}
                    </span>
                    <span className="shrink-0 text-xs text-text-muted">
                      {MARKET_NAMES[it.marketId] ?? it.marketId}
                      {it.securityGroupId === 'EF' ? ' · ETF' : ''}
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
            {pages > 1 && (
              <div className="mt-3 flex items-center justify-between">
                <Button variant="ghost" disabled={page <= 1} onClick={() => setPage((p) => p - 1)}>
                  {t('prev')}
                </Button>
                <span className="num text-xs text-text-muted">
                  {page} / {pages}
                </span>
                <Button variant="ghost" disabled={page >= pages} onClick={() => setPage((p) => p + 1)}>
                  {t('next')}
                </Button>
              </div>
            )}
          </>
        ) : (
          <p className="text-sm text-text-muted">{t('empty')}</p>
        )}
      </div>
      <p className="mt-3 text-xs text-text-muted">{t('hint')}</p>
    </Panel>
  );
}
