'use client';

import { useLocale, useTranslations } from 'next-intl';
import { formatDate } from '@/shared/utils/format';
import type { DataStatus } from '../types';

/** Tells when the last bar is not a final, current one. Nothing for a closed session. */
export function DataNotice({ status, lastDate }: { status: DataStatus; lastDate: string }) {
  const t = useTranslations('insight.dataState');
  const locale = useLocale();
  if (status.state === 'closed') return null;
  const text = t(status.state, { date: formatDate(locale, lastDate) });
  if (status.state === 'stale') {
    return (
      <p role="status" className="rounded-lg border border-hairline bg-fill px-3 py-2 text-sm text-text">
        {text}
      </p>
    );
  }
  return <p className="text-xs text-text-muted">{text}</p>;
}
