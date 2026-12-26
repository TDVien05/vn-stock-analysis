'use client';

import { useLocale, useTranslations } from 'next-intl';
import { Notice } from '@/shared/components/ui';
import { formatDate } from '@/shared/utils/format';
import type { DataStatus } from '../types';

/** Tells when the last bar is not a final, current one. Nothing for a closed session. */
export function DataNotice({ status, lastDate }: { status: DataStatus; lastDate: string }) {
  const t = useTranslations('insight.dataState');
  const locale = useLocale();
  if (status.state === 'closed') return null;
  const text = t(status.state, { date: formatDate(locale, lastDate) });
  if (status.state === 'stale') {
    return <Notice kind="warning">{text}</Notice>;
  }
  return <p className="text-xs text-text-muted">{text}</p>;
}
