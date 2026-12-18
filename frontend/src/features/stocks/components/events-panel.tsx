'use client';

import { useLocale, useTranslations } from 'next-intl';
import { Panel, Skeleton } from '@/shared/components/ui';
import { ApiError } from '@/shared/lib/http-client';
import { formatDate } from '@/shared/utils/format';
import { useStockEvents } from '../hooks/use-stocks';

/** Upcoming dividends, rights and meetings of one symbol, as DNSE publishes them (past ones are not listed). */
export function EventsPanel({ symbol }: { symbol: string }) {
  const t = useTranslations('stocks.events');
  const locale = useLocale();
  const q = useStockEvents(symbol);
  const events = q.data?.events;
  const failed = q.error && !(q.error instanceof ApiError && q.error.code === 'no_data');

  return (
    <Panel title={t('title')}>
      {q.isLoading ? (
        <Skeleton className="mt-3 h-12 w-full" />
      ) : !events ? (
        <p className="mt-3 text-sm text-text-muted">{failed ? t('error') : t('noData')}</p>
      ) : events.length === 0 ? (
        <p className="mt-3 text-sm text-text-muted">{t('empty')}</p>
      ) : (
        <ul className="mt-1 divide-y divide-hairline">
          {events.map((e) => (
            <li
              key={`${e.name}-${e.exDate}-${e.recordDate}-${e.processDate}-${e.description}`}
              className="flex flex-wrap justify-between gap-x-8 gap-y-2 py-3 text-sm"
            >
              <div className="min-w-0 flex-1 basis-72">
                <p className="font-medium text-text">{e.name || t('unnamed')}</p>
                {e.description && <p className="mt-0.5 break-words text-text-muted">{e.description}</p>}
              </div>
              <dl className="num flex flex-wrap gap-x-6 gap-y-2">
                {(['exDate', 'recordDate', 'processDate'] as const).map((k) => (
                  <div key={k}>
                    <dt className="text-xs text-text-muted">{t(k)}</dt>
                    <dd className="mt-0.5">{e[k] ? formatDate(locale, e[k]) : '—'}</dd>
                  </div>
                ))}
              </dl>
            </li>
          ))}
        </ul>
      )}
      {q.data && <p className="mt-2 text-xs text-text-muted">{t('source')}</p>}
    </Panel>
  );
}
