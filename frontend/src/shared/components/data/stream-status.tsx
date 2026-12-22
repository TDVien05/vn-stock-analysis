'use client';

import { useTranslations } from 'next-intl';
import type { StreamStatus } from '@/shared/lib/sse-client';
import { cn } from '@/shared/utils/cn';

const DOT: Record<StreamStatus, string> = {
  live: 'bg-tone-good',
  connecting: 'bg-warning',
  offline: 'bg-text-muted/50',
};

/** Realtime link state: plain text with a small dot (not a pill). */
export function StreamStatusText({ status }: { status: StreamStatus }) {
  const t = useTranslations('common.stream');
  return (
    <span className="inline-flex items-center gap-1.5 text-xs text-text-muted">
      <span
        aria-hidden
        className={cn('size-1.5 rounded-full', DOT[status])}
      />
      {t(status)}
    </span>
  );
}
