'use client';

import type { UseQueryResult } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useState } from 'react';
import { Button } from '@/shared/components/ui';
import { cn } from '@/shared/utils/cn';

/**
 * The error of a query that has nothing to show, else null. It is kept while the query tries again: TanStack
 * goes back to "loading" on every refetch, which would flash a skeleton and repeat the alert at each poll.
 */
export function useLoadError(q: Pick<UseQueryResult<unknown>, 'data' | 'error' | 'errorUpdatedAt'>): unknown {
  const [last, setLast] = useState<unknown>(null);
  if (q.error && q.error !== last) setLast(q.error);
  if (q.data !== undefined) return null;
  return q.error ?? (q.errorUpdatedAt > 0 ? last : null);
}

/** Shown when data could not be loaded (DESIGN.md B12): never an empty state, which would be untrue. */
export function LoadError({
  onRetry,
  retrying,
  message,
  className,
}: {
  onRetry: () => void;
  retrying: boolean;
  message?: string;
  className?: string;
}) {
  const t = useTranslations('common.loadError');
  return (
    <div role="alert" className={cn('flex flex-wrap items-center gap-x-3 gap-y-2 text-sm', className)}>
      <p className="text-danger">{message ?? t('message')}</p>
      {/* aria-disabled, not disabled: a disabled button would drop the keyboard focus at every retry. */}
      <Button
        size="sm"
        variant="secondary"
        aria-disabled={retrying}
        className={retrying ? 'cursor-not-allowed opacity-50' : undefined}
        onClick={() => !retrying && onRetry()}
      >
        {t('retry')}
      </Button>
    </div>
  );
}
