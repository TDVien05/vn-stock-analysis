'use client';

import { useLocale, useTranslations } from 'next-intl';
import { Panel, Skeleton } from '@/shared/components/ui';
import { ApiError } from '@/shared/lib/http-client';
import { formatDate, formatNumber } from '@/shared/utils/format';
import { useCompany, useStock } from '../hooks/use-stocks';

/** Sector, shares, market cap, leadership and major shareholders, from the admin's CSV import. */
export function CompanyPanel({ symbol }: { symbol: string }) {
  const t = useTranslations('stocks.company');
  const locale = useLocale();
  const q = useCompany(symbol);
  const last = useStock(symbol).data?.price?.last;
  const c = q.data;

  if (!c) {
    return (
      <Panel title={t('title')}>
        {q.isLoading ? (
          <div className="mt-3 space-y-3">
            <Skeleton className="h-12 w-full" />
            <Skeleton className="h-24 w-full" />
          </div>
        ) : (
          <p className="mt-3 text-sm text-text-muted">
            {q.error instanceof ApiError && q.error.status === 404 ? t('noData') : t('error')}
          </p>
        )}
      </Panel>
    );
  }

  // Prices are in thousand VND; the cap is shown in billion VND.
  const cap = c.sharesOutstanding !== null && last ? (c.sharesOutstanding * last * 1000) / 1e9 : null;
  const th = 'py-2 font-medium';
  return (
    <Panel title={t('title')}>
      <dl className="num mt-3 grid grid-cols-2 gap-x-6 gap-y-3 text-sm sm:grid-cols-3">
        <div>
          <dt className="text-xs text-text-muted">{t('sector')}</dt>
          <dd className="mt-0.5 break-words">{c.sector || '—'}</dd>
        </div>
        <div>
          <dt className="text-xs text-text-muted">{t('shares')}</dt>
          <dd className="mt-0.5">
            {c.sharesOutstanding === null
              ? '—'
              : t('sharesValue', { value: formatNumber(locale, c.sharesOutstanding) })}
          </dd>
        </div>
        <div>
          <dt className="text-xs text-text-muted" title={t('capHint')}>
            {t('cap')}
          </dt>
          <dd className="mt-0.5">
            {cap === null ? '—' : t('capValue', { value: formatNumber(locale, cap, cap >= 1000 ? 0 : 1) })}
          </dd>
        </div>
      </dl>
      <div className="mt-4 grid gap-x-8 gap-y-5 border-t border-hairline pt-4 lg:grid-cols-2">
        <div>
          <h3 className="text-xs font-medium text-text-muted">{t('leaders')}</h3>
          {c.leaders.length === 0 ? (
            <p className="mt-2 text-sm text-text-muted">—</p>
          ) : (
            <ul className="mt-1 divide-y divide-hairline text-sm">
              {c.leaders.map((l, i) => (
                <li key={i} className="py-2">
                  <span className="font-medium text-text">{l.name}</span>
                  <span className="text-text-muted"> · {l.position}</span>
                </li>
              ))}
            </ul>
          )}
        </div>
        <div>
          <h3 className="text-xs font-medium text-text-muted">{t('shareholders')}</h3>
          {c.shareholders.length === 0 ? (
            <p className="mt-2 text-sm text-text-muted">—</p>
          ) : (
            <table className="mt-1 w-full text-sm">
              <caption className="sr-only">{t('shareholders')}</caption>
              <thead className="text-xs text-text-muted">
                <tr>
                  <th scope="col" className={`${th} text-left`}>
                    {t('holder')}
                  </th>
                  <th scope="col" className={`${th} pl-3 text-right`}>
                    {t('percent')}
                  </th>
                </tr>
              </thead>
              <tbody>
                {c.shareholders.map((s, i) => (
                  <tr key={i} className="border-t border-hairline">
                    <td className="break-words py-2">{s.name}</td>
                    <td className="num whitespace-nowrap py-2 pl-3 text-right">
                      {formatNumber(locale, s.percent, 2)}%
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </div>
      <p className="mt-3 text-xs text-text-muted">
        {t('updated', { date: formatDate(locale, c.importedAt) })}
      </p>
    </Panel>
  );
}
