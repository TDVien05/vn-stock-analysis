'use client';

import { useLocale, useTranslations } from 'next-intl';
import { useMemo, useState } from 'react';
import { Link } from '@/i18n/navigation';
import { DeltaBadge } from '@/shared/components/data';
import { Panel, Segmented, Skeleton } from '@/shared/components/ui';
import { formatNumber } from '@/shared/utils/format';
import { useStockList } from '../hooks/use-stocks';
import { CatalogSearch } from './catalog-search';
import { MARKET_NAMES, STATE_CLASS, STATE_GLYPH, basisOf, changeOf, priceState } from '../lib/price-state';
import type { Stock } from '../types';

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

/** The tracked symbols, one row each, linking to the detail page. */
export function StockList() {
  const t = useTranslations('stocks');
  const locale = useLocale();
  const { data: all, isLoading, error } = useStockList();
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
      <header className="border-b border-hairline pb-4">
        <h1 className="text-xl font-semibold tracking-tight">{t('title')}</h1>
        <p className="mt-1 text-sm text-text-muted">{t('subtitle')}</p>
      </header>

      {tab === 'tracked' && (
        <dl className="grid grid-cols-2 gap-3 lg:grid-cols-4">
          {summary.map(({ key, value, tone, glyph }) => (
            <div key={key} className="surface px-4 py-3">
              <dt className="text-xs text-text-muted">{t(`summary.${key}`)}</dt>
              <dd className={`num mt-1 text-xl font-semibold tracking-tight ${tone}`}>
                {isLoading ? <Skeleton className="h-7 w-12" /> : `${glyph}${formatNumber(locale, value)}`}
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
          ) : error ? (
            <p className="mt-4 text-sm text-text-muted">{t('loadError')}</p>
          ) : data && data.length > 0 ? (
            <table className="mt-3 w-full text-sm">
              <thead className="sticky top-0 z-10 bg-surface-2 text-xs text-text-muted">
                <tr>
                  <th scope="col" className="rounded-l-lg py-2 pl-3 text-left font-medium">
                    {t('colSymbol')}
                  </th>
                  <th scope="col" className="py-2 text-right font-medium">
                    {t('colPrice')}
                  </th>
                  <th scope="col" className="py-2 text-right font-medium">
                    {t('colChange')}
                  </th>
                  <th
                    scope="col"
                    className="hidden rounded-r-lg py-2 pr-3 text-right font-medium sm:table-cell"
                  >
                    {t('colVolume')}
                  </th>
                </tr>
              </thead>
              <tbody>
                {data.map((s) => {
                  const state = s.price ? priceState(s.price.last, basisOf(s)) : null;
                  const change = s.price ? changeOf(s.price.last, basisOf(s)) : null;
                  return (
                    <tr
                      key={s.symbol}
                      className="border-t border-hairline transition-colors hover:bg-fill/60"
                    >
                      <td className="py-2.5 pl-3">
                        <Link
                          href={`/stocks/${s.symbol}`}
                          className={`block font-bold focus-visible:outline-2 focus-visible:outline-focus ${state ? STATE_CLASS[state] : ''}`}
                        >
                          {s.symbol}
                          {s.instrument?.shortName && (
                            <span className="ml-2 hidden font-normal text-text-muted md:inline">
                              {s.instrument.shortName}
                            </span>
                          )}
                        </Link>
                      </td>
                      <td className={`num py-2.5 text-right font-medium ${state ? STATE_CLASS[state] : ''}`}>
                        {s.price ? (
                          <>
                            {state && <span className="mr-1 text-[0.7em]">{STATE_GLYPH[state]}</span>}
                            {formatNumber(locale, s.price.last, 2)}
                          </>
                        ) : (
                          <span className="text-text-muted">—</span>
                        )}
                      </td>
                      <td className="py-2.5 text-right">
                        {change ? (
                          <DeltaBadge percent={change.pct} />
                        ) : (
                          <span className="text-text-muted">—</span>
                        )}
                      </td>
                      <td className="num hidden py-2.5 pr-3 text-right text-text-muted sm:table-cell">
                        {s.price ? formatNumber(locale, s.price.volume) : '—'}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          ) : (
            <p className="mt-4 text-sm text-text-muted">{t('listEmpty')}</p>
          )}
        </Panel>
      )}
    </div>
  );
}
