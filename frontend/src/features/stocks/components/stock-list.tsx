'use client';

import { useLocale, useTranslations } from 'next-intl';
import { useMemo, useState } from 'react';
import { LoadError, StreamStatusText, useLoadError } from '@/shared/components/data';
import { Panel, Segmented, Skeleton } from '@/shared/components/ui';
import { formatNumber } from '@/shared/utils/format';
import { useStockListStream } from '../hooks/use-stock-list-stream';
import { useStockList } from '../hooks/use-stocks';
import { sortRows, toRow } from '../lib/board';
import { BoardTable } from './board-table';
import { CatalogSearch } from './catalog-search';
import { MARKET_NAMES, basisOf, priceState } from '../lib/price-state';
import type { Sort, Stock } from '../types';

type Tab = 'tracked' | 'catalog';

/** A category a tracked stock belongs to: exchange, ETF or an index basket. */
function categoriesOf(s: Stock): string[] {
  const i = s.instrument;
  if (!i) return [];
  const out = [`mkt:${i.marketId}`, ...i.indices.map((x) => `idx:${x}`)];
  if (i.securityGroupId === 'EF') out.push('grp:EF');
  return out;
}

function categoryLabel(key: string): string {
  const [kind, value] = key.split(':');
  return kind === 'mkt' ? (MARKET_NAMES[value] ?? value) : value;
}

const CATEGORY_ORDER = ['mkt:STO', 'mkt:STX', 'mkt:UPX', 'grp:EF', 'idx:VN30', 'idx:VN100', 'idx:HNX30'];

/** The price board: tracked symbols in realtime, or the whole listing. */
export function StockList() {
  const t = useTranslations('stocks');
  const locale = useLocale();
  const list = useStockList();
  const all = list.data;
  const loadError = useLoadError(list);
  const isLoading = !all && !loadError;
  const live = useStockListStream();
  const [sort, setSort] = useState<Sort>({ key: 'symbol', desc: false });
  const [tab, setTab] = useState<Tab>('tracked');
  const [category, setCategory] = useState('all');

  // Only categories that have at least one tracked symbol are offered, with how many.
  const categories = useMemo(() => {
    const counts = new Map<string, number>();
    for (const s of all ?? []) for (const c of categoriesOf(s)) counts.set(c, (counts.get(c) ?? 0) + 1);
    const known = CATEGORY_ORDER.filter((c) => counts.has(c));
    const other = [...counts.keys()].filter((c) => !CATEGORY_ORDER.includes(c)).sort();
    return [...known, ...other].map((c) => ({ value: c, label: `${categoryLabel(c)} · ${counts.get(c)}` }));
  }, [all]);
  const active = categories.some((c) => c.value === category) ? category : 'all';
  const data = useMemo(
    () => (active === 'all' ? all : all?.filter((s) => categoriesOf(s).includes(active))),
    [all, active],
  );

  const rows = useMemo(() => sortRows((data ?? []).map(toRow), sort), [data, sort]);

  const breadth = useMemo(() => {
    const b = { up: 0, flat: 0, down: 0 };
    for (const s of all ?? []) {
      const st = s.price ? priceState(s.price.last, basisOf(s)) : null;
      if (st === 'up' || st === 'ceil') b.up++;
      else if (st === 'down' || st === 'floor') b.down++;
      else if (st === 'ref') b.flat++;
    }
    return b;
  }, [all]);
  const summary = [
    { key: 'tracked', value: all?.length ?? 0, tone: 'text-text', glyph: '' },
    { key: 'advancers', value: breadth.up, tone: 'text-price-up', glyph: '▲ ' },
    { key: 'unchanged', value: breadth.flat, tone: 'text-price-ref', glyph: '■ ' },
    { key: 'decliners', value: breadth.down, tone: 'text-price-down', glyph: '▼ ' },
  ] as const;

  return (
    <div className="space-y-4">
      <header className="flex flex-wrap items-end justify-between gap-x-6 gap-y-2 border-b border-hairline pb-4">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">{t('title')}</h1>
          <p className="mt-1 text-sm text-text-muted">{t('subtitle')}</p>
        </div>
        <StreamStatusText status={live} />
      </header>

      {tab === 'tracked' && (
        <dl className="grid grid-cols-2 gap-3 lg:grid-cols-4">
          {summary.map(({ key, value, tone, glyph }) => (
            <div key={key} className="surface px-4 py-3">
              <dt className="text-xs text-text-muted">{t(`summary.${key}`)}</dt>
              <dd className={`num mt-1 text-xl font-semibold tracking-tight ${all ? tone : 'text-text-muted'}`}>
                {isLoading ? (
                  <Skeleton className="h-7 w-12" />
                ) : all ? (
                  `${glyph}${formatNumber(locale, value)}`
                ) : (
                  '—'
                )}
              </dd>
            </div>
          ))}
        </dl>
      )}

      <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
        <Segmented
          label={t('tabsLabel')}
          value={tab}
          onChange={setTab}
          options={[
            { value: 'tracked', label: `${t('trackedTitle')}${all ? ` · ${all.length}` : ''}` },
            { value: 'catalog', label: t('catalogTab') },
          ]}
        />
        {tab === 'tracked' && categories.length > 1 && (
          <Segmented
            label={t('categoryLabel')}
            value={active}
            onChange={setCategory}
            options={[{ value: 'all', label: `${t('categoryAll')} · ${all?.length ?? 0}` }, ...categories]}
          />
        )}
      </div>

      {tab === 'catalog' ? (
        <CatalogSearch />
      ) : (
        <Panel title={t('trackedTitle')}>
          {isLoading ? (
            <div className="mt-4 space-y-2">
              {Array.from({ length: 5 }, (_, i) => (
                <Skeleton key={i} className="h-10 w-full" />
              ))}
            </div>
          ) : loadError ? (
            <LoadError className="mt-4" onRetry={() => void list.refetch()} retrying={list.isFetching} />
          ) : rows.length > 0 ? (
            <BoardTable rows={rows} sort={sort} onSort={setSort} label={t('trackedTitle')} />
          ) : (
            <p className="mt-4 text-sm text-text-muted">{t('listEmpty')}</p>
          )}
        </Panel>
      )}
    </div>
  );
}
