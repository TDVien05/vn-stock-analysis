'use client';

import { useLocale, useTranslations } from 'next-intl';
import { useState } from 'react';
import { LoadError, useLoadError } from '@/shared/components/data';
import { Button, Skeleton } from '@/shared/components/ui';
import { formatNumber } from '@/shared/utils/format';
import { BOARD_PAGE_SIZE } from '../api/stocks-api';
import { useBoard } from '../hooks/use-stocks';
import type { BoardCriteria, Sort } from '../types';
import { BoardTable } from './board-table';

/** The symbols matching the criteria, one page at a time, sorted by the server. */
export function BoardResults({ criteria, q = '' }: { criteria: BoardCriteria; q?: string }) {
  const t = useTranslations('stocks');
  const locale = useLocale();
  const [sort, setSort] = useState<Sort | null>(null);
  // The page belongs to one filter: another filter starts at page 1 again.
  const filter = JSON.stringify([criteria, q, sort]);
  const [at, setAt] = useState({ filter, page: 1 });
  const page = at.filter === filter ? at.page : 1;
  const board = useBoard({ criteria, q, sort, page });
  const { data, isFetching } = board;
  const loadError = useLoadError(board);
  const pages = data ? Math.max(1, Math.ceil(data.total / BOARD_PAGE_SIZE)) : 1;

  if (loadError) {
    return (
      <LoadError
        className="mt-4"
        message={t('catalog.loadError')}
        onRetry={() => void board.refetch()}
        retrying={isFetching}
      />
    );
  }
  if (!data) {
    return (
      <div className="mt-4 space-y-2">
        {Array.from({ length: 6 }, (_, i) => (
          <Skeleton key={i} className="h-9 w-full" />
        ))}
      </div>
    );
  }
  return (
    <div aria-busy={isFetching}>
      <p className="mt-4 text-xs text-text-muted" role="status">
        {t('catalog.count', { count: formatNumber(locale, data.total) })}
        {data.coverage.withData < data.coverage.listed &&
          ` · ${t('coverage', {
            count: formatNumber(locale, data.coverage.withData),
            total: formatNumber(locale, data.coverage.listed),
          })}`}
      </p>
      {data.items.length === 0 ? (
        <p className="mt-3 text-sm text-text-muted">{t('catalog.empty')}</p>
      ) : (
        <BoardTable endOfDay rows={data.items} sort={sort} onSort={setSort} label={t('catalogTab')} />
      )}
      {pages > 1 && (
        <div className="mt-3 flex items-center justify-between">
          <Button variant="ghost" disabled={page <= 1} onClick={() => setAt({ filter, page: page - 1 })}>
            {t('catalog.prev')}
          </Button>
          <span className="num text-xs text-text-muted">
            {page} / {pages}
          </span>
          <Button variant="ghost" disabled={page >= pages} onClick={() => setAt({ filter, page: page + 1 })}>
            {t('catalog.next')}
          </Button>
        </div>
      )}
    </div>
  );
}
