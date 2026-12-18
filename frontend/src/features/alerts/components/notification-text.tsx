'use client';

import { useLocale, useTranslations } from 'next-intl';
import { Link } from '@/i18n/navigation';
import { formatNumber } from '@/shared/utils/format';
import type { Notification } from '../types';

/** What happened, in one sentence. News links out to the article (http/https only). */
export function NotificationText({ n }: { n: Notification }) {
  const t = useTranslations('alerts');
  const locale = useLocale();
  const digits = n.kind === 'volume_spike' ? 1 : 2;
  return (
    <>
      <Link href={`/stocks/${n.symbol}`} className="font-semibold hover:underline">
        {n.symbol}
      </Link>{' '}
      {n.kind === 'news' ? (
        /^https?:\/\//i.test(n.url) ? (
          <a href={n.url} target="_blank" rel="noopener noreferrer" className="underline-offset-4 hover:underline">
            {n.title}
          </a>
        ) : (
          n.title
        )
      ) : (
        <span className="num">
          {t(`fired.${n.kind}`, {
            value: formatNumber(locale, n.value, digits),
            threshold: formatNumber(locale, n.threshold, digits),
          })}
        </span>
      )}
    </>
  );
}
