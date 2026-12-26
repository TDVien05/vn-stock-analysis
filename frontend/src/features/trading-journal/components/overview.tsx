'use client';

import { useLocale, useTranslations } from 'next-intl';
import type { ReactNode } from 'react';
import { Link } from '@/i18n/navigation';
import { BarChart } from '@/shared/components/charts';
import { Panel, Term, type GlossaryId } from '@/shared/components/ui';
import { formatNumber, formatSignedCompact } from '@/shared/utils/format';
import type { Journal } from '../types';
import { Pnl, STICKY_CELL, STICKY_HEAD, ScrollTable } from '@/shared/components/data';

const head = 'px-2 py-2 font-medium';
const STAT_TERMS: Partial<Record<string, GlossaryId>> = { total: 'realized', winRate: 'winRate' };
const cell = 'num px-2 py-2 text-right';
// The strategy table fits a phone without scrolling: tighter cells, flush at both ends.
const tagX = 'px-1.5 @max-[24rem]:first:pl-0 @max-[24rem]:last:pr-0 @min-[24rem]:px-2';
const tagHead = `${tagX} py-2 font-medium`;
const tagCell = `num ${tagX} py-2 text-right`;

export function Holdings({ journal }: { journal: Journal }) {
  const t = useTranslations('journal');
  const locale = useLocale();
  const amount = (v: number | null) => (v === null ? '—' : formatNumber(locale, v));
  return (
    <Panel title={t('holdings.title')}>
      {journal.holdings.length === 0 ? (
        <p className="mt-3 text-sm text-text-muted">{t('holdings.empty')}</p>
      ) : (
        <ScrollTable label={t('holdings.title')} className="mt-3">
          <table className="w-full min-w-[480px] text-sm">
            <thead className="bg-surface-2 text-xs text-text-muted">
              <tr className="border-b border-hairline">
                <th className={`${head} ${STICKY_HEAD} text-left`}>{t('form.symbol')}</th>
                <th className={`${head} text-right`}>{t('form.quantity')}</th>
                <th className={`${head} text-right`}>
                  <Term id="avgCost">{t('holdings.avgCost')}</Term>
                </th>
                <th className={`${head} text-right`}>{t('holdings.last')}</th>
                <th className={`${head} text-right`}>{t('holdings.value')}</th>
                <th className={`${head} text-right`}>
                  <Term id="unrealized">{t('holdings.unrealized')}</Term>
                </th>
              </tr>
            </thead>
            <tbody>
              {journal.holdings.map((h) => (
                <tr key={h.symbol} className="group border-b border-hairline last:border-0 hover:bg-fill/60">
                  <td className={`px-2 py-2 ${STICKY_CELL}`}>
                    <Link href={`/stocks/${h.symbol}`} className="font-semibold hover:underline">
                      {h.symbol}
                    </Link>
                  </td>
                  <td className={cell}>{formatNumber(locale, h.quantity)}</td>
                  <td className={cell}>{formatNumber(locale, h.avgCost)}</td>
                  <td className={cell}>{amount(h.last)}</td>
                  <td className={cell}>{amount(h.value)}</td>
                  <td className="px-2 py-2 text-right">
                    <Pnl value={h.unrealized} percent={h.unrealizedPct} locale={locale} />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </ScrollTable>
      )}
      <p className="mt-3 text-xs text-text-muted">{t('holdings.note')}</p>
    </Panel>
  );
}

export function Statistics({ journal }: { journal: Journal }) {
  const t = useTranslations('journal.stats');
  const locale = useLocale();
  const s = journal.stats;
  const extreme = (r: Journal['stats']['best']) =>
    r ? (
      <>
        <Pnl value={r.pnl} locale={locale} />
        <span className="ml-2 text-xs text-text-muted">{r.symbol}</span>
      </>
    ) : (
      '—'
    );
  const items: [string, ReactNode][] = [
    ['total', <Pnl key="t" value={s.total} locale={locale} />],
    ['winRate', s.winRate === null ? '—' : `${formatNumber(locale, s.winRate, 1)}% (${s.wins}/${s.count})`],
    ['average', <Pnl key="a" value={s.average} locale={locale} />],
    ['avgWin', <Pnl key="w" value={s.avgWin} locale={locale} />],
    ['avgLoss', <Pnl key="l" value={s.avgLoss} locale={locale} />],
    ['best', extreme(s.best)],
    ['worst', extreme(s.worst)],
  ];

  return (
    <Panel title={t('title')}>
      {s.count === 0 ? (
        <p className="mt-3 text-sm text-text-muted">{t('empty')}</p>
      ) : (
        <>
          <dl className="num mt-3 grid grid-cols-2 gap-4 2xl:grid-cols-4">
            {items.map(([k, v]) => (
              <div key={k}>
                <dt className="text-xs text-text-muted">
                  {STAT_TERMS[k] ? <Term id={STAT_TERMS[k]}>{t(k)}</Term> : t(k)}
                </dt>
                <dd className="mt-1 text-sm font-semibold">{v}</dd>
              </div>
            ))}
          </dl>
          {journal.monthly.length > 0 && (
            <div className="mt-6">
              <p className="mb-2 text-xs text-text-muted">{t('monthly')}</p>
              <BarChart
                signed
                locale={locale}
                ariaLabel={t('monthly')}
                series={[{ key: 'pnl', label: t('total') }]}
                groups={journal.monthly.slice(-12).map((m) => ({
                  label: `${m.month.slice(5)}/${m.month.slice(2, 4)}`,
                  values: [m.pnl],
                }))}
                format={(v) => formatSignedCompact(locale, v)}
              />
            </div>
          )}
          {journal.byTag.length > 0 && (
            <ScrollTable label={t('byTag')} className="@container mt-6">
              <table className="w-full text-sm">
                <thead className="text-xs text-text-muted">
                  <tr className="border-b border-hairline">
                    <th className={`${tagHead} text-left`}>{t('byTag')}</th>
                    <th className={`${tagHead} text-right`}>{t('count')}</th>
                    <th className={`${tagHead} text-right`}>
                      <Term id="winRate">{t('winRate')}</Term>
                    </th>
                    <th className={`${tagHead} text-right`}>{t('total')}</th>
                  </tr>
                </thead>
                <tbody>
                  {journal.byTag.map((g) => (
                    <tr key={g.tag} className="border-b border-hairline last:border-0">
                      <td className={`min-w-18 @min-[24rem]:min-w-22 ${tagX} py-2 wrap-anywhere`}>{g.tag}</td>
                      <td className={tagCell}>{g.count}</td>
                      <td className={tagCell}>
                        {g.winRate === null ? '—' : `${formatNumber(locale, g.winRate, 1)}%`}
                      </td>
                      <td className={tagCell}>
                        <Pnl value={g.total} locale={locale} />
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </ScrollTable>
          )}
        </>
      )}
    </Panel>
  );
}
