'use client';

import { useLocale, useTranslations } from 'next-intl';
import { cn } from '@/shared/utils/cn';
import { formatDate } from '@/shared/utils/format';
import { formatNumber, formatPct, formatPrice, formatSignedPct, signTone } from '../lib/format';
import type { Technical } from '../types';

/**
 * The numbers the AI text was written from, frozen at the time of the reading. The live table above keeps
 * moving; this list does not, so the text and its numbers always agree.
 */
export function ReadingNumbers({ technical: x, generatedAt }: { technical: Technical; generatedAt: string }) {
  const t = useTranslations('insight');
  const locale = useLocale();
  const at = {
    time: formatDate(locale, generatedAt, { hour: '2-digit', minute: '2-digit' }),
    date: formatDate(locale, generatedAt, { day: '2-digit', month: '2-digit' }),
  };
  const row = (key: string, value: string, note?: string, tone?: string) => ({ key, value, note, tone });
  const rows = [
    row('close', formatPrice(locale, x.lastClose), formatDate(locale, x.lastDate, { dateStyle: 'medium' })),
    row('rsi14', formatNumber(locale, x.rsi14, 1)),
    row('macdHistogram', formatNumber(locale, x.macdHistogram, 3)),
    row('sma20', formatPrice(locale, x.sma20)),
    row('sma50', formatPrice(locale, x.sma50)),
    row('sma200', formatPrice(locale, x.sma200)),
    row('adx14', formatNumber(locale, x.adx14, 1)),
    row('atr14', formatPct(locale, x.atr14Pct)),
    row(
      'volumeRatio',
      x.volumeRatio20 === null ? '—' : `${formatNumber(locale, x.volumeRatio20)}×`,
      x.volumeBasis === 'same_time' && x.volumeAsOf
        ? t('technical.volumeSameTime', { time: x.volumeAsOf })
        : undefined,
    ),
    row('change120', formatSignedPct(locale, x.change120), undefined, signTone(x.change120)),
    row('change250', formatSignedPct(locale, x.change250), undefined, signTone(x.change250)),
  ];
  return (
    <section aria-label={t('reading.numbersTitle')}>
      <h3 className="text-sm font-medium">{t('reading.numbersTitle')}</h3>
      <p className="mt-0.5 text-xs text-text-muted">{t('reading.analyzedAt', at)}</p>
      <dl className="num mt-2 grid gap-x-6 gap-y-1 text-sm sm:grid-cols-2">
        {rows.map((r) => (
          <div key={r.key} className="flex items-baseline justify-between gap-3">
            <dt className="text-text-muted">{t(`technical.rows.${r.key}`)}</dt>
            <dd className={cn('text-right font-semibold', r.tone)}>
              {r.value}
              {r.note && <span className="ml-2 text-xs font-normal text-text-muted">{r.note}</span>}
            </dd>
          </div>
        ))}
      </dl>
    </section>
  );
}
